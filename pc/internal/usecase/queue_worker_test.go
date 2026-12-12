package usecase

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

// workerNow は、処理役のテストの今の時刻。
var workerNow = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

// workerRun は、処理役と、処理役が読み書きする fake。
type workerRun struct {
	w        *QueueWorker
	project  *project.Project
	requests *fakeRequestQueueRepository
	videos   *fakeVideoRepository
	queue    *fakeQueueControlRepository
	logs     *fakeRequestLogRepository
	agents   *fakeAgentSessionClient
	commands *fakeCommandRunner
	folders  *fakeFolderClient
	images   *fakeImageWaker
	notifier *fakeNotifier
	files    *fakeVideoFileClient
	decks    *fakeMotionDeckClient
	tts      *fakeLocalTTSClient
	// YouTube に上げる依頼で使う
	uploads     *fakeYouTubeUploadRepository
	youtube     *fakeYouTubeUploadClient
	credentials *fakeCredentialStore
	voicevox    *fakeVoicevoxClient
	// YouTube の設定を変える依頼で使う。hides は、取り消しより先に上がった動画を非公開にする依頼を入れる記録
	update *fakeYouTubeUpdateClient
	hides  *fakeRequestRepository
	// reuploads は、YouTube で動画が消えていたときに、同じ run に入れた上げ直す依頼の記録
	reuploads *fakeReuploads
	// publications と relay は説明文の公開ページの住所を、publisher は上げ終えた後に起こした公開の処理役を見る
	publications *fakePublicationRepository
	relay        *fakeRelayCredentials
	publisher    *fakePublicationWaker
	// notifications はスマホへの知らせを置いた記録、notificationWaker は知らせを送る処理役を起こした回数を見る
	notifications     *fakeRequestNotificationRepository
	notificationWaker *fakeNotificationWaker
}

// waitingRequest は、待ちの依頼と、その依頼で作る作成中の動画。
type waitingRequest struct {
	request *request.Request
	video   *video.Video
}

