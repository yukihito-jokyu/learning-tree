package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.VideoFixRepository = (*VideoRepository)(nil)

// UpdateContent は、保存した版が v.Revision() - 1 のときだけ、内容の版・長さ・ナレーションの声・版・最後に変えた時刻を書き換える。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) UpdateContent(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			content_revision = ?,
			duration_ms = ?,
			voice = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	return r.execRevisioned(
		ctx,
		q,
		"update video content",
		v.ContentRevision(),
		v.DurationMs(),
		nullIfEmpty(v.Voice()),
		v.Revision(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
		v.Revision()-1,
	)
}

// execRevisioned は、版を条件にした更新 q を流し、1行も変わらなければ usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) execRevisioned(ctx context.Context, q, what string, args ...any) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}

	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("count updated videos: %w", err)
	} else if n == 0 {
		return usecase.ErrRevisionConflict
	}

	return nil
}

// MarkCutCheckNeeded は、parentID の動画の子の派生（削除した動画を含む）のうち印の無い行に、切り出し点を確かめてほしい印を
// 付け、版を上げて最後に変えた時刻を now にする（設計書の「動画の中身を手直しする」の6）。
func (r *VideoRepository) MarkCutCheckNeeded(ctx context.Context, parentID video.ID, now time.Time) error {
	const q = `
		UPDATE videos
		SET
			needs_cut_check = 1,
			revision = revision + 1,
			updated_at = ?
		WHERE parent_video_id = ?
			AND needs_cut_check = 0
	`

	if _, err := conn(ctx, r.db).ExecContext(ctx, q, now.UnixMilli(), parentID.String()); err != nil {
		return fmt.Errorf("mark cut check: %w", err)
	}

	return nil
}
