package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.YouTubeUploadRepository = (*YouTubeUploadRepository)(nil)

// YouTubeUploadRepository は、YouTube に上げた動画の記録の SQLite での実装。
type YouTubeUploadRepository struct {
	db *sql.DB
}

// NewYouTubeUploadRepository は YouTubeUploadRepository を作る。
func NewYouTubeUploadRepository(db *sql.DB) *YouTubeUploadRepository {
	return &YouTubeUploadRepository{db: db}
}

// Create は、同じ動画のほかの行を今の行でなくしてから、u の行を加える。同じ ID の行がもうあれば、加えずにその行を今の行にする
// （送り終えていたかを確かめてから同じ ID を記録し直しても、行を重ねない）。2つの書き込みなので、呼び手が TxManager.Do で囲む。
func (r *YouTubeUploadRepository) Create(ctx context.Context, u *youtubeupload.YouTubeUpload) error {
	const old = `
		UPDATE youtube_uploads
		SET
			current = 0
		WHERE video_id = ?
			AND youtube_video_id <> ?
			AND current = 1
	`

	const ins = `
		INSERT INTO youtube_uploads (
			youtube_video_id,
			video_id,
			project_id,
			content_revision,
			privacy,
			current,
			uploaded_at,
			privacy_changed_at,
			title
		) VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?)
		ON CONFLICT (youtube_video_id) DO UPDATE SET
			current = 1
	`

	db := conn(ctx, r.db)

	if _, err := db.ExecContext(ctx, old, u.VideoID().String(), u.ID().String()); err != nil {
		return fmt.Errorf("clear current youtube upload: %w", err)
	}

	_, err := db.ExecContext(ctx, ins,
		u.ID().String(),
		u.VideoID().String(),
		u.ProjectID().String(),
		u.ContentRevision(),
		string(u.Privacy()),
		u.UploadedAt().UnixMilli(),
		nullMilli(u.PrivacyChangedAt()),
		nullIfEmpty(u.Title()),
	)
	if err != nil {
		return fmt.Errorf("insert youtube upload: %w", err)
	}

	return nil
}

// ListCurrentByProject は、プロジェクトの動画ごとの今の行を、動画の ID の順に返す。
func (r *YouTubeUploadRepository) ListCurrentByProject(
	ctx context.Context, projectID project.ID,
) ([]*youtubeupload.YouTubeUpload, error) {
	const q = `
		SELECT
			youtube_video_id,
			video_id,
			project_id,
			content_revision,
			privacy,
			current,
			uploaded_at,
			privacy_changed_at,
			title
		FROM youtube_uploads
		WHERE project_id = ?
			AND current = 1
		ORDER BY
			video_id,
			youtube_video_id
	`

	return r.selectUploads(ctx, "current youtube uploads", q, projectID.String())
}