func TestQueueWorker_drain(t *testing.T) {
	t.Parallel()

	resetAt := workerNow.Add(2 * time.Hour)

	tests := []drainCase{
		{
			name:        "作り終えて出力がそろうと、依頼を完了・動画を完了にし、実行枠を空ける",
			agents:      []request.Agent{request.AgentClaudeCode},
			wantStates:  []request.State{request.StateDone},
			wantReady:   true,
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:        "続けて待ちの依頼を上から1本ずつ作る",
			agents:      []request.Agent{request.AgentClaudeCode, request.AgentClaudeCode},
			wantStates:  []request.State{request.StateDone, request.StateDone},
			wantReady:   true,
			wantPrompts: 2,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:       "依頼の AI とつながっていないと取り出さない",
			agents:     []request.Agent{request.AgentCodex},
			wantStates: []request.State{request.StateWaiting},
			wantSlot:   queuecontrol.Record{RunState: queuecontrol.RunStateActive},
		},
		{
			name:        "先頭の依頼の AI とつながっていなければ飛ばし、次の依頼を作る。ほかの AI へは移さない",
			agents:      []request.Agent{request.AgentCodex, request.AgentClaudeCode},
			wantStates:  []request.State{request.StateWaiting, request.StateDone},
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "キューを自動で進めるが 0 なら、1本終えたら止まり、次を取り出さない",
			agents: []request.Agent{request.AgentClaudeCode, request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.w.records.Settings = &fakeAppSettingRepository{
					settings: map[string]string{"auto_advance_queue": "0"},
				}
			},
			wantStates:  []request.State{request.StateDone, request.StateWaiting},
			wantReady:   true,
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: workerNow},
		},
		{
			name:   "キューが止まっていると取り出さない",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.queue.row.RunState = queuecontrol.RunStateStopped
			},
			wantStates: []request.State{request.StateWaiting},
			wantSlot:   queuecontrol.Record{RunState: queuecontrol.RunStateStopped},
		},
		{
			name:   "要る道具が足りないと取り出さず、足りない道具を知らせる",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.commands.missing = []string{"FFmpeg（入れ方）"}
			},
			wantStates: []request.State{request.StateWaiting},
			wantNotice: "notice:" + noticeMissingTools + "FFmpeg（入れ方）",
			wantSlot:   queuecontrol.Record{RunState: queuecontrol.RunStateActive},
		},
		{
			name:   "利用の上限に当たると、失敗にせず待ちに戻し、その AI を戻る時刻まで取り出さない",
			agents: []request.Agent{request.AgentClaudeCode, request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{
					Failure: agentconnection.FailureUsageLimited, ResetAt: resetAt,
				}
			},
			wantStates:  []request.State{request.StateWaiting, request.StateWaiting},
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
			wantResetAt: resetAt,
		},
		{
			name:   "上限が戻る時刻が今より後でなければ1時間後にし、休まずに取り出し直さない",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{
					Failure: agentconnection.FailureUsageLimited, ResetAt: workerNow.Add(-time.Minute),
				}
			},
			wantStates:  []request.State{request.StateWaiting},
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
			wantResetAt: workerNow.Add(usageLimitRetry),
		},
		{
			name:   "上限が戻る時刻が答えに無ければ1時間後にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{Failure: agentconnection.FailureUsageLimited}
			},
			wantStates:  []request.State{request.StateWaiting},
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
			wantResetAt: workerNow.Add(usageLimitRetry),
		},
		{
			name:   "道具を確かめられないと取り出さず、記録の誤りではなく道具を確かめられないことを学習者向けの文で知らせる",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.commands.missingErr = errFake
			},
			wantStates: []request.State{request.StateWaiting},
			wantNotice: "notice:" + noticeToolCheck,
			wantSlot:   queuecontrol.Record{RunState: queuecontrol.RunStateActive},
		},
		{
			name:   "記録を読めないと、誤りの中身を混ぜずに記録を読み書きできないことを知らせる",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.queue.err = errFake
			},
			wantStates: []request.State{request.StateWaiting},
			wantNotice: "notice:" + noticeWorkerFailed,
			wantSlot:   queuecontrol.Record{RunState: queuecontrol.RunStateActive},
		},
		{
			name:   "ログインが要ると失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{Failure: agentconnection.FailureLoginRequired}
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: summaryLoginNeeded,
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "依頼のモデルに変えられないと、別のモデルで作らずに失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{Failure: agentconnection.FailureModelUnavailable}
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: summaryModelUnavailable,
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "接続が切れると失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{Failure: agentconnection.FailureDisconnected}
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: summaryDisconnected,
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "許可の要求を断った後は、end_turn で終わっても失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.result = &AgentResult{StopReason: "end_turn", Rejected: "execute rm -rf"}
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: "許可しない操作を求めたため止めた: execute rm -rf",
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "声の道具が TTS_NOT_READY を返し、声を作れないまま作り終えたら、動画を完了にせず失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.onPrompt = func() { run.w.AppToolSession().Voice.markUnready() }
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: summaryTTSNotReady,
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "end_turn 以外で終わると失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.agents.result = &AgentResult{StopReason: "max_tokens"}
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: "作成のAIが作り終えずに止まった: max_tokens",
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "出力先のフォルダに動画がそろっていないと失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.commands.inspectErr = errFake
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: "出力先のフォルダに動画がそろっていない",
			wantPrompts: 1,
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
		{
			name:   "作業の場所が無いと、作成の AI を呼ばずに失敗にする",
			agents: []request.Agent{request.AgentClaudeCode},
			prepare: func(run *workerRun) {
				run.folders.writable = nil
			},
			wantStates:  []request.State{request.StateFailed},
			wantSummary: "作業の場所が無いか書き込めない",
			wantSlot:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: workerNow},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, tt.agents...)
			if tt.prepare != nil {
				tt.prepare(run)
			}

			run.w.drain(t.Context())

			tt.checkRecords(t, run, waiting)
			tt.checkSignals(t, run)
		})
	}
}

