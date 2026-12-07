package usecase

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// keepDeletedForTest は、設計書の「削除の30日は2592000000ミリ秒」。
const keepDeletedForTest = 2592000000 * time.Millisecond

// restoreTree は、元に戻すテストの動画。root（完了）から切り出した child と、child から切り出した grandchild を、
// 時刻 at に同じまとまり a で削除した。gone は元の動画で at の1時間前にまとまり b で削除し、そこから切り出した goneKid は
// その前にまとまり c で削除した（親が削除済み）。old は at の31日前にまとまり d で削除した（期限切れ）。
type restoreTree struct {
	project                                     *project.Project
	at                                          time.Time
	root, child, grandchild, gone, goneKid, old *video.Video
	a, b, c, d                                  video.DeleteGroupID
}

func TestVideoUsecase_Restore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		group func(tr restoreTree) string
		// after は、削除した時刻から今までの長さ
		after      time.Duration
		restoreErr error
		// want は、完了に戻す動画。空なら断る
		want    func(tr restoreTree) []*video.Video
		wantErr error
	}{
		{
			name:  "まとまりの全てを完了に戻し、切り出し元と時刻はそのまま",
			group: func(tr restoreTree) string { return tr.a.String() },
			after: 24 * time.Hour,
			want:  func(tr restoreTree) []*video.Video { return []*video.Video{tr.child, tr.grandchild} },
		},
		{
			name:  "期限の1ミリ秒前は戻せる",
			group: func(tr restoreTree) string { return tr.a.String() },
			after: keepDeletedForTest - time.Millisecond,
			want:  func(tr restoreTree) []*video.Video { return []*video.Video{tr.child, tr.grandchild} },
		},
		{
			name:    "期限と等しいときは ErrExpired",
			group:   func(tr restoreTree) string { return tr.a.String() },
			after:   keepDeletedForTest,
			wantErr: video.ErrExpired,
		},
		{
			name:  "元の動画は切り出し元を調べずに戻す",
			group: func(tr restoreTree) string { return tr.b.String() },
			after: time.Hour,
			want:  func(tr restoreTree) []*video.Video { return []*video.Video{tr.gone} },
		},
		{
			name:    "最上位の動画の切り出し元が削除済みなら ErrParentDeleted",
			group:   func(tr restoreTree) string { return tr.c.String() },
			after:   time.Hour,
			wantErr: ErrParentDeleted,
		},
		{
			name:    "期限は親より先に調べる",
			group:   func(tr restoreTree) string { return tr.c.String() },
			after:   keepDeletedForTest + time.Hour,
			wantErr: video.ErrExpired,
		},
		{
			name:    "30日を過ぎたまとまりは ErrExpired",
			group:   func(tr restoreTree) string { return tr.d.String() },
			wantErr: video.ErrExpired,
		},
		{
			name:    "ID の形が違えば ErrInvalidDeleteGroupID",
			group:   func(restoreTree) string { return "x" },
			wantErr: video.ErrInvalidDeleteGroupID,
		},
		{
			name:    "まとまりが無ければ（戻した後にもう一度送っても）ErrNotFound",
			group:   func(restoreTree) string { return video.NewDeleteGroupID().String() },
			wantErr: video.ErrNotFound,
		},
		{
			name:       "保存できなければ包んで返し、知らせない",
			group:      func(tr restoreTree) string { return tr.a.String() },
			after:      time.Hour,
			restoreErr: errVideoStore,
			wantErr:    errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tr := newRestoreTree(t)
			videos := &fakeVideoRepository{videos: tr.videos(), restoreErr: tt.restoreErr}
			notifier := &fakeNotifier{}
			uc := NewVideoUsecase(
				VideoRecords{
					Videos: videos, Deletions: videos, Requests: &fakeRequestRepository{},
					Projects: &fakeProjectRepository{projects: []*project.Project{tr.project}},
					Ranges:   &fakeWatchedRangeRepository{},
				},
				recordingTxManager{}, notifier, VideoClients{Folders: &fakeFolderClient{}, Waker: &fakeQueueWaker{}},
			)
			now := tr.at.Add(tt.after)
			uc.now = func() time.Time { return now }

			got, err := uc.Restore(t.Context(), RestoreVideoInput{DeleteGroupID: tt.group(tr)})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Restore() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.want == nil {
				checkNothingRestored(t, videos, notifier, tr)

				return
			}

			want := tt.want(tr)
			if got.RestoredCount != int64(len(want)) {
				t.Errorf("Restore() = %d 本, want %d", got.RestoredCount, len(want))
			}

			checkRestored(t, videos, want, now)

			wantCalls := []string{"map_changed:" + tr.project.ID().String()}
			if !slices.Equal(notifier.calls, wantCalls) || notifier.calledInTx != 0 {
				t.Errorf("知らせ = %v（トランザクションの中で %d 回）, want %v", notifier.calls, notifier.calledInTx, wantCalls)
			}
		})
	}
}

