package request_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    request.ID
		wantErr error
	}{
		{
			name:  "大文字の UUID は小文字にそろえる",
			input: "0F8FAD5B-D9CB-469F-A165-70867728950E",
			want:  "0f8fad5b-d9cb-469f-a165-70867728950e",
		},
		{name: "UUID でなければ ErrInvalidRequestID", input: "abc", wantErr: request.ErrInvalidRequestID},
		{name: "空なら ErrInvalidRequestID", input: "", wantErr: request.ErrInvalidRequestID},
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

func TestParseDirection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    request.Direction
		wantErr error
	}{
		{name: "up は1つ前へ", input: "up", want: request.DirectionUp},
		{name: "down は1つ後ろへ", input: "down", want: request.DirectionDown},
		{name: "大文字は受けず ErrInvalidDirection", input: "UP", wantErr: request.ErrInvalidDirection},
		{name: "空なら ErrInvalidDirection", input: "", wantErr: request.ErrInvalidDirection},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ParseDirection(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseDirection() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseDirection() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequest_SwapPosition(t *testing.T) {
	t.Parallel()

	newRequest := func(state request.State, position, revision int64) *request.Request {
		return request.Reconstruct(request.Record{
			ID:            request.NewID(),
			ProjectID:     project.NewID(),
			Kind:          request.KindRootCreate,
			Origin:        request.OriginPC,
			Agent:         request.AgentClaudeCode,
			Instruction:   "指示文",
			State:         state,
			QueuePosition: position,
			Revision:      revision,
			CreatedAt:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		})
	}

	tests := []struct {
		name       string
		selfState  request.State
		otherState request.State
		wantSelf   [2]int64 // 待ちの並びと版
		wantOther  [2]int64
		wantErr    error
	}{
		{
			name:      "待ちの2件は並びを入れ替え、両方の版を1つ上げる",
			selfState: request.StateWaiting, otherState: request.StateWaiting,
			wantSelf: [2]int64{3, 2}, wantOther: [2]int64{5, 8},
		},
		{
			name:      "自分が作成中なら ErrInvalidTransition で、どちらも変えない",
			selfState: request.StateRunning, otherState: request.StateWaiting,
			wantSelf: [2]int64{5, 1}, wantOther: [2]int64{3, 7}, wantErr: request.ErrInvalidTransition,
		},
		{
			name:      "隣が作成中（処理役が先に取り出した）なら ErrInvalidTransition で、どちらも変えない",
			selfState: request.StateWaiting, otherState: request.StateRunning,
			wantSelf: [2]int64{5, 1}, wantOther: [2]int64{3, 7}, wantErr: request.ErrInvalidTransition,
		},
		{
			name:      "失敗の依頼は並べ替えられない",
			selfState: request.StateFailed, otherState: request.StateWaiting,
			wantSelf: [2]int64{5, 1}, wantOther: [2]int64{3, 7}, wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			self := newRequest(tt.selfState, 5, 1)
			other := newRequest(tt.otherState, 3, 7)

			err := self.SwapPosition(other)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("SwapPosition() error = %v, want %v", err, tt.wantErr)
			}

			if got := [2]int64{self.QueuePosition(), self.Revision()}; got != tt.wantSelf {
				t.Errorf("self = %v, want %v", got, tt.wantSelf)
			}

			if got := [2]int64{other.QueuePosition(), other.Revision()}; got != tt.wantOther {
				t.Errorf("other = %v, want %v", got, tt.wantOther)
			}
		})
	}
}