func TestQueueWorker_drain_model(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		model string
	}{
		{name: "依頼のモデルを作成の AI に渡す", model: "haiku"},
		{name: "モデルを指定しない依頼は空で渡す（AIの既定のまま）", model: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode)
			r := waiting[0].request
			run.requests.requests[0] = request.Reconstruct(request.Record{
				ID: r.ID(), ProjectID: r.ProjectID(), VideoID: r.VideoID(), Kind: r.Kind(), Origin: r.Origin(),
				TemplateID: r.TemplateID(), Agent: r.Agent(), Model: tt.model, Instruction: r.Instruction(),
				State: r.State(), QueuePosition: r.QueuePosition(), CreatedAt: r.CreatedAt(),
			})

			run.w.drain(t.Context())

			prompts := run.agents.promptsSent()
			if len(prompts) != 1 || prompts[0].Model != tt.model {
				t.Fatalf("送った指示 = %+v, want モデル %q の1つ", prompts, tt.model)
			}
		})
	}
}

func TestQueueWorker_drain_done(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode)
	run.agents.updates = []AgentUpdate{
		{Kind: AgentUpdateMessage, Text: "台本を書きます"},
		{Kind: AgentUpdateTool, Text: "mcp__learning-tree__voice_speak"},
	}
	run.w.newKey = func() string { return "key-1" }

	var during AppToolSession

	run.agents.onPrompt = func() { during = run.w.AppToolSession() }

	run.w.drain(t.Context())

	r, v := waiting[0].request, waiting[0].video
	folder := "/work/p1/" + v.FolderName()

	// アプリの道具の鍵は、作成中の間だけ、その依頼と出力先に結びつけて持つ
	done := during.Done
	during.Done = nil

	checkSessionShared(t, &during)

	if want := (AppToolSession{RequestID: r.ID(), Key: "key-1", Folder: folder}); during != want {
		t.Errorf("作成中の道具のセッション = %+v, want %+v", during, want)
	}

	// 実行を終えたら、voice_speak が続ける合成を止められるよう Done が閉じている
	select {
	case <-done:
	default:
		t.Errorf("作り終えた後も道具のセッションの Done が閉じていない（nil なら %v）", done == nil)
	}

	if after := run.w.AppToolSession(); after != (AppToolSession{}) {
		t.Errorf("作り終えた後の道具のセッション = %+v, want 空", after)
	}

	prompts := run.agents.promptsSent()
	if len(prompts) != 1 || prompts[0].Cwd != "/work/p1" || prompts[0].OutputFolder != folder ||
		prompts[0].Agent != agentconnection.AgentClaudeCode ||
		prompts[0].RequestID != r.ID().String() || prompts[0].ToolKey != "key-1" ||
		!strings.HasPrefix(prompts[0].Text, "行列を3分で") || !strings.Contains(prompts[0].Text, folder) ||
		!strings.Contains(prompts[0].Text, "voicevox:8") {
		t.Errorf("送った指示文 = %+v", prompts)
	}

	got := run.requests.get(r.ID())
	if got.Revision() != 2 || !got.StartedAt().Equal(workerNow) || !got.FinishedAt().Equal(workerNow) {
		t.Errorf("完了した依頼 = 版 %d・始め %v・終わり %v", got.Revision(), got.StartedAt(), got.FinishedAt())
	}

	if gotV := run.videos.videos[0]; gotV.DurationMs() != 183000 || gotV.Revision() != 1 {
		t.Errorf("完了した動画 = 長さ %d・版 %d", gotV.DurationMs(), gotV.Revision())
	}

	// 作る前に、前の作りかけのフォルダを消す
	if !slices.Equal(run.folders.removedAll, []string{folder}) {
		t.Errorf("消したフォルダ = %v, want %v", run.folders.removedAll, []string{folder})
	}

	wantLogs := []string{
		"info message: 台本を書きます",
		"info tool: mcp__learning-tree__voice_speak",
		"info 完了した",
	}
	if logs := run.logs.of(r.ID()); !slices.Equal(logs, wantLogs) {
		t.Errorf("ログ = %v, want %v", logs, wantLogs)
	}

	if !slices.Contains(run.notifier.calls, "map_changed:"+run.project.ID().String()) ||
		!slices.Contains(run.notifier.calls, "queue_changed:"+r.ID().String()) || run.notifier.calledInTx != 0 {
		t.Errorf("知らせ = %v（トランザクションの中で %d 回）", run.notifier.calls, run.notifier.calledInTx)
	}

	// 待ちと作成中が無くなったので、音声のサーバーを止める
	if run.commands.stopCount() != 1 {
		t.Errorf("音声のサーバーを止めた回数 = %d, want 1", run.commands.stopCount())
	}
}

