package usecase

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// deleteTree は、削除のテストの動画の木。root から child、child から grandchild を切り出し、root から切り出した
// gone（とその先の goneChild）は削除済み、failed は作成に失敗した作成中の派生。
type deleteTree struct {
	project                                          *project.Project
	root, child, grandchild, gone, goneChild, failed *video.Video
}

func TestVideoUsecase_PreviewDelete(t *testing.T) {
	t.Parallel()

	d := newDeleteTree(t)

	tests := []struct {
		name     string
		videoID  string
		requests []*request.Request
		videoErr error
		want     int64
		wantErr  error
		// wantState は、STATE_CONFLICT の今の状態
		wantState string
	}{
		{
			name:    "削除していない子孫を数える（削除済みの派生とその先は数えず、作成に失敗した派生は数える）",
			videoID: d.root.ID().String(),
			requests: []*request.Request{
				requestOn(d.failed, request.KindRootCreate, request.StateFailed),
			},
			want: 3,
		},
		{name: "子孫が無ければ 0", videoID: d.grandchild.ID().String(), want: 0},
		{name: "ID の形が違えば ErrInvalidVideoID", videoID: "x", wantErr: video.ErrInvalidVideoID},
		{name: "動画が無ければ ErrNotFound", videoID: video.NewID().String(), wantErr: video.ErrNotFound},
		{name: "削除済みは ErrNotFound", videoID: d.gone.ID().String(), wantErr: video.ErrNotFound},
		{name: "作成中は STATE_CONFLICT", videoID: d.failed.ID().String(), wantState: "making"},
		{
			name:      "子孫に作成中の依頼があれば STATE_CONFLICT",
			videoID:   d.root.ID().String(),
			requests:  []*request.Request{requestOn(d.grandchild, request.KindRootCreate, request.StateRunning)},
			wantState: "ready",
		},
		{
			name:     "記録を読めなければ包んで返す",
			videoID:  d.root.ID().String(),
			videoErr: errVideoStore,
			wantErr:  errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: d.videos(), err: tt.videoErr}
			uc := newVideoUsecaseFixture(VideoRecords{
				Videos: videos, Deletions: videos, Requests: &fakeRequestRepository{requests: tt.requests},
			})

			got, err := uc.PreviewDelete(t.Context(), PreviewDeleteVideoInput{VideoID: tt.videoID})
			if tt.wantState != "" {
				checkStateConflict(t, err, tt.wantState)

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("PreviewDelete() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && got.DescendantCount != tt.want {
				t.Errorf("PreviewDelete() = %d, want %d", got.DescendantCount, tt.want)
			}
		})
	}
}

