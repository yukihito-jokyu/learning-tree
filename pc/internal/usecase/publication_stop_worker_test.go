package usecase

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// TestPublicationWorker_AdvanceAllStopping は、公開をやめている公開について、取り次ぎ役から公開の情報を消し、run の依頼が全て
// 完了したら公開していないにして最後に反映した一覧を消すことと、run に非公開にする依頼の無い限定公開のアップロード（上げている途中
// だった依頼が後で完了したもの）に、今の run で非公開にする依頼を足すことを確かめる（遷移「stopping → unpublished（公開をやめ終えた）」、
// 並行制御「publicationsの状態とrun_id、published…」、回復「…stoppingなら公開の情報の削除を送り直す」）。
func TestPublicationWorker_AdvanceAllStopping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// hide は run-2 の uploaded0001 を非公開にする依頼の状態（空なら入れない）。done なら記録も非公開にする（hiddenRecord が false でなければ）
		hide request.State
		// stillUnlisted は、非公開にする依頼が完了しても記録が限定公開のまま（YouTube に動画が無かった）か
		stillUnlisted bool
		// outsideHide は run の外の uploaded0001 を非公開にする依頼の状態（空なら入れない。上げ終えた後の取り消しや30日後の掃除が入れる）
		outsideHide  request.State
		maps         *fakePublicMapClient
		noCredential bool
		// notReflected は、今の公開でまだ公開の情報を置けていない（最後に反映した時刻が空）か。置いた版は前の公開の 3 のまま
		notReflected bool
		wantDeleted  []int64
		wantState    publication.State
		wantRevision int64
		wantHidden   []youtubeupload.ID
		wantErr      bool
		wantNotices  []string
		// wantAdopted は、run の外の非公開にする依頼を今の run に移すか
		wantAdopted bool
	}{
		{
			name:         "非公開にする依頼が全て完了し、消せたら公開していないにする",
			hide:         request.StateDone,
			maps:         &fakePublicMapClient{},
			wantDeleted:  []int64{4},
			wantState:    publication.StateUnpublished,
			wantRevision: 4,
		},
		{
			name:         "非公開にする依頼が待ちなら、公開の情報を消すが公開をやめているのままにする",
			hide:         request.StateWaiting,
			maps:         &fakePublicMapClient{},
			wantDeleted:  []int64{4},
			wantState:    publication.StateStopping,
			wantRevision: 3,
		},
		{
			name:         "非公開にする依頼が失敗なら、公開をやめているのままにして作り直さない",
			hide:         request.StateFailed,
			maps:         &fakePublicMapClient{},
			wantDeleted:  []int64{4},
			wantState:    publication.StateStopping,
			wantRevision: 3,
		},
		{
			name: "取り次ぎ役により新しい公開の情報があれば、答えの今の版で消し直す", hide: request.StateDone,
			maps:        &fakePublicMapClient{deleteStale: 1, staleAt: 7},
			wantDeleted: []int64{4, 7}, wantState: publication.StateUnpublished, wantRevision: 7,
		},
		{
			name: "消せなければ公開をやめているのままエラーを返し、知らせる", hide: request.StateDone,
			maps: &fakePublicMapClient{err: errFake}, wantState: publication.StateStopping, wantRevision: 3,
			wantErr: true, wantNotices: []string{deleteFailedNotice("Go")},
		},
		{
			name:         "run に非公開にする依頼の無い限定公開のアップロードがあれば、今の run で非公開にする依頼を足す",
			maps:         &fakePublicMapClient{},
			wantDeleted:  []int64{4},
			wantState:    publication.StateStopping,
			wantRevision: 3,
			wantHidden:   []youtubeupload.ID{"uploaded0001"},
		},
		{
			name:          "非公開にする依頼が完了したのに限定公開のままの記録（YouTube に動画が無かった）には、足さずにやめ終える",
			hide:          request.StateDone,
			stillUnlisted: true,
			maps:          &fakePublicMapClient{},
			wantDeleted:   []int64{4},
			wantState:     publication.StateUnpublished,
			wantRevision:  4,
		},
		{
			name: "今の公開で公開の情報を置いたのに資格情報が無ければ、公開をやめているのままエラーを返し、知らせる",
			hide: request.StateDone, maps: &fakePublicMapClient{}, noCredential: true,
			wantState: publication.StateStopping, wantRevision: 3, wantErr: true,
			wantNotices: []string{deleteFailedNotice("Go")},
		},
		{
			name: "一度公開してやめた後、資格情報が無いままもう一度公開して止まったなら、今回は何も置いていないのでやめ終える",
			hide: request.StateDone, maps: &fakePublicMapClient{}, noCredential: true, notReflected: true,
			wantState: publication.StateUnpublished, wantRevision: 3,
		},
		{
			name: "取り次ぎ役が鍵が合わないと断れば、公開をやめているのままエラーを返し、鍵を作り直すよう知らせる",
			hide: request.StateDone, maps: &fakePublicMapClient{err: errUnauthorized},
			wantState: publication.StateStopping, wantRevision: 3, wantErr: true,
			wantNotices: []string{unauthorizedNotice("Go")},
		},
		{
			name: "消せなくても、run に非公開にする依頼の無い限定公開のアップロードには非公開にする依頼を足す",
			maps: &fakePublicMapClient{err: errFake}, wantState: publication.StateStopping, wantRevision: 3,
			wantHidden: []youtubeupload.ID{"uploaded0001"}, wantErr: true,
			wantNotices: []string{deleteFailedNotice("Go")},
		},
		{
			name:        "run の外に待ちの非公開にする依頼があれば、重ねずに今の run に移し、終わるまでやめ終えない",
			outsideHide: request.StateWaiting, maps: &fakePublicMapClient{}, wantDeleted: []int64{4},
			wantState: publication.StateStopping, wantRevision: 3, wantAdopted: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.prepareStopping(tt.hide, tt.stillUnlisted)

			var outside *request.Request
			if tt.outsideHide != "" {
				outside = f.addHide("", "uploaded0001", tt.outsideHide)
			}

			w := newStoppingWorker(f, tt.maps, tt.noCredential, tt.notReflected)

			before := len(f.requests.requests)

			err := w.AdvanceAll(t.Context())
			if (err != nil) != tt.wantErr {
				t.Fatalf("AdvanceAll error = %v, wantErr %v", err, tt.wantErr)
			}

			checkStopped(t, f, tt.wantState, tt.wantRevision)

			if !slices.Equal(tt.maps.deleted, tt.wantDeleted) || !slices.Equal(f.notifier.notices, tt.wantNotices) {
				t.Errorf(
					"消した版 = %v・知らせ = %q, want %v・%q",
					tt.maps.deleted,
					f.notifier.notices,
					tt.wantDeleted,
					tt.wantNotices,
				)
			}

			checkUnpublishHides(t, f, "run-2", before, tt.wantHidden)
			checkAdopted(t, f, outside, tt.wantAdopted)

			wantWoken := min(len(tt.wantHidden), 1)
			if f.queue.count() != wantWoken || f.notifier.queueChangedCount() != wantWoken {
				t.Errorf(
					"起こした回数 = %d・キューの知らせ = %d, want %d",
					f.queue.count(),
					f.notifier.queueChangedCount(),
					wantWoken,
				)
			}
		})
	}
}