func TestQueueWorker_progress(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode)
	started := make(chan struct{})
	run.agents.started = started
	run.agents.block = true
	run.agents.updates = []AgentUpdate{
		{Kind: AgentUpdateMessage, Text: "台本を書きます"},
		{Kind: AgentUpdateTool, Text: "mcp__learning-tree__voice_speak"},
		{Kind: AgentUpdateMessage, Text: "声を作っています"},
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})

	go func() {
		defer close(done)

		run.w.drain(ctx)
	}()

	<-started

	got := run.w.Progress()
	if got.RequestID != waiting[0].request.ID() || got.Stage != request.StageVoice ||
		got.LastLine != "声を作っています" || len(got.Limits) != 0 {
		t.Errorf("Progress() = %+v, want 作成中・声・最後の1行「声を作っています」・上限なし", got)
	}

	cancel()
	<-done
}

func TestQueueWorker_Run(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode)
	started := make(chan struct{})
	run.agents.started = started
	run.agents.block = true

	ctx, cancel := context.WithCancel(t.Context())
	errs := make(chan error, 1)

	go func() { errs <- run.w.Run(ctx) }()

	<-started
	cancel()

	if err := <-errs; err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// 終了の手順8：作成中の依頼は失敗にし、実行枠を空け、音声のサーバーを止める
	got := run.requests.get(waiting[0].request.ID())
	if got.State() != request.StateFailed || got.ErrorSummary() != summaryShutdown {
		t.Errorf("依頼 = %s %q, want failed %q", got.State(), got.ErrorSummary(), summaryShutdown)
	}

	if run.queue.current().RunningRequestID != "" {
		t.Errorf("実行枠が空いていない: %+v", run.queue.current())
	}

	if run.commands.stopCount() != 1 {
		t.Errorf("音声のサーバーを止めた回数 = %d, want 1", run.commands.stopCount())
	}
}

func TestQueueWorker_Run_wake(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentCodex)

	ctx, cancel := context.WithCancel(t.Context())
	errs := make(chan error, 1)

	go func() { errs <- run.w.Run(ctx) }()

	// つながっていないので取り出さない。つながったら起こされて取り出す
	run.agents.mu.Lock()
	run.agents.connected[agentconnection.AgentCodex] = true
	run.agents.mu.Unlock()
	run.w.Wake()

	waitFor(t, "依頼が完了する", func() bool {
		return run.requests.get(waiting[0].request.ID()).State() == request.StateDone
	})

	cancel()

	if err := <-errs; err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestQueueWorker_runOnce_concurrent(t *testing.T) {
	t.Parallel()

	run, _ := newWorkerRun(t, request.AgentClaudeCode, request.AgentClaudeCode)
	started := make(chan struct{})
	run.agents.started = started
	run.agents.block = true

	ctx, cancel := context.WithCancel(t.Context())

	var wg sync.WaitGroup

	for range 2 {
		wg.Go(func() {
			// 負けた方は取り出さずに戻り、勝った方は ctx の停止で失敗にして戻る。どちらも記録の誤りは無い
			if _, err := run.w.runOnce(ctx); err != nil {
				t.Errorf("runOnce() error = %v", err)
			}
		})
	}

	<-started

	// 同時に2回起こしても、作成中の依頼は1本だけ
	running, err := run.requests.ListByState(t.Context(), request.StateRunning)
	if err != nil {
		t.Fatal(err)
	}

	if len(running) != 1 || len(run.queue.claims) != 1 {
		t.Errorf("作成中 %d 本・実行枠の確保 %d 回, want 1 本・1 回", len(running), len(run.queue.claims))
	}

	cancel()
	wg.Wait()
}

