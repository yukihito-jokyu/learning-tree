package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// queueControlNow は、運転の操作のテストの今の時刻。
var queueControlNow = time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)

// queueControlCase は、止める・再開するの1つの場合。
type queueControlCase struct {
	name       string
	row        queuecontrol.Record
	repoErr    error // 設定すると記録の読み書きがすべてこのエラーを返す
	wantState  string
	wantRow    queuecontrol.Record
	wantNotify bool
	wantWoken  int
	wantErr    error
}

func TestQueueControlUsecase_Pause(t *testing.T) {
	t.Parallel()

	before := queueControlNow.Add(-time.Hour)
	running := request.NewID()

	tests := []queueControlCase{
		{
			name: "作成中があれば止める予約にし、作成キューの変化を知らせる",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateActive,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState: "stopping",
			wantRow: queuecontrol.Record{
				RunState: queuecontrol.RunStateStopping, RunningRequestID: running, UpdatedAt: queueControlNow,
			},
			wantNotify: true,
		},
		{
			name:       "作成中が無ければすぐ止め、作成キューの変化を知らせる",
			row:        queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: before},
			wantState:  "stopped",
			wantRow:    queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: queueControlNow},
			wantNotify: true,
		},
		{
			name: "止める予約への送り直しは、記録を変えず知らせずに stopping を返す",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateStopping,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState: "stopping",
			wantRow: queuecontrol.Record{
				RunState:         queuecontrol.RunStateStopping,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
		},
		{
			name:      "止まっているときの送り直しは、記録を変えず知らせずに stopped を返す",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
			wantState: "stopped",
			wantRow:   queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
		},
		{
			name:    "記録を読み書きできなければ誤りを返し、知らせない",
			row:     queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: before},
			repoErr: errFake,
			wantRow: queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: before},
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runQueueControlCase(t, tt, (*QueueControlUsecase).Pause)
		})
	}
}

func TestQueueControlUsecase_Resume(t *testing.T) {
	t.Parallel()

	before := queueControlNow.Add(-time.Hour)
	running := request.NewID()

	tests := []queueControlCase{
		{
			name: "止める予約なら動いているに戻す。処理役は作成中の1本の後に続けて取り出すので起こさない",
			row: queuecontrol.Record{
				RunState:         queuecontrol.RunStateStopping,
				RunningRequestID: running,
				UpdatedAt:        before,
			},
			wantState: "active",
			wantRow: queuecontrol.Record{
				RunState: queuecontrol.RunStateActive, RunningRequestID: running, UpdatedAt: queueControlNow,
			},
			wantNotify: true,
		},
		{
			name:       "止まっていれば動いているにし、知らせて処理役を起こす",
			row:        queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
			wantState:  "active",
			wantRow:    queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: queueControlNow},
			wantNotify: true,
			wantWoken:  1,
		},
		{
			name:      "動いているときの送り直しは、記録を変えず知らせず起こさずに active を返す",
			row:       queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: before},
			wantState: "active",
			wantRow:   queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: before},
		},
		{
			name:    "記録を読み書きできなければ誤りを返し、知らせず起こさない",
			row:     queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
			repoErr: errFake,
			wantRow: queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: before},
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runQueueControlCase(t, tt, (*QueueControlUsecase).Resume)
		})
	}
}

func TestQueueControlUsecase_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		state   queuecontrol.RunState
		repoErr error
		wantErr error
	}{
		{name: "動いている", state: queuecontrol.RunStateActive},
		{name: "止める予約", state: queuecontrol.RunStateStopping},
		{name: "止まっている", state: queuecontrol.RunStateStopped},
		{name: "記録を読めなければ誤りを返す", state: queuecontrol.RunStateActive, repoErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			queue := &fakeQueueControlRepository{row: queuecontrol.Record{RunState: tt.state}, err: tt.repoErr}
			uc := NewQueueControlUsecase(queue, fakeTxManager{}, &fakeNotifier{}, &fakeQueueWaker{})

			out, err := uc.Get(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && out.RunState != string(tt.state) {
				t.Errorf("Get() = %q, want %q", out.RunState, tt.state)
			}
		})
	}
}

