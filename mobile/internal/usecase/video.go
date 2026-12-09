package usecase

import (
	"context"
	"fmt"
)

// ListVideoInput は、動画の一覧を見るプロジェクト。
type ListVideoInput struct {
	ProjectID string
}

// VideoOutput は、スマホの動画の一覧の1件。VideoSummary と同じ項目。
type VideoOutput struct {
	ID             string
	Title          string
	State          string
	ParentVideoID  string
	CutTimeMs      int64
	Term           string
	DurationMs     int64
	Depth          int64
	YouTubeVideoID string
	Failed         bool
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
	d, err := uc.store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}

	items, err := readAllPages(func(cursor string) ([]VideoSummary, string, error) {
		res, listErr := uc.pc.ListVideos(ctx, d, ListVideosParams{ProjectID: in.ProjectID, Cursor: cursor})
		if listErr != nil {
			return nil, "", fmt.Errorf("list videos: %w", forgetIfUnauthorized(ctx, uc.store, listErr))
		}

		return res.Items, res.NextCursor, nil
	}, func(v VideoSummary) string { return v.ID })
	if err != nil {
		return nil, err
	}

	out := &VideoListOutput{Items: make([]VideoOutput, 0, len(items))}
	for _, v := range items {
		out.Items = append(out.Items, VideoOutput(v))
	}

	return out, nil
}
