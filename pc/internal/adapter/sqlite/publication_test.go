// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 公開の行と範囲の元の動画・合言葉のハッシュが保存したとおりに読め、古い版の書き込みが断られることを確かめる。
func TestPublicationRepository_SaveAndFind(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		start   publication.Start
		reflect bool
	}{
		{
			name:  "全ての動画を合言葉で公開する",
			start: publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerPassphrase},
		},
		{
			name:  "選んだ元の動画をリンクで公開する",
			start: publication.Start{Scope: publication.ScopeSelected, Viewer: publication.ViewerLink},
		},
		{
			name:    "公開の情報を置けたら公開中で版と時刻を持つ",
			start:   publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerLink},
			reflect: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			v := readyVideo(t, db, base)
			repo := NewPublicationRepository(db)

			if _, err := repo.FindByProject(t.Context(), v.ProjectID()); !errors.Is(err, publication.ErrNotFound) {
				t.Fatalf("FindByProject（行が無い）error = %v, want ErrNotFound", err)
			}

			pub, plain := startedPublication(t, v, tt.start, tt.reflect, base)

			if err := repo.Create(t.Context(), pub); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			got, err := repo.FindByProject(t.Context(), v.ProjectID())
			if err != nil {
				t.Fatalf("FindByProject() error = %v", err)
			}

			checkPublication(t, got, pub, plain)

			// 同じ版の書き込みは2回目で断られる
			stale := publication.Reconstruct(publication.Record{
				ProjectID: pub.ProjectID(), State: pub.State(), Scope: pub.Scope(), Viewer: pub.Viewer(),
				Slug: pub.Slug(), Revision: pub.Revision(),
			})
			if err = repo.Update(t.Context(), stale); !errors.Is(err, usecase.ErrRevisionConflict) {
				t.Errorf("Update（古い版）error = %v, want ErrRevisionConflict", err)
			}
		})
	}
}

// 最後に反映した動画の一覧を置き換えると、前の一覧が残らないことを確かめる。
func TestPublicationRepository_ReplacePublishedVideos(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewPublicationRepository(db)

	if err := repo.Create(t.Context(), publication.New(v.ProjectID())); err != nil {
		t.Fatal(err)
	}

	for _, want := range [][]publication.PublishedVideo{
		{{VideoID: v.ID(), YouTubeVideoID: "first", Title: "行列", ContentRevision: 1, ReflectedAt: base}},
		{{
			VideoID: v.ID(), YouTubeVideoID: "second", Title: "行列式", ContentRevision: 2,
			ReflectedAt: base.Add(time.Hour),
		}},
		nil,
	} {
		if err := repo.ReplacePublishedVideos(t.Context(), v.ProjectID(), want); err != nil {
			t.Fatalf("ReplacePublishedVideos() error = %v", err)
		}

		got, err := repo.ListPublishedVideos(t.Context(), v.ProjectID())
		if err != nil {
			t.Fatalf("ListPublishedVideos() error = %v", err)
		}

		if len(got) != len(want) || (len(want) == 1 && (got[0].YouTubeVideoID != want[0].YouTubeVideoID ||
			got[0].Title != want[0].Title || !got[0].ReflectedAt.Equal(want[0].ReflectedAt))) {
			t.Errorf("一覧 = %+v, want %+v", got, want)
		}
	}
}

// 公開の処理の依頼を run で作り、run の依頼の状態を読み、続きの依頼を新しい run に移せることを確かめる。
func TestRequestRepository_PublishRun(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewRequestRepository(db)

	req, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: 1}, base)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.CreateInRun(t.Context(), req, "run-1"); err != nil {
		t.Fatalf("CreateInRun() error = %v", err)
	}

	states, err := repo.ListStatesByRun(t.Context(), "run-1")
	if err != nil || !slices.Equal(states, []request.State{request.StateWaiting}) {
		t.Fatalf("ListStatesByRun(run-1) = %v, %v, want [waiting]", states, err)
	}

	// 範囲の外の動画の依頼は移さない（狭めた範囲の外の失敗で、新しい run が止まらないように）
	videos := NewVideoRepository(db)
	outside := createVideo(t, videos, v.ProjectID(), "範囲の外", base)

	if err = outside.MarkReady(1000, base); err != nil {
		t.Fatal(err)
	}

	if err = videos.MarkReady(t.Context(), outside); err != nil {
		t.Fatalf("MarkReady() error = %v", err)
	}

	outsideReq, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: outside, QueuePosition: 2}, base)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.CreateInRun(t.Context(), outsideReq, "run-1"); err != nil {
		t.Fatalf("CreateInRun(outside) error = %v", err)
	}

	// 前の run の設定を変える依頼も移し、run の外の非公開にする依頼は移さない（見直しの指摘1）
	createYouTubeUpdates(t, repo, v, base)

	ids, err := repo.AdoptOpenYouTubeRequests(t.Context(), v.ProjectID(), "run-2", []video.ID{v.ID()})
	if err != nil || !slices.Equal(ids, []video.ID{v.ID()}) {
		t.Fatalf("AdoptOpenYouTubeRequests() = %v, %v, want [%s]", ids, err, v.ID())
	}

	for run, want := range map[publication.RunID]int{"run-1": 1, "run-2": 2} {
		got, listErr := repo.ListStatesByRun(t.Context(), run)
		if listErr != nil || len(got) != want {
			t.Errorf("ListStatesByRun(%s) = %v, %v, want %d本", run, got, listErr, want)
		}
	}
}

