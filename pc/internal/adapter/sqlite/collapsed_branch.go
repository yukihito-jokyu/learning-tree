package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.CollapsedBranchRepository = (*CollapsedBranchRepository)(nil)

// CollapsedBranchRepository は、マップで折りたたんでいる枝の記録の SQLite での実装。
type CollapsedBranchRepository struct {
	db *sql.DB
}

// NewCollapsedBranchRepository は CollapsedBranchRepository を作る。
func NewCollapsedBranchRepository(db *sql.DB) *CollapsedBranchRepository {
	return &CollapsedBranchRepository{db: db}
}

// ListByProject は、プロジェクトの削除していない動画へ出る、閉じている枝を動画の ID の順に返す。
func (r *CollapsedBranchRepository) ListByProject(
	ctx context.Context, projectID project.ID,
) ([]*collapsedbranch.CollapsedBranch, error) {
	const q = `
		SELECT
			c.project_id,
			c.video_id
		FROM collapsed_branches AS c
		JOIN videos AS v
			ON v.id = c.video_id
		WHERE c.project_id = ?
			AND v.state <> 'deleted'
		ORDER BY
			c.video_id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, projectID.String())
	if err != nil {
		return nil, fmt.Errorf("select collapsed branches: %w", err)
	}

	branches, err := scanAll(rows, scanCollapsedBranch)

	return branches, errors.Join(err, closeRows(rows))
}

// Add は枝の行を足す。もう閉じていれば何も変えない（同じ枝を2回記録しない）。
func (r *CollapsedBranchRepository) Add(ctx context.Context, b *collapsedbranch.CollapsedBranch) error {
	const q = `
		INSERT INTO collapsed_branches (
			project_id,
			video_id
		)
		VALUES (
			?,
			?
		)
		ON CONFLICT (project_id, video_id) DO NOTHING
	`

	if _, err := conn(ctx, r.db).ExecContext(ctx, q, b.ProjectID().String(), b.VideoID().String()); err != nil {
		return fmt.Errorf("insert collapsed branch: %w", err)
	}

	return nil
}

// Remove は枝の行を消す。行が無ければ collapsedbranch.ErrNotFound を返す。
func (r *CollapsedBranchRepository) Remove(ctx context.Context, b *collapsedbranch.CollapsedBranch) error {
	const q = `
		DELETE FROM collapsed_branches
		WHERE project_id = ?
			AND video_id = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, b.ProjectID().String(), b.VideoID().String())
	if err != nil {
		return fmt.Errorf("delete collapsed branch: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete collapsed branch rows affected: %w", err)
	}

	if n == 0 {
		return collapsedbranch.ErrNotFound
	}

	return nil
}

func scanCollapsedBranch(s scanner) (*collapsedbranch.CollapsedBranch, error) {
	var projectID, videoID string

	if err := s.Scan(&projectID, &videoID); err != nil {
		return nil, fmt.Errorf("scan collapsed branch: %w", err)
	}

	return collapsedbranch.Reconstruct(project.ID(projectID), video.ID(videoID)), nil
}
