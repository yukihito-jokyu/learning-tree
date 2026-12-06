package wails

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestAppErrorMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "状態を持たない対象（プロジェクトの削除）の STATE_CONFLICT は currentState を null で出す",
			err: toAppError(
				t.Context(),
				fmt.Errorf("delete project: %w", &usecase.StateConflictError{}),
				fallbackSaveFailed,
			),
			want: `{"code":"STATE_CONFLICT","currentState":null}`,
		},
		{
			name: "状態のある対象の STATE_CONFLICT は今の状態を出す",
			err:  toAppError(t.Context(), &usecase.StateConflictError{CurrentState: "saved"}, fallbackSaveFailed),
			want: `{"code":"STATE_CONFLICT","currentState":"saved"}`,
		},
		{
			name: "ほかのコードでは使わない項目を出さない",
			err:  &AppError{Code: "NOT_FOUND"},
			want: `{"code":"NOT_FOUND"}`,
		},
		{
			name: "FOLDER_FAILED は理由を出す",
			err:  &AppError{Code: "FOLDER_FAILED", Reason: "permission denied"},
			want: `{"code":"FOLDER_FAILED","reason":"permission denied"}`,
		},
		{
			name: "既定のテンプレートの削除は、プロジェクトの名前の一覧を出し、currentState を出さない",
			err: toAppError(
				t.Context(),
				fmt.Errorf("delete template: %w", &template.DefaultError{
					Err:          template.ErrTemplateIsDefault,
					ProjectNames: []string{"線形代数"},
				}),
				fallbackSaveFailed,
			),
			want: `{"code":"TEMPLATE_IS_DEFAULT","projectNames":["線形代数"]}`,
		},
		{
			name: "MISSING_PLACEHOLDER は名前の一覧を出す",
			err:  &AppError{Code: "MISSING_PLACEHOLDER", Names: []string{"title"}},
			want: `{"code":"MISSING_PLACEHOLDER","names":["title"]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Wails の既定のエラーの JSON 化と同じく、error の値を渡す
			got, err := json.Marshal(&tt.err)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}

			if string(got) != tt.want {
				t.Errorf("json.Marshal() = %s, want %s", got, tt.want)
			}
		})
	}
}
