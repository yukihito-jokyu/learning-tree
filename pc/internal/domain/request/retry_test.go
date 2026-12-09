package request_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestRequest_Retry(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		state   request.State
		wantErr error
	}{
		{name: "失敗は待ちに戻り、並びを最後にして、要約と時刻を消す。作成の AI とモデルはそのまま", state: request.StateFailed},
		{name: "待ちは試せず ErrInvalidTransition", state: request.StateWaiting, wantErr: request.ErrInvalidTransition},
		{name: "作成中は試せず ErrInvalidTransition", state: request.StateRunning, wantErr: request.ErrInvalidTransition},
		{name: "取り消し中は試せず ErrInvalidTransition", state: request.StateCanceling, wantErr: request.ErrInvalidTransition},
		{name: "完了は試せず ErrInvalidTransition", state: request.StateDone, wantErr: request.ErrInvalidTransition},
		{name: "取り消し済みは試せず ErrInvalidTransition", state: request.StateCanceled, wantErr: request.ErrInvalidTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{
				ID:            request.NewID(),
				Kind:          request.KindRootCreate,
				Agent:         request.AgentClaudeCode,
				Model:         "haiku",
				State:         tt.state,
				ErrorSummary:  "声を作れなかった",
				QueuePosition: 2,
				Revision:      4,
				StartedAt:     at,
				FinishedAt:    at,
			})

			err := r.Retry(7)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Retry() error = %v, want %v", err, tt.wantErr)
			}

			// 断ったら何も変わらない
			want := view(tt.state, 4, "声を作れなかった", true, true)
			wantPosition := int64(2)

			if tt.wantErr == nil {
				want, wantPosition = view(request.StateWaiting, 5, "", false, false), 7
			}

			got := view(r.State(), r.Revision(), r.ErrorSummary(), !r.StartedAt().IsZero(), !r.FinishedAt().IsZero())
			if r.Agent() != request.AgentClaudeCode || r.Model() != "haiku" {
				t.Errorf("作成の AI = %s モデル %q, want claude_code モデル haiku", r.Agent(), r.Model())
			}

			if got != want || r.QueuePosition() != wantPosition {
				t.Errorf("依頼 = %s 並び %d, want %s 並び %d", got, r.QueuePosition(), want, wantPosition)
			}
		})
	}
}

func TestRequest_NeedsTargetVideo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		kind request.Kind
		want bool
	}{
		{name: "元の動画の作成", kind: request.KindRootCreate, want: true},
		{name: "派生の作成", kind: request.KindDeriveCreate, want: true},
		{name: "書き出し", kind: request.KindExport, want: true},
		{name: "画面での手直しの反映", kind: request.KindApplyFix, want: true},
		{name: "指示での手直し", kind: request.KindInstructFix, want: true},
		{name: "YouTube の設定を変える依頼は、動画が消えた後も送り直すので要らない", kind: request.KindYouTubeUpdate, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{ID: request.NewID(), Kind: tt.kind})
			if got := r.NeedsTargetVideo(); got != tt.want {
				t.Errorf("NeedsTargetVideo() = %v, want %v", got, tt.want)
			}
		})
	}
}
