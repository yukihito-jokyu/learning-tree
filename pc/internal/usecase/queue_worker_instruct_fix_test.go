package usecase

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestQueueWorker_drain_instructFix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		durationMs int64
		result     *AgentResult
		agentErr   error
		checkErr   error
		videoState video.State
		wantState  request.State
		// wantContent は動画の内容の版、wantCutCheck は子の派生に印を付けたか、wantRestored は写しで戻したか、
		// wantPrompted は作成の AI に送ったか
		wantContent  int64
		wantCutCheck bool
		wantRestored bool
		wantPrompted bool
		wantSummary  string
		// sceneVoices は、直した後のデッキのシーンごとの声の記録。wantVoice は記録に残る動画の声（空なら前の voicevox:3 のまま）
		sceneVoices []string
		wantVoice   string
		// voiceUnready は、作成の AI に送っている間に、声の道具が TTS_NOT_READY を返したか
		voiceUnready bool
	}{
		{
			name: "直し終えて長さが同じなら内容の版を1増やして完了にし、写しを消す", durationMs: 183000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantPrompted: true,
			sceneVoices: []string{"voicevox:3", "voicevox:3"},
		},
		{
			name: "作成の AI がシーンの声を作り直していたら、その声を動画の声として記録する", durationMs: 183000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantPrompted: true,
			sceneVoices: []string{"voicevox:8", "voicevox:8"}, wantVoice: "voicevox:8",
		},
		{
			name: "シーンの声がそろっていなければ、動画の声の記録を変えない", durationMs: 183000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantPrompted: true,
			sceneVoices: []string{"voicevox:8", "voicevox:3"},
		},
		{
			name: "声の記録が無いシーンがあれば、動画の声の記録を変えない", durationMs: 183000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantPrompted: true,
			sceneVoices: []string{"voicevox:8", ""},
		},
		{
			name: "長さが変わったら子の派生に切り出し点を確かめてほしい印を付ける", durationMs: 190000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantCutCheck: true,
			wantPrompted: true,
		},
		{
			name: "作成の AI が作り終えずに止まったら失敗にし、写しで動画のフォルダを戻す", durationMs: 183000,
			result: &AgentResult{StopReason: "max_tokens"}, videoState: video.StateReady,
			wantState: request.StateFailed, wantContent: 3, wantRestored: true, wantPrompted: true,
			wantSummary: "作成のAIが作り終えずに止まった: max_tokens",
		},
		{
			name: "声の道具が TTS_NOT_READY を返し、声を作れないまま直し終えたら失敗にし、写しで戻す", durationMs: 183000,
			videoState: video.StateReady, voiceUnready: true,
			wantState: request.StateFailed, wantContent: 3, wantRestored: true, wantPrompted: true,
			wantSummary: summaryTTSNotReady,
		},
		{
			name: "直した動画の検査が通らなければ失敗にし、写しで戻す", durationMs: 183000,
			checkErr: &StepError{Output: "エラー 2 件"}, videoState: video.StateReady,
			wantState: request.StateFailed, wantContent: 3, wantRestored: true, wantPrompted: true,
			wantSummary: "作り直した動画の検査が通らない: usecase: step failed: エラー 2 件",
		},
		{
			name: "作成の AI が上限に当たったら待ちに戻し、写しで戻す（作りかけのフォルダは消さない）", durationMs: 183000,
			agentErr:   &agentconnection.SessionError{Failure: agentconnection.FailureUsageLimited},
			videoState: video.StateReady, wantState: request.StateWaiting, wantContent: 3, wantRestored: true,
			wantPrompted: true,
		},
		{
			name: "動画が削除されていたら作成の AI に送らずに失敗にする", durationMs: 183000, videoState: video.StateDeleted,
			wantState: request.StateFailed, wantContent: 3,
			wantSummary: "動画が完了していないか削除されたため手直しできない",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, _ := newWorkerRun(t)

			record := video.Record{
				ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
				State: video.StateReady, DurationMs: 183000, ContentRevision: 3, Revision: 5,
				Voice: "voicevox:3", CreatedAt: workerNow, UpdatedAt: workerNow,
			}

			r, err := request.NewInstructFix(request.InstructFix{
				Video: video.Reconstruct(record), Instruction: "2つ目の場面の図を大きくして",
				Agent: request.AgentClaudeCode, QueuePosition: 1,
			}, workerNow)
			if err != nil {
				t.Fatal(err)
			}

			record.State = tt.videoState
			run.videos.videos = []*video.Video{video.Reconstruct(record)}
			run.requests.requests = []*request.Request{r}
			run.commands.inspection = &VideoInspection{DurationMs: tt.durationMs}
			run.decks.err = tt.checkErr
			run.decks.voices = tt.sceneVoices
			run.agents.err = tt.agentErr

			if tt.result != nil {
				run.agents.result = tt.result
			}

			if tt.voiceUnready {
				run.agents.onPrompt = func() { run.w.AppToolSession().Voice.markUnready() }
			}

			folder := filepath.Join(run.project.FolderPath(), "videos", "v1")
			run.files.files[filepath.Join(folder, "index.html")] = []byte("前の動画")

			run.w.drain(t.Context())

			checkApplyFix(t, run, r, record.ID, applyFixWant{
				state: tt.wantState, content: tt.wantContent, cutCheck: tt.wantCutCheck,
				restored: tt.wantRestored, summary: tt.wantSummary, folder: folder,
				voice: cmp.Or(tt.wantVoice, "voicevox:3"),
			})
			checkInstructPrompt(t, run, folder, tt.wantPrompted)
		})
	}
}