// prepareStopping は、上げ済みの動画を載せて公開した後に run-2 で公開をやめている途中にする。hide が空でなければ、run-2 に
// uploaded0001 を非公開にする依頼を hide の状態で足し、完了なら（stillUnlisted でなければ）記録も非公開にする。
func (f *publishFixture) prepareStopping(hide request.State, stillUnlisted bool) {
	f.publications.pubs = []*publication.Publication{withPublicationState(f, publication.StateStopping, "run-2")}
	f.publications.published = map[project.ID][]publication.PublishedVideo{f.project.ID(): {
		{VideoID: f.uploaded.ID(), YouTubeVideoID: "uploaded0001", Title: "select", ContentRevision: 2},
	}}

	if hide != "" {
		f.addHide("run-2", "uploaded0001", hide)
	}

	if hide == request.StateDone && !stillUnlisted {
		f.hideUpload("uploaded0001")
	}
}

// TestPublicationWorker_UnpublishEscapesStuckPublish は、STALE でない失敗が続いて準備中・反映中のまま進めない公開から、「公開を
// やめる」で抜けられることを確かめる（設計書の遷移「preparing → stopping（公開をやめる）」「updating → stopping（公開をやめる）」。#87 に引き継ぐことは人が決めた（2026-12-09、
// PR #253 の見直しで答えた））。
func TestPublicationWorker_UnpublishEscapesStuckPublish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		state  publication.State // 止まっている状態
		states []request.State   // run-1 の依頼の状態
		putErr error
		// wantDeleted は消した版（反映中は前に置いた版 2 の次）
		wantDeleted []int64
	}{
		{
			name: "準備中で run の依頼が失敗のまま残っている", state: publication.StatePreparing,
			states: []request.State{request.StateDone, request.StateFailed}, wantDeleted: []int64{1},
		},
		{
			name: "準備中で取り次ぎ役が公開の情報を FAILED で断り続ける", state: publication.StatePreparing,
			states: []request.State{request.StateDone}, putErr: errFake, wantDeleted: []int64{1},
		},
		{
			name:  "反映中で run の依頼が失敗のまま残っている（公開の情報を版 2 で置き、最後に反映した一覧がある）",
			state: publication.StateUpdating, states: []request.State{request.StateDone, request.StateFailed},
			wantDeleted: []int64{3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.prepareStuck(tt.state)
			f.addRunRequests("run-1", tt.states)

			maps := &fakePublicMapClient{putErr: tt.putErr}
			w := newTestPublicationWorker(f, maps, newImagesOf(f.project, f.videos.videos))

			checkStuck(t, f, w, tt.state, tt.putErr != nil)

			out, err := f.usecase().
				Unpublish(t.Context(), UnpublishPublicationInput{ProjectID: f.project.ID().String()})
			if err != nil {
				t.Fatal(err)
			}

			// 作成キューが、新しい run の非公開にする依頼を終えたことにする
			f.finishRun(publication.RunID(out.RunID))

			if err = w.AdvanceAll(t.Context()); err != nil {
				t.Fatal(err)
			}

			pub := f.publications.find(f.project.ID())
			if pub.State() != publication.StateUnpublished || !slices.Equal(maps.deleted, tt.wantDeleted) ||
				len(f.publications.published[f.project.ID()]) != 0 {
				t.Errorf("状態 = %s・消した版 = %v・最後に反映した一覧 = %+v, want unpublished・%v・空",
					pub.State(), maps.deleted, f.publications.published[f.project.ID()], tt.wantDeleted)
			}
		})
	}
}

