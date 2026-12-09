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
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// TestPublicationWorker_AdvanceAll は、run の依頼が全て完了したら画像と公開の情報を置いて公開中にし、そうでなければ
// 記録を変えないことを確かめる（公開の設計の「公開する・反映する・公開をやめる」の4）。
func TestPublicationWorker_AdvanceAll(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		states   []request.State // run の依頼の状態
		putErr   error
		putStale int // 取り次ぎ役が PUT に STALE を返す回数（STALE の答えの今の版は 5）
		// wantRevision は置けた公開の情報の版（0 なら 1）
		wantRevision int64
		wantState    publication.State
		wantMaps     int
		wantErr      bool
		// wantNotices は学習者に知らせた文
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
			name:   "取り次ぎ役により新しい公開の情報があれば、答えの今の版の次の版で置き直して公開中にする",
			states: []request.State{request.StateDone}, putStale: 1, wantState: publication.StatePublished, wantMaps: 1,
			wantRevision: 6,
		},
		{
			name: "置き直しても STALE なら、準備中のままエラーを返して知らせる",
			states: []request.State{
				request.StateDone,
			},
			putStale:    2,
			wantState:   publication.StatePreparing,
			wantErr:     true,
			wantNotices: []string{failedNotice("Go")},
		},
		{
			name: "公開の情報を置けなければ準備中のままエラーを返し、知らせる", states: []request.State{request.StateDone},
			putErr: errFake, wantState: publication.StatePreparing, wantErr: true,
			wantNotices: []string{failedNotice("Go")},
		},
		{
			name:   "取り次ぎ役が鍵が合わないと断れば、準備中のままエラーを返し、鍵を作り直すよう知らせる",
			states: []request.State{request.StateDone}, putErr: errUnauthorized, wantState: publication.StatePreparing,
			wantErr: true, wantNotices: []string{unauthorizedNotice("Go")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}
			f.addRunRequests("run-1", tt.states)

			maps := &fakePublicMapClient{putErr: tt.putErr, putStale: tt.putStale, staleAt: 5}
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
				checkReflected(t, maps, pub, f, max(tt.wantRevision, 1))
			}

			checkWorkerNotices(t, maps, f.notifier, tt.wantNotices)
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

// TestPublicationWorker_AdvanceAllHides は、反映で公開の情報を置けたら、最後に反映した一覧を置き換えるのと同じトランザクションで、
// 範囲から外れた動画と上げ直した動画の前のアップロードを非公開にする依頼を入れ、作成の処理役を起こすことを確かめる
// （遷移「updating → published（公開の情報を置けた）」、確かめ方 C021）。
func TestPublicationWorker_AdvanceAllHides(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state publication.State
		// failedHide は、前の反映で removed00001 に入れた非公開にする依頼が失敗のまま残っているか
		failedHide bool
		// wantHidden は、非公開にする依頼を入れた YouTube の動画の ID（入れた順）
		wantHidden []youtubeupload.ID
	}{
		{
			name: "反映では、外れた動画と前のアップロードの限定公開のものだけを非公開にする", state: publication.StateUpdating,
			wantHidden: []youtubeupload.ID{"removed00001", "uploadedold1"},
		},
		{
			name: "前の反映の非公開にする依頼が失敗のまま残っていれば、その動画には重ねない", state: publication.StateUpdating,
			failedHide: true, wantHidden: []youtubeupload.ID{"uploadedold1"},
		},
		{name: "初めての公開では非公開にしない", state: publication.StatePreparing},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			hides := f.prepareReflect(tt.state)

			if tt.failedHide {
				failed := request.Reconstruct(request.Record{
					ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(),
					Kind: request.KindYouTubeUpdate, State: request.StateFailed,
					YouTubeChange: request.YouTubeChange{
						YouTubeVideoID: "removed00001", Privacy: youtubeupload.PrivacyPrivate,
					},
				})
				f.requests.requests = append(f.requests.requests, runRequest{request: failed})
			}

			w := newTestPublicationWorker(f, &fakePublicMapClient{}, newImagesOf(f.project, f.videos.videos))
			w.records.Hides = hides

			if err := w.AdvanceAll(t.Context()); err != nil {
				t.Fatal(err)
			}

			if pub := f.publications.find(f.project.ID()); pub.State() != publication.StatePublished {
				t.Fatalf("状態 = %s, want published", pub.State())
			}

			checkHidden(t, f, hides, tt.wantHidden)
		})
	}
}

