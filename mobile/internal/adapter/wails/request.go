package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// requestUsecase は RequestService が使う、PC へ作成を頼む操作。
type requestUsecase interface {
	Create(ctx context.Context, in usecase.CreateRequestInput) (*usecase.CreateRequestOutput, error)
}

// RequestService は、画面から呼ぶ作成の依頼の操作（ui.md の「スマホアプリ 頼む」）。
type RequestService struct {
	uc requestUsecase
}

// NewRequestService は RequestService を作る。
func NewRequestService(uc requestUsecase) *RequestService {
	return &RequestService{uc: uc}
}

// Create は、PC の作成キューに依頼を入れる（設計書の「スマホの操作を取り次ぐ」の create_request）。
func (s *RequestService) Create(ctx context.Context, req CreateRequestRequest) (*CreateRequestResponse, error) {
	in := usecase.CreateRequestInput{
		ClientRequestID: req.ClientRequestID,
		Kind:            req.Kind,
		ProjectID:       req.ProjectID,
		TemplateID:      req.TemplateID,
		Title:           req.Title,
		Description:     req.Description,
		ParentVideoID:   req.ParentVideoID,
		CutTimeMs:       req.CutTimeMs,
		Term:            req.Term,
	}
	if req.Agent != nil {
		in.Agent = *req.Agent
	}

	out, err := s.uc.Create(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	return &CreateRequestResponse{RequestID: out.RequestID, VideoID: out.VideoID, Duplicate: out.Duplicate}, nil
}