// 設計書の確認「作成中の依頼が1件、待ちが1件ある / キューを止め、作成中を終わらせ、再開する / 止めた直後はstopping、
// 作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す」。
func TestQueueControlUsecase_withWorker(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode, request.AgentClaudeCode)
	uc := newWorkerQueueControl(run)

	var paused *QueueControlOutput

	// 1本目を作っている間に止める
	run.agents.onPrompt = func() {
		if paused != nil {
			return
		}

		out, err := uc.Pause(t.Context())
		if err != nil {
			t.Errorf("Pause() error = %v", err)
			return
		}

		paused = out
	}

	run.w.drain(t.Context())

	if paused == nil || paused.RunState != "stopping" {
		t.Fatalf("作成中に止めた答え = %+v, want stopping", paused)
	}

	first, second := waiting[0].request.ID(), waiting[1].request.ID()
	if run.requests.get(first).State() != request.StateDone ||
		run.requests.get(second).State() != request.StateWaiting {
		t.Fatalf("止めた後 = %s・%s, want done・waiting", run.requests.get(first).State(), run.requests.get(second).State())
	}

	if got := run.queue.current(); got.RunState != queuecontrol.RunStateStopped || got.RunningRequestID != "" {
		t.Fatalf("作成中が終わった後の記録 = %+v, want stopped で実行枠が空", got)
	}

	// 再開すると処理役が起こされ、待ちを取り出す
	out, err := uc.Resume(t.Context())
	if err != nil || out.RunState != "active" {
		t.Fatalf("Resume() = %+v, %v, want active", out, err)
	}

	select {
	case <-run.w.wake:
	default:
		t.Fatal("再開しても処理役が起こされない")
	}

	run.w.drain(t.Context())

	if got := run.requests.get(second).State(); got != request.StateDone {
		t.Errorf("再開した後の2本目 = %s, want done", got)
	}

	if prompts := len(run.agents.promptsSent()); prompts != 2 {
		t.Errorf("作成の AI に送った数 = %d, want 2", prompts)
	}
}

// 止めるのと処理役のほかの動きが前後したときの記録。
func TestQueueControlUsecase_Pause_withWorker(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// setup は、処理役を動かす前に、止めるときと、止めた後に行うことを決める
		setup       func(t *testing.T, run *workerRun, uc *QueueControlUsecase, first request.ID)
		wantFirst   request.State
		wantSecond  request.State
		wantPrompts int
	}{
		{
			name: "取り出す前に止めると、起こされても取り出さない（もう一度試すで待ちに戻して起こしたときも同じ）",
			setup: func(t *testing.T, run *workerRun, uc *QueueControlUsecase, _ request.ID) {
				t.Helper()

				if _, err := uc.Pause(t.Context()); err != nil {
					t.Fatal(err)
				}

				run.w.Wake()
			},
			wantFirst: request.StateWaiting, wantSecond: request.StateWaiting,
		},
		{
			name: "止める予約の後に作成中を取り消すと、取り消し済みになったところで止まり、次を取り出さない",
			setup: func(t *testing.T, run *workerRun, uc *QueueControlUsecase, first request.ID) {
				t.Helper()

				run.agents.block = true
				pauseWhileRunning(t, run, uc, func() {
					markCanceling(t, run, first)
					run.w.Cancel(first)
				})
			},
			wantFirst: request.StateCanceled, wantSecond: request.StateWaiting, wantPrompts: 1,
		},
		{
			name: "止める予約の後に作成中が失敗しても、止まって次を取り出さない",
			setup: func(t *testing.T, run *workerRun, uc *QueueControlUsecase, _ request.ID) {
				t.Helper()

				run.agents.err = errors.New("作成の AI がエラーを返した")
				run.agents.result = nil
				pauseWhileRunning(t, run, uc, func() {})
			},
			wantFirst: request.StateFailed, wantSecond: request.StateWaiting, wantPrompts: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode, request.AgentClaudeCode)
			first := waiting[0].request.ID()

			tt.setup(t, run, newWorkerQueueControl(run), first)
			run.w.drain(t.Context())

			got1, got2 := run.requests.get(first).State(), run.requests.get(waiting[1].request.ID()).State()
			if got1 != tt.wantFirst || got2 != tt.wantSecond {
				t.Errorf("依頼 = %s・%s, want %s・%s", got1, got2, tt.wantFirst, tt.wantSecond)
			}

			if row := run.queue.current(); row.RunState != queuecontrol.RunStateStopped || row.RunningRequestID != "" {
				t.Errorf("記録 = %+v, want stopped で実行枠が空", row)
			}

			if n := len(run.agents.promptsSent()); n != tt.wantPrompts {
				t.Errorf("作成の AI に送った数 = %d, want %d", n, tt.wantPrompts)
			}
		})
	}
}

