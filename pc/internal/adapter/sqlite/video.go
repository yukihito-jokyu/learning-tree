package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.VideoRepository = (*VideoRepository)(nil)

// VideoRepository は動画の記録の SQLite での実装。
type VideoRepository struct {
	db *sql.DB
}

// NewVideoRepository は VideoRepository を作る。
func NewVideoRepository(db *sql.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

// Create は動画の行を1つ足す。切り出し元・長さなど、作成中に持たない列は表の既定値（NULL か 0）にする。
func (r *VideoRepository) Create(ctx context.Context, v *video.Video) error {
	const q = `
		INSERT INTO videos (
			id,
			project_id,
			title,
			folder_name,
			state,
			revision,
			created_at,
			updated_at
		)
		VALUES (
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?
		)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		v.ID().String(),
		v.ProjectID().String(),
		v.Title(),
		v.FolderName(),
		string(v.State()),
		v.Revision(),
		v.CreatedAt().UnixMilli(),
		v.UpdatedAt().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("insert video: %w", err)
	}

	return nil
}

// LatestRootTitle は、プロジェクトで最後に作った、削除していない元の動画の題を返す。無ければ空を返す。
func (r *VideoRepository) LatestRootTitle(ctx context.Context, projectID project.ID) (string, error) {
	const q = `
		SELECT
			title
		FROM videos
		WHERE project_id = ?
			AND parent_video_id IS NULL
			AND state <> 'deleted'
		ORDER BY
			created_at DESC,
			id DESC
		LIMIT 1
	`

	var title string

	err := conn(ctx, r.db).QueryRowContext(ctx, q, projectID.String()).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("select latest root video: %w", err)
	}

	return title, nil
}

// CountByProject は、プロジェクトの削除していない元の動画と派生の本数を、この順に返す。
func (r *VideoRepository) CountByProject(ctx context.Context, projectID project.ID) (int64, int64, error) {
	const q = `
		SELECT
			COUNT(*) FILTER (WHERE parent_video_id IS NULL),
			COUNT(*) FILTER (WHERE parent_video_id IS NOT NULL)
		FROM videos
		WHERE project_id = ?
			AND state <> 'deleted'
	`

	var roots, derived int64

	if err := conn(ctx, r.db).QueryRowContext(ctx, q, projectID.String()).Scan(&roots, &derived); err != nil {
		return 0, 0, fmt.Errorf("count videos: %w", err)
	}

	return roots, derived, nil
}
