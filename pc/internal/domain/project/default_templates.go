package project

import "github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"

// DefaultTemplates は、プロジェクトの種類ごとの既定のテンプレート（設計書 data.md の projects の
// default_root_template_id・default_derive_template_id）。テンプレートは全プロジェクトで共有するので、ID だけで持つ。
// 空の ID は選んでいないことを表し、ゼロの値はどちらも選んでいない。値で比べられる。
type DefaultTemplates struct {
	root   template.ID
	derive template.ID
}

// NewDefaultTemplates は、既定に選んだテンプレートが保存済みで種類が合うかを確かめる（設計書の「プロジェクトを作る・直す」の検査順）。
// nil は選んでいないことを表す。元の動画用に root 種類の保存済みでないものを選んだら ErrInvalidDefaultRootTemplateID を、
// 派生用に derive 種類の保存済みでないものを選んだら ErrInvalidDefaultDeriveTemplateID を返す。
func NewDefaultTemplates(root, derive *template.Template) (DefaultTemplates, error) {
	rootID, ok := savedTemplateID(root, template.KindRoot)
	if !ok {
		return DefaultTemplates{}, ErrInvalidDefaultRootTemplateID
	}

	deriveID, ok := savedTemplateID(derive, template.KindDerive)
	if !ok {
		return DefaultTemplates{}, ErrInvalidDefaultDeriveTemplateID
	}

	return DefaultTemplates{root: rootID, derive: deriveID}, nil
}

// Root は元の動画用の既定のテンプレートの ID を返す。選んでいなければ空。
func (d DefaultTemplates) Root() template.ID { return d.root }

// Derive は派生用の既定のテンプレートの ID を返す。選んでいなければ空。
func (d DefaultTemplates) Derive() template.ID { return d.derive }

// savedTemplateID は、t が kind 種類の保存済みならその ID を返す。t が nil なら空の ID と true を返す。
func savedTemplateID(t *template.Template, kind template.Kind) (template.ID, bool) {
	if t == nil {
		return "", true
	}

	if t.Kind() != kind || t.State() != template.StateSaved {
		return "", false
	}

	return t.ID(), true
}