// 止める予約のままアプリを終了すると、作成中の依頼は失敗になり、記録は止まったまま残る（次の起動でも取り出さない）。
func TestQueueControlUsecase_Pause_shutdown(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode, request.AgentClaudeCode)
	uc := newWorkerQueueControl(run)
	started := make(chan struct{})
	run.agents.started = started
	run.agents.block = true

	ctx, cancel := context.WithCancel(t.Context())
	errs := make(chan error, 1)

	go func() { errs <- run.w.Run(ctx) }()

	<-started

	if out, err := uc.Pause(t.Context()); err != nil || out.RunState != "stopping" {
		t.Fatalf("Pause() = %+v, %v, want stopping", out, err)
	}

	cancel()

	if err := <-errs; err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := run.requests.get(waiting[0].request.ID()); got.State() != request.StateFailed ||
		got.ErrorSummary() != summaryShutdown {
		t.Errorf("作成中だった依頼 = %s %q, want failed %q", got.State(), got.ErrorSummary(), summaryShutdown)
	}

	if got := run.requests.get(waiting[1].request.ID()).State(); got != request.StateWaiting {
		t.Errorf("待ちの依頼 = %s, want waiting", got)
	}

	if row := run.queue.current(); row.RunState != queuecontrol.RunStateStopped || row.RunningRequestID != "" {
		t.Errorf("終了した後の記録 = %+v, want stopped で実行枠が空", row)
	}
}

func runQueueControlCase(
	t *testing.T,
	tt queueControlCase,
	op func(uc *QueueControlUsecase, ctx context.Context) (*QueueControlOutput, error),
) {
	t.Helper()

	queue := &fakeQueueControlRepository{row: tt.row, err: tt.repoErr}
	notifier := &fakeNotifier{}
	waker := &fakeQueueWaker{}
	uc := NewQueueControlUsecase(queue, fakeTxManager{}, notifier, waker)
	uc.now = func() time.Time { return queueControlNow }

	out, err := op(uc, t.Context())
	if !errors.Is(err, tt.wantErr) {
		t.Fatalf("error = %v, want %v", err, tt.wantErr)
	}

	if tt.wantErr == nil && out.RunState != tt.wantState {
		t.Errorf("RunState = %q, want %q", out.RunState, tt.wantState)
	}

	queue.err = nil
	if got := queue.current(); got != tt.wantRow {
		t.Errorf("記録 = %+v, want %+v", got, tt.wantRow)
	}

	var wantCalls []string
	if tt.wantNotify {
		wantCalls = []string{"queue_changed:"}
	}

	if !slices.Equal(notifier.calls, wantCalls) || notifier.calledInTx != 0 {
		t.Errorf("知らせ = %v（トランザクションの中で %d 回）, want %v をコミットの後に", notifier.calls, notifier.calledInTx, wantCalls)
	}

	if waker.count() != tt.wantWoken {
		t.Errorf("処理役を起こした回数 = %d, want %d", waker.count(), tt.wantWoken)
	}
}

// newWorkerQueueControl は、処理役と同じ記録を読み書きし、処理役を起こす運転の操作を作る。
func newWorkerQueueControl(run *workerRun) *QueueControlUsecase {
	uc := NewQueueControlUsecase(run.queue, fakeTxManager{}, run.notifier, run.w)
	uc.now = func() time.Time { return workerNow }

	return uc
}

// pauseWhileRunning は、1本目を作っている間（作成の AI に指示文を送ったところ）に止め、stopping が返ることを確かめてから then を行う。
func pauseWhileRunning(t *testing.T, run *workerRun, uc *QueueControlUsecase, then func()) {
	t.Helper()

	run.agents.onPrompt = func() {
		if out, err := uc.Pause(t.Context()); err != nil || out.RunState != "stopping" {
			t.Errorf("作成中の Pause() = %+v, %v, want stopping", out, err)
		}

		then()
	}
}
