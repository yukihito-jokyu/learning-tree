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

// AppError は画面に返すエラー。画面では error.cause.code で種類を見分ける。Reason は FOLDER_FAILED の OS の理由。
type AppError struct {
	Code   string `json:"code"`
	Reason string `json:"reason,omitempty"`
}

func (e *AppError) Error() string { return e.Code }

func toAppError(ctx context.Context, err error, fallback string) error {
	info, known := usecase.DescribeError(err, fallback)
	if !known {
		slog.ErrorContext(ctx, "unexpected error", "error", err)
	}

	return &AppError{Code: info.Code, Reason: info.Reason}
}
