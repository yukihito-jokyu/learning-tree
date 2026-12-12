package wails

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

const codeInternal = "INTERNAL"

// errorMappings は、Go のエラーから画面に返すコードへの対応（mobile-implement の rules 4・5.3）。
// コードの形の誤りは naming.md 1.4 の <集約>_INVALID_<項目> で DEVICE_INVALID_CODE（人が決めた（2026-12-09、PR #254 の質問で答えた））、
// 取り次ぎ役の答えは取り次ぎ役のコードのまま。
var errorMappings = []struct {
	err  error
	code string
}{
	{err: device.ErrInvalidCode, code: "DEVICE_INVALID_CODE"},
	{err: device.ErrCodeInvalid, code: "CODE_INVALID"},
	{err: device.ErrDeviceLimit, code: "DEVICE_LIMIT"},
	{err: usecase.ErrInvalidInput, code: "INVALID_INPUT"},
	{err: usecase.ErrRelayUnavailable, code: "RELAY_UNAVAILABLE"},
	// つないでいないのに PC への操作を頼んだ。naming.md 1.4 に形が無いので <集約>_NOT_PAIRED にした（人が決めた（2026-12-09、PR #260 の質問で答えた））
	{err: device.ErrNotPaired, code: "DEVICE_NOT_PAIRED"},
	{err: device.ErrUnauthorized, code: "UNAUTHORIZED"},
	{err: usecase.ErrPCOffline, code: "PC_OFFLINE"},
	{err: usecase.ErrResultUnknown, code: "RESULT_UNKNOWN"},
	{err: usecase.ErrAppUpdateRequired, code: "APP_UPDATE_REQUIRED"},
}

// AppError は画面に返すエラー。画面では error.cause.code（Android では error.message の末尾の JSON）で種類を見分ける。
// currentState は、PC が STATE_CONFLICT で断ったときの今の状態で、無ければ出さない（手直しの画面が、前の声の作り直しの
// 写しが残って断られたことを見分ける。PC の画面の AppError と同じ名前）。
type AppError struct {
	Code         string `json:"code"`
	CurrentState string `json:"currentState,omitempty"`
}

// Error は AppError を JSON の文字列にする。Android の Wails（v3.1.0）は誤りの JSON（error.cause）を画面に渡さず、
// この文を error.message の末尾に付けて渡すだけなので、画面はここからコードと今の状態を読む（#318）。
func (e AppError) Error() string {
	data, err := json.Marshal(e)
	if err != nil {
		return e.Code
	}

	return string(data)
}

func toAppError(ctx context.Context, err error) error {
	// PC の境界が断った操作は、PC のコードをそのまま返す（mobile-implement の rules 4）
	if rejected, ok := errors.AsType[*usecase.RejectedError](err); ok {
		return &AppError{Code: rejected.Code, CurrentState: rejected.CurrentState}
	}

	for _, m := range errorMappings {
		if errors.Is(err, m.err) {
			return &AppError{Code: m.code}
		}
	}

	slog.ErrorContext(ctx, "unexpected error", "error", err)

	return &AppError{Code: codeInternal}
}
