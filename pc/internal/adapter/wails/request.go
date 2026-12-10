package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// requestUsecase は RequestService が使う作成の依頼の操作。
type requestUsecase interface {
	Create(ctx context.Context, in usecase.CreateRequestInput) (*usecase.CreateRequestOutput, error)
	List(ctx context.Context) (*usecase.RequestListOutput, error)
	Reorder(ctx context.Context, in usecase.ReorderRequestInput) (*usecase.ReorderRequestOutput, error)
	Update(ctx context.Context, in usecase.UpdateRequestInput) (*usecase.UpdateRequestOutput, error)
	SwitchAgent(ctx context.Context, in usecase.SwitchAgentRequestInput) (*usecase.SwitchAgentRequestOutput, error)
	Cancel(ctx context.Context, in usecase.CancelRequestInput) (*usecase.CancelRequestOutput, error)
	Retry(ctx context.Context, in usecase.RetryRequestInput) (*usecase.RetryRequestOutput, error)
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
		Kind:          req.Kind,
		ProjectID:     req.ProjectID,
		TemplateID:    req.TemplateID,
		Title:         req.Title,
		Description:   req.Description,
		ParentVideoID: req.ParentVideoID,
		CutTimeMs:     req.CutTimeMs,
		Term:          req.Term,
		VideoID:       req.VideoID,
		Instruction:   req.Instruction,
		Agent:         req.Agent,
		Model:         req.Model,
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

// Reorder は、待ちの依頼の順番を隣の待ちの依頼と入れ替える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=move）。
func (s *RequestService) Reorder(ctx context.Context, req ReorderRequestRequest) (*ReorderRequestResponse, error) {
	out, err := s.uc.Reorder(ctx, usecase.ReorderRequestInput{
		RequestID:        req.RequestID,
		ExpectedRevision: req.ExpectedRevision,
		Direction:        req.Direction,
	})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &ReorderRequestResponse{Revision: out.Revision, QueuePosition: out.QueuePosition}, nil
}

// Update は、待ちの依頼の指示文の写しを置き換える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=edit_instruction）。
func (s *RequestService) Update(ctx context.Context, req UpdateRequestRequest) (*UpdateRequestResponse, error) {
	out, err := s.uc.Update(ctx, usecase.UpdateRequestInput{
		RequestID:        req.RequestID,
		ExpectedRevision: req.ExpectedRevision,
		Instruction:      req.Instruction,
	})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := UpdateRequestResponse(*out)

	return &res, nil
}

// SwitchAgent は、待ちの依頼の作成の AI を Claude Code か Codex に変える
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=set_agent）。
// 入力と usecase の入力は同じ項目なので、型の変換で渡す。
func (s *RequestService) SwitchAgent(
	ctx context.Context,
	req SwitchAgentRequestRequest,
) (*SwitchAgentRequestResponse, error) {
	out, err := s.uc.SwitchAgent(ctx, usecase.SwitchAgentRequestInput(req))
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := SwitchAgentRequestResponse(*out)

	return &res, nil
}

// Cancel は、依頼を取り消す（設計書の「依頼を取り消す」）。待ちと失敗はすぐ取り消し済みにし、作成中は取り消し中にして処理役に止めさせる。
// 入力と usecase の入力は同じ項目なので、型の変換で渡す。
func (s *RequestService) Cancel(ctx context.Context, req CancelRequestRequest) (*CancelRequestResponse, error) {
	out, err := s.uc.Cancel(ctx, usecase.CancelRequestInput(req))
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := CancelRequestResponse(*out)

	return &res, nil
}

// Retry は、失敗した依頼を待ちに戻し、待ちの最後に並べる（設計書の「失敗した依頼をもう一度試す」）。
// PC の画面からなので、スマホの ID は付けない。
func (s *RequestService) Retry(ctx context.Context, req RetryRequestRequest) (*RetryRequestResponse, error) {
	out, err := s.uc.Retry(ctx, usecase.RetryRequestInput{RequestID: req.RequestID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := RetryRequestResponse(*out)

	return &res, nil
}
