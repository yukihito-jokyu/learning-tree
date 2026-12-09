package usecase

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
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
			c := NewCleanup(
				CleanupRecords{
					Videos:         videos,
					Projects:       &fakeProjectRepository{projects: []*project.Project{tr.project}},
					YouTubeUploads: &fakeYouTubeUploadRepository{},
					Requests:       &fakeRequestRepository{},
					Publishing:     CleanupPublishing{Publications: &fakePublicationRepository{}},
				},
				recordingTxManager{},
				folders,
				notifier,
				&fakeQueueWaker{},
			)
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

func TestCleanup_Run_HideYouTubeUploads(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	tr := newCleanupTree(t, now)

	tests := []struct {
		name      string
		uploadErr error
		createErr error
		// wantHidden は、非公開にする依頼を入れた YouTube の動画の ID（入れた順）と、その待ちの並び
		// （fake の待ちの並びの最大は 4 のまま変わらないので、まとまりごとに 5 から数える）
		wantHidden    []youtubeupload.ID
		wantPositions []int64
		// wantLeft は、消した後に残る動画
		wantLeft []*video.Video
		// wantWoken は処理役を起こした回数で、作成キューの変化を知らせた回数も同じ
		wantWoken int
		wantErr   error
	}{
		{
			name: "消す動画の限定公開のままの YouTube の動画（今の行でないものを含む）を、行を消すのと同じトランザクションで" +
				"非公開にする依頼にし、処理役を起こす",
			// 非公開の動画と、消さない動画（root・fresh）の YouTube の動画は選ばない
			wantHidden:    []youtubeupload.ID{"child", "expired-new", "expired-old"},
			wantPositions: []int64{5, 5, 6},
			wantLeft:      []*video.Video{tr.root, tr.fresh},
			wantWoken:     2,
		},
		{
			name:      "依頼を入れられなければ、そのまとまりの行を残して理由を返し、処理役を起こさない",
			createErr: errFake,
			wantLeft:  []*video.Video{tr.root, tr.expired, tr.expiredChild, tr.fresh},
			wantErr:   errFake,
		},
		{
			name:      "YouTube に上げた動画の記録を読めなければ、行を残して包んで返す",
			uploadErr: errFake,
			// other は YouTube に上げた動画の記録も読むので、どのまとまりも消えない
			wantLeft: tr.videos(),
			wantErr:  errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: tr.videos()}
			requests := &fakeRequestRepository{maxPosition: 4, createErr: tt.createErr}
			waker := &fakeQueueWaker{}
			notifier := &fakeNotifier{}
			c := NewCleanup(
				CleanupRecords{
					Videos:         videos,
					Projects:       &fakeProjectRepository{projects: []*project.Project{tr.project}},
					YouTubeUploads: &fakeYouTubeUploadRepository{uploads: tr.uploads(now), err: tt.uploadErr},
					Requests:       requests,
					Publishing:     CleanupPublishing{Publications: &fakePublicationRepository{}},
				},
				recordingTxManager{},
				&fakeFolderClient{},
				notifier,
				waker,
			)
			c.now = func() time.Time { return now }

			err := c.Run(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run() error = %v, wantErr %v", err, tt.wantErr)
			}

			hidden, positions := hiddenUploads(t, requests, tr.project.ID(), now)
			if !slices.Equal(hidden, tt.wantHidden) || !slices.Equal(positions, tt.wantPositions) {
				t.Errorf("非公開にする依頼 = %v %v, want %v %v", hidden, positions, tt.wantHidden, tt.wantPositions)
			}

			if got, want := videoIDs(videos.videos), videoIDs(tt.wantLeft); !slices.Equal(got, want) {
				t.Errorf("残った動画 = %v, want %v", got, want)
			}

			queued := slices.DeleteFunc(
				slices.Clone(notifier.calls),
				func(c string) bool { return c != "queue_changed:" },
			)
			if waker.count() != tt.wantWoken || len(queued) != tt.wantWoken {
				t.Errorf("処理役を起こした回数 = %d・作成キューの知らせ = %d, want %d", waker.count(), len(queued), tt.wantWoken)
			}
		})
	}
}

// TestCleanup_RunRepublish は、公開中のプロジェクトの動画を消すとき、消す動画を外した公開の情報を次の版ですぐ置き直し、
// 最後に反映した一覧からも外すことを確かめる（公開の設計の回復「30日後の掃除」）。
func TestCleanup_RunRepublish(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		state     publication.State
		putErr    error
		putStale  int // 取り次ぎ役が PUT に STALE を返す回数（STALE の答えの今の版は 7）
		wantMaps  int
		wantErr   error
		wantNotif int
		// wantRevision は置き直した版
		wantRevision int64
	}{
		{
			name: "公開中なら消す動画を外して置き直す", state: publication.StatePublished,
			wantMaps: 1, wantNotif: 1, wantRevision: 3,
		},
		{
			name: "STALE なら、答えの今の版の次の版で置き直す", state: publication.StatePublished,
			putStale: 1, wantMaps: 1, wantNotif: 1, wantRevision: 8,
		},
		{
			name: "公開していなければ置き直さない", state: publication.StateUnpublished,
		},
		{
			name: "置き直せなければ動画を消さずに理由を返す", state: publication.StatePublished,
			putErr: errFake, wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tr := newCleanupTree(t, now)
			pubs := republishedRecords(tr, tt.state, now)
			maps := &fakePublicMapClient{putErr: tt.putErr, putStale: tt.putStale, staleAt: 7}
			notifier := &fakePublicationNotifier{}
			videos := &fakeVideoRepository{videos: tr.videos()}
			c := NewCleanup(
				CleanupRecords{
					Videos:         videos,
					Projects:       &fakeProjectRepository{projects: []*project.Project{tr.project}},
					YouTubeUploads: &fakeYouTubeUploadRepository{},
					Requests:       &fakeRequestRepository{},
					Publishing: CleanupPublishing{
						Publications: pubs,
						Videos:       videos,
						Maps: PublicMapClients{
							Maps: maps, Credentials: &fakeRelayCredentials{current: testRelayCredential},
							Images: &fakeImageClient{},
						},
						Notifier: notifier,
						Tx:       fakeTxManager{},
					},
				},
				recordingTxManager{},
				&fakeFolderClient{},
				&fakeNotifier{},
				&fakeQueueWaker{},
			)
			c.now = func() time.Time { return now }

			if err := c.Run(t.Context()); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run() error = %v, wantErr %v", err, tt.wantErr)
			}

			if len(maps.maps) != tt.wantMaps || len(notifier.changed) != tt.wantNotif {
				t.Fatalf("置き直した回数 = %d・知らせ = %d, want %d・%d",
					len(maps.maps), len(notifier.changed), tt.wantMaps, tt.wantNotif)
			}

			if tt.wantMaps == 0 {
				return
			}

			checkRepublished(t, maps.maps[0], pubs, tr, tt.wantRevision)
		})
	}
}