func TestQueueWorker_Run_recover(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		running   bool
		recordErr error
		wantState request.State
		wantErr   error
	}{
		{name: "作成中の依頼を失敗にし、中断の理由をログに書いて実行枠を空ける", running: true, wantState: request.StateFailed},
		{name: "作成中の依頼が無ければ何もしない", wantState: request.StateWaiting},
		{name: "記録を読めなければ、依頼を取り出さずにエラーを包んで返す", running: true, recordErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode)
			r := waiting[0].request

			if tt.running {
				startRunning(t, run, r)
			}

			run.requests.err = tt.recordErr

			// 止めた ctx で回すと、回復処理だけをして、依頼を取り出さずに戻る
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			err := run.w.Run(ctx)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if n := len(run.agents.promptsSent()); n != 0 {
					t.Errorf("指示文を送った回数 = %d, want 0", n)
				}

				return
			}

			checkRecovered(t, run, r.ID(), tt.running, tt.wantState)
		})
	}
}

// newWorkerRun は、プロジェクトのフォルダが書き込める処理役を作る。依頼は agents の順に待ちに並ぶ。
func newWorkerRun(t *testing.T, agents ...request.Agent) (*workerRun, []waitingRequest) {
	t.Helper()

	p := project.Reconstruct(project.Record{
		ID: project.NewID(), Name: "線形代数", FolderPath: "/work/p1", Voice: "voicevox:8",
		CreatedAt: workerNow, UpdatedAt: workerNow, OpenedAt: workerNow,
	})

	run := &workerRun{
		project:  p,
		requests: &fakeRequestQueueRepository{},
		videos:   &fakeVideoRepository{},
		queue:    &fakeQueueControlRepository{row: queuecontrol.Record{RunState: queuecontrol.RunStateActive}},
		logs:     &fakeRequestLogRepository{},
		agents: &fakeAgentSessionClient{
			connected: map[agentconnection.Agent]bool{
				agentconnection.AgentClaudeCode: true,
				agentconnection.AgentCodex:      false,
			},
			result: &AgentResult{StopReason: "end_turn"},
		},
		commands:     &fakeCommandRunner{inspection: &VideoInspection{DurationMs: 183000}},
		folders:      &fakeFolderClient{writable: []string{p.FolderPath()}},
		images:       &fakeImageWaker{},
		notifier:     &fakeNotifier{},
		files:        newFakeVideoFileClient(map[string][]byte{}),
		decks:        &fakeMotionDeckClient{},
		tts:          &fakeLocalTTSClient{},
		uploads:      &fakeYouTubeUploadRepository{},
		publications: &fakePublicationRepository{},
		relay:        &fakeRelayCredentials{},
		publisher:    &fakePublicationWaker{},
		youtube:      &fakeYouTubeUploadClient{},
		credentials: &fakeCredentialStore{
			client:  youtubeaccount.ReconstructClient("client-id", "client-secret"),
			account: youtubeaccount.Reconstruct("the-refresh", "UC1", "学習チャンネル"),
		},
		voicevox: &fakeVoicevoxClient{speakers: []VoicevoxSpeaker{
			{ID: 8, Name: "春日部つむぎ", Style: "ノーマル"}, {ID: 3, Name: "ずんだもん", Style: "ノーマル"},
		}},
		update:            &fakeYouTubeUpdateClient{},
		hides:             &fakeRequestRepository{},
		reuploads:         &fakeReuploads{maxPosition: 6},
		notifications:     &fakeRequestNotificationRepository{},
		notificationWaker: &fakeNotificationWaker{},
	}

	var waiting []waitingRequest

	for i, a := range agents {
		v := video.Reconstruct(video.Record{
			ID: video.NewID(), ProjectID: p.ID(), Title: "行列", FolderName: "videos/v" + string(rune('1'+i)),
			State: video.StateMaking, CreatedAt: workerNow, UpdatedAt: workerNow,
		})
		r := request.Reconstruct(request.Record{
			ID: request.NewID(), ProjectID: p.ID(), VideoID: v.ID(), Kind: request.KindRootCreate,
			Origin: request.OriginPC, TemplateID: template.NewID(), Agent: a, Instruction: "行列を3分で",
			State: request.StateWaiting, QueuePosition: int64(i + 1), CreatedAt: workerNow,
		})

		run.videos.videos = append(run.videos.videos, v)
		run.requests.requests = append(run.requests.requests, r)
		waiting = append(waiting, waitingRequest{request: r, video: v})
	}

	run.w = NewQueueWorker(
		QueueWorkerRecords{
			Requests:       run.requests,
			Videos:         run.videos,
			Projects:       &fakeProjectRepository{projects: []*project.Project{p}},
			Settings:       &fakeAppSettingRepository{settings: map[string]string{}},
			QueueControl:   run.queue,
			Logs:           run.logs,
			Fixes:          run.videos,
			Params:         run.requests,
			YouTubeUploads: run.uploads,
			Publications:   run.publications,

			YouTubeUpdateRequests: run.hides,
			Reuploads:             run.reuploads,
			Notifications:         run.notifications,
		},
		QueueWorkerClients{
			Agents: run.agents, Commands: run.commands, Folders: run.folders, Images: run.images,
			Decks: run.decks, TTS: run.tts, Files: run.files,
			YouTube: run.youtube, Credentials: run.credentials, Voicevox: run.voicevox, YouTubeUpdate: run.update,
			Relay: run.relay, Publisher: run.publisher, Notifier: run.notificationWaker,
		},
		recordingTxManager{},
		run.notifier,
	)
	run.w.now = func() time.Time { return workerNow }

	return run, waiting
}

