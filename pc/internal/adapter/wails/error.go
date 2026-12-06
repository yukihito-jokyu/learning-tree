package wails

import (
	"context"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	fallbackSaveFailed = "SAVE_FAILED"
	fallbackInternal   = "INTERNAL"
)

// AppError は画面に返すエラー。画面では error.cause.code で種類を見分ける。Reason は FOLDER_FAILED の OS の理由、
// CurrentState は STATE_CONFLICT の今の状態、Names は MISSING_PLACEHOLDER・UNKNOWN_PLACEHOLDER の項目の名前の一覧、
// ProjectNames は TEMPLATE_IS_DEFAULT の既定にしているプロジェクトの名前の一覧。
type AppError struct {
	Code         string   `json:"code"`
	Reason       string   `json:"reason,omitempty"`
	CurrentState *string  `json:"currentState,omitempty"`
	Names        []string `json:"names,omitempty"`
	ProjectNames []string `json:"projectNames,omitempty"`
}

func (e *AppError) Error() string { return e.Code }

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
	}
}
