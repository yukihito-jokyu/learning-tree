package request_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestRequest_transitions(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	long := strings.Repeat("あ", 201)

	tests := []struct {
		name        string
		state       request.State
		do          func(r *request.Request) error
		wantState   request.State
		wantSummary string
		wantStarted bool
		wantEnded   bool
		wantErr     error
	}{
		{
			name: "待ちを取り出すと作成中になり、始めた時刻を持つ", state: request.StateWaiting,
			do:        func(r *request.Request) error { return r.Start(now) },
			wantState: request.StateRunning, wantStarted: true,
		},
		{
			name: "作成中は取り出せず ErrInvalidTransition", state: request.StateRunning,
			do: func(r *request.Request) error { return r.Start(now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "作成中を終えると完了になり、終えた時刻を持つ", state: request.StateRunning,
			do:        func(r *request.Request) error { return r.Complete(now) },
			wantState: request.StateDone, wantStarted: true, wantEnded: true,
		},
		{
			name: "待ちは完了にできず ErrInvalidTransition", state: request.StateWaiting,
			do: func(r *request.Request) error { return r.Complete(now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "作成中を失敗にすると、要約は最初の行の前後の空白を除いたものになる", state: request.StateRunning,
			do:        func(r *request.Request) error { return r.Fail("  接続が切れた \n詳しい理由", now) },
			wantState: request.StateFailed, wantSummary: "接続が切れた", wantStarted: true, wantEnded: true,
		},
		{
			name: "失敗の要約は 200 文字までに切り詰める", state: request.StateRunning,
			do:        func(r *request.Request) error { return r.Fail(long, now) },
			wantState: request.StateFailed, wantSummary: long[:len(long)-len("あ")], wantStarted: true, wantEnded: true,
		},
		{
			name: "失敗の要約が空なら ErrInvalidErrorSummary", state: request.StateRunning,
			do: func(r *request.Request) error { return r.Fail(" \n", now) }, wantErr: request.ErrInvalidErrorSummary,
		},
		{
			name: "取り消し中は失敗にできず ErrInvalidTransition", state: request.StateCanceling,
			do: func(r *request.Request) error { return r.Fail("止まった", now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "上限に当たった作成中は待ちに戻り、始めた時刻を消す", state: request.StateRunning,
			do:        func(r *request.Request) error { return r.Postpone() },
			wantState: request.StateWaiting,
		},
		{
			name: "失敗は上限で待ちに戻せず ErrInvalidTransition", state: request.StateFailed,
			do: func(r *request.Request) error { return r.Postpone() }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "完了は待ちに戻せず ErrInvalidTransition", state: request.StateDone,
			do: func(r *request.Request) error { return r.Postpone() }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "待ちを取り消すと、すぐ取り消し済みになり、終えた時刻を持つ", state: request.StateWaiting,
			do:        func(r *request.Request) error { return r.Cancel(now) },
			wantState: request.StateCanceled, wantEnded: true,
		},
		{
			name: "失敗を取り消すと、すぐ取り消し済みになる", state: request.StateFailed,
			do:        func(r *request.Request) error { return r.Cancel(now) },
			wantState: request.StateCanceled, wantEnded: true,
		},
		{
			name: "作成中を取り消すと取り消し中になり、まだ終えた時刻を持たない", state: request.StateRunning,
			do:        func(r *request.Request) error { return r.Cancel(now) },
			wantState: request.StateCanceling, wantStarted: true,
		},
		{
			name: "取り消し中は取り消しを受けず ErrInvalidTransition", state: request.StateCanceling,
			do: func(r *request.Request) error { return r.Cancel(now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "完了は取り消せず ErrInvalidTransition", state: request.StateDone,
			do: func(r *request.Request) error { return r.Cancel(now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "取り消し済みは取り消せず ErrInvalidTransition", state: request.StateCanceled,
			do: func(r *request.Request) error { return r.Cancel(now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "取り消し中の実行が止まると取り消し済みになり、終えた時刻を持つ", state: request.StateCanceling,
			do:        func(r *request.Request) error { return r.FinishCancel(now) },
			wantState: request.StateCanceled, wantEnded: true,
		},
		{
			name: "作成中は止まった取り消しにできず ErrInvalidTransition", state: request.StateRunning,
			do: func(r *request.Request) error { return r.FinishCancel(now) }, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "取り消し中は完了にできず ErrInvalidTransition", state: request.StateCanceling,
			do: func(r *request.Request) error { return r.Complete(now) }, wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			running := tt.state == request.StateRunning

			started := time.Time{}
			if running {
				started = now
			}

			r := request.Reconstruct(request.Record{
				ID: request.NewID(), Kind: request.KindRootCreate, Agent: request.AgentClaudeCode, State: tt.state,
				QueuePosition: 3, Revision: 4, StartedAt: started,
			})

			err := tt.do(r)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			// 失敗したら何も変わらない
			want := view(tt.state, 4, "", running, false)
			if tt.wantErr == nil {
				want = view(tt.wantState, 5, tt.wantSummary, tt.wantStarted, tt.wantEnded)
			}

			got := view(r.State(), r.Revision(), r.ErrorSummary(), !r.StartedAt().IsZero(), !r.FinishedAt().IsZero())
			if got != want || r.QueuePosition() != 3 {
				t.Errorf("依頼 = %s 並び %d, want %s 並び 3", got, r.QueuePosition(), want)
			}
		})
	}
}

func TestRequest_Prompt(t *testing.T) {
	t.Parallel()

	common := []string{
		"行列を3分で\n\n---\n", "出力先のフォルダ: /work/p1/videos/v1", "使う声: voicevox:8",
		"workflow・style・authoring・narration", "絶対パスで指した sed -i '' だけを使えます",
	}
	titleRequest := "script.json の title に書いてください"
	fixRequest := "作り直さずに"

	tests := []struct {
		name      string
		kind      request.Kind
		wantTitle bool
		wantFix   bool
	}{
		{name: "元の動画には題を頼む文も手直しの文も付けない", kind: request.KindRootCreate},
		{name: "派生には、題を付けてデッキの script.json に書くよう頼む文を付ける", kind: request.KindDeriveCreate, wantTitle: true},
		{name: "指示での手直しには、作った動画を直したいことだけ直すよう頼む文を付ける", kind: request.KindInstructFix, wantFix: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{ID: request.NewID(), Kind: tt.kind, Instruction: "行列を3分で"})

			got := r.Prompt("/work/p1/videos/v1", "voicevox:8")
			for _, want := range common {
				if n := strings.Count(got, want); n != 1 {
					t.Errorf("Prompt() = %q, %q が %d 回, want ちょうど1回", got, want, n)
				}
			}

			if strings.Contains(got, titleRequest) != tt.wantTitle {
				t.Errorf("Prompt() = %q, 題を頼む文 %v, want %v", got, !tt.wantTitle, tt.wantTitle)
			}

			if strings.Contains(got, fixRequest) != tt.wantFix {
				t.Errorf("Prompt() = %q, 手直しを頼む文 %v, want %v", got, !tt.wantFix, tt.wantFix)
			}
		})
	}
}

func TestStageForTool(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  request.Stage
	}{
		{name: "Claude Code のアプリの声の道具は声", input: "mcp__learning-tree__voice_speak", want: request.StageVoice},
		{name: "Codex のアプリの声の道具は声", input: "mcp.learning-tree.deck_voice", want: request.StageVoice},
		{name: "アプリのほかの道具は台本", input: "mcp__learning-tree__deck_check", want: request.StageScript},
		{name: "アプリの外の道具は名前に voice があっても台本", input: "voice_memo", want: request.StageScript},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := request.StageForTool(tt.input); got != tt.want {
				t.Errorf("StageForTool(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// view は、遷移の後に確かめる依頼の値を1つの文にする。
func view(state request.State, revision int64, summary string, started, ended bool) string {
	return fmt.Sprintf("%s 版%d 要約%q 始め%v 終わり%v", state, revision, summary, started, ended)
}
