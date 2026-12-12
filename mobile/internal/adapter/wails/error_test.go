package wails

import (
	"errors"
	"fmt"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

func TestToAppError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     error
		wantCode  string
		wantState string
	}{
		{name: "コードの形の誤り", input: device.ErrInvalidCode, wantCode: "DEVICE_INVALID_CODE"},
		{name: "コードが違うか期限切れ", input: fmt.Errorf("pair device: %w", device.ErrCodeInvalid), wantCode: "CODE_INVALID"},
		{name: "5台つないである", input: fmt.Errorf("pair device: %w", device.ErrDeviceLimit), wantCode: "DEVICE_LIMIT"},
		{name: "取り次ぎ役が1通の形を断った", input: usecase.ErrInvalidInput, wantCode: "INVALID_INPUT"},
		{name: "取り次ぎ役が答えない", input: fmt.Errorf("pair: %w", usecase.ErrRelayUnavailable), wantCode: "RELAY_UNAVAILABLE"},
		{
			name:     "答えの形が違う",
			input:    fmt.Errorf("pair: %w: %w", device.ErrInvalidDeviceID, usecase.ErrRelayUnavailable),
			wantCode: "RELAY_UNAVAILABLE",
		},
		{name: "つないでいない", input: fmt.Errorf("load device: %w", device.ErrNotPaired), wantCode: "DEVICE_NOT_PAIRED"},
		{name: "鍵を断られた", input: fmt.Errorf("op: %w", device.ErrUnauthorized), wantCode: "UNAUTHORIZED"},
		{name: "PC がつながっていない", input: fmt.Errorf("op: %w", usecase.ErrPCOffline), wantCode: "PC_OFFLINE"},
		{name: "答えが分からない", input: fmt.Errorf("op: %w", usecase.ErrResultUnknown), wantCode: "RESULT_UNKNOWN"},
		{
			name:     "取り次ぎ役が受けない版",
			input:    fmt.Errorf("op: %w", usecase.ErrAppUpdateRequired),
			wantCode: "APP_UPDATE_REQUIRED",
		},
		{
			name:     "PC が断ったコードはそのまま",
			input:    fmt.Errorf("list videos: %w", &usecase.RejectedError{Code: "PROJECT_NOT_FOUND"}),
			wantCode: "PROJECT_NOT_FOUND",
		},
		{
			name: "PC が断った STATE_CONFLICT は今の状態も返す",
			input: fmt.Errorf(
				"save fix: %w", &usecase.RejectedError{Code: "STATE_CONFLICT", CurrentState: "failed"},
			),
			wantCode:  "STATE_CONFLICT",
			wantState: "failed",
		},
		{name: "表にないエラー（端末の保管が使えないなど）", input: errors.New("secure storage is not supported"), wantCode: "INTERNAL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := errors.AsType[*AppError](toAppError(t.Context(), tt.input))
			if !ok || got.Code != tt.wantCode || got.CurrentState != tt.wantState {
				t.Errorf("AppError = %+v, want %s %s", got, tt.wantCode, tt.wantState)
			}
		})
	}
}

// Android の Wails は error.cause を画面に渡さず、誤りの文だけを渡すので、文にコードと今の状態が入ることを確かめる（#318）。
func TestAppErrorMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input AppError
		want  string
	}{
		{name: "コードだけ", input: AppError{Code: "UNAUTHORIZED"}, want: `{"code":"UNAUTHORIZED"}`},
		{
			name:  "今の状態もある",
			input: AppError{Code: "STATE_CONFLICT", CurrentState: "failed"},
			want:  `{"code":"STATE_CONFLICT","currentState":"failed"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.input.Error(); got != tt.want {
				t.Errorf("Error() = %s, want %s", got, tt.want)
			}
		})
	}
}