// TestPublicationWorker_UnpublishWhilePutting は、公開の情報を置いている間に公開をやめても、置けた結果で公開中にせず、次に見たときに
// 置いた版の公開の情報を消すことを確かめる（並行制御「公開の処理の各段階は、run_idが今のrun_idと等しいときだけ進める」）。
func TestPublicationWorker_UnpublishWhilePutting(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}

	maps := &fakePublicMapClient{entered: make(chan struct{}), release: make(chan struct{})}
	w := newTestPublicationWorker(f, maps, newImagesOf(f.project, f.videos.videos))

	done := make(chan error, 1)

	go func() { done <- w.AdvanceAll(t.Context()) }()

	<-maps.entered

	out, err := f.usecase().Unpublish(t.Context(), UnpublishPublicationInput{ProjectID: f.project.ID().String()})
	if err != nil {
		t.Fatal(err)
	}

	close(maps.release)

	if err = <-done; err != nil {
		t.Fatal(err)
	}

	if pub := f.publications.find(f.project.ID()); pub.State() != publication.StateStopping || len(maps.maps) != 1 {
		t.Fatalf("状態 = %s・置いた = %d, want 公開をやめているのまま・1", pub.State(), len(maps.maps))
	}

	f.finishRun(publication.RunID(out.RunID))

	if err = w.AdvanceAll(t.Context()); err != nil {
		t.Fatal(err)
	}

	if pub := f.publications.find(f.project.ID()); pub.State() != publication.StateUnpublished ||
		!slices.Equal(maps.deleted, []int64{maps.maps[0].Revision}) {
		t.Errorf("状態 = %s・消した版 = %v, want unpublished・置いた版 %d", pub.State(), maps.deleted, maps.maps[0].Revision)
	}
}