func TestVideoUsecase_Delete(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		target   func(d deleteTree) *video.Video
		requests func(d deleteTree) []*request.Request
		softErr  error
		// wantDeleted は、削除の印を付ける動画。空なら断る
		wantDeleted func(d deleteTree) []*video.Video
		// wantDiscarded は、取り消し済みにする依頼を持つ作成中の動画
		wantDiscarded bool
		wantErr       error
		wantState     string
	}{
		{
			name:   "対象と完了の子孫に同じまとまりで印を付け、作成に失敗した派生は依頼を取り消して行とフォルダを消す",
			target: func(d deleteTree) *video.Video { return d.root },
			requests: func(d deleteTree) []*request.Request {
				return []*request.Request{requestOn(d.failed, request.KindRootCreate, request.StateFailed)}
			},
			wantDeleted:   func(d deleteTree) []*video.Video { return []*video.Video{d.root, d.child, d.grandchild} },
			wantDiscarded: true,
		},
		{
			name:   "完了の動画の失敗した依頼（書き出しなど）は変えずに削除する",
			target: func(d deleteTree) *video.Video { return d.grandchild },
			requests: func(d deleteTree) []*request.Request {
				return []*request.Request{requestOn(d.grandchild, request.KindRootCreate, request.StateFailed)}
			},
			wantDeleted: func(d deleteTree) []*video.Video { return []*video.Video{d.grandchild} },
		},
		{
			name:   "対象に待ちの依頼があれば STATE_CONFLICT",
			target: func(d deleteTree) *video.Video { return d.child },
			requests: func(d deleteTree) []*request.Request {
				return []*request.Request{requestOn(d.child, request.KindRootCreate, request.StateWaiting)}
			},
			wantState: "ready",
		},
		{
			name:   "孫に取り消し中の依頼があれば STATE_CONFLICT",
			target: func(d deleteTree) *video.Video { return d.root },
			requests: func(d deleteTree) []*request.Request {
				return []*request.Request{requestOn(d.grandchild, request.KindRootCreate, request.StateCanceling)}
			},
			wantState: "ready",
		},
		{name: "作成中は STATE_CONFLICT", target: func(d deleteTree) *video.Video { return d.failed }, wantState: "making"},
		{
			name:    "削除済みは ErrNotFound",
			target:  func(d deleteTree) *video.Video { return d.gone },
			wantErr: video.ErrNotFound,
		},
		{
			name:    "保存できなければ包んで返し、知らせない",
			target:  func(d deleteTree) *video.Video { return d.child },
			softErr: errVideoStore,
			wantErr: errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := newDeleteTree(t)

			var reqs []*request.Request
			if tt.requests != nil {
				reqs = tt.requests(d)
			}

			videos := &fakeVideoRepository{videos: d.videos(), softDeleteErr: tt.softErr}
			requests := &fakeRequestRepository{requests: reqs}
			notifier := &fakeNotifier{}
			folders := &fakeFolderClient{}
			uc := NewVideoUsecase(
				VideoRecords{
					Videos: videos, Deletions: videos, Requests: requests,
					Projects: &fakeProjectRepository{projects: []*project.Project{d.project}},
					Ranges:   &fakeWatchedRangeRepository{},
				},
				recordingTxManager{}, notifier, VideoClients{Folders: folders, Waker: &fakeQueueWaker{}},
			)
			uc.now = func() time.Time { return now }

			got, err := uc.Delete(t.Context(), DeleteVideoInput{VideoID: tt.target(d).ID().String()})

			switch {
			case tt.wantState != "":
				checkStateConflict(t, err, tt.wantState)
			case !errors.Is(err, tt.wantErr):
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantDeleted == nil {
				if len(notifier.calls) != 0 || len(requests.savedStates) != 0 {
					t.Errorf("断った後に知らせ %v か依頼の書き込み %v がある", notifier.calls, requests.savedStates)
				}

				checkNothingDeleted(t, videos)

				return
			}

			checkDeletedGroup(t, videos, tt.wantDeleted(d), got, now)
			checkDiscarded(t, discardCheck{
				tree: d, videos: videos, requests: requests, reqs: reqs, notifier: notifier, folders: folders,
				want: tt.wantDiscarded,
			})
		})
	}
}

// checkNothingDeleted は、断った後に、削除済みの動画が初めからの2本のままで、どの行も消していないことを確かめる。
func checkNothingDeleted(t *testing.T, videos *fakeVideoRepository) {
	t.Helper()

	deleted := 0

	for _, v := range videos.videos {
		if v.State() == video.StateDeleted {
			deleted++
		}
	}

	if deleted != 2 || len(videos.videos) != 6 || len(videos.deleted) != 0 {
		t.Errorf("断った後の削除済み %d 本、行 %d 本、消した行 %v", deleted, len(videos.videos), videos.deleted)
	}
}

// checkDeletedGroup は、want の動画が答えのまとまりの ID と now の削除の印で保存され、答えの本数が want の数であることを確かめる。
func checkDeletedGroup(
	t *testing.T,
	videos *fakeVideoRepository,
	want []*video.Video,
	got *DeleteVideoOutput,
	now time.Time,
) {
	t.Helper()

	if got.DeletedCount != int64(len(want)) || got.DeleteGroupID == "" {
		t.Errorf("Delete() = %+v, want %d 本", *got, len(want))
	}

	for _, w := range want {
		saved, err := videos.FindByID(t.Context(), w.ID())
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}

		if saved.State() != video.StateDeleted || saved.DeleteGroupID().String() != got.DeleteGroupID ||
			!saved.DeletedAt().Equal(now) || saved.Revision() != w.Revision()+1 {
			t.Errorf(
				"%q = %s %q %v 版 %d",
				saved.Title(),
				saved.State(),
				saved.DeleteGroupID(),
				saved.DeletedAt(),
				saved.Revision(),
			)
		}
	}
}

