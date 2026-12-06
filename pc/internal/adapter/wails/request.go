package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// requestUsecase は RequestService が使う作成の依頼の操作。
type requestUsecase interface {
	Create(ctx context.Context, in usecase.CreateRequestInput) (*usecase.CreateRequestOutput, error)
	List(ctx context.Context) (*usecase.RequestListOutput, error)
}

// RequestService は画面から呼ぶ作成の依頼の操作。
type RequestService struct {
	uc requestUsecase
}

// NewRequestService は RequestService を作る。
func NewRequestService(uc requestUsecase) *RequestService {
	return &RequestService{uc: uc}
}

// Create は、依頼を作って作成キューに入れる（設計書の「作成キューに入れる依頼を作る」）。
func (s *RequestService) Create(ctx context.Context, req CreateRequestRequest) (*CreateRequestResponse, error) {
	out, err := s.uc.Create(ctx, usecase.CreateRequestInput{
		Kind:        req.Kind,
		ProjectID:   req.ProjectID,
		TemplateID:  req.TemplateID,
		Title:       req.Title,
		Description: req.Description,
		Agent:       req.Agent,
	})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &CreateRequestResponse{RequestID: out.RequestID, VideoID: out.VideoID}, nil
}

// List は、作成キューの依頼を、取り消し済みを除いて待ちの並びの順にすべて返す（設計書の「記録を読み取る」の op=queue）。
func (s *RequestService) List(ctx context.Context) (*RequestListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newRequestListResponse(out)

	return &res, nil
}
