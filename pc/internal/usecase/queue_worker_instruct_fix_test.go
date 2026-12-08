package usecase

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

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
	}{
		{
			name: "直し終えて長さが同じなら内容の版を1増やして完了にし、写しを消す", durationMs: 183000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantPrompted: true,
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
				CreatedAt: workerNow, UpdatedAt: workerNow,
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
			run.agents.err = tt.agentErr

			if tt.result != nil {
				run.agents.result = tt.result
			}

			folder := filepath.Join(run.project.FolderPath(), "videos", "v1")
			run.files.files[filepath.Join(folder, "index.html")] = []byte("前の動画")

			run.w.drain(t.Context())

			checkApplyFix(t, run, r, record.ID, applyFixWant{
				state: tt.wantState, content: tt.wantContent, cutCheck: tt.wantCutCheck,
				restored: tt.wantRestored, summary: tt.wantSummary, folder: folder,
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

	var (
		mu           sync.Mutex
		jobEnded     bool
		endedAtStore []bool
	)

	// 作成の AI が道具を呼び、中核が声の作業を始めた様子。セッションが終わると止まり、少し後に止まりきる
	run.agents.onPrompt = func() {
		sess := run.w.AppToolSession()
		if sess.Work == nil || !sess.Work.Start() {
			t.Error("作成中のセッションで作業を始められない")

			return
		}

		go func() {
			defer sess.Work.End()

			<-sess.Done
			time.Sleep(20 * time.Millisecond)

			mu.Lock()
			jobEnded = true
			mu.Unlock()
		}()
	}
	run.files.restoreHook = func() {
		mu.Lock()

		endedAtStore = append(endedAtStore, jobEnded)
		mu.Unlock()
	}

	run.w.drain(t.Context())

	mu.Lock()
	defer mu.Unlock()

	if !slices.Equal(endedAtStore, []bool{true}) {
		t.Errorf("写しで戻したときに作業が止まりきっていたか = %v, want [true]", endedAtStore)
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
