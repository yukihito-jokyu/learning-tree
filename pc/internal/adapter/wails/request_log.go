package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// requestLogUsecase は RequestLogService が使う、依頼のログの読み取り。
type requestLogUsecase interface {
	List(ctx context.Context, in usecase.ListRequestLogInput) (*usecase.RequestLogListOutput, error)
}

// RequestLogService は、画面から呼ぶ依頼のログの読み取り。
type RequestLogService struct {
	uc requestLogUsecase
}

// NewRequestLogService は RequestLogService を作る。
func NewRequestLogService(uc requestLogUsecase) *RequestLogService {
	return &RequestLogService{uc: uc}
}

// List は、依頼のログを書いた順に返す（設計書の「作成キュー」の項目のログ）。
func (s *RequestLogService) List(ctx context.Context, req ListRequestLogRequest) (*RequestLogListResponse, error) {
	out, err := s.uc.List(ctx, usecase.ListRequestLogInput{RequestID: req.RequestID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newRequestLogListResponse(out)

	return &res, nil
}
