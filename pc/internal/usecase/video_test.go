package usecase

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
)

var errVideoStore = errors.New("store failed")

func TestVideoUsecase_List(t *testing.T) {
	t.Parallel()

	folder := filepath.Join(t.TempDir(), "proj")
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: folder})
	other := project.Reconstruct(project.Record{ID: project.NewID(), Name: "別", FolderPath: t.TempDir()})
	ready := videoFixture(p.ID(), "第1回 fmt", video.StateReady, 180000)
	making := videoFixture(p.ID(), "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(p.ID(), "消した", video.StateDeleted, 60000)
	elsewhere := videoFixture(other.ID(), "別の動画", video.StateReady, 1000)
	derived := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "io.Readerとは", FolderName: "videos/d", State: video.StateMaking,
		Cut:           &video.Cut{ParentID: ready.ID(), TimeMs: 134000, Term: "io.Reader"},
		NeedsCutCheck: true,
	})
	ranges := []*watchedrange.WatchedRange{
		watchedrange.Reconstruct(ready.ID(), 0, 15000),
		watchedrange.Reconstruct(ready.ID(), 60000, 90000),
		watchedrange.Reconstruct(deleted.ID(), 0, 1000),
		watchedrange.Reconstruct(elsewhere.ID(), 0, 1000),
	}

	tests := []struct {
		name      string
		videoErr  error
		rangeErr  error
		projectID string
		want      []VideoOutput
		wantErr   error
	}{
		{
			name:      "削除していない動画を作った順に、切り出し元・再生した範囲・作成の失敗を付けて返す",
			projectID: p.ID().String(),
			want: []VideoOutput{
				{
					ID: ready.ID().String(), Title: "第1回 fmt", State: "ready", DurationMs: 180000,
					Folder:  filepath.Join(folder, "videos", ready.ID().String()),
					Watched: []WatchedRangeOutput{{StartMs: 0, EndMs: 15000}, {StartMs: 60000, EndMs: 90000}},
				},
				{
					ID: making.ID().String(), Title: "第2回 io", State: "making",
					Folder: filepath.Join(folder, "videos", making.ID().String()),
				},
				{
					ID: derived.ID().String(), ParentVideoID: ready.ID().String(), CutTimeMs: 134000, Term: "io.Reader",
					Title: "io.Readerとは", State: "making", NeedsCutCheck: true,
					Folder: filepath.Join(folder, "videos", "d"), Failed: true,
				},
			},
		},
		{name: "プロジェクトの ID の形が違えば ErrInvalidProjectID", projectID: "x", wantErr: project.ErrInvalidProjectID},
		{name: "プロジェクトが無ければ ErrNotFound", projectID: project.NewID().String(), wantErr: project.ErrNotFound},
		{
			name: "記録を読めなければ包んで返す", videoErr: errVideoStore, projectID: p.ID().String(),
			wantErr: errVideoStore,
		},
		{
			name: "再生した範囲を読めなければ包んで返す", rangeErr: errVideoStore, projectID: p.ID().String(),
			wantErr: errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			all := []*video.Video{ready, making, deleted, elsewhere, derived}
			// 作成の依頼が失敗している動画。別のプロジェクトの動画は返さない
			failed := []video.ID{derived.ID(), elsewhere.ID()}
			videos := &fakeVideoRepository{videos: all, failed: failed, err: tt.videoErr}
			watched := &fakeWatchedRangeRepository{ranges: ranges, videos: all, err: tt.rangeErr}
			uc := NewVideoUsecase(videos, &fakeProjectRepository{projects: []*project.Project{p, other}}, watched)

			got, err := uc.List(t.Context(), ListVideoInput{ProjectID: tt.projectID})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(got.Items, tt.want) {
				t.Errorf("List() = %+v, want %+v", got.Items, tt.want)
			}
		})
	}
}

func TestVideoUsecase_Get(t *testing.T) {
	t.Parallel()

	folder := filepath.Join(t.TempDir(), "proj")
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: folder})
	ready := videoFixture(p.ID(), "第1回 fmt", video.StateReady, 180000)
	making := videoFixture(p.ID(), "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(p.ID(), "消した", video.StateDeleted, 60000)
	orphan := videoFixture(project.NewID(), "親の無い動画", video.StateReady, 1000)

	tests := []struct {
		name          string
		videoErr      error
		videoID       string
		want          VideoOutput
		wantErr       error
		wantConflicts string
	}{
		{
			name:    "完了の動画のフォルダを返す",
			videoID: ready.ID().String(),
			want: VideoOutput{
				ID: ready.ID().String(), Title: "第1回 fmt", State: "ready", DurationMs: 180000,
				Folder: filepath.Join(folder, "videos", ready.ID().String()),
			},
		},
		{name: "動画の ID の形が違えば ErrInvalidVideoID", videoID: "../index.html", wantErr: video.ErrInvalidVideoID},
		{name: "動画が無ければ ErrNotFound", videoID: video.NewID().String(), wantErr: video.ErrNotFound},
		{name: "作成中なら再生できない", videoID: making.ID().String(), wantConflicts: "making"},
		{name: "削除済みなら再生できない", videoID: deleted.ID().String(), wantConflicts: "deleted"},
		{name: "プロジェクトが無ければ ErrNotFound", videoID: orphan.ID().String(), wantErr: project.ErrNotFound},
		{name: "記録を読めなければ包んで返す", videoErr: errVideoStore, videoID: ready.ID().String(), wantErr: errVideoStore},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: []*video.Video{ready, making, deleted, orphan}, err: tt.videoErr}
			uc := NewVideoUsecase(
				videos,
				&fakeProjectRepository{projects: []*project.Project{p}},
				&fakeWatchedRangeRepository{},
			)

			got, err := uc.Get(t.Context(), GetVideoInput{VideoID: tt.videoID})
			if tt.wantConflicts != "" {
				checkStateConflict(t, err, tt.wantConflicts)

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Get() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// videoFixture は、動画の usecase のテストで使うプロジェクトと動画を作る。
func videoFixture(projectID project.ID, title string, state video.State, durationMs int64) *video.Video {
	id := video.NewID()

	return video.Reconstruct(video.Record{
		ID:         id,
		ProjectID:  projectID,
		Title:      title,
		FolderName: "videos/" + id.String(),
		State:      state,
		DurationMs: durationMs,
		CreatedAt:  time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
}

// checkStateConflict は、err が今の状態 want を持つ StateConflictError かを確かめる。
func checkStateConflict(t *testing.T, err error, want string) {
	t.Helper()

	conflict, ok := errors.AsType[*StateConflictError](err)
	if !ok || conflict.CurrentState != want {
		t.Fatalf("error = %v, want state conflict %q", err, want)
	}
}
