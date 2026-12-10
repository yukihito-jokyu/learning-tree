package usecase

import (
	"context"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// ListTemplateInput は、テンプレートの一覧を読む種類（root か derive。空なら絞らない）。
type ListTemplateInput struct {
	Kind string
}

// TemplateOutput は、頼む画面のテンプレートの選択肢の1件。TemplateSummary と同じ項目。
type TemplateOutput struct {
	ID          string
	Kind        string
	Name        string
	Description string
	LengthLabel string
	IsDefault   bool
}

// TemplateListOutput は、PC の保存済みのテンプレートの一覧（PC で最後に保存した順）。
type TemplateListOutput struct {
	Items []TemplateOutput
}

// TemplateUsecase は、頼む画面のテンプレートを読む操作（ui.md の「スマホアプリ 頼む」）。
type TemplateUsecase struct {
	store DeviceStore
	pc    PCClient
}

// NewTemplateUsecase は TemplateUsecase を作る。
func NewTemplateUsecase(store DeviceStore, pc PCClient) *TemplateUsecase {
	return &TemplateUsecase{store: store, pc: pc}
}

// List は、PC の保存済みのテンプレートを list_templates で全て読む。つないでいなければ device.ErrNotPaired を返し、送らない。
// 種類が root・derive・空のどれでもなければ ErrInvalidInput を返し、送らない。
func (uc *TemplateUsecase) List(ctx context.Context, in ListTemplateInput) (*TemplateListOutput, error) {
	// PC が断る種類は送らない（設計書の op=list_templates の template_kind）
	if !slices.Contains([]string{"", "root", "derive"}, in.Kind) {
		return nil, ErrInvalidInput
	}

	read := func(d *device.Device, cursor string) (listPage[TemplateSummary], error) {
		return uc.pc.ListTemplates(ctx, d, ListTemplatesParams{Kind: in.Kind, Cursor: cursor})
	}

	items, err := listAll(
		ctx,
		uc.store,
		"list templates",
		read,
		func(t TemplateSummary) TemplateOutput { return TemplateOutput(t) },
	)
	if err != nil {
		return nil, err
	}

	return &TemplateListOutput{Items: items}, nil
}
