package usecase

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// ListVideoInput は、動画の一覧を見るプロジェクト。
type ListVideoInput struct {
	ProjectID string
}

// VideoOutput は、スマホの動画の一覧の1件。VideoSummary と同じ項目。
type VideoOutput struct {
	ID              string
	Title           string
	State           string
	ParentVideoID   string
	CutTimeMs       int64
	Term            string
	DurationMs      int64
	Depth           int64
	YouTubeVideoID  string
	YouTubeOutdated bool
	Failed          bool
}

// VideoListOutput は、プロジェクトの動画の一覧（親の下に派生が続く順）。
type VideoListOutput struct {
	Items []VideoOutput
}

// VideoUsecase は、PC の動画を見る操作（ui.md の「スマホアプリ プロジェクトと動画」）。
type VideoUsecase struct {
	store DeviceStore
	pc    PCClient
}

// NewVideoUsecase は VideoUsecase を作る。
func NewVideoUsecase(store DeviceStore, pc PCClient) *VideoUsecase {
	return &VideoUsecase{store: store, pc: pc}
}

// List は、プロジェクトの動画を list_videos で全て読む。つないでいなければ device.ErrNotPaired を返し、送らない。
func (uc *VideoUsecase) List(ctx context.Context, in ListVideoInput) (*VideoListOutput, error) {
	read := func(d *device.Device, cursor string) (listPage[VideoSummary], error) {
		return uc.pc.ListVideos(ctx, d, ListVideosParams{ProjectID: in.ProjectID, Cursor: cursor})
	}

	items, err := listAll(
		ctx,
		uc.store,
		"list videos",
		read,
		func(v VideoSummary) VideoOutput { return VideoOutput(v) },
	)
	if err != nil {
		return nil, err
	}

	return &VideoListOutput{Items: items}, nil
}
