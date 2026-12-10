package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// requestUsecase は RequestService が使う、PC へ作成を頼む操作。
type requestUsecase interface {
	Create(ctx context.Context, in usecase.CreateRequestInput) (*usecase.CreateRequestOutput, error)
	List(ctx context.Context) (*usecase.RequestListOutput, error)
	Cancel(ctx context.Context, in usecase.CancelRequestInput) (*usecase.CancelRequestOutput, error)
	Retry(ctx context.Context, in usecase.RetryRequestInput) (*usecase.RetryRequestOutput, error)
}

// RequestService は、画面から呼ぶ作成の依頼の操作（ui.md の「スマホアプリ 頼む」と「スマホアプリ キューと設定」のキュー）。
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
		VideoID:         req.VideoID,
		Instruction:     req.Instruction,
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

// List は、PC の作成キューの依頼を返す（設計書の「スマホの操作を取り次ぐ」の list_queue）。
func (s *RequestService) List(ctx context.Context) (*RequestListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	res := newRequestListResponse(out)

	return &res, nil
}

// Cancel は、依頼を取り消す（設計書の「スマホの操作を取り次ぐ」の cancel_request）。
func (s *RequestService) Cancel(ctx context.Context, req CancelRequestRequest) (*CancelRequestResponse, error) {
	out, err := s.uc.Cancel(ctx, usecase.CancelRequestInput(req))
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	return &CancelRequestResponse{State: out.State}, nil
}

// Retry は、失敗した依頼をもう一度試す（設計書の「スマホの操作を取り次ぐ」の retry_request）。
func (s *RequestService) Retry(ctx context.Context, req RetryRequestRequest) (*RetryRequestResponse, error) {
	out, err := s.uc.Retry(ctx, usecase.RetryRequestInput(req))
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	return &RetryRequestResponse{QueuePosition: out.QueuePosition}, nil
}