// TestPublicationWorker_UploadFinishesDuringDelete は、公開の情報を消している間に、run に移した上げる依頼が完了して限定公開の
// アップロードが増えたら、その動画を非公開にする依頼を足し、やめ終えずに公開をやめているのままにすることを確かめる（PR #257 の
// 2回目の見直しで貼られたテスト）。
func TestPublicationWorker_UploadFinishesDuringDelete(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	f.prepareStopping(request.StateDone, false)
	f.addRunRequests("run-2", []request.State{request.StateRunning})

	idx := len(f.requests.requests) - 1

	maps := &fakePublicMapClient{}
	maps.onDelete = func() {
		r := f.requests.requests[idx].request
		f.requests.requests[idx].request = request.Reconstruct(request.Record{
			ID: r.ID(), ProjectID: r.ProjectID(), VideoID: r.VideoID(), Kind: r.Kind(), State: request.StateDone,
		})
		f.uploads.uploads = append(f.uploads.uploads, youtubeupload.Reconstruct(youtubeupload.Record{
			ID: "uploaded0002", VideoID: f.ready.ID(), ProjectID: f.project.ID(), ContentRevision: 1,
			Privacy: youtubeupload.PrivacyUnlisted, Current: true, UploadedAt: publishNow,
		}))
	}

	w := newStoppingWorker(f, maps, false, false)
	before := len(f.requests.requests)

	if err := w.AdvanceAll(t.Context()); err != nil {
		t.Fatal(err)
	}

	checkStopped(t, f, publication.StateStopping, 3)
	checkUnpublishHides(t, f, "run-2", before, []youtubeupload.ID{"uploaded0002"})

	if f.queue.count() != 1 || f.notifier.queueChangedCount() != 1 {
		t.Errorf("起こした回数 = %d・キューの知らせ = %d, want 1・1", f.queue.count(), f.notifier.queueChangedCount())
	}
}

// finishRun は、run の依頼を全て完了にし、非公開にする依頼のアップロードの記録を非公開にする（作成キューが終えたことにする）。
func (f *publishFixture) finishRun(run publication.RunID) {
	for i, rr := range f.requests.requests {
		if rr.run != run {
			continue
		}

		r := rr.request
		f.requests.requests[i].request = request.Reconstruct(request.Record{
			ID: r.ID(), ProjectID: r.ProjectID(), VideoID: r.VideoID(), Kind: r.Kind(), State: request.StateDone,
			YouTubeChange: r.YouTubeChange(), QueuePosition: r.QueuePosition(),
		})

		if c := r.YouTubeChange(); c.Hides() {
			f.hideUpload(c.YouTubeVideoID)
		}
	}
}

// hideUpload は、YouTube の動画 id のアップロードの記録を非公開にする。
func (f *publishFixture) hideUpload(id youtubeupload.ID) {
	for j, u := range f.uploads.uploads {
		if u.ID() != id {
			continue
		}

		rec := youtubeUploadRecord(u)
		rec.Privacy = youtubeupload.PrivacyPrivate
		f.uploads.uploads[j] = youtubeupload.Reconstruct(rec)
	}
}

