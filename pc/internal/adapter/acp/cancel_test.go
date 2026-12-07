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

	time.AfterFunc(300*time.Millisecond, func() { cancel(usecase.ErrRequestCanceled) })

	start := time.Now()

	got, err := runSession(ctx, lc, usecase.AgentPrompt{
		Agent: agentconnection.AgentClaudeCode, Cwd: dir, Text: "行列を3分で",
	}, func(usecase.AgentUpdate) {})
	if err != nil {
		t.Fatalf("runSession() error = %v", err)
	}

	if elapsed := time.Since(start); elapsed < requestCancelWait {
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
