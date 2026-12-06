package wails

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	fallbackSaveFailed = "SAVE_FAILED"
	fallbackInternal   = "INTERNAL"

	codeStateConflict = "STATE_CONFLICT"
)

// AppError は画面に返すエラー。画面では error.cause.code で種類を見分ける。Reason は FOLDER_FAILED の OS の理由、
// CurrentState は STATE_CONFLICT の今の状態、Names は MISSING_PLACEHOLDER・UNKNOWN_PLACEHOLDER の項目の名前の一覧、
// ProjectNames は TEMPLATE_IS_DEFAULT の既定にしているプロジェクトの名前の一覧、Seconds は VOICE_INVALID_RECORDING のうち
// 長さが範囲の外のときの測った長さ（秒）。
// currentState は STATE_CONFLICT で必須なので、対象が状態を持たないときも null で出す（MarshalJSON）。
type AppError struct {
	Code         string   `json:"code"`
	Reason       string   `json:"reason,omitempty"`
	CurrentState *string  `json:"currentState,omitempty"`
	Names        []string `json:"names,omitempty"`
	ProjectNames []string `json:"projectNames,omitempty"`
	Seconds      *float64 `json:"seconds,omitempty"`
}

func (e AppError) Error() string { return e.Code }

// MarshalJSON は、STATE_CONFLICT のときだけ currentState を null でも出す（interfaces.md の conflict の current_state は必須で NULL 可）。
// ほかのコードでは、使わない項目を出さない。
func (e AppError) MarshalJSON() ([]byte, error) {
	type plain AppError

	var value any = plain(e)
	if e.Code == codeStateConflict {
		value = struct {
			plain

			CurrentState *string `json:"currentState"`
		}{plain: plain(e), CurrentState: e.CurrentState}
	}

	b, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("app error: %w", err)
	}

	return b, nil
}

func toAppError(ctx context.Context, err error, fallback string) error {
	info, known := usecase.DescribeError(err, fallback)
	if !known {
		slog.ErrorContext(ctx, "unexpected error", "error", err)
	}

	return &AppError{
		Code:         info.Code,
		Reason:       info.Reason,
		CurrentState: info.CurrentState,
		Names:        info.Names,
		ProjectNames: info.ProjectNames,
		Seconds:      info.Seconds,
	}
}