// republishedRecords は、tr のプロジェクトを state で公開し、元の動画と30日たった派生を版 2 で最後に反映した記録を作る。
func republishedRecords(tr cleanupTree, state publication.State, now time.Time) *fakePublicationRepository {
	return &fakePublicationRepository{
		pubs: []*publication.Publication{publication.Reconstruct(publication.Record{
			ProjectID: tr.project.ID(), State: state, Scope: publication.ScopeAll,
			Viewer: publication.ViewerLink, Slug: "abcdefghijkl", MapRevision: 2,
		})},
		published: map[project.ID][]publication.PublishedVideo{tr.project.ID(): {
			{VideoID: tr.root.ID(), YouTubeVideoID: "root00000001", Title: "第1回 io", ReflectedAt: now},
			{VideoID: tr.expired.ID(), YouTubeVideoID: "expired00001", Title: "io.Reader", ReflectedAt: now},
		}},
	}
}

// checkRepublished は、置き直した公開の情報 m と記録が、版 want で元の動画だけを載せていることを確かめる。
func checkRepublished(t *testing.T, m PublicMap, pubs *fakePublicationRepository, tr cleanupTree, want int64) {
	t.Helper()

	if m.Revision != want || len(m.Videos) != 1 || m.Videos[0].ID != tr.root.ID() || m.Videos[0].Title != "第1回 io" {
		t.Errorf("公開の情報 = %+v, want 版 %d で元の動画だけ", m, want)
	}

	kept := pubs.published[tr.project.ID()]
	if revision := pubs.find(tr.project.ID()).MapRevision(); len(kept) != 1 || kept[0].VideoID != tr.root.ID() ||
		revision != want {
		t.Errorf("最後に反映した一覧 = %+v（版 %d）, want 元の動画だけ・版 %d", kept, revision, want)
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

// uploads は、掃除のテストの YouTube に上げた動画。expired に限定公開の今の行と前の行と非公開の行、expiredChild に限定公開の
// 今の行、消さない root と fresh に限定公開の今の行を置く。
func (tr cleanupTree) uploads(now time.Time) []*youtubeupload.YouTubeUpload {
	row := func(id youtubeupload.ID, v *video.Video, p youtubeupload.Privacy, cur bool) *youtubeupload.YouTubeUpload {
		return youtubeupload.Reconstruct(youtubeupload.Record{
			ID: id, VideoID: v.ID(), ProjectID: tr.project.ID(), ContentRevision: 1, Privacy: p, Current: cur,
			UploadedAt: now.AddDate(0, -2, 0),
		})
	}

	return []*youtubeupload.YouTubeUpload{
		row("expired-new", tr.expired, youtubeupload.PrivacyUnlisted, true),
		row("expired-old", tr.expired, youtubeupload.PrivacyUnlisted, false),
		row("expired-hidden", tr.expired, youtubeupload.PrivacyPrivate, false),
		row("child", tr.expiredChild, youtubeupload.PrivacyUnlisted, true),
		row("root", tr.root, youtubeupload.PrivacyUnlisted, true),
		row("fresh", tr.fresh, youtubeupload.PrivacyUnlisted, true),
	}
}

// hiddenUploads は、掃除が入れた依頼が、プロジェクト projectID の動画を持たない非公開にする待ちの依頼で、トランザクションの中で
// 入れたことを確かめ、その YouTube の動画の ID と待ちの並びを入れた順に返す。
func hiddenUploads(
	t *testing.T, requests *fakeRequestRepository, projectID project.ID, now time.Time,
) ([]youtubeupload.ID, []int64) {
	t.Helper()

	if requests.createdOutsideTx != 0 {
		t.Errorf("トランザクションの外で依頼を %d 件入れた", requests.createdOutsideTx)
	}

	hidden := make([]youtubeupload.ID, 0, len(requests.requests))
	positions := make([]int64, 0, len(requests.requests))

	for _, r := range requests.requests {
		change := r.YouTubeChange()
		if r.Kind() != request.KindYouTubeUpdate || r.State() != request.StateWaiting || r.ProjectID() != projectID ||
			r.VideoID() != "" || !change.Hides() || !r.CreatedAt().Equal(now) {
			t.Errorf("入れた依頼 = %+v", r)
		}

		hidden = append(hidden, change.YouTubeVideoID)
		positions = append(positions, r.QueuePosition())
	}

	return hidden, positions
}
