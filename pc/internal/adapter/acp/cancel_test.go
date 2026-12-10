//go:build !windows

package acp

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestCancelWaitOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		cause error
		want  time.Duration
	}{
		{name: "依頼の取り消しなら10秒待つ", cause: usecase.ErrRequestCanceled, want: requestCancelWait},
		{name: "PC アプリの終了（理由なしで止めた）なら5秒待つ", want: cancelWait},
		{name: "ほかの理由で止めたら5秒待つ", cause: errors.New("止めた"), want: cancelWait},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancelCause(t.Context())
			cancel(tt.cause)

			if got := cancelWaitOf(ctx); got != tt.want {
				t.Errorf("cancelWaitOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 依頼を取り消すと session/cancel を送り、返らなければ10秒待ってから、部品（子のプロセス）と、部品が別のグループで
// 起こした命令（孫のプロセス）を止める（設計書の「作成のAIに取り消しを送る」）。台本の部品は session/cancel に答えない。
func TestRunSession_requestCancel(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	lc, reasons := startFakeAgent(t, "hang", dir)
	agentPID := lc.cmd.Process.Pid

	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)

	canceled := cancelOnPrompt(ctx, dir, func() { cancel(usecase.ErrRequestCanceled) })

	got, err := runSession(ctx, lc, usecase.AgentPrompt{
		Agent: agentconnection.AgentClaudeCode, Cwd: dir, Text: "行列を3分で",
	}, func(usecase.AgentUpdate) {})

	// 待ち時間は、取り消した時から測る
	canceledAt := canceledAfterPrompt(t, dir, canceled)

	if err != nil {
		t.Fatalf("runSession() error = %v", err)
	}

	if elapsed := time.Since(canceledAt); elapsed < requestCancelWait {
		t.Errorf("返るまで %v, want 取り消しの待ち時間 %v 以上", elapsed, requestCancelWait)
	}

	if want := (usecase.AgentResult{StopReason: string(sdk.StopReasonCancelled)}); *got != want {
		t.Errorf("runSession() = %+v, want %+v", *got, want)
	}

	select {
	case reason := <-reasons:
		if reason != agentconnection.ReasonExited {
			t.Errorf("部品が終わった理由 = %q, want %q", reason, agentconnection.ReasonExited)
		}

	case <-time.After(stopMargin):
		t.Fatal("部品が止まらない")
	}

	grandchild, err := strconv.Atoi(readRecord(t, dir, "child"))
	if err != nil {
		t.Fatal(err)
	}

	waitGone(t, agentPID)
	waitGone(t, grandchild)
}

func TestWaitStopped(t *testing.T) {
	t.Parallel()

	const short = 300 * time.Millisecond

	tests := []struct {
		name  string
		first time.Duration
		// answerAt は答えが返る時。0 なら返らない
		answerAt time.Duration
		// shutdownAt は終了が来る時。0 なら来ない
		shutdownAt time.Duration
		wantMin    time.Duration
		wantMax    time.Duration
	}{
		{
			name: "答えが返れば、上限を待たずに戻る", first: requestCancelWait, answerAt: short,
			wantMin: short, wantMax: cancelWait,
		},
		{
			name: "答えも終了も来なければ、上限で戻る", first: short,
			wantMin: short, wantMax: cancelWait,
		},
		{
			name: "取り消しの10秒の間に終了が来たら、待ち始めてから5秒で戻る", first: requestCancelWait, shutdownAt: short,
			wantMin: cancelWait, wantMax: cancelWait + 2*time.Second,
		},
		{
			name: "上限が5秒より短ければ、終了が来ても延ばさない", first: short * 2, shutdownAt: short,
			wantMin: short * 2, wantMax: cancelWait,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			answers := make(chan struct{}, 1)
			shutdown := make(chan struct{})

			// 答えと終了を予約する前に測り始める（予約の後に測ると、戻るまでが予約の時より短く見える）
			start := time.Now()

			if tt.answerAt > 0 {
				time.AfterFunc(tt.answerAt, func() { answers <- struct{}{} })
			}

			if tt.shutdownAt > 0 {
				time.AfterFunc(tt.shutdownAt, func() { close(shutdown) })
			}

			waitStopped(answers, make(chan struct{}), tt.first, shutdown)

			if elapsed := time.Since(start); elapsed < tt.wantMin || elapsed > tt.wantMax {
				t.Errorf("戻るまで %v, want %v〜%v", elapsed, tt.wantMin, tt.wantMax)
			}
		})
	}
}

// 依頼の取り消しの10秒を待っている間に PC アプリを閉じると、取り消しを始めた時から5秒で部品と孫を止める（終了の手順8）。
func TestRunSession_shutdownWhileCanceling(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	lc, _ := startFakeAgent(t, "hang", dir)
	agentPID := lc.cmd.Process.Pid

	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)

	shutdown := make(chan struct{})

	// 取り消しを始めてから少し後に閉じる
	canceled := cancelOnPrompt(ctx, dir, func() {
		cancel(usecase.ErrRequestCanceled)
		time.AfterFunc(700*time.Millisecond, func() { close(shutdown) })
	})

	in := usecase.AgentPrompt{Agent: agentconnection.AgentClaudeCode, Cwd: dir, Text: "行列を3分で", Shutdown: shutdown}
	_, err := runSession(ctx, lc, in, func(usecase.AgentUpdate) {})

	// 待ち時間は、取り消しを始めた時から測る
	canceledAt := canceledAfterPrompt(t, dir, canceled)

	if err != nil {
		t.Fatalf("runSession() error = %v", err)
	}

	if elapsed := time.Since(canceledAt); elapsed < cancelWait || elapsed >= requestCancelWait {
		t.Errorf("返るまで %v, want 終了の待ち時間 %v 以上、取り消しの %v 未満", elapsed, cancelWait, requestCancelWait)
	}

	grandchild, err := strconv.Atoi(readRecord(t, dir, "child"))
	if err != nil {
		t.Fatal(err)
	}

	waitGone(t, agentPID)
	waitGone(t, grandchild)
}
