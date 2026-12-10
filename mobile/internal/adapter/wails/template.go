package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// templateUsecase は TemplateService が使う、PC のテンプレートを読む操作。
type templateUsecase interface {
	List(ctx context.Context, in usecase.ListTemplateInput) (*usecase.TemplateListOutput, error)
}

// TemplateService は、画面から呼ぶテンプレートの操作（ui.md の「スマホアプリ 頼む」のテンプレートの選択）。
type TemplateService struct {
	uc templateUsecase
}

// NewTemplateService は TemplateService を作る。
func NewTemplateService(uc templateUsecase) *TemplateService {
	return &TemplateService{uc: uc}
}

// List は、PC の保存済みのテンプレートのうち、req の種類のものを返す（設計書の「スマホの操作を取り次ぐ」の list_templates）。
func (s *TemplateService) List(ctx context.Context, req ListTemplateRequest) (*TemplateListResponse, error) {
	out, err := s.uc.List(ctx, usecase.ListTemplateInput{Kind: req.Kind})
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	return &TemplateListResponse{Items: templateResponses(out)}, nil
}