// startRunning は、r を作成中にして実行枠を埋めた記録にする（PCアプリが作成中に止まった後の記録）。
func startRunning(t *testing.T, run *workerRun, r *request.Request) {
	t.Helper()

	started := copyRequest(r)
	if err := started.Start(workerNow); err != nil {
		t.Fatal(err)
	}

	run.requests.requests = []*request.Request{started}
	run.queue.row = queuecontrol.Record{RunState: queuecontrol.RunStateActive, RunningRequestID: r.ID()}
}

// drainCase は、TestQueueWorker_drain の1つの場合。
type drainCase struct {
	name string
	// agents は、待ちに並べる依頼の作成の AI を順に
	agents  []request.Agent
	prepare func(run *workerRun)
	// wantStates は、依頼の状態を待ちの並びの順に
	wantStates []request.State
	// wantSummary は、最初の依頼の失敗の要約の頭
	wantSummary string
	wantReady   bool
	wantPrompts int
	wantNotice  string
	wantSlot    queuecontrol.Record
	// wantResetAt は、Claude Code の上限が戻る時刻。ゼロの値なら上限なし
	wantResetAt time.Time
}

// checkRecords は、依頼・動画・実行枠の記録を確かめる。
func (tt drainCase) checkRecords(t *testing.T, run *workerRun, waiting []waitingRequest) {
	t.Helper()

	states := make([]request.State, 0, len(waiting))
	for _, wr := range waiting {
		states = append(states, run.requests.get(wr.request.ID()).State())
	}

	if !slices.Equal(states, tt.wantStates) {
		t.Fatalf("状態 = %v, want %v", states, tt.wantStates)
	}

	summary := run.requests.get(waiting[0].request.ID()).ErrorSummary()
	if !strings.HasPrefix(summary, tt.wantSummary) || (tt.wantSummary == "") != (summary == "") {
		t.Errorf("失敗の要約 = %q, want %q で始まる", summary, tt.wantSummary)
	}

	if got := run.videos.videos[0].State() == video.StateReady; got != tt.wantReady {
		t.Errorf("動画が完了 = %v, want %v", got, tt.wantReady)
	}

	// 完了にした動画には、作った声としてプロジェクトの声（voicevox:8）を記録する
	if wantVoice := map[bool]string{true: "voicevox:8"}[tt.wantReady]; run.videos.videos[0].Voice() != wantVoice {
		t.Errorf("ナレーションの声 = %q, want %q", run.videos.videos[0].Voice(), wantVoice)
	}

	if got := run.queue.current(); got != tt.wantSlot {
		t.Errorf("実行枠 = %+v, want %+v", got, tt.wantSlot)
	}
}

