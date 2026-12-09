package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// videoUsecase は VideoService が使う、PC の動画を見る操作。
type videoUsecase interface {
	List(ctx context.Context, in usecase.ListVideoInput) (*usecase.VideoListOutput, error)
}

// VideoService は、画面から呼ぶ動画の操作（ui.md の「スマホアプリ プロジェクトと動画」）。
type VideoService struct {
	uc videoUsecase
}

// NewVideoService は VideoService を作る。
func NewVideoService(uc videoUsecase) *VideoService {
	return &VideoService{uc: uc}
}

// List は、プロジェクトの動画の一覧を返す（設計書の「スマホの操作を取り次ぐ」の list_videos）。
// 読めなければ ProjectService.List と同じコードを返す。
func (s *VideoService) List(ctx context.Context, req ListVideoRequest) (*VideoListResponse, error) {
	out, err := s.uc.List(ctx, usecase.ListVideoInput{ProjectID: req.ProjectID})
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	res := newVideoListResponse(out)

	return &res, nil
}
