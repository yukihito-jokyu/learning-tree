package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.WatchedRangeRepository = (*WatchedRangeRepository)(nil)

// WatchedRangeRepository は、PC アプリで再生した範囲の記録の SQLite での実装。
type WatchedRangeRepository struct {
	db *sql.DB
}

// NewWatchedRangeRepository は WatchedRangeRepository を作る。
func NewWatchedRangeRepository(db *sql.DB) *WatchedRangeRepository {
	return &WatchedRangeRepository{db: db}
}

// ListByVideo は、動画の再生した範囲を始まりの順に返す。
func (r *WatchedRangeRepository) ListByVideo(
	ctx context.Context,
	videoID video.ID,
) ([]*watchedrange.WatchedRange, error) {
	const q = `
		SELECT
			video_id,
			start_ms,
			end_ms
		FROM watched_ranges
		WHERE video_id = ?
		ORDER BY
			start_ms
	`

	return r.list(ctx, q, videoID.String())
}

// ListByProject は、プロジェクトの削除していない動画の再生した範囲を、動画ごとに始まりの順に返す。
func (r *WatchedRangeRepository) ListByProject(
	ctx context.Context, projectID project.ID,
) ([]*watchedrange.WatchedRange, error) {
	const q = `
		SELECT
			w.video_id,
			w.start_ms,
			w.end_ms
		FROM watched_ranges AS w
		JOIN videos AS v
			ON v.id = w.video_id
		WHERE v.project_id = ?
			AND v.state <> 'deleted'
		ORDER BY
			w.video_id,
			w.start_ms
	`

	return r.list(ctx, q, projectID.String())
}

// Replace は、同じ動画の w に含まれる範囲の行を消してから、w の行を足す。
// 重なりをまとめた範囲を渡すので、取り込んだ行はどれも w に含まれる。2つの書き込みなので、呼び手が TxManager.Do で囲む。
func (r *WatchedRangeRepository) Replace(ctx context.Context, w *watchedrange.WatchedRange) error {
	const del = `
		DELETE FROM watched_ranges
		WHERE video_id = ?
			AND start_ms >= ?
			AND end_ms <= ?
	`

	const ins = `
		INSERT INTO watched_ranges (
			video_id,
			start_ms,
			end_ms
		)
		VALUES (
			?,
			?,
			?
		)
	`

	db := conn(ctx, r.db)

	if _, err := db.ExecContext(ctx, del, w.VideoID().String(), w.StartMs(), w.EndMs()); err != nil {
		return fmt.Errorf("delete watched ranges: %w", err)
	}

	if _, err := db.ExecContext(ctx, ins, w.VideoID().String(), w.StartMs(), w.EndMs()); err != nil {
		return fmt.Errorf("insert watched range: %w", err)
	}

	return nil
}

// list は、video_id・start_ms・end_ms を選ぶ q を arg で流し、範囲に読む。
func (r *WatchedRangeRepository) list(ctx context.Context, q, arg string) ([]*watchedrange.WatchedRange, error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, q, arg)
	if err != nil {
		return nil, fmt.Errorf("select watched ranges: %w", err)
	}

	ranges, err := scanAll(rows, scanWatchedRange)

	return ranges, errors.Join(err, closeRows(rows))
}

func scanWatchedRange(s scanner) (*watchedrange.WatchedRange, error) {
	var (
		videoID        string
		startMs, endMs int64
	)

	if err := s.Scan(&videoID, &startMs, &endMs); err != nil {
		return nil, fmt.Errorf("scan watched range: %w", err)
	}

	return watchedrange.Reconstruct(video.ID(videoID), startMs, endMs), nil
}
