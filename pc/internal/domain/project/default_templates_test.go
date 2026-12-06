package project_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
)

func TestNewDefaultTemplates(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	savedRoot := savedTemplate(template.KindRoot, now)
	savedDerive := savedTemplate(template.KindDerive, now)
	draftRoot := template.New(template.KindRoot, now)
	draftDerive := template.New(template.KindDerive, now)

	tests := []struct {
		name       string
		root       *template.Template
		derive     *template.Template
		wantRoot   template.ID
		wantDerive template.ID
		wantErr    error
	}{
		{
			name:       "種類が合う保存済みを両方選べる",
			root:       savedRoot,
			derive:     savedDerive,
			wantRoot:   savedRoot.ID(),
			wantDerive: savedDerive.ID(),
		},
		{name: "両方とも選ばないこともできる"},
		{name: "元の動画用だけを選べる", root: savedRoot, wantRoot: savedRoot.ID()},
		{name: "派生用だけを選べる", derive: savedDerive, wantDerive: savedDerive.ID()},
		{
			name:    "元の動画用に派生用のテンプレートを選ぶと ErrInvalidDefaultRootTemplateID",
			root:    savedDerive,
			wantErr: project.ErrInvalidDefaultRootTemplateID,
		},
		{
			name:    "元の動画用に下書きを選ぶと ErrInvalidDefaultRootTemplateID",
			root:    draftRoot,
			wantErr: project.ErrInvalidDefaultRootTemplateID,
		},
		{
			name:    "派生用に元の動画用のテンプレートを選ぶと ErrInvalidDefaultDeriveTemplateID",
			derive:  savedRoot,
			wantErr: project.ErrInvalidDefaultDeriveTemplateID,
		},
		{
			name:    "派生用に下書きを選ぶと ErrInvalidDefaultDeriveTemplateID",
			derive:  draftDerive,
			wantErr: project.ErrInvalidDefaultDeriveTemplateID,
		},
		{
			name:    "両方とも正しくなければ、元の動画用の誤りを先に返す",
			root:    draftRoot,
			derive:  draftDerive,
			wantErr: project.ErrInvalidDefaultRootTemplateID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := project.NewDefaultTemplates(tt.root, tt.derive)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewDefaultTemplates() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Root() != tt.wantRoot || got.Derive() != tt.wantDerive {
				t.Errorf("NewDefaultTemplates() = (%q, %q), want (%q, %q)",
					got.Root(), got.Derive(), tt.wantRoot, tt.wantDerive)
			}
		})
	}
}

// savedTemplate は、kind 種類の保存済みのテンプレートを作る。
func savedTemplate(kind template.Kind, now time.Time) *template.Template {
	return template.Reconstruct(template.Record{
		ID: template.NewID(), Kind: kind, Name: "テンプレート", Body: "本文",
		State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})
}

// mustDefaultTemplates は、正しい組み合わせの既定のテンプレートを作る。
func mustDefaultTemplates(t *testing.T, root, derive *template.Template) project.DefaultTemplates {
	t.Helper()

	d, err := project.NewDefaultTemplates(root, derive)
	if err != nil {
		t.Fatalf("NewDefaultTemplates() error = %v", err)
	}

	return d
}
