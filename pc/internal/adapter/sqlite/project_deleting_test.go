package sqlite

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// TestProjectRepository_UpdateDeletingAt は、削除中の印を書くと、ID で読めば印が戻り、一覧と開いた時刻の更新からは隠れることを
// 確かめる（本体の設計書の「プロジェクトを削除する」。削除中は一覧から隠す。人が決めた（2026-12-09、#259 の質問で答えた））。
func TestProjectRepository_UpdateDeletingAt(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	deleting := base.Add(time.Hour)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewProjectRepository(db)
	kept := createProject(t, repo, base)
	p := createProject(t, repo, base.Add(time.Minute))

	if err := p.StartDeleting(deleting); err != nil {
		t.Fatal(err)
	}

	if err := repo.UpdateDeletingAt(t.Context(), p); err != nil {
		t.Fatalf("UpdateDeletingAt() error = %v", err)
	}

	got, err := repo.FindByID(t.Context(), p.ID())
	if err != nil {
		t.Fatal(err)
	}

	if !got.DeletingAt().Equal(deleting) || got.Revision() != p.Revision() {
		t.Errorf("読み直した印 = %v・版 %d, want %v・%d", got.DeletingAt(), got.Revision(), deleting, p.Revision())
	}

	listed, err := repo.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if ids := projectIDs(listed); !slices.Equal(ids, []project.ID{kept.ID()}) {
		t.Errorf("List() = %v, want 削除中を除いた %v", ids, []project.ID{kept.ID()})
	}

	if err := repo.UpdateOpenedAt(t.Context(), p.ID(), deleting); !errors.Is(err, project.ErrNotFound) {
		t.Errorf("削除中の UpdateOpenedAt() error = %v, want %v（開けない）", err, project.ErrNotFound)
	}

	if err := repo.UpdateDeletingAt(t.Context(), reconstructMissing(base)); !errors.Is(err, project.ErrNotFound) {
		t.Errorf("無いプロジェクトの UpdateDeletingAt() error = %v, want %v", err, project.ErrNotFound)
	}
}

// TestProjectRepository_DeletingStillDefault は、削除中のプロジェクトの既定のテンプレートを消そうとすると、外部キーを有効にした
// 記録で、プロジェクトの名前を挙げて TEMPLATE_IS_DEFAULT で断ることを確かめる（projects の既定のテンプレートの列は
// ON DELETE RESTRICT なので、行が消えるまでは数えないと削除が参照の制約で落ちる。人が決めた（2026-12-10、PR #264 の質問で答えた））。
func TestProjectRepository_DeletingStillDefault(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	repo := NewProjectRepository(db)
	defaults := saveDefaultTemplates(t, db, now)
	p := createProjectWith(t, repo, defaults, now)

	if err := p.StartDeleting(now); err != nil {
		t.Fatal(err)
	}

	if err := repo.UpdateDeletingAt(t.Context(), p); err != nil {
		t.Fatal(err)
	}

	templates := NewTemplateRepository(db)
	uc := usecase.NewTemplateUsecase(templates, repo, NewTxManager(db))

	for _, id := range []template.ID{defaults.Root(), defaults.Derive()} {
		err := uc.Delete(t.Context(), usecase.DeleteTemplateInput{TemplateID: id.String()})

		var defaultErr *template.DefaultError
		if !errors.As(err, &defaultErr) || !errors.Is(err, template.ErrTemplateIsDefault) ||
			!slices.Equal(defaultErr.ProjectNames, []string{p.Name()}) {
			t.Errorf("Delete(%s) error = %v, want TEMPLATE_IS_DEFAULT（%s）", id, err, p.Name())
		}
	}

	usages, err := templates.ListUsages(t.Context())
	if err != nil {
		t.Fatalf("ListUsages() error = %v", err)
	}

	for _, u := range usages {
		if !u.IsDefault {
			t.Errorf("ListUsages() の %s = 既定でない, want 削除中も既定に数える", u.TemplateID)
		}
	}
}

// reconstructMissing は、保存していない削除中のプロジェクトを作る。
func reconstructMissing(at time.Time) *project.Project {
	return project.Reconstruct(project.Record{ID: project.NewID(), Name: "無い", DeletingAt: at})
}
