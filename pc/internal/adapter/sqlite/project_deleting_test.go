package sqlite

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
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

// TestProjectRepository_DeletingNotDefault は、削除中のプロジェクトを、テンプレートの既定にしているプロジェクトに数えないことを
// 確かめる（一覧に無いプロジェクトの名前を挙げてテンプレートの削除を断らないため。行が消えるときの ON DELETE SET NULL と同じ結果に
// する。作業役の案（人の確認待ち、#259））。
func TestProjectRepository_DeletingNotDefault(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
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

	for _, id := range []template.ID{defaults.Root(), defaults.Derive()} {
		names, err := repo.ListNamesByDefaultTemplate(t.Context(), id)
		if err != nil {
			t.Fatalf("ListNamesByDefaultTemplate() error = %v", err)
		}

		if len(names) != 0 {
			t.Errorf("ListNamesByDefaultTemplate(%s) = %v, want 削除中を数えない", id, names)
		}
	}

	usages, err := NewTemplateRepository(db).ListUsages(t.Context())
	if err != nil {
		t.Fatalf("ListUsages() error = %v", err)
	}

	for _, u := range usages {
		if u.IsDefault {
			t.Errorf("ListUsages() の %s = 既定, want 削除中を数えない", u.TemplateID)
		}
	}
}

// reconstructMissing は、保存していない削除中のプロジェクトを作る。
func reconstructMissing(at time.Time) *project.Project {
	return project.Reconstruct(project.Record{ID: project.NewID(), Name: "無い", DeletingAt: at})
}
