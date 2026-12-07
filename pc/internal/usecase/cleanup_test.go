package usecase

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// cleanupTree は、掃除のテストの動画。root は削除していない元の動画。expired は root から切り出して30日ちょうど前に削除した派生で、
// expiredChild は expired から切り出して、それより前に別のまとまりで削除した派生。other は30日より前に削除した別の元の動画、
// fresh は30日の1ミリ秒後に削除した元の動画（まだ元に戻せる）。
type cleanupTree struct {
	project                                   *project.Project
	root, expired, expiredChild, other, fresh *video.Video
}

func TestCleanup_Run(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	tr := newCleanupTree(t, now)
	folder := func(v *video.Video) string { return filepath.Join(tr.project.FolderPath(), "videos", v.ID().String()) }

	tests := []struct {
		name          string
		videoErr      error
		deleteErr     error
		removeAllErrs map[string]error
		// wantRemoved は、消したフォルダ（消した順）
		wantRemoved []string
		// wantLeft は、消した後に残る動画
		wantLeft []*video.Video
		// wantNotified は、マップの変化を知らせた回数
		wantNotified int
		wantErr      error
	}{
		{
			name: "30日たったまとまりを削除した順に選び、フォルダを消してから行を消し、まとまりごとにマップの変化を知らせる",
			// expiredChild の行は先のまとまりで消えるので、expired のまとまりでは expired のフォルダだけを消す
			wantRemoved:  []string{folder(tr.other), folder(tr.expiredChild), folder(tr.expired)},
			wantLeft:     []*video.Video{tr.root, tr.fresh},
			wantNotified: 3,
		},
		{
			name:          "フォルダを消せないまとまりは行を残して理由を返し、ほかのまとまりは消す",
			removeAllErrs: map[string]error{folder(tr.other): errRemove},
			wantRemoved:   []string{folder(tr.expiredChild), folder(tr.expired)},
			wantLeft:      []*video.Video{tr.root, tr.other, tr.fresh},
			wantNotified:  2,
			wantErr:       errRemove,
		},
		{
			name:          "先に削除した子孫のフォルダを消せなければ、行を消すと一緒に消える親のまとまりの行も残す",
			removeAllErrs: map[string]error{folder(tr.expiredChild): errRemove},
			// expired のまとまりは、子孫の expiredChild のフォルダで止まり、次の掃除で続きから消す
			wantRemoved:  []string{folder(tr.other), folder(tr.expired)},
			wantLeft:     []*video.Video{tr.root, tr.expired, tr.expiredChild, tr.fresh},
			wantNotified: 1,
			wantErr:      errRemove,
		},
		{
			name:      "行を消せなければ理由を返し、知らせない",
			deleteErr: errVideoStore,
			wantRemoved: []string{
				folder(tr.other),
				folder(tr.expiredChild),
				folder(tr.expired),
				folder(tr.expiredChild),
			},
			wantLeft: tr.videos(),
			wantErr:  errVideoStore,
		},
		{
			name:     "まとまりを選べなければ包んで返し、何も消さない",
			videoErr: errVideoStore,
			wantLeft: tr.videos(),
			wantErr:  errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: tr.videos(), err: tt.videoErr, deleteGroupErr: tt.deleteErr}
			folders := &fakeFolderClient{removeAllErrs: tt.removeAllErrs}
			notifier := &fakeNotifier{}
			c := NewCleanup(videos, &fakeProjectRepository{projects: []*project.Project{tr.project}}, folders, notifier)
			c.now = func() time.Time { return now }

			err := c.Run(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !slices.Equal(folders.removedAll, tt.wantRemoved) {
				t.Errorf("消したフォルダ = %v, want %v", folders.removedAll, tt.wantRemoved)
			}

			if got, want := videoIDs(videos.videos), videoIDs(tt.wantLeft); !slices.Equal(got, want) {
				t.Errorf("残った動画 = %v, want %v", got, want)
			}

			want := slices.Repeat([]string{"map_changed:" + tr.project.ID().String()}, tt.wantNotified)
			if !slices.Equal(notifier.calls, want) {
				t.Errorf("知らせ = %v, want %v", notifier.calls, want)
			}
		})
	}
}

func newCleanupTree(t *testing.T, now time.Time) cleanupTree {
	t.Helper()

	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: t.TempDir()})
	expiredAt := video.CleanupCutoff(now)
	deleted := func(parent *video.Video, title string, at time.Time, group video.DeleteGroupID) *video.Video {
		id := video.NewID()

		var cut *video.Cut
		if parent != nil {
			cut = &video.Cut{ParentID: parent.ID(), TimeMs: 1000, Term: title}
		}

		return video.Reconstruct(video.Record{
			ID: id, ProjectID: p.ID(), Title: title, FolderName: "videos/" + id.String(), State: video.StateDeleted,
			Cut: cut, DeletedAt: at, DeleteGroupID: group,
		})
	}
	root := videoFixture(p.ID(), "第1回 io", video.StateReady, 180000)
	expired := deleted(root, "io.Reader", expiredAt, video.NewDeleteGroupID())

	return cleanupTree{
		project:      p,
		root:         root,
		expired:      expired,
		expiredChild: deleted(expired, "Read", expiredAt.Add(-time.Hour), video.NewDeleteGroupID()),
		other:        deleted(nil, "第2回 os", expiredAt.Add(-2*time.Hour), video.NewDeleteGroupID()),
		fresh:        deleted(nil, "第3回 net", expiredAt.Add(time.Millisecond), video.NewDeleteGroupID()),
	}
}

func (tr cleanupTree) videos() []*video.Video {
	return []*video.Video{tr.root, tr.expired, tr.expiredChild, tr.other, tr.fresh}
}

// videoIDs は、動画の ID を並びのまま返す。
func videoIDs(videos []*video.Video) []video.ID {
	ids := make([]video.ID, 0, len(videos))
	for _, v := range videos {
		ids = append(ids, v.ID())
	}

	return ids
}
