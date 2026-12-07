// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestCollapsedBranchRepository(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	p := createProject(t, NewProjectRepository(db), base)
	other := createProject(t, NewProjectRepository(db), base)
	videos := NewVideoRepository(db)
	root := createVideo(t, videos, p.ID(), "第3回 io", base)
	child := createVideo(t, videos, p.ID(), "io.Readerとは", base)
	gone := createVideo(t, videos, p.ID(), "消した派生", base)
	foreign := createVideo(t, videos, other.ID(), "別の動画", base)

	execOrFatal(t, db, `UPDATE videos SET parent_video_id = ?, cut_time_ms = 1000, term = 'x' WHERE id IN (?, ?)`,
		root.ID().String(), child.ID().String(), gone.ID().String())
	execOrFatal(t, db, `UPDATE videos SET state = 'deleted', deleted_at = 1, delete_group_id = ? WHERE id = ?`,
		video.NewDeleteGroupID().String(), gone.ID().String())

	repo := NewCollapsedBranchRepository(db)
	for _, b := range []*collapsedbranch.CollapsedBranch{
		collapsedbranch.Reconstruct(p.ID(), child.ID()),
		collapsedbranch.Reconstruct(p.ID(), child.ID()), // 2回目は何も変えない
		collapsedbranch.Reconstruct(p.ID(), gone.ID()),
		collapsedbranch.Reconstruct(other.ID(), foreign.ID()),
	} {
		if err := repo.Add(t.Context(), b); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}

	// プロジェクトの、削除していない動画へ出る枝だけを1行ずつ返す
	if got := listedIDs(t, repo, p); !slices.Equal(got, []video.ID{child.ID()}) {
		t.Errorf("ListByProject() = %v, want %v", got, []video.ID{child.ID()})
	}

	if err := repo.Remove(t.Context(), collapsedbranch.Reconstruct(p.ID(), child.ID())); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	if got := listedIDs(t, repo, p); len(got) != 0 {
		t.Errorf("ListByProject() after Remove = %v, want none", got)
	}

	err := repo.Remove(t.Context(), collapsedbranch.Reconstruct(p.ID(), child.ID()))
	if !errors.Is(err, collapsedbranch.ErrNotFound) {
		t.Errorf("Remove() again error = %v, want ErrNotFound", err)
	}

	// 動画の行を消すと枝の行も消える（ON DELETE CASCADE）
	execOrFatal(t, db, `DELETE FROM videos WHERE id = ?`, foreign.ID().String())

	// ListByProject は videos と JOIN するので、行が残っても結果に出ない。表の行の数を直接見る
	var rows int

	row := db.QueryRowContext(
		t.Context(),
		`SELECT COUNT(*) FROM collapsed_branches WHERE video_id = ?`,
		foreign.ID().String(),
	)
	if err := row.Scan(&rows); err != nil {
		t.Fatalf("count collapsed_branches: %v", err)
	}

	if rows != 0 {
		t.Errorf("collapsed_branches rows after video delete = %d, want 0", rows)
	}
}

// listedIDs は、プロジェクト p の閉じている枝の先の派生を返す。
func listedIDs(t *testing.T, repo *CollapsedBranchRepository, p *project.Project) []video.ID {
	t.Helper()

	branches, err := repo.ListByProject(t.Context(), p.ID())
	if err != nil {
		t.Fatalf("ListByProject() error = %v", err)
	}

	var ids []video.ID
	for _, b := range branches {
		ids = append(ids, b.VideoID())
	}

	return ids
}