// discardCheck は、作成に失敗した派生の後始末を確かめる材料。
type discardCheck struct {
	tree     deleteTree
	videos   *fakeVideoRepository
	requests *fakeRequestRepository
	reqs     []*request.Request
	notifier *fakeNotifier
	folders  *fakeFolderClient
	want     bool
}

// checkDiscarded は、知らせがマップの1つ（と、取り消した依頼の作成キュー）であることと、want なら作成に失敗した派生の依頼を
// トランザクションの中で取り消し済みにし、行とフォルダを消したことを確かめる。
func checkDiscarded(t *testing.T, c discardCheck) {
	t.Helper()

	wantCalls := []string{"map_changed:" + c.tree.project.ID().String()}
	if c.want {
		wantCalls = append(wantCalls, "queue_changed:"+c.reqs[0].ID().String())
	}

	if !slices.Equal(c.notifier.calls, wantCalls) || c.notifier.calledInTx != 0 {
		t.Errorf("知らせ = %v（トランザクションの中で %d 回）, want %v", c.notifier.calls, c.notifier.calledInTx, wantCalls)
	}

	if !c.want {
		if len(c.requests.savedStates) != 0 || len(c.videos.deleted) != 0 || len(c.folders.removedAll) != 0 {
			t.Errorf("依頼 %v・行 %v・フォルダ %v を変えた", c.requests.savedStates, c.videos.deleted, c.folders.removedAll)
		}

		return
	}

	saved := c.requests.savedStates[c.reqs[0].ID()]
	if saved.state != request.StateCanceled || !saved.inTx {
		t.Errorf("失敗した依頼 = %+v, want トランザクションの中で canceled", saved)
	}

	wantFolder := filepath.Join(c.tree.project.FolderPath(), "videos", c.tree.failed.ID().String())
	if !slices.Equal(c.videos.deleted, []video.ID{c.tree.failed.ID()}) ||
		!slices.Equal(c.folders.removedAll, []string{wantFolder}) {
		t.Errorf("消した行 %v・フォルダ %v, want %s と %s",
			c.videos.deleted, c.folders.removedAll, c.tree.failed.ID(), wantFolder)
	}
}

func newDeleteTree(t *testing.T) deleteTree {
	t.Helper()

	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: t.TempDir()})
	root := videoFixture(p.ID(), "第1回 io", video.StateReady, 180000)
	derive := func(parent *video.Video, title string, state video.State) *video.Video {
		id := video.NewID()

		return video.Reconstruct(video.Record{
			ID: id, ProjectID: p.ID(), Title: title, FolderName: "videos/" + id.String(), State: state,
			Cut: &video.Cut{ParentID: parent.ID(), TimeMs: 1000, Term: title},
		})
	}
	child := derive(root, "io.Reader", video.StateReady)
	gone := derive(root, "消した", video.StateDeleted)

	return deleteTree{
		project: p, root: root, child: child, grandchild: derive(child, "Read", video.StateReady),
		gone: gone, goneChild: derive(gone, "消した先", video.StateDeleted),
		failed: derive(root, "io.Writer", video.StateMaking),
	}
}

func (d deleteTree) videos() []*video.Video {
	return []*video.Video{d.root, d.child, d.grandchild, d.gone, d.goneChild, d.failed}
}

// requestOn は、動画 v の、state の依頼を作る。
func requestOn(v *video.Video, kind request.Kind, state request.State) *request.Request {
	return request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: v.ProjectID(), VideoID: v.ID(), Kind: kind, State: state, Revision: 1,
	})
}