func TestVideoUsecase_ListDeleted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		projectID func(tr restoreTree) string
		videoErr  error
		want      func(tr restoreTree) []DeletedVideoOutput
		wantErr   error
	}{
		{
			name:      "元に戻せるまとまりを削除した時刻の新しい順に、最上位の題と派生の本数と期限で返す（期限切れは返さない）",
			projectID: func(tr restoreTree) string { return tr.project.ID().String() },
			want: func(tr restoreTree) []DeletedVideoOutput {
				return []DeletedVideoOutput{
					{
						DeleteGroupID: tr.a.String(), Title: "io.Reader", DescendantCount: 1,
						RestoreDeadline: tr.at.Add(keepDeletedForTest),
					},
					{
						DeleteGroupID: tr.b.String(), Title: "第2回 bufio",
						RestoreDeadline: tr.at.Add(keepDeletedForTest - time.Hour),
					},
					{
						DeleteGroupID: tr.c.String(), Title: "Scanner",
						RestoreDeadline: tr.at.Add(keepDeletedForTest - 2*time.Hour),
					},
				}
			},
		},
		{
			name:      "ID の形が違えば ErrInvalidProjectID",
			projectID: func(restoreTree) string { return "x" },
			wantErr:   project.ErrInvalidProjectID,
		},
		{
			name:      "プロジェクトが無ければ ErrNotFound",
			projectID: func(restoreTree) string { return project.NewID().String() },
			wantErr:   project.ErrNotFound,
		},
		{
			name:      "記録を読めなければ包んで返す",
			projectID: func(tr restoreTree) string { return tr.project.ID().String() },
			videoErr:  errVideoStore,
			wantErr:   errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tr := newRestoreTree(t)
			videos := &fakeVideoRepository{videos: tr.videos(), err: tt.videoErr}
			uc := newVideoUsecaseFixture(VideoRecords{
				Videos: videos, Deletions: videos,
				Projects: &fakeProjectRepository{projects: []*project.Project{tr.project}},
			})
			uc.now = func() time.Time { return tr.at.Add(24 * time.Hour) }

			got, err := uc.ListDeleted(t.Context(), ListDeletedVideoInput{ProjectID: tt.projectID(tr)})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ListDeleted() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if want := tt.want(tr); !slices.Equal(got.Items, want) {
				t.Errorf("ListDeleted() = %+v, want %+v", got.Items, want)
			}
		})
	}
}

func newRestoreTree(t *testing.T) restoreTree {
	t.Helper()

	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: t.TempDir()})
	at := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	tr := restoreTree{
		project: p,
		at:      at,
		a:       video.NewDeleteGroupID(),
		b:       video.NewDeleteGroupID(),
		c:       video.NewDeleteGroupID(),
		d:       video.NewDeleteGroupID(),
	}
	newVideo := func(parent *video.Video, title string, group video.DeleteGroupID, deletedAt time.Time) *video.Video {
		rec := video.Record{
			ID: video.NewID(), ProjectID: p.ID(), Title: title, State: video.StateReady, DurationMs: 60000, Revision: 2,
		}
		if parent != nil {
			rec.Cut = &video.Cut{ParentID: parent.ID(), TimeMs: 1000, Term: title}
		}

		if group != "" {
			rec.State, rec.DeleteGroupID, rec.DeletedAt = video.StateDeleted, group, deletedAt
		}

		return video.Reconstruct(rec)
	}

	tr.root = newVideo(nil, "第1回 io", "", time.Time{})
	tr.child = newVideo(tr.root, "io.Reader", tr.a, at)
	tr.grandchild = newVideo(tr.child, "Read", tr.a, at)
	tr.gone = newVideo(nil, "第2回 bufio", tr.b, at.Add(-time.Hour))
	tr.goneKid = newVideo(tr.gone, "Scanner", tr.c, at.Add(-2*time.Hour))
	tr.old = newVideo(nil, "第0回", tr.d, at.Add(-31*24*time.Hour))

	return tr
}

func (tr restoreTree) videos() []*video.Video {
	return []*video.Video{tr.root, tr.child, tr.grandchild, tr.gone, tr.goneKid, tr.old}
}

// checkRestored は、want の動画が完了で、削除の印が無く、版が1つ上がり、切り出し元がそのままであることを確かめる。
func checkRestored(t *testing.T, videos *fakeVideoRepository, want []*video.Video, now time.Time) {
	t.Helper()

	for _, w := range want {
		saved, err := videos.FindByID(t.Context(), w.ID())
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}

		wantCut, _ := w.Cut()
		gotCut, _ := saved.Cut()

		if saved.State() != video.StateReady || !saved.DeletedAt().IsZero() || saved.DeleteGroupID() != "" ||
			saved.Revision() != w.Revision()+1 || !saved.UpdatedAt().Equal(now) || gotCut != wantCut {
			t.Errorf("%q = %s %v %q 版 %d 切り出し %+v", saved.Title(), saved.State(), saved.DeletedAt(),
				saved.DeleteGroupID(), saved.Revision(), gotCut)
		}
	}
}

// checkNothingRestored は、断った後に、知らせが無く、削除済みの動画が初めの5本のままであることを確かめる。
func checkNothingRestored(t *testing.T, videos *fakeVideoRepository, notifier *fakeNotifier, tr restoreTree) {
	t.Helper()

	if len(notifier.calls) != 0 {
		t.Errorf("断った後に知らせ %v がある", notifier.calls)
	}

	for _, v := range tr.videos()[1:] {
		saved, err := videos.FindByID(t.Context(), v.ID())
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}

		if saved.State() != video.StateDeleted || saved.Revision() != v.Revision() {
			t.Errorf("断った後の %q = %s 版 %d", saved.Title(), saved.State(), saved.Revision())
		}
	}
}
