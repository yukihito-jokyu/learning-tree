package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var (
	_ usecase.VideoRepository         = (*VideoRepository)(nil)
	_ usecase.VideoDeletionRepository = (*VideoRepository)(nil)
	_ usecase.VideoCleanupRepository  = (*VideoRepository)(nil)
	_ usecase.VideoReparentRepository = (*VideoRepository)(nil)
)

// VideoRepository は動画の記録の SQLite での実装。
type VideoRepository struct {
	db *sql.DB
}

// NewVideoRepository は VideoRepository を作る。
func NewVideoRepository(db *sql.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

// Create は動画の行を1つ足す。切り出し元の3列は、派生なら値を、元の動画なら NULL にする。
// 長さなど、作成中に持たない列は表の既定値（NULL か 0）にする。
func (r *VideoRepository) Create(ctx context.Context, v *video.Video) error {
	const q = `
		INSERT INTO videos (
			id,
			project_id,
			parent_video_id,
			cut_time_ms,
			term,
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
			?,
			?,
			?,
			?
		)
	`

	cut, derived := v.Cut()

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		v.ID().String(),
		v.ProjectID().String(),
		sql.Null[string]{V: cut.ParentID.String(), Valid: derived},
		sql.Null[int64]{V: cut.TimeMs, Valid: derived},
		sql.Null[string]{V: cut.Term, Valid: derived},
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

// ListByProject は、プロジェクトの削除していない動画を、作った順に返す。
func (r *VideoRepository) ListByProject(ctx context.Context, projectID project.ID) ([]*video.Video, error) {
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
			AND state <> 'deleted'
		ORDER BY
			created_at,
			id
	`

	return r.list(ctx, q, projectID.String())
}

// ListFailedIDs は、プロジェクトの、作成の依頼（元の動画と派生）が失敗している動画の ID を返す（ui.md の「ツリー」の、
// 失敗した作成の帯に「失敗」を付ける）。もう一度試すと同じ依頼が待ちに戻るので、失敗の依頼を持つ動画が、今失敗している動画になる。
func (r *VideoRepository) ListFailedIDs(ctx context.Context, projectID project.ID) ([]video.ID, error) {
	const q = `
		SELECT DISTINCT
			v.id
		FROM videos v
		JOIN requests r ON r.video_id = v.id
		WHERE v.project_id = ?
			AND r.kind IN ('root_create', 'derive_create')
			AND r.state = 'failed'
		ORDER BY
			v.id
	`

	return listStrings[video.ID](ctx, r.db, "failed videos", q, projectID.String())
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

// FindByID は ID で動画を取る。なければ video.ErrNotFound を返す。
func (r *VideoRepository) FindByID(ctx context.Context, id video.ID) (*video.Video, error) {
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
		WHERE id = ?
	`

	return scanOne(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()), scanVideo, video.ErrNotFound)
}

// MarkReady は、保存した版が v.Revision() - 1 のときだけ、状態・長さ・題・内容の版・ナレーションの声・版・最後に変えた時刻を
// 書き換える。
// 題は、派生で作成の AI が付けた題を同じ書き込みで保存するため（設計書の遷移「making → ready（作成の依頼が完了する）」）。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) MarkReady(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			state = ?,
			duration_ms = ?,
			title = ?,
			content_revision = ?,
			voice = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(v.State()),
		v.DurationMs(),
		v.Title(),
		v.ContentRevision(),
		nullIfEmpty(v.Voice()),
		v.Revision(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
		v.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update video ready: %w", err)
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

// UpdateMP4Revision は、完了の動画の、最後に MP4 を書き出したときの内容の版だけを書き換える。版と最後に変えた時刻は変えない
// （書き出しは学習者が直す操作ではないため。video.MarkMP4Exported）。完了の行が無ければ video.ErrNotFound を返す。
func (r *VideoRepository) UpdateMP4Revision(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			mp4_revision = ?
		WHERE id = ?
			AND state = 'ready'
	`

	rev, ok := v.MP4Revision()

	res, err := conn(ctx, r.db).ExecContext(ctx, q, sql.Null[int64]{V: rev, Valid: ok}, v.ID().String())
	if err != nil {
		return fmt.Errorf("update video mp4 revision: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated videos: %w", err)
	}

	if n == 0 {
		return video.ErrNotFound
	}

	return nil
}

// Rename は、保存した版が v.Revision() - 1 のときだけ、題・題を変えた印・版・最後に変えた時刻を書き換える。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) Rename(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			title = ?,
			title_edited = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		v.Title(),
		v.TitleEdited(),
		v.Revision(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
		v.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update video title: %w", err)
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

// DeleteMaking は、作成中（making）の動画の行を消す（取り消した作成の依頼の後始末）。依頼の video_id は、表の
// ON DELETE SET NULL で NULL になる。作成中の行が無ければ video.ErrNotFound を返す。
func (r *VideoRepository) DeleteMaking(ctx context.Context, id video.ID) error {
	const q = `
		DELETE FROM videos
		WHERE id = ?
			AND state = 'making'
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, id.String())
	if err != nil {
		return fmt.Errorf("delete making video: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted videos: %w", err)
	}

	if n == 0 {
		return video.ErrNotFound
	}

	return nil
}

// ListDescendants は、id の動画から切り出した派生と、その先の派生のうち、削除していないものを作った順に返す。
// 削除済みの派生の先は、その派生と一緒に削除してあるので、たどらない。
func (r *VideoRepository) ListDescendants(ctx context.Context, id video.ID) ([]*video.Video, error) {
	const q = `
		WITH RECURSIVE descendants (id) AS (
			SELECT
				id
			FROM videos
			WHERE parent_video_id = ?
				AND state <> 'deleted'
			UNION
			SELECT
				v.id
			FROM videos v
			JOIN descendants d ON v.parent_video_id = d.id
			WHERE v.state <> 'deleted'
		)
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
		WHERE id IN (SELECT id FROM descendants)
		ORDER BY
			created_at,
			id
	`

	return r.list(ctx, q, id.String())
}

// Delete は、保存した版が v.Revision() - 1 のときだけ、状態・削除した時刻・削除のまとまり・版・最後に変えた時刻を書き換える。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) Delete(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			state = ?,
			deleted_at = ?,
			delete_group_id = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(v.State()),
		v.DeletedAt().UnixMilli(),
		v.DeleteGroupID().String(),
		v.Revision(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
		v.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update video deleted: %w", err)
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

// ListExpiredGroups は、削除した時刻が cutoff 以下の削除のまとまりを、削除した順（同じ時刻ならまとまりの ID の順）に返す。
func (r *VideoRepository) ListExpiredGroups(ctx context.Context, cutoff time.Time) ([]video.DeleteGroupID, error) {
	const q = `
		SELECT
			delete_group_id
		FROM videos
		WHERE state = 'deleted'
			AND deleted_at <= ?
		GROUP BY
			delete_group_id
		ORDER BY
			MIN(deleted_at),
			delete_group_id
	`

	return listStrings[video.DeleteGroupID](ctx, r.db, "expired delete groups", q, cutoff.UnixMilli())
}

// ListGroupWithDescendants は、まとまりの動画と、それらから切り出した派生とその先の派生（状態を問わない）を作った順に返す。
func (r *VideoRepository) ListGroupWithDescendants(
	ctx context.Context,
	group video.DeleteGroupID,
) ([]*video.Video, error) {
	const q = `
		WITH RECURSIVE tree (id) AS (
			SELECT
				id
			FROM videos
			WHERE delete_group_id = ?
			UNION
			SELECT
				v.id
			FROM videos v
			JOIN tree t ON v.parent_video_id = t.id
		)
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
		WHERE id IN (SELECT id FROM tree)
		ORDER BY
			created_at,
			id
	`

	return r.list(ctx, q, group.String())
}

// DeleteGroup は、まとまりの、削除済みで削除した時刻が cutoff 以下の行を消す。子孫の行と再生した範囲は表の ON DELETE CASCADE で
// 一緒に消え、依頼の video_id は ON DELETE SET NULL で NULL になる。消す行が無ければ video.ErrNotFound を返す。
func (r *VideoRepository) DeleteGroup(ctx context.Context, group video.DeleteGroupID, cutoff time.Time) error {
	const q = `
		DELETE FROM videos
		WHERE delete_group_id = ?
			AND state = 'deleted'
			AND deleted_at <= ?
	`

	return deleteRows(ctx, r.db, q, video.ErrNotFound, group.String(), cutoff.UnixMilli())
}

// Reparent は、保存した版が v.Revision() - 1 のときだけ、切り出し元・切り出し点・切り出し点を確かめてほしい印・版・
// 最後に変えた時刻を書き換える（設計書の「切り出し元を付け替える」の4）。用語は変えない。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *VideoRepository) Reparent(ctx context.Context, v *video.Video) error {
	const q = `
		UPDATE videos
		SET
			parent_video_id = ?,
			cut_time_ms = ?,
			needs_cut_check = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	cut, _ := v.Cut()

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		cut.ParentID.String(),
		cut.TimeMs,
		v.NeedsCutCheck(),
		v.Revision(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
		v.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update video parent: %w", err)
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

// list は、q で動画の行を読む。ListByProject と ListDescendants と ListGroupWithDescendants で使う。
func (r *VideoRepository) list(ctx context.Context, q, arg string) ([]*video.Video, error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, q, arg)
	if err != nil {
		return nil, fmt.Errorf("select videos: %w", err)
	}

	videos, err := scanAll(rows, scanVideo)

	return videos, errors.Join(err, closeRows(rows))
}

// scanVideo は、FindByID と ListByProject と ListDescendants の1行を動画にする。切り出しの3列は、どれも NULL（元の動画）か、どれも値を持つ（表の CHECK）。
func scanVideo(s scanner) (*video.Video, error) {
	var (
		vid, projectID, title, folderName, state string
		parentID, term, deleteGroupID, voice     sql.Null[string]
		cutTimeMs, duration, deletedAt, mp4      sql.Null[int64]
		needsCutCheck, titleEdited               bool
		contentRevision                          int64
		revision, createdAt, updatedAt           int64
	)

	err := s.Scan(
		&vid, &projectID, &parentID, &cutTimeMs, &term, &title, &folderName, &state, &duration, &needsCutCheck,
		&titleEdited, &contentRevision, &mp4, &voice, &deletedAt, &deleteGroupID, &revision, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan video: %w", err)
	}

	var cut *video.Cut
	if parentID.Valid {
		cut = &video.Cut{ParentID: video.ID(parentID.V), TimeMs: cutTimeMs.V, Term: term.V}
	}

	var mp4Revision *int64
	if mp4.Valid {
		mp4Revision = &mp4.V
	}

	var deletedTime time.Time
	if deletedAt.Valid {
		deletedTime = time.UnixMilli(deletedAt.V).UTC()
	}

	return video.Reconstruct(video.Record{
		ID:              video.ID(vid),
		ProjectID:       project.ID(projectID),
		Cut:             cut,
		Title:           title,
		FolderName:      folderName,
		State:           video.State(state),
		DurationMs:      duration.V,
		NeedsCutCheck:   needsCutCheck,
		TitleEdited:     titleEdited,
		ContentRevision: contentRevision,
		MP4Revision:     mp4Revision,
		Voice:           voice.V,
		DeletedAt:       deletedTime,
		DeleteGroupID:   video.DeleteGroupID(deleteGroupID.V),
		Revision:        revision,
		CreatedAt:       time.UnixMilli(createdAt).UTC(),
		UpdatedAt:       time.UnixMilli(updatedAt).UTC(),
	}), nil
}