// checkStopped は、公開の状態と置いた版が want で、やめ終えたときだけ最後に反映した一覧を消して公開が変わったことを知らせたことを
// 確かめる。
func checkStopped(t *testing.T, f *publishFixture, wantState publication.State, wantRevision int64) {
	t.Helper()

	pub := f.publications.find(f.project.ID())
	if pub.State() != wantState || pub.MapRevision() != wantRevision {
		t.Errorf("状態 = %s・置いた版 = %d, want %s・%d", pub.State(), pub.MapRevision(), wantState, wantRevision)
	}

	finished := wantState == publication.StateUnpublished
	if published := f.publications.published[f.project.ID()]; (len(published) == 0) != finished {
		t.Errorf("最後に反映した一覧 = %+v, want やめ終えたときだけ消す", published)
	}

	if finished != slices.Contains(f.notifier.changed, f.project.ID().String()) {
		t.Errorf("公開の知らせ = %v, want やめ終えたときだけ", f.notifier.changed)
	}
}

// checkStuck は、処理役が進めても state のまま進めないこと（置けなかったときだけ誤りを返す）を確かめる。
func checkStuck(t *testing.T, f *publishFixture, w *PublicationWorker, state publication.State, wantErr bool) {
	t.Helper()

	if err := w.AdvanceAll(t.Context()); (err != nil) != wantErr {
		t.Fatalf("AdvanceAll error = %v, want 置けなかったときだけ誤り", err)
	}

	if pub := f.publications.find(f.project.ID()); pub.State() != state {
		t.Fatalf("状態 = %s, want %s のまま進めない", pub.State(), state)
	}
}

// prepareStuck は、run-1 で state（準備中か反映中）にする。反映中なら、前の公開で公開の情報を版 2 で置き、上げ済みの動画を
// 最後に反映した一覧に載せておく。
func (f *publishFixture) prepareStuck(state publication.State) {
	if state == publication.StatePreparing {
		f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}

		return
	}

	f.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
		ProjectID: f.project.ID(), State: state, Scope: publication.ScopeAll, Viewer: publication.ViewerLink,
		Slug: "abcdefghijkl", RunID: "run-1", MapRevision: 2, LastReflectedAt: publishNow,
	})}
	f.publications.published = map[project.ID][]publication.PublishedVideo{f.project.ID(): {
		{VideoID: f.uploaded.ID(), YouTubeVideoID: "uploaded0001", Title: "select", ContentRevision: 2},
	}}
}

// newStoppingWorker は、公開をやめている途中の f を見る処理役を作る。noCredential なら取り次ぎ役の資格情報を無くし、notReflected
// なら今の公開でまだ公開の情報を置けていないことにする（最後に反映した時刻を空にし、置いた版は前の公開の 3 のままにする）。
func newStoppingWorker(
	f *publishFixture,
	maps *fakePublicMapClient,
	noCredential, notReflected bool,
) *PublicationWorker {
	if notReflected {
		f.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
			ProjectID: f.project.ID(), State: publication.StateStopping, Scope: publication.ScopeAll,
			Viewer: publication.ViewerLink, Slug: "abcdefghijkl", RunID: "run-2", MapRevision: 3,
		})}
	}

	w := newTestPublicationWorker(f, maps, newImagesOf(f.project, f.videos.videos))
	if noCredential {
		w.clients.Credentials = &fakeRelayCredentials{err: relaycredential.ErrNotFound}
	}

	return w
}

// checkAdopted は、run の外の非公開にする依頼 outside（nil なら見ない）を、wantAdopted のときだけ今の run（run-2）に移したことを
// 確かめる。
func checkAdopted(t *testing.T, f *publishFixture, outside *request.Request, wantAdopted bool) {
	t.Helper()

	if outside == nil {
		return
	}

	for _, rr := range f.requests.requests {
		if rr.request.ID() == outside.ID() && (rr.run == "run-2") != wantAdopted {
			t.Errorf("run の外の非公開にする依頼の run = %q, want 移す %v", rr.run, wantAdopted)
		}
	}
}
