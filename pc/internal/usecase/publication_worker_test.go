package usecase

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// TestPublicationWorker_AdvanceAll は、run の依頼が全て完了したら画像と公開の情報を置いて公開中にし、そうでなければ
// 記録を変えないことを確かめる（公開の設計の「公開する・反映する・公開をやめる」の4）。
func TestPublicationWorker_AdvanceAll(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		states    []request.State // run の依頼の状態
		putErr    error
		putStale  int // 取り次ぎ役が PUT に STALE を返す回数
		wantState publication.State
		wantMaps  int
		wantErr   bool
		// wantDeleted は DeleteMap に渡した revision、wantNotices は学習者に知らせた文
		wantDeleted []int64
		wantNotices []string
	}{
		{
			name: "依頼が全て完了したら公開の情報を置いて公開中にする", states: []request.State{request.StateDone},
			wantState: publication.StatePublished, wantMaps: 1,
		},
		{
			name: "依頼が無ければ直ちに公開の情報を置く", wantState: publication.StatePublished, wantMaps: 1,
		},
		{
			name:   "完了していない依頼があれば何もしない",
			states: []request.State{request.StateDone, request.StateFailed}, wantState: publication.StatePreparing,
		},
		{
			name:   "取り次ぎ役により新しい公開の情報があれば、知らせてから最大の版で消し、置き直して公開中にする",
			states: []request.State{request.StateDone}, putStale: 1, wantState: publication.StatePublished, wantMaps: 1,
			wantDeleted: []int64{maxPublicMapRevision}, wantNotices: []string{staleNotice("Go")},
		},
		{
			name: "消して置き直しても STALE なら、準備中のままエラーを返す",
			states: []request.State{
				request.StateDone,
			},
			putErr:      ErrPublicMapStale,
			wantState:   publication.StatePreparing,
			wantErr:     true,
			wantDeleted: []int64{maxPublicMapRevision},
			wantNotices: []string{staleNotice("Go"), failedNotice("Go")},
		},
		{
			name: "公開の情報を置けなければ準備中のままエラーを返し、知らせる", states: []request.State{request.StateDone},
			putErr: errFake, wantState: publication.StatePreparing, wantErr: true,
			wantNotices: []string{failedNotice("Go")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}
			f.addRunRequests("run-1", tt.states)

			maps := &fakePublicMapClient{putErr: tt.putErr, putStale: tt.putStale}
			w := newTestPublicationWorker(f, maps, newImagesOf(f.project, f.videos.videos))

			err := w.AdvanceAll(t.Context())
			if (err != nil) != tt.wantErr {
				t.Fatalf("AdvanceAll error = %v, wantErr %v", err, tt.wantErr)
			}

			pub := f.publications.find(f.project.ID())
			if pub.State() != tt.wantState {
				t.Errorf("状態 = %s, want %s", pub.State(), tt.wantState)
			}

			// 公開の情報を置けたら、載せた1本を最後に反映した動画にする
			got := len(f.publications.published[f.project.ID()])
			if len(maps.maps) != tt.wantMaps || got != tt.wantMaps {
				t.Fatalf("置いた公開の情報 = %d・反映した動画 = %d 本, want %d", len(maps.maps), got, tt.wantMaps)
			}

			if tt.wantMaps > 0 {
				checkReflected(t, maps, pub, f)
			}

			checkWorkerNotices(t, maps, f.notifier, tt.wantDeleted, tt.wantNotices)
		})
	}
}

