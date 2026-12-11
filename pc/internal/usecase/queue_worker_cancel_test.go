package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestQueueWorker_Cancel(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode, request.AgentClaudeCode)
	started := make(chan struct{})
	run.agents.started = started
	run.agents.block = true

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)

		run.w.drain(ctx)
	}()

	<-started

	first := waiting[0].request.ID()
	// 取り消しの usecase が確定した後の記録にしてから、処理役に止めるよう伝える
	markCanceling(t, run, first)
	run.w.Cancel(first)

	waitFor(t, "取り消した依頼が取り消し済みになる", func() bool {
		return run.requests.get(first).State() == request.StateCanceled
	})

	run.agents.mu.Lock()
	causes := slices.Clone(run.agents.causes)
	run.agents.mu.Unlock()

	if len(causes) != 1 || !errors.Is(causes[0], ErrRequestCanceled) {
		t.Errorf("作成の AI の ctx を止めた理由 = %v, want ErrRequestCanceled", causes)
	}

	if logs := run.logs.of(first); !slices.Contains(logs, "info 取り消した") {
		t.Errorf("ログ = %v, want 「取り消した」を含む", logs)
	}

	// 止めた後は実行枠が空き、次の待ちの依頼を取り出す
	waitFor(t, "次の依頼が作成中になる", func() bool {
		return run.requests.get(waiting[1].request.ID()).State() == request.StateRunning
	})

	// 動画とフォルダの fake は守りが無く、知らせの fake の calls もロックの外で読むので、処理役が書き終えてから読む。
	// 取り消し済みの保存の後にも知らせとフォルダの削除が続き、次の依頼を取り出すときにも書く。次の依頼の指示文を送った後は、
	// 作成の AI の返事を待って止まり、どれにも書かない（updates と onPrompt を設定していないので）
	waitFor(t, "次の依頼の指示文を送る", func() bool {
		return len(run.agents.promptsSent()) == 2
	})

	folder := run.project.FolderPath() + "/" + waiting[0].video.FolderName()
	if !slices.Contains(run.videos.deleted, waiting[0].video.ID()) || !slices.Contains(run.folders.removedAll, folder) {
		t.Errorf("消した動画 = %v・フォルダ = %v, want %s と %s", run.videos.deleted, run.folders.removedAll,
			waiting[0].video.ID(), folder)
	}

	if !slices.Contains(run.notifier.calls, "map_changed:"+run.project.ID().String()) {
		t.Errorf("知らせ = %v, want マップが変わったことを含む", run.notifier.calls)
	}

	run.agents.mu.Lock()
	shutdown := run.agents.prompts[0].Shutdown
	run.agents.mu.Unlock()

	// 作成の AI には、処理役の終了で閉じる通り道を渡す（取り消しの10秒の待ちを、終了なら5秒に縮めるため）
	select {
	case <-shutdown:
		t.Fatal("処理役を止める前に、終了の通り道が閉じている")
	default:
	}

	cancel()
	<-done

	select {
	case <-shutdown:
	case <-time.After(time.Second):
		t.Error("処理役を止めても、作成の AI に渡した終了の通り道が閉じない")
	}
}

func TestQueueWorker_Cancel_notRunning(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode)

	// 実行していない依頼を取り消しても何もしない（止める実行が無い）
	run.w.Cancel(waiting[0].request.ID())

	if got := run.requests.get(waiting[0].request.ID()).State(); got != request.StateWaiting {
		t.Errorf("状態 = %s, want waiting", got)
	}
}

// 設計書の確認「取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない」。
// 実行の結果がどれでも、結果の保存の時点で取り消し中なら取り消し済みにする。
func TestQueueWorker_finish_canceling(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		outcome outcome
	}{
		{name: "作り終えていても、取り消し済みにし、動画を完了にしない", outcome: outcome{kind: outcomeDone, durationMs: 183000}},
		{name: "作れなかったときも、失敗ではなく取り消し済みにする", outcome: failed("作成のAIがエラーを返した")},
		{name: "上限に当たったときも、待ちに戻さず取り消し済みにする", outcome: outcome{kind: outcomePostponed}},
		{name: "取り消しで止まったら、取り消し済みにする", outcome: outcome{kind: outcomeCanceled, summary: summaryCanceled}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode)
			r := waiting[0].request

			startRunning(t, run, r)
			markCanceling(t, run, r.ID())

			if err := run.w.finish(t.Context(), run.requests.get(r.ID()), tt.outcome); err != nil {
				t.Fatalf("finish() error = %v", err)
			}

			checkCanceled(t, run, waiting[0])
		})
	}
}

func TestQueueWorker_Run_recoverCanceling(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode)
	r := waiting[0].request

	// 取り消し中の依頼の停止を待つ間に PC アプリが止まった後の記録
	startRunning(t, run, r)
	markCanceling(t, run, r.ID())

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := run.w.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	checkCanceled(t, run, waiting[0])

	if !slices.Contains(run.notifier.calls, "queue_changed:"+r.ID().String()) {
		t.Errorf("知らせ = %v, want 作成キューが変わったことを含む", run.notifier.calls)
	}
}

// markCanceling は、id の依頼を、取り消しの usecase が確定した後と同じ取り消し中の記録にする。
func markCanceling(t *testing.T, run *workerRun, id request.ID) {
	t.Helper()

	r := copyRequest(run.requests.get(id))
	if err := r.Cancel(workerNow); err != nil {
		t.Fatal(err)
	}

	if err := run.requests.UpdateState(t.Context(), r); err != nil {
		t.Fatal(err)
	}
}

// checkCanceled は、依頼が取り消し済みで、動画の行と作りかけのフォルダが消え、実行枠が空いたことを確かめる。
func checkCanceled(t *testing.T, run *workerRun, wr waitingRequest) {
	t.Helper()

	got := run.requests.get(wr.request.ID())
	if got.State() != request.StateCanceled || got.FinishedAt().IsZero() {
		t.Errorf("依頼 = %s（終えた時刻 %v）, want canceled と終えた時刻", got.State(), got.FinishedAt())
	}

	if _, err := run.videos.FindByID(t.Context(), wr.video.ID()); !errors.Is(err, video.ErrNotFound) {
		t.Errorf("動画の行が残った: %v", err)
	}

	folder := run.project.FolderPath() + "/" + wr.video.FolderName()
	if !slices.Contains(run.folders.removedAll, folder) {
		t.Errorf("消したフォルダ = %v, want %s を含む", run.folders.removedAll, folder)
	}

	if run.queue.current().RunningRequestID != "" {
		t.Errorf("実行枠が空いていない: %+v", run.queue.current())
	}
}