// 依頼を、ほかの依頼と同じ公開の処理の run の依頼として足せ、run の外の依頼と同じなら run に入れず、無い依頼なら ErrNotFound を
// 返すことを確かめる（YouTube で消えた動画を上げ直す依頼）。
func TestRequestRepository_CreateInRunOf(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewRequestRepository(db)

	newUpload := func(position int64) *request.Request {
		r, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: position}, base)
		if err != nil {
			t.Fatal(err)
		}

		return r
	}

	inRun, outside := newUpload(1), newUpload(2)

	err := errors.Join(repo.CreateInRun(t.Context(), inRun, "run-1"), repo.Create(t.Context(), outside))
	if err != nil {
		t.Fatal(err)
	}

	err = errors.Join(
		repo.CreateInRunOf(t.Context(), newUpload(3), inRun.ID()),
		repo.CreateInRunOf(t.Context(), newUpload(4), outside.ID()),
	)
	if err != nil {
		t.Fatalf("CreateInRunOf() error = %v", err)
	}

	if states, err := repo.ListStatesByRun(t.Context(), "run-1"); err != nil || len(states) != 2 {
		t.Errorf("ListStatesByRun(run-1) = %v, %v, want 2本", states, err)
	}

	if err := repo.CreateInRunOf(t.Context(), newUpload(5), request.NewID()); !errors.Is(err, request.ErrNotFound) {
		t.Errorf("CreateInRunOf(無い依頼) error = %v, want ErrNotFound", err)
	}
}

func checkPublication(t *testing.T, got, want *publication.Publication, plain string) {
	t.Helper()

	if got.State() != want.State() || got.Scope() != want.Scope() || got.Viewer() != want.Viewer() ||
		got.Slug() != want.Slug() || got.RunID() != want.RunID() || got.MapRevision() != want.MapRevision() ||
		!got.LastReflectedAt().Equal(want.LastReflectedAt()) || got.Revision() != want.Revision() {
		t.Errorf("読んだ公開 = %+v, want %+v", got, want)
	}

	if !slices.Equal(got.Roots(), want.Roots()) {
		t.Errorf("範囲の元の動画 = %v, want %v", got.Roots(), want.Roots())
	}

	phrase, ok := got.Passphrase()
	if (plain != "") != ok || (ok && !phrase.Matches(plain)) {
		t.Errorf("合言葉のハッシュ（有る = %v）が作った合言葉 %q と合わない", ok, plain)
	}
}

// startedPublication は、動画 v のプロジェクトの公開を in で始め（scope=selected なら v を元の動画にする）、reflect なら公開の
// 情報を版 1 で置けたことにする。作った合言葉も返す。
func startedPublication(
	t *testing.T, v *video.Video, in publication.Start, reflect bool, now time.Time,
) (*publication.Publication, string) {
	t.Helper()

	pub := publication.New(v.ProjectID())
	if in.Scope == publication.ScopeSelected {
		in.Roots = []video.ID{v.ID()}
	}

	plain, err := pub.Start(in)
	if err != nil {
		t.Fatal(err)
	}

	if reflect {
		if err = pub.Reflect(pub.RunID(), 1, now); err != nil {
			t.Fatal(err)
		}
	}

	return pub, plain
}

// createYouTubeUpdates は、動画 v に、run-1 の題を変える依頼と、run の外の非公開にする依頼を入れる。
func createYouTubeUpdates(t *testing.T, repo *RequestRepository, v *video.Video, now time.Time) {
	t.Helper()

	retitle, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID: v.ProjectID(), VideoID: v.ID(), QueuePosition: 3,
		Change: request.YouTubeChange{YouTubeVideoID: "abcdefghijk", Title: "題"},
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	hide, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID: v.ProjectID(), VideoID: v.ID(), QueuePosition: 4,
		Change: request.YouTubeChange{YouTubeVideoID: "abcdefghijk", Privacy: youtubeupload.PrivacyPrivate},
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err = errors.Join(repo.CreateInRun(t.Context(), retitle, "run-1"), repo.Create(t.Context(), hide)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}
