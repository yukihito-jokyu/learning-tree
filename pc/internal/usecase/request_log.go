package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// ListRequestLogInput は、ログを読む依頼。
type ListRequestLogInput struct {
	RequestID string
}

// RequestLogOutput は、依頼のログの1行。
type RequestLogOutput struct {
	Seq     int64
	At      time.Time
	Level   string
	Message string
}

// RequestLogListOutput は、依頼のログの一覧。
type RequestLogListOutput struct {
	Items []RequestLogOutput
}

// RequestLogUsecase は、依頼ごとのログを読む（設計書の「作成キュー」の項目のログ）。ログを書くのは処理役。
type RequestLogUsecase struct {
	logs RequestLogRepository
}

// NewRequestLogUsecase は RequestLogUsecase を作る。
func NewRequestLogUsecase(logs RequestLogRepository) *RequestLogUsecase {
	return &RequestLogUsecase{logs: logs}
}

// List は、依頼のログを書いた順に返す。ID の形が違えば request.ErrInvalidRequestID を返す。ログが無ければ空を返す。
func (uc *RequestLogUsecase) List(ctx context.Context, in ListRequestLogInput) (*RequestLogListOutput, error) {
	id, err := request.ParseID(in.RequestID)
	if err != nil {
		return nil, err
	}

	logs, err := uc.logs.ListByRequest(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list request logs: %w", err)
	}

	out := &RequestLogListOutput{Items: make([]RequestLogOutput, 0, len(logs))}
	for _, l := range logs {
		out.Items = append(out.Items, RequestLogOutput{
			Seq:     l.Seq(),
			At:      l.At(),
			Level:   string(l.Level()),
			Message: l.Message(),
		})
	}

	return out, nil
}
