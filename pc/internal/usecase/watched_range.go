package usecase

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
)

// UpdateWatchedRangeInput は、再生した範囲（設計書の「表示の記録を保存する」の op=watched）。
type UpdateWatchedRangeInput struct {
	ProjectID string
	VideoID   string
	StartMs   int64
	EndMs     int64
}

// WatchedRangeOutput は、動画の中の再生した範囲（ミリ秒）。
type WatchedRangeOutput struct {
	StartMs int64
	EndMs   int64
}

// WatchedRangeUsecase は、PC アプリで再生した範囲を保存する操作。
type WatchedRangeUsecase struct {
	ranges WatchedRangeRepository
	videos VideoRepository
	tx     TxManager
}

// NewWatchedRangeUsecase は WatchedRangeUsecase を作る。
func NewWatchedRangeUsecase(ranges WatchedRangeRepository, videos VideoRepository, tx TxManager) *WatchedRangeUsecase {
	return &WatchedRangeUsecase{ranges: ranges, videos: videos, tx: tx}
}

// Update は、再生した範囲を、保存してある重なる範囲と隣り合う範囲とまとめて1つの行にする
// （設計書の「動画を再生し再生した範囲を記録する」の4）。検査は、ID の形、範囲の値、動画の有無、動画の長さの順に行う。
// 動画が無いか、削除済みか、ほかのプロジェクトの動画なら video.ErrNotFound を返す。
func (uc *WatchedRangeUsecase) Update(ctx context.Context, in UpdateWatchedRangeInput) error {
	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return err
	}

	videoID, err := video.ParseID(in.VideoID)
	if err != nil {
		return err
	}

	err = watchedrange.Validate(in.StartMs, in.EndMs)
	if err != nil {
		return err
	}

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		return uc.merge(ctx, projectID, videoID, in)
	})
	if err != nil {
		return fmt.Errorf("update watched range: %w", err)
	}

	return nil
}

// merge は、動画を確かめてから、範囲を保存してある範囲とまとめて書く。TxManager.Do の中で呼ぶ。
func (uc *WatchedRangeUsecase) merge(
	ctx context.Context, projectID project.ID, videoID video.ID, in UpdateWatchedRangeInput,
) error {
	v, err := uc.videos.FindByID(ctx, videoID)
	if err != nil {
		return fmt.Errorf("find video: %w", err)
	}

	if v.ProjectID() != projectID || v.State() == video.StateDeleted {
		return video.ErrNotFound
	}

	r, err := watchedrange.New(v, in.StartMs, in.EndMs)
	if err != nil {
		return err
	}

	saved, err := uc.ranges.ListByVideo(ctx, videoID)
	if err != nil {
		return fmt.Errorf("list watched ranges: %w", err)
	}

	if err := uc.ranges.Replace(ctx, r.Merge(saved)); err != nil {
		return fmt.Errorf("replace watched range: %w", err)
	}

	return nil
}