// TestPublicationWorker_AdvanceAllSentTitle は、run の依頼が完了してから反映するまでに題を変えても、最後に反映した題には YouTube に
// 送った題を記録し、公開ページには今の題を出すことを確かめる（次の反映で題を変える依頼を作るため。見直しの指摘4、C055）。
func TestPublicationWorker_AdvanceAllSentTitle(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}
	f.uploads.uploads[0] = withTitle(f.uploads.uploads[0], "select")
	f.videos.videos[1] = video.Reconstruct(video.Record{
		ID: f.uploaded.ID(), ProjectID: f.project.ID(), Title: "select と case", State: video.StateReady,
		ContentRevision: 2, DurationMs: 30_000,
	})

	maps := &fakePublicMapClient{}
	w := newTestPublicationWorker(f, maps, newImagesOf(f.project, f.videos.videos))

	if err := w.AdvanceAll(t.Context()); err != nil {
		t.Fatal(err)
	}

	published := f.publications.published[f.project.ID()]
	if len(published) != 1 || published[0].Title != "select" {
		t.Errorf("最後に反映した一覧 = %+v, want 送った題「select」", published)
	}

	if len(maps.maps) != 1 || maps.maps[0].Videos[0].Title != "select と case" {
		t.Errorf("公開の情報 = %+v, want 今の題を出す", maps.maps)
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
			Hides:        &fakeRequestRepository{},
			// 削除中のプロジェクトの行を消す前に、run の外の依頼も見る
			RequestStates: f.requests,
		},
		PublicMapClients{Maps: maps, Credentials: &fakeRelayCredentials{current: testRelayCredential}, Images: images},
		recordingTxManager{},
		f.notifier,
		f.queue,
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
func checkReflected(
	t *testing.T, maps *fakePublicMapClient, pub *publication.Publication, f *publishFixture, revision int64,
) {
	t.Helper()

	m := maps.maps[0]
	if m.Revision != revision || len(m.Videos) != 1 || m.Videos[0].ID != f.uploaded.ID() ||
		m.Videos[0].YouTubeVideoID != "uploaded0001" || m.Videos[0].StartImageHash == "" {
		t.Errorf("公開の情報 = %+v, want 版 %d で上げた動画1本と始まりの画像", m, revision)
	}

	if pub.MapRevision() != revision || !pub.LastReflectedAt().Equal(publishNow) || maps.images == 0 {
		t.Errorf("版 = %d・反映した時刻 = %v・画像 %d 枚, want %d・%v・1枚以上",
			pub.MapRevision(), pub.LastReflectedAt(), maps.images, revision, publishNow)
	}
}

// checkWorkerNotices は、公開の情報を消していないことと、学習者に知らせた文を確かめる。
func checkWorkerNotices(
	t *testing.T,
	maps *fakePublicMapClient,
	notifier *fakePublicationNotifier,
	wantNotices []string,
) {
	t.Helper()

	// STALE でも公開の情報を消さずに、次の版で置き直す
	if len(maps.deleted) != 0 || !slices.Equal(notifier.notices, wantNotices) {
		t.Errorf("消した版 = %v・知らせ = %q, want 消さない・%q", maps.deleted, notifier.notices, wantNotices)
	}
}

// prepareReflect は、上げ済みの動画だけを範囲にして state で公開を進めている途中にし、前の反映で外れる動画（ready）と上げ済みの
// 動画を載せていたことにする。外れる動画の限定公開のアップロードと、上げ済みの動画の前の限定公開と非公開のアップロードを足し、
// 非公開にする依頼を入れる記録を返す。
func (f *publishFixture) prepareReflect(state publication.State) *fakeRequestRepository {
	f.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
		ProjectID: f.project.ID(), State: state, Scope: publication.ScopeSelected, Roots: []video.ID{f.uploaded.ID()},
		Viewer: publication.ViewerLink, Slug: "abcdefghijkl", RunID: "run-1", MapRevision: 1,
	})}
	f.publications.published = map[project.ID][]publication.PublishedVideo{f.project.ID(): {
		{VideoID: f.ready.ID(), YouTubeVideoID: "removed00001", Title: "chan", ContentRevision: 1},
		{VideoID: f.uploaded.ID(), YouTubeVideoID: "uploadedold1", Title: "select", ContentRevision: 1},
	}}

	for _, r := range []youtubeupload.Record{
		{ID: "removed00001", VideoID: f.ready.ID(), Privacy: youtubeupload.PrivacyUnlisted, Current: true},
		{ID: "uploadedold1", VideoID: f.uploaded.ID(), Privacy: youtubeupload.PrivacyUnlisted},
		{ID: "hidden000001", VideoID: f.uploaded.ID(), Privacy: youtubeupload.PrivacyPrivate},
	} {
		r.ProjectID, r.ContentRevision, r.UploadedAt = f.project.ID(), 1, publishNow
		f.uploads.uploads = append(f.uploads.uploads, youtubeupload.Reconstruct(r))
	}

	return &fakeRequestRepository{maxPosition: 7}
}

// checkHidden は、want の YouTube の動画を、この順に待ちの最後（並び 8 から）へ非公開にする依頼をトランザクションの中で入れ、
// 入れたときだけ作成キューが変わったことを知らせて作成の処理役を起こしたことを確かめる。
func checkHidden(t *testing.T, f *publishFixture, hides *fakeRequestRepository, want []youtubeupload.ID) {
	t.Helper()

	var hidden []youtubeupload.ID

	for i, r := range hides.requests {
		c := r.YouTubeChange()
		if !c.Hides() || r.QueuePosition() != int64(8+i) {
			t.Errorf("依頼 = %+v（並び %d）, want 非公開にする・並び %d", c, r.QueuePosition(), 8+i)
		}

		hidden = append(hidden, c.YouTubeVideoID)
	}

	if !slices.Equal(hidden, want) || hides.createdOutsideTx != 0 {
		t.Errorf("非公開にした = %v（トランザクションの外 %d 本）, want %v", hidden, hides.createdOutsideTx, want)
	}

	wantWoken := min(len(want), 1)
	if f.queue.count() != wantWoken || f.notifier.queueChangedCount() != wantWoken {
		t.Errorf("起こした回数 = %d・知らせ = %d, want %d", f.queue.count(), f.notifier.queueChangedCount(), wantWoken)
	}
}
