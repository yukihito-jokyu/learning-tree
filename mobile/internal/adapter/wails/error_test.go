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
		name     string
		input    error
		wantCode string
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
		{name: "表にないエラー（端末の保管が使えないなど）", input: errors.New("secure storage is not supported"), wantCode: "INTERNAL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := errors.AsType[*AppError](toAppError(t.Context(), tt.input))
			if !ok || got.Code != tt.wantCode {
				t.Errorf("code = %v, want %s", got, tt.wantCode)
			}
		})
	}
}