// FindByID は、YouTube の動画の ID の行を取る。無ければ youtubeupload.ErrNotFound を返す。
func (r *YouTubeUploadRepository) FindByID(
	ctx context.Context, id youtubeupload.ID,
) (*youtubeupload.YouTubeUpload, error) {
	const q = `
		SELECT
			youtube_video_id,
			video_id,
			project_id,
			content_revision,
			privacy,
			current,
			uploaded_at,
			privacy_changed_at,
			title
		FROM youtube_uploads
		WHERE youtube_video_id = ?
	`

	u, err := scanYouTubeUpload(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, youtubeupload.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return u, nil
}

// UpdatePrivacy は、u の行の公開の設定と、それを変えた時刻を書き換える。行が無ければ youtubeupload.ErrNotFound を返す。
func (r *YouTubeUploadRepository) UpdatePrivacy(ctx context.Context, u *youtubeupload.YouTubeUpload) error {
	const q = `
		UPDATE youtube_uploads
		SET
			privacy = ?,
			privacy_changed_at = ?
		WHERE youtube_video_id = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(u.Privacy()),
		nullMilli(u.PrivacyChangedAt()),
		u.ID().String(),
	)
	if err != nil {
		return fmt.Errorf("update youtube privacy: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("youtube privacy rows affected: %w", err)
	}

	if n == 0 {
		return youtubeupload.ErrNotFound
	}

	return nil
}

// UpdateTitle は、u の行の YouTube に送った題を書き換える。行が無ければ youtubeupload.ErrNotFound を返す。
func (r *YouTubeUploadRepository) UpdateTitle(ctx context.Context, u *youtubeupload.YouTubeUpload) error {
	const q = `
		UPDATE youtube_uploads
		SET
			title = ?
		WHERE youtube_video_id = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, nullIfEmpty(u.Title()), u.ID().String())
	if err != nil {
		return fmt.Errorf("update youtube title: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("youtube title rows affected: %w", err)
	}

	if n == 0 {
		return youtubeupload.ErrNotFound
	}

	return nil
}

// ListUnlistedByVideos は、videoIDs の動画の、限定公開のままの行（今の行でないものを含む）を、YouTube の動画の ID の順に返す。
func (r *YouTubeUploadRepository) ListUnlistedByVideos(
	ctx context.Context, videoIDs []video.ID,
) ([]*youtubeupload.YouTubeUpload, error) {
	if len(videoIDs) == 0 {
		return []*youtubeupload.YouTubeUpload{}, nil
	}

	// 動画の ID の並びは JSON の配列にして1つの引数で渡す（数に合わせて ? を並べない）
	ids := make([]string, len(videoIDs))
	for i, id := range videoIDs {
		ids[i] = id.String()
	}

	list, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("encode video ids: %w", err)
	}

	const q = `
		SELECT
			youtube_video_id,
			video_id,
			project_id,
			content_revision,
			privacy,
			current,
			uploaded_at,
			privacy_changed_at,
			title
		FROM youtube_uploads
		WHERE privacy = 'unlisted'
			AND video_id IN (
				SELECT
					value
				FROM json_each(?)
			)
		ORDER BY
			youtube_video_id
	`

	return r.selectUploads(ctx, "unlisted youtube uploads", q, string(list))
}

// ListUnlistedByProject は、プロジェクトの、限定公開のままの行（今の行でないものと、動画の行が消えたものを含む）を、YouTube の
// 動画の ID の順に返す。
func (r *YouTubeUploadRepository) ListUnlistedByProject(
	ctx context.Context, projectID project.ID,
) ([]*youtubeupload.YouTubeUpload, error) {
	const q = `
		SELECT
			youtube_video_id,
			video_id,
			project_id,
			content_revision,
			privacy,
			current,
			uploaded_at,
			privacy_changed_at,
			title
		FROM youtube_uploads
		WHERE privacy = 'unlisted'
			AND project_id = ?
		ORDER BY
			youtube_video_id
	`

	return r.selectUploads(ctx, "unlisted youtube uploads of project", q, projectID.String())
}

// selectUploads は、行の全ての列を読む q を args で流し、YouTube に上げた動画を返す。what は誤りに付ける読んだものの名前。
func (r *YouTubeUploadRepository) selectUploads(
	ctx context.Context, what, q string, args ...any,
) ([]*youtubeupload.YouTubeUpload, error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("select %s: %w", what, err)
	}
	defer rows.Close()

	return scanAll(rows, scanYouTubeUpload)
}

func scanYouTubeUpload(row scanner) (*youtubeupload.YouTubeUpload, error) {
	var (
		id, videoID, projectID, privacy      string
		contentRevision, current, uploadedAt int64
		privacyChangedAt                     sql.Null[int64]
		title                                sql.Null[string]
	)

	err := row.Scan(
		&id, &videoID, &projectID, &contentRevision, &privacy, &current, &uploadedAt, &privacyChangedAt, &title,
	)
	if err != nil {
		return nil, fmt.Errorf("scan youtube upload: %w", err)
	}

	return youtubeupload.Reconstruct(youtubeupload.Record{
		ID:               youtubeupload.ID(id),
		VideoID:          video.ID(videoID),
		ProjectID:        project.ID(projectID),
		ContentRevision:  contentRevision,
		Privacy:          youtubeupload.Privacy(privacy),
		Current:          current == 1,
		UploadedAt:       time.UnixMilli(uploadedAt).UTC(),
		PrivacyChangedAt: fromNullMilli(privacyChangedAt),
		Title:            title.V,
	}), nil
}
