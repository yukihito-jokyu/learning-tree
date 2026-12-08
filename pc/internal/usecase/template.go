package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
)

// CreateTemplateInput は、テンプレートの空の下書きを作るときの入力（設計書の op=create）。Kind は root か derive。
type CreateTemplateInput struct {
	Kind string
}

// UpdateTemplateInput は、テンプレートを検査して保存済みにするときの入力（設計書の op=save）。
// ExpectedRevision は画面が持っている版。
type UpdateTemplateInput struct {
	TemplateID       string
	Name             string
	Description      string
	LengthLabel      string
	Body             string
	ExpectedRevision int64
}

// UpdateDraftTemplateInput は、テンプレートの下書きを差し込む項目の検査なしで保存するときの入力（設計書の op=save_draft）。
// ExpectedRevision は画面が持っている版。
type UpdateDraftTemplateInput struct {
	TemplateID       string
	Name             string
	Description      string
	LengthLabel      string
	Body             string
	ExpectedRevision int64
}

// DuplicateTemplateInput は、テンプレートを写した下書きを作るときの入力（設計書の op=duplicate）。TemplateID は写す元。
type DuplicateTemplateInput struct {
	TemplateID string
}

// DeleteTemplateInput は、テンプレートを削除するときの入力（設計書の「テンプレートを削除する」）。
type DeleteTemplateInput struct {
	TemplateID string
}

// TemplateOutput は、テンプレートの一覧と保存の答えに出す値と版。一覧の中身（説明・長さ・指示文）は、直す画面が欄を作るのに使う。
type TemplateOutput struct {
	ID          string
	Kind        string
	Name        string
	Description string
	LengthLabel string
	Body        string
	State       string
	Revision    int64
	// UpdatedAt は最後に保存した日時（ui.md の一覧の「保存した日時」）
	UpdatedAt time.Time
}

// TemplateListItemOutput は、テンプレートの一覧の1件。値と版に、既定か・使った回数（ui.md の一覧の「既定・使った回数」）を足す。
type TemplateListItemOutput struct {
	TemplateOutput

	// IsDefault は、どれかのプロジェクトの既定（元の動画用か派生用）になっているか
	IsDefault bool
	// UseCount は、このテンプレートを使った作成の依頼のうち、取り消し中でも取り消し済みでもないものの数
	UseCount int64
}

// TemplateListOutput は、テンプレートの一覧。
type TemplateListOutput struct {
	Items []TemplateListItemOutput
}

// TemplateUsecase はテンプレートの操作。
type TemplateUsecase struct {
	templates TemplateRepository
	projects  ProjectRepository
	tx        TxManager
	now       func() time.Time
}

// NewTemplateUsecase は TemplateUsecase を作る。projects は、削除の前にどれかのプロジェクトの既定かを確かめるのに使う。
func NewTemplateUsecase(templates TemplateRepository, projects ProjectRepository, tx TxManager) *TemplateUsecase {
	return &TemplateUsecase{templates: templates, projects: projects, tx: tx, now: time.Now}
}

// Create は、種類だけを決めた空の下書きを作って保存する（設計書の「テンプレートを作る・保存する・複製する」の op=create）。
func (uc *TemplateUsecase) Create(ctx context.Context, in CreateTemplateInput) (*TemplateOutput, error) {
	kind, err := template.ParseKind(in.Kind)
	if err != nil {
		return nil, err
	}

	t := template.New(kind, uc.now())
	if err := uc.templates.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create template: %w", err)
	}

	out := newTemplateOutput(t)

	return &out, nil
}

// Update は、中身を検査してテンプレートを保存済みにする（設計書の op=save）。
// 設計書の検査順（ID の形・文字数 → テンプレートの有無 → revision → 差し込む項目）のとおりに確かめる。
func (uc *TemplateUsecase) Update(ctx context.Context, in UpdateTemplateInput) (*TemplateOutput, error) {
	return uc.save(ctx, in.TemplateID, in.ExpectedRevision, template.Content{
		Name: in.Name, Description: in.Description, LengthLabel: in.LengthLabel, Body: in.Body,
	}, (*template.Template).Update)
}

// UpdateDraft は、下書きの中身を差し込む項目の検査なしで保存する（設計書の op=save_draft）。
// 保存済みのテンプレートには許さず、今の状態を付けた *StateConflictError を返す。
func (uc *TemplateUsecase) UpdateDraft(ctx context.Context, in UpdateDraftTemplateInput) (*TemplateOutput, error) {
	return uc.save(ctx, in.TemplateID, in.ExpectedRevision, template.Content{
		Name: in.Name, Description: in.Description, LengthLabel: in.LengthLabel, Body: in.Body,
	}, (*template.Template).UpdateDraft)
}

