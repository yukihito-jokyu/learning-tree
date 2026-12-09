package sqlite

import (
	"context"
	"database/sql"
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
			privacy_changed_at
		) VALUES (?, ?, ?, ?, ?, 1, ?, ?)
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
			uploaded_at,
			privacy_changed_at
		FROM youtube_uploads
		WHERE project_id = ?
			AND current = 1
		ORDER BY
			video_id,
			youtube_video_id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, projectID.String())
	if err != nil {
		return nil, fmt.Errorf("select current youtube uploads: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, scanYouTubeUpload)
}

func scanYouTubeUpload(row scanner) (*youtubeupload.YouTubeUpload, error) {
	var (
		id, videoID, projectID, privacy string
		contentRevision, uploadedAt     int64
		privacyChangedAt                sql.Null[int64]
	)

	err := row.Scan(&id, &videoID, &projectID, &contentRevision, &privacy, &uploadedAt, &privacyChangedAt)
	if err != nil {
		return nil, fmt.Errorf("scan youtube upload: %w", err)
	}

	return youtubeupload.Reconstruct(youtubeupload.Record{
		ID:               youtubeupload.ID(id),
		VideoID:          video.ID(videoID),
		ProjectID:        project.ID(projectID),
		ContentRevision:  contentRevision,
		Privacy:          youtubeupload.Privacy(privacy),
		Current:          true,
		UploadedAt:       time.UnixMilli(uploadedAt).UTC(),
		PrivacyChangedAt: fromNullMilli(privacyChangedAt),
	}), nil
}
