package sqlite

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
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

// reconstructMissing は、保存していない削除中のプロジェクトを作る。
func reconstructMissing(at time.Time) *project.Project {
	return project.Reconstruct(project.Record{ID: project.NewID(), Name: "無い", DeletingAt: at})
}