// TestPublicationWorker_AdvanceAllNotice は、置けないことが続いても同じ文は1度だけ知らせ、置けたら次の失敗をまた知らせることを
// 確かめる（処理役の誤りを学習者と開発者に残す。PR #253 の見直しの指摘）。
func TestPublicationWorker_AdvanceAllNotice(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}

	maps := &fakePublicMapClient{putErr: errFake}
	w := newTestPublicationWorker(f, maps, newImagesOf(f.project, f.videos.videos))

	for range 2 {
		if err := w.AdvanceAll(t.Context()); err == nil {
			t.Fatal("AdvanceAll error = nil, want 置けなかった誤り")
		}
	}

	if !slices.Equal(f.notifier.notices, []string{failedNotice("Go")}) || !errors.Is(f.notifier.causes[0], errFake) {
		t.Fatalf("知らせ = %q・%v, want 1度だけ・もとの誤りを付ける", f.notifier.notices, f.notifier.causes)
	}

	// 置けたら公開中になり、次の公開で置けなければもう一度知らせる
	maps.mu.Lock()
	maps.putErr = nil
	maps.mu.Unlock()

	if err := w.AdvanceAll(t.Context()); err != nil {
		t.Fatal(err)
	}

	f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-2")}

	maps.mu.Lock()
	maps.putErr = errFake
	maps.mu.Unlock()

	if err := w.AdvanceAll(t.Context()); err == nil {
		t.Fatal("AdvanceAll error = nil, want 置けなかった誤り")
	}

	if len(f.notifier.notices) != 2 {
		t.Errorf("知らせ = %q, want 置けた後の失敗でもう一度", f.notifier.notices)
	}
}

func newTestPublicationWorker(
	f *publishFixture,
	maps *fakePublicMapClient,
	images *fakeImageClient,
) *PublicationWorker {
	w := NewPublicationWorker(
		PublicationWorkerRecords{
			Publications: f.publications,
			Requests:     f.requests,
			Projects:     &fakeProjectRepository{projects: []*project.Project{f.project}},
			Videos:       f.videos,
			Uploads:      f.uploads,
		},
		PublicMapClients{Maps: maps, Credentials: &fakeRelayCredentials{current: testRelayCredential}, Images: images},
		fakeTxManager{},
		f.notifier,
	)
	w.now = func() time.Time { return publishNow }

	return w
}

// newImagesOf は、videos の全ての画像を撮ってある画像のつなぎを作る。
func newImagesOf(p *project.Project, videos []*video.Video) *fakeImageClient {
	files := map[string]string{}
	for _, s := range imageSpots(p, videos) {
		files[s.path] = "jpeg:" + s.path
	}

	return &fakeImageClient{files: files}
}

// checkReflected は、限定公開で上げた動画だけを、次の版で、撮ってある画像のハッシュを付けて載せ、公開中にしたことを確かめる。
func checkReflected(t *testing.T, maps *fakePublicMapClient, pub *publication.Publication, f *publishFixture) {
	t.Helper()

	m := maps.maps[0]
	if m.Revision != 1 || len(m.Videos) != 1 || m.Videos[0].ID != f.uploaded.ID() ||
		m.Videos[0].YouTubeVideoID != "uploaded0001" || m.Videos[0].StartImageHash == "" {
		t.Errorf("公開の情報 = %+v, want 版 1 で上げた動画1本と始まりの画像", m)
	}

	if pub.MapRevision() != 1 || !pub.LastReflectedAt().Equal(publishNow) || maps.images == 0 {
		t.Errorf("版 = %d・反映した時刻 = %v・画像 %d 枚, want 1・%v・1枚以上",
			pub.MapRevision(), pub.LastReflectedAt(), maps.images, publishNow)
	}
}

// checkWorkerNotices は、DeleteMap に渡した revision と、学習者に知らせた文を確かめる。
func checkWorkerNotices(
	t *testing.T,
	maps *fakePublicMapClient,
	notifier *fakePublicationNotifier,
	wantDeleted []int64,
	wantNotices []string,
) {
	t.Helper()

	if !slices.Equal(maps.deleted, wantDeleted) || !slices.Equal(notifier.notices, wantNotices) {
		t.Errorf("消した版 = %v・知らせ = %q, want %v・%q", maps.deleted, notifier.notices, wantDeleted, wantNotices)
	}
}
