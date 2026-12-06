package usecase

import (
	"fmt"
	"testing"
)

func TestDescribeError_StateConflict(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		err       error
		wantState *string
	}{
		{
			name:      "今の状態があれば、その名前を返す",
			err:       &StateConflictError{CurrentState: "saved"},
			wantState: new("saved"),
		},
		{
			name:      "状態を持たない対象（空）なら、今の状態は nil にする",
			err:       fmt.Errorf("delete project: %w", &StateConflictError{}),
			wantState: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, known := DescribeError(tt.err, "SAVE_FAILED")
			if !known || got.Code != "STATE_CONFLICT" {
				t.Fatalf("DescribeError() = (%q, %v), want (STATE_CONFLICT, true)", got.Code, known)
			}

			switch {
			case tt.wantState == nil && got.CurrentState != nil:
				t.Errorf("CurrentState = %q, want nil", *got.CurrentState)
			case tt.wantState != nil && (got.CurrentState == nil || *got.CurrentState != *tt.wantState):
				t.Errorf("CurrentState = %v, want %q", got.CurrentState, *tt.wantState)
			}
		})
	}
}
