package sqlite

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// ListDeleted は、プロジェクトの削除済みの動画を、削除した時刻の新しい順（同じなら作った順）に返す
// （設計書の「記録を読み取る」の op=deleted_videos）。
func (r *VideoRepository) ListDeleted(ctx context.Context, projectID project.ID) ([]*video.Video, error) {
	const q = `
		SELECT
			id,
			project_id,
			parent_video_id,
			cut_time_ms,
			term,
			title,
			folder_name,
			state,
			duration_ms,
			needs_cut_check,
			title_edited,
			content_revision,
			mp4_revision,
			voice,
			deleted_at,
			delete_group_id,
			revision,
			created_at,
			updated_at
		FROM videos
		WHERE project_id = ?
			AND state = 'deleted'
		ORDER BY
			deleted_at DESC,
			created_at,
			id
	`

	return r.list(ctx, q, projectID.String())
}

// ListGroup は、削除のまとまりの動画を作った順に返す。無ければ空を返す（設計書の「削除した動画を元に戻す」）。
func (r *VideoRepository) ListGroup(ctx context.Context, group video.DeleteGroupID) ([]*video.Video, error) {
	const q = `
		SELECT
			id,
			project_id,
			parent_video_id,
			cut_time_ms,
			term,
			title,
			folder_name,
			state,
			duration_ms,
			needs_cut_check,
			title_edited,
			content_revision,
			mp4_revision,
			voice,
			deleted_at,
			delete_group_id,
			revision,
			created_at,
			updated_at
		FROM videos
		WHERE delete_group_id = ?
		ORDER BY
			created_at,
			id
	`

	return r.list(ctx, q, group.String())
}

// Restore は、保存した版が v.Revision() - 1 のときだけ、状態・版・最後に変えた時刻を書き換え、削除した時刻と削除のまとまりを空にする。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) Restore(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			state = ?,
			deleted_at = NULL,
			delete_group_id = NULL,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(v.State()),
		v.Revision(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
		v.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update video restored: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated videos: %w", err)
	}

	if n == 0 {
		return usecase.ErrRevisionConflict
	}

	return nil
}