// Duplicate は、元のテンプレートの種類と中身を写した下書きを作って保存する（設計書の op=duplicate）。
// 設計書の検査順（ID の形 → テンプレートの有無）のとおりに確かめ、元は変えない。
func (uc *TemplateUsecase) Duplicate(ctx context.Context, in DuplicateTemplateInput) (*TemplateOutput, error) {
	id, parseErr := template.ParseID(in.TemplateID)
	if parseErr != nil {
		return nil, parseErr
	}

	var out TemplateOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		src, err := uc.templates.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find template: %w", err)
		}

		c := src.Duplicate(uc.now())
		if err := uc.templates.Create(ctx, c); err != nil {
			return fmt.Errorf("create template: %w", err)
		}

		out = newTemplateOutput(c)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// List は、すべてのテンプレートを最後に保存した順に、既定か・使った回数とともに返す（設計書の「記録を読み取る」の op=templates）。
// 種類ごとに分けるのは画面が行う。
func (uc *TemplateUsecase) List(ctx context.Context) (*TemplateListOutput, error) {
	templates, err := uc.templates.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}

	usages, err := uc.templates.ListUsages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list template usages: %w", err)
	}

	byID := make(map[template.ID]TemplateUsage, len(usages))
	for _, u := range usages {
		byID[u.TemplateID] = u
	}

	// 2つの読み取りの間に足されたテンプレートは、既定でも使われてもいないので、無ければ false と 0 のままにする
	items := make([]TemplateListItemOutput, len(templates))
	for i, t := range templates {
		u := byID[t.ID()]
		items[i] = TemplateListItemOutput{
			TemplateOutput: newTemplateOutput(t),
			IsDefault:      u.IsDefault,
			UseCount:       u.UseCount,
		}
	}

	return &TemplateListOutput{Items: items}, nil
}

// Delete は、テンプレートの行を消す（設計書の「テンプレートを削除する」）。下書きも保存済みも消せる。
// 設計書の検査順（ID の形 → テンプレートの有無 → どれかのプロジェクトの既定か）のとおりに確かめ、
// 既定にしているプロジェクトがあれば、消さずにその名前を付けた *template.DefaultError を返す。
// 依頼（requests）の template_id を空にするのは、表の参照の ON DELETE SET NULL に任せる。
func (uc *TemplateUsecase) Delete(ctx context.Context, in DeleteTemplateInput) error {
	id, parseErr := template.ParseID(in.TemplateID)
	if parseErr != nil {
		return parseErr
	}

	return uc.tx.Do(ctx, func(ctx context.Context) error {
		if _, err := uc.templates.FindByID(ctx, id); err != nil {
			return fmt.Errorf("find template: %w", err)
		}

		names, err := uc.projects.ListNamesByDefaultTemplate(ctx, id)
		if err != nil {
			return fmt.Errorf("list projects by default template: %w", err)
		}

		if len(names) > 0 {
			return &template.DefaultError{Err: template.ErrTemplateIsDefault, ProjectNames: names}
		}

		if err := uc.templates.Delete(ctx, id); err != nil {
			return fmt.Errorf("delete template: %w", err)
		}

		return nil
	})
}

// save は、入力だけで決まる検査を先にし、その後に1つのトランザクションの中で、取る、版を比べる、
// apply で変える、保存する、の順に行う。
func (uc *TemplateUsecase) save(
	ctx context.Context,
	templateID string,
	expectedRevision int64,
	content template.Content,
	apply func(t *template.Template, c template.Content, now time.Time) error,
) (*TemplateOutput, error) {
	id, parseErr := template.ParseID(templateID)
	if parseErr != nil {
		return nil, parseErr
	}

	if err := template.ValidateContent(content); err != nil {
		return nil, err
	}

	var out TemplateOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		t, err := uc.templates.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find template: %w", err)
		}

		if t.Revision() != expectedRevision {
			return ErrRevisionConflict
		}

		if err := apply(t, content, uc.now()); err != nil {
			if errors.Is(err, template.ErrInvalidTransition) {
				return &StateConflictError{CurrentState: string(t.State())}
			}

			return err
		}

		if err := uc.templates.Update(ctx, t); err != nil {
			return fmt.Errorf("update template: %w", err)
		}

		out = newTemplateOutput(t)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

func newTemplateOutput(t *template.Template) TemplateOutput {
	return TemplateOutput{
		ID:          t.ID().String(),
		Kind:        string(t.Kind()),
		Name:        t.Name(),
		Description: t.Description(),
		LengthLabel: t.LengthLabel(),
		Body:        t.Body(),
		State:       string(t.State()),
		Revision:    t.Revision(),
		UpdatedAt:   t.UpdatedAt(),
	}
}
