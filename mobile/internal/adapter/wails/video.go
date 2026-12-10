package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// videoUsecase は VideoService が使う、PC の動画を見る操作。
type videoUsecase interface {
	List(ctx context.Context, in usecase.ListVideoInput) (*usecase.VideoListOutput, error)
	ListFixContent(ctx context.Context, in usecase.ListFixContentVideoInput) (*usecase.VideoFixContentOutput, error)
	Update(ctx context.Context, in usecase.UpdateVideoInput) (*usecase.UpdateVideoOutput, error)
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

// ListFixContent は、完了の動画の場面ごとの文字とナレーションの文と内容の版を返す（設計書の「スマホの操作を取り次ぐ」の
// get_fix_content）。
func (s *VideoService) ListFixContent(
	ctx context.Context,
	req ListFixContentVideoRequest,
) (*VideoFixContentResponse, error) {
	out, err := s.uc.ListFixContent(ctx, usecase.ListFixContentVideoInput{VideoID: req.VideoID})
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	res := newVideoFixContentResponse(out)

	return &res, nil
}

// Update は、手直しの画面で直した文を保存する（設計書の「スマホの操作を取り次ぐ」の save_fix）。
func (s *VideoService) Update(ctx context.Context, req UpdateVideoRequest) (*UpdateVideoResponse, error) {
	in := usecase.UpdateVideoInput{
		ClientRequestID:         req.ClientRequestID,
		VideoID:                 req.VideoID,
		ExpectedContentRevision: req.ExpectedContentRevision,
		Edits:                   make([]usecase.FixEdit, 0, len(req.Edits)),
	}
	for _, e := range req.Edits {
		in.Edits = append(in.Edits, usecase.FixEdit(e))
	}

	out, err := s.uc.Update(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	return &UpdateVideoResponse{ContentRevision: out.ContentRevision, RequestID: nullIfEmpty(out.RequestID)}, nil
}
