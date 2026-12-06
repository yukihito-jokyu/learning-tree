package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// templateUsecase は TemplateService が使うテンプレートの操作。
type templateUsecase interface {
	Create(ctx context.Context, in usecase.CreateTemplateInput) (*usecase.TemplateOutput, error)
	List(ctx context.Context) (*usecase.TemplateListOutput, error)
	Update(ctx context.Context, in usecase.UpdateTemplateInput) (*usecase.TemplateOutput, error)
	UpdateDraft(ctx context.Context, in usecase.UpdateDraftTemplateInput) (*usecase.TemplateOutput, error)
	Duplicate(ctx context.Context, in usecase.DuplicateTemplateInput) (*usecase.TemplateOutput, error)
	Delete(ctx context.Context, in usecase.DeleteTemplateInput) error
}

// TemplateService は画面から呼ぶテンプレートの操作。
type TemplateService struct {
	uc templateUsecase
}

// NewTemplateService は TemplateService を作る。
func NewTemplateService(uc templateUsecase) *TemplateService {
	return &TemplateService{uc: uc}
}

// Create はテンプレートの空の下書きを作る（設計書の「テンプレートを作る・保存する・複製する」の op=create）。
func (s *TemplateService) Create(ctx context.Context, req CreateTemplateRequest) (*CreateTemplateResponse, error) {
	out, err := s.uc.Create(ctx, usecase.CreateTemplateInput{Kind: req.Kind})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := newCreateTemplateResponse(out)

	return &res, nil
}

// List はテンプレートを最後に保存した順にすべて返す（設計書の「記録を読み取る」の op=templates）。
func (s *TemplateService) List(ctx context.Context) (*TemplateListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newTemplateListResponse(out)

	return &res, nil
}

// Update はテンプレートを検査して保存済みにする（設計書の op=save）。
func (s *TemplateService) Update(ctx context.Context, req UpdateTemplateRequest) (*UpdateTemplateResponse, error) {
	out, err := s.uc.Update(ctx, newUpdateTemplateInput(req))
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &UpdateTemplateResponse{TemplateID: out.ID, Revision: out.Revision, State: out.State}, nil
}

// UpdateDraft はテンプレートの下書きを差し込む項目の検査なしで保存する（設計書の op=save_draft）。
// 項目は op=save と同じなので、同じ詰め替えを使う。
func (s *TemplateService) UpdateDraft(
	ctx context.Context,
	req UpdateDraftTemplateRequest,
) (*UpdateDraftTemplateResponse, error) {
	out, err := s.uc.UpdateDraft(
		ctx,
		usecase.UpdateDraftTemplateInput(newUpdateTemplateInput(UpdateTemplateRequest(req))),
	)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &UpdateDraftTemplateResponse{TemplateID: out.ID, Revision: out.Revision, State: out.State}, nil
}

// Duplicate はテンプレートの種類と中身を写した下書きを作る（設計書の op=duplicate）。
func (s *TemplateService) Duplicate(
	ctx context.Context,
	req DuplicateTemplateRequest,
) (*DuplicateTemplateResponse, error) {
	out, err := s.uc.Duplicate(ctx, usecase.DuplicateTemplateInput{TemplateID: req.TemplateID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	// 作った写しの応答は、空の下書きを作ったときと同じ項目なので、同じ詰め替えを使う
	res := DuplicateTemplateResponse(newCreateTemplateResponse(out))

	return &res, nil
}

// Delete はテンプレートを削除する（設計書の「テンプレートを削除する」）。
func (s *TemplateService) Delete(ctx context.Context, req DeleteTemplateRequest) error {
	if err := s.uc.Delete(ctx, usecase.DeleteTemplateInput{TemplateID: req.TemplateID}); err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}

// newCreateTemplateResponse は、作った下書きの ID と版と状態を応答に詰め替える。
func newCreateTemplateResponse(out *usecase.TemplateOutput) CreateTemplateResponse {
	return CreateTemplateResponse{TemplateID: out.ID, Revision: out.Revision, State: out.State}
}

// newUpdateTemplateInput は、保存の要求を usecase の入力に詰め替える。説明と長さの null は空とする（設計書）。
func newUpdateTemplateInput(req UpdateTemplateRequest) usecase.UpdateTemplateInput {
	return usecase.UpdateTemplateInput{
		TemplateID:       req.TemplateID,
		Name:             req.Name,
		Description:      valueOrEmpty(req.Description),
		LengthLabel:      valueOrEmpty(req.LengthLabel),
		Body:             req.Body,
		ExpectedRevision: req.ExpectedRevision,
	}
}

// valueOrEmpty は、null の文字列を空にする。
func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
