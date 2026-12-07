package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// watchedRangeUsecase は WatchedRangeService が使う、再生した範囲の保存。
type watchedRangeUsecase interface {
	Update(ctx context.Context, in usecase.UpdateWatchedRangeInput) error
}

// WatchedRangeService は、画面から呼ぶ再生した範囲の保存。
type WatchedRangeService struct {
	uc watchedRangeUsecase
}

// NewWatchedRangeService は WatchedRangeService を作る。
func NewWatchedRangeService(uc watchedRangeUsecase) *WatchedRangeService {
	return &WatchedRangeService{uc: uc}
}

// Update は再生した範囲を保存する（設計書の「表示の記録を保存する」の op=watched）。
// 始まりか終わりが欠けているか null なら、その項目の INVALID_INPUT で断る。
func (s *WatchedRangeService) Update(ctx context.Context, req UpdateWatchedRangeRequest) error {
	if req.StartMs == nil {
		return toAppError(ctx, watchedrange.ErrInvalidStartMs, fallbackSaveFailed)
	}

	if req.EndMs == nil {
		return toAppError(ctx, watchedrange.ErrInvalidEndMs, fallbackSaveFailed)
	}

	err := s.uc.Update(ctx, usecase.UpdateWatchedRangeInput{
		ProjectID: req.ProjectID,
		VideoID:   req.VideoID,
		StartMs:   *req.StartMs,
		EndMs:     *req.EndMs,
	})
	if err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}