// 指示での手直しが失敗して写しで戻せなかったときは、手直しの前に戻せなかったことを知らせる（声の作り直しの文にしない）。
func TestQueueWorker_drain_instructFixRestoreFailed(t *testing.T) {
	t.Parallel()

	run, _ := newWorkerRun(t)
	v := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
		State: video.StateReady, DurationMs: 183000, ContentRevision: 3, Revision: 5,
		CreatedAt: workerNow, UpdatedAt: workerNow,
	})

	r, err := request.NewInstructFix(request.InstructFix{
		Video: v, Instruction: "直す", Agent: request.AgentClaudeCode, QueuePosition: 1,
	}, workerNow)
	if err != nil {
		t.Fatal(err)
	}

	run.videos.videos = []*video.Video{v}
	run.requests.requests = []*request.Request{r}
	run.agents.result = &AgentResult{StopReason: "refusal"}
	run.files.restoreErr = errFake

	run.w.drain(t.Context())

	notices := strings.Join(run.notifier.calls, "\n")
	if !strings.Contains(notices, noticeInstructBackupFailed) || strings.Contains(notices, noticeBackupFailed) {
		t.Errorf("知らせ = %v, want %q だけ", run.notifier.calls, noticeInstructBackupFailed)
	}
}

// 作成の AI が始めた声の作業（voice_speak・deck_voice）が続いている間に作り終えずに止まったら、その作業を止めて
// 止まりきるのを待ってから写しで戻す（戻した動画のフォルダへ、止める前の作業が書き続けないように）。
func TestQueueWorker_drain_instructFixWaitsToolWork(t *testing.T) {
	t.Parallel()

	run, _ := newWorkerRun(t)
	v := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
		State: video.StateReady, DurationMs: 183000, ContentRevision: 3, Revision: 5,
		CreatedAt: workerNow, UpdatedAt: workerNow,
	})

	r, err := request.NewInstructFix(request.InstructFix{
		Video: v, Instruction: "直す", Agent: request.AgentClaudeCode, QueuePosition: 1,
	}, workerNow)
	if err != nil {
		t.Fatal(err)
	}

	run.videos.videos = []*video.Video{v}
	run.requests.requests = []*request.Request{r}
	run.agents.result = &AgentResult{StopReason: "max_tokens"}

	probe := &toolWorkProbe{}
	run.agents.onPrompt = func() { probe.start(t, run) }
	run.files.restoreHook = probe.record

	run.w.drain(t.Context())

	if got := probe.seen(); !slices.Equal(got, []bool{true}) {
		t.Errorf("写しで戻したときに作業が止まりきっていたか = %v, want [true]", got)
	}
}

// checkInstructPrompt は、作成の AI に、直す動画のフォルダを作業の場所と出力先にして、直したいことを送ったかを確かめる。
// 作りかけのフォルダのように動画のフォルダを消していないことも確かめる。
func checkInstructPrompt(t *testing.T, run *workerRun, folder string, wantPrompted bool) {
	t.Helper()

	if slices.Contains(run.folders.removedAll, folder) {
		t.Errorf("removedAll = %v, want 動画のフォルダ %s を消さない", run.folders.removedAll, folder)
	}

	if !wantPrompted {
		if len(run.agents.prompts) != 0 {
			t.Errorf("prompts = %d, want 0", len(run.agents.prompts))
		}

		return
	}

	if len(run.agents.prompts) != 1 {
		t.Fatalf("prompts = %d, want 1", len(run.agents.prompts))
	}

	p := run.agents.prompts[0]
	if p.Cwd != folder || p.OutputFolder != folder || !strings.Contains(p.Text, "2つ目の場面の図を大きくして") {
		t.Errorf("prompt = cwd %s, output %s, text %q, want 動画のフォルダ %s で直したいことを送る",
			p.Cwd, p.OutputFolder, p.Text, folder)
	}
}
