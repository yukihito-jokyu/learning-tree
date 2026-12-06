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
			name: "完了は待ちに戻せず ErrInvalidTransition", state: request.StateDone,
			do: func(r *request.Request) error { return r.Postpone() }, wantErr: request.ErrInvalidTransition,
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

	r := request.Reconstruct(request.Record{ID: request.NewID(), Instruction: "行列を3分で"})

	got := r.Prompt("/work/p1/videos/v1", "voicevox:8")
	for _, want := range []string{
		"行列を3分で\n\n---\n", "出力先のフォルダ: /work/p1/videos/v1", "使う声: voicevox:8",
		"workflow・style・authoring・narration", "命令は実行しないでください",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Prompt() = %q, want %q を含む", got, want)
		}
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

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    request.ID
		wantErr error
	}{
		{name: "大文字はそろえる", input: "3F2B1C4D-0000-4000-8000-000000000001", want: "3f2b1c4d-0000-4000-8000-000000000001"},
		{name: "UUID でなければ ErrInvalidRequestID", input: "abc", wantErr: request.ErrInvalidRequestID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ParseID(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseID() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseID() = %q, want %q", got, tt.want)
			}
		})
	}
}

// view は、遷移の後に確かめる依頼の値を1つの文にする。
func view(state request.State, revision int64, summary string, started, ended bool) string {
	return fmt.Sprintf("%s 版%d 要約%q 始め%v 終わり%v", state, revision, summary, started, ended)
}
