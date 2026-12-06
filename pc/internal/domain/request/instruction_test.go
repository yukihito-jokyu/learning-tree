package request_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestValidateInstruction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "1文字なら通る", input: "a"},
		{name: "4000文字なら通る", input: strings.Repeat("あ", 4000)},
		{name: "前後の空白は数えない", input: "  " + strings.Repeat("あ", 4000) + "\n"},
		{name: "空なら ErrInvalidInstruction", input: "", wantErr: request.ErrInvalidInstruction},
		{name: "空白だけなら ErrInvalidInstruction", input: " \n\t　", wantErr: request.ErrInvalidInstruction},
		{
			name:    "4001文字なら ErrInvalidInstruction",
			input:   strings.Repeat("あ", 4001),
			wantErr: request.ErrInvalidInstruction,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := request.ValidateInstruction(tt.input); !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateInstruction() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRequest_EditInstruction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		state           request.State
		input           string
		wantInstruction string
		wantRevision    int64
		wantErr         error
	}{
		{
			name:  "待ちなら、前後の空白を除いた指示文に置き換えて版を1つ上げる",
			state: request.StateWaiting, input: "\n  直した指示文\n2行目  \n",
			wantInstruction: "直した指示文\n2行目", wantRevision: 4,
		},
		{
			name:  "作成中なら ErrInvalidTransition で変えない",
			state: request.StateRunning, input: "直した指示文",
			wantInstruction: "元の指示文", wantRevision: 3, wantErr: request.ErrInvalidTransition,
		},
		{
			name:  "失敗なら ErrInvalidTransition で変えない",
			state: request.StateFailed, input: "直した指示文",
			wantInstruction: "元の指示文", wantRevision: 3, wantErr: request.ErrInvalidTransition,
		},
		{
			name:  "状態の検査は指示文の検査より先",
			state: request.StateRunning, input: "",
			wantInstruction: "元の指示文", wantRevision: 3, wantErr: request.ErrInvalidTransition,
		},
		{
			name:  "空白だけなら ErrInvalidInstruction で変えない",
			state: request.StateWaiting, input: "   ",
			wantInstruction: "元の指示文", wantRevision: 3, wantErr: request.ErrInvalidInstruction,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{
				ID:            request.NewID(),
				ProjectID:     project.NewID(),
				Kind:          request.KindRootCreate,
				Origin:        request.OriginPC,
				Agent:         request.AgentClaudeCode,
				Instruction:   "元の指示文",
				State:         tt.state,
				QueuePosition: 2,
				Revision:      3,
				CreatedAt:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			})

			err := r.EditInstruction(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("EditInstruction() error = %v, want %v", err, tt.wantErr)
			}

			if r.Instruction() != tt.wantInstruction || r.Revision() != tt.wantRevision || r.QueuePosition() != 2 {
				t.Errorf("EditInstruction() 後 = %q 版 %d 並び %d, want %q 版 %d 並び 2",
					r.Instruction(), r.Revision(), r.QueuePosition(), tt.wantInstruction, tt.wantRevision)
			}
		})
	}
}