// checkSignals は、作成の AI へ送った指示文・画面への知らせ・処理役の様子を確かめる。
func (tt drainCase) checkSignals(t *testing.T, run *workerRun) {
	t.Helper()

	if got := len(run.agents.promptsSent()); got != tt.wantPrompts {
		t.Errorf("指示文を送った回数 = %d, want %d", got, tt.wantPrompts)
	}

	if tt.wantNotice != "" && !slices.Contains(run.notifier.calls, tt.wantNotice) {
		t.Errorf("知らせ = %v, want %q を含む", run.notifier.calls, tt.wantNotice)
	}

	// 失敗も、マップの帯に「失敗」を付けるので map_changed を知らせる
	mapChanged := "map_changed:" + run.project.ID().String()
	if slices.Contains(tt.wantStates, request.StateFailed) && !slices.Contains(run.notifier.calls, mapChanged) {
		t.Errorf("知らせ = %v, want %q を含む", run.notifier.calls, mapChanged)
	}

	// 作り終えた依頼ごとに、始まりと切り出し点の画面を撮るよう頼む。失敗・待ちに戻した依頼では頼まない
	var wantImages []string

	for _, st := range tt.wantStates {
		if st == request.StateDone {
			wantImages = append(wantImages, run.project.ID().String())
		}
	}

	if got := run.images.list(); !slices.Equal(got, wantImages) {
		t.Errorf("画面の画像を頼んだプロジェクト = %v, want %v", got, wantImages)
	}

	wantLimits := make(map[agentconnection.Agent]time.Time, 1)
	if !tt.wantResetAt.IsZero() {
		wantLimits[agentconnection.AgentClaudeCode] = tt.wantResetAt
	}

	progress := run.w.Progress()
	if progress.RequestID != "" || !maps.Equal(progress.Limits, wantLimits) {
		t.Errorf("Progress() = %+v, want 作成中なし・上限 %v", progress, wantLimits)
	}
}

// checkRecovered は、回復の後の依頼の状態・空いた実行枠と、作成中だった依頼のログと失敗の要約を確かめる。
func checkRecovered(t *testing.T, run *workerRun, id request.ID, wasRunning bool, wantState request.State) {
	t.Helper()

	got := run.requests.get(id)
	if got.State() != wantState || run.queue.current().RunningRequestID != "" {
		t.Errorf("依頼 = %s・実行枠 %+v, want %s・空", got.State(), run.queue.current(), wantState)
	}

	wantLogs, wantSummary := []string(nil), ""
	if wasRunning {
		wantLogs, wantSummary = []string{"error " + summaryInterrupted}, summaryInterrupted
	}

	if logs := run.logs.of(id); !slices.Equal(logs, wantLogs) || got.ErrorSummary() != wantSummary {
		t.Errorf("ログ = %v・失敗の要約 %q, want %v・%q", logs, got.ErrorSummary(), wantLogs, wantSummary)
	}
	// 失敗にした依頼は、帯の「失敗」を付けるために map_changed も出す（common.md の TR003）
	mapChanged := "map_changed:" + run.project.ID().String()
	if slices.Contains(run.notifier.calls, mapChanged) != wasRunning {
		t.Errorf("知らせ = %v, map_changed を出すか want %v", run.notifier.calls, wasRunning)
	}
}

// checkSessionShared は、作成中の道具のセッションに、処理役と道具が分け持つ Work と Voice があることを確かめ、比べやすいように外す。
func checkSessionShared(t *testing.T, sess *AppToolSession) {
	t.Helper()

	if sess.Work == nil {
		t.Error("作成中の道具のセッションに、続けている作業を数える Work が無い")
	}

	if sess.Voice == nil {
		t.Error("作成中の道具のセッションに、声の結果を持つ Voice が無い")
	}

	sess.Work, sess.Voice = nil, nil
}
