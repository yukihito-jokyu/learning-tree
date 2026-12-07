package usecase

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// ListVideoInput は、動画の一覧を読むプロジェクト（設計書の「記録を読み取る」の op=map の project_id）。
type ListVideoInput struct {
	ProjectID string
}

// GetVideoInput は、再生の枠で開く動画（設計書の「動画を再生し再生した範囲を記録する」）。
type GetVideoInput struct {
	VideoID string
}

// VideoOutput は、プロジェクトの中の1本の動画。DurationMs は作成中は 0。
// ParentVideoID・CutTimeMs・Term は派生の切り出し元で、元の動画は空と 0。NeedsCutCheck は切り出し点を確かめてほしい派生か。
// Folder は動画のフォルダの絶対パスで、再生の枠に動画の HTML を配るときに使う。
// Watched は PC アプリで再生した範囲を始まりの順に並べたもので、Failed は作成の依頼が失敗している作成中の動画か。
// この2つは一覧（op=map）でだけ入れる。
type VideoOutput struct {
	ID            string
	ParentVideoID string
	CutTimeMs     int64
	Term          string
	Title         string
	State         string
	DurationMs    int64
	NeedsCutCheck bool
	Folder        string
	Watched       []WatchedRangeOutput
	Failed        bool
}

// VideoListOutput は、プロジェクトの動画の一覧。
type VideoListOutput struct {
	Items []VideoOutput
}

// VideoUsecase は、動画を読む操作（マップの一覧と、再生の枠で開く動画）。
type VideoUsecase struct {
	videos   VideoRepository
	projects ProjectRepository
	ranges   WatchedRangeRepository
}

// NewVideoUsecase は VideoUsecase を作る。
func NewVideoUsecase(videos VideoRepository, projects ProjectRepository, ranges WatchedRangeRepository) *VideoUsecase {
	return &VideoUsecase{videos: videos, projects: projects, ranges: ranges}
}

// Get は、再生の枠で開く動画を返す。再生できるのは完了の動画だけで、ほかの状態なら StateConflictError を返す。
func (uc *VideoUsecase) Get(ctx context.Context, in GetVideoInput) (*VideoOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	v, err := uc.videos.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	if !v.Playable() {
		return nil, &StateConflictError{CurrentState: string(v.State())}
	}

	p, err := uc.projects.FindByID(ctx, v.ProjectID())
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	out := newVideoOutput(v, p)

	return &out, nil
}

// List は、プロジェクトの削除していない動画を作った順に、再生した範囲と、作成の依頼が失敗しているかを付けて返す
// （設計書の「記録を読み取る」の op=map と、ui.md の「ツリー」の失敗した作成の帯）。
func (uc *VideoUsecase) List(ctx context.Context, in ListVideoInput) (*VideoListOutput, error) {
	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	p, err := uc.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	videos, err := uc.videos.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list videos: %w", err)
	}

	ranges, err := uc.ranges.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list watched ranges: %w", err)
	}

	failedIDs, err := uc.videos.ListFailedIDs(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list failed videos: %w", err)
	}

	failed := make(map[video.ID]bool, len(failedIDs))
	for _, id := range failedIDs {
		failed[id] = true
	}

	watched := make(map[video.ID][]WatchedRangeOutput, len(videos))
	for _, r := range ranges {
		watched[r.VideoID()] = append(watched[r.VideoID()], WatchedRangeOutput{StartMs: r.StartMs(), EndMs: r.EndMs()})
	}

	out := &VideoListOutput{Items: make([]VideoOutput, 0, len(videos))}
	for _, v := range videos {
		item := newVideoOutput(v, p)
		item.Watched = watched[v.ID()]
		item.Failed = v.State() == video.StateMaking && failed[v.ID()]
		out.Items = append(out.Items, item)
	}

	return out, nil
}

func newVideoOutput(v *video.Video, p *project.Project) VideoOutput {
	out := VideoOutput{
		ID:            v.ID().String(),
		Title:         v.Title(),
		State:         string(v.State()),
		DurationMs:    v.DurationMs(),
		NeedsCutCheck: v.NeedsCutCheck(),
		Folder:        filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName())),
	}

	if cut, ok := v.Cut(); ok {
		out.ParentVideoID = cut.ParentID.String()
		out.CutTimeMs = cut.TimeMs
		out.Term = cut.Term
	}

	return out
}
