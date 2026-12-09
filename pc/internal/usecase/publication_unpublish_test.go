package usecase

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// TestPublicationUsecase_Unpublish は、公開をやめると、公開をやめているにして新しい run を付け、前の run の待ちと失敗の依頼を
// 取り消し、作成中の依頼と待ちの非公開にする依頼を新しい run に移し、限定公開の全てのアップロードのうち、まだ非公開にする依頼の
// 無いものに非公開にする依頼を新しい run で入れることを確かめる（公開の設計の「公開をやめる」、確かめ方 C022・C054）。
func TestPublicationUsecase_Unpublish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(f *publishFixture)
		// wantCanceled は取り消した依頼の数、wantAdopted は新しい run に移した依頼の数
		wantCanceled, wantAdopted int
		// wantHidden は、新しく入れた非公開にする依頼の YouTube の動画の ID（入れた順）
		wantHidden []youtubeupload.ID
	}{
		{
			name: "公開中なら、限定公開の全てのアップロード（動画の行が消えたものも）を非公開にする依頼を入れる",
			prepare: func(f *publishFixture) {
				f.publications.pubs = []*publication.Publication{
					withPublicationState(f, publication.StatePublished, ""),
				}
			},
			wantHidden: []youtubeupload.ID{"gone00000001", "uploaded0001"},
		},
		{
			name: "準備中なら、前の run の待ちと失敗の依頼を取り消し、作成中の依頼を新しい run に移す",
			prepare: func(f *publishFixture) {
				f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}
				f.addRunRequests(
					"run-1",
					[]request.State{request.StateWaiting, request.StateFailed, request.StateRunning},
				)
			},
			wantCanceled: 2, wantAdopted: 1,
			wantHidden: []youtubeupload.ID{"gone00000001", "uploaded0001"},
		},
		{
			name: "公開をやめている間なら、失敗した非公開にする依頼だけを作り直し、待ちのものは新しい run に移す",
			prepare: func(f *publishFixture) {
				f.publications.pubs = []*publication.Publication{
					withPublicationState(f, publication.StateStopping, "run-1"),
				}
				f.addHide("run-1", "uploaded0001", request.StateFailed)
				f.addHide("run-1", "gone00000001", request.StateWaiting)
			},
			wantCanceled: 1, wantAdopted: 1,
			wantHidden: []youtubeupload.ID{"uploaded0001"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.addGoneAndHiddenUploads()
			tt.prepare(f)

			before := slices.Clone(f.requests.requests)

			out, err := f.usecase().
				Unpublish(t.Context(), UnpublishPublicationInput{ProjectID: f.project.ID().String()})
			if err != nil {
				t.Fatal(err)
			}

			pub := f.publications.find(f.project.ID())
			if pub.State() != publication.StateStopping || pub.RunID().String() != out.RunID || out.RunID == "run-1" {
				t.Fatalf("保存した公開 = 状態 %s・run %s, want stopping・新しい run %s", pub.State(), pub.RunID(), out.RunID)
			}

			canceled, adopted := settledCounts(before, f.requests.inRun(pub.RunID()))
			if canceled != tt.wantCanceled || adopted != tt.wantAdopted {
				t.Errorf("取り消した = %d・移した = %d, want %d・%d", canceled, adopted, tt.wantCanceled, tt.wantAdopted)
			}

			checkUnpublishHides(t, f, pub.RunID(), len(before), tt.wantHidden)
			checkUnpublishWoken(t, f)
		})
	}
}

func TestPublicationUsecase_UnpublishRejected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		projectID func(f *publishFixture) string
		prepare   func(f *publishFixture)
		wantErr   error
		wantState string
	}{
		{
			name:      "ID の形が違えば ErrInvalidProjectID",
			projectID: func(*publishFixture) string { return "x" },
			wantErr:   project.ErrInvalidProjectID,
		},
		{
			name:      "無いプロジェクトなら ErrNotFound",
			projectID: func(*publishFixture) string { return project.NewID().String() },
			wantErr:   project.ErrNotFound,
		},
		{
			name:      "公開の設定がまだ無ければ STATE_CONFLICT（unpublished）",
			projectID: func(f *publishFixture) string { return f.project.ID().String() },
			wantState: "unpublished",
		},
		{
			name:      "公開していなければ STATE_CONFLICT（unpublished）",
			projectID: func(f *publishFixture) string { return f.project.ID().String() },
			prepare: func(f *publishFixture) {
				f.publications.pubs = []*publication.Publication{
					withPublicationState(f, publication.StateUnpublished, ""),
				}
			},
			wantState: "unpublished",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			if tt.prepare != nil {
				tt.prepare(f)
			}

			_, err := f.usecase().Unpublish(t.Context(), UnpublishPublicationInput{ProjectID: tt.projectID(f)})

			want := tt.wantErr
			if tt.wantState != "" {
				want = &StateConflictError{CurrentState: tt.wantState}
			}

			checkStateErr(t, err, want)

			if f.publications.saved != 0 || len(f.requests.requests) != 0 || f.publisher.count != 0 {
				t.Errorf(
					"記録を変えた: 保存 %d・依頼 %d・起こした %d",
					f.publications.saved,
					len(f.requests.requests),
					f.publisher.count,
				)
			}
		})
	}
}

// withPublicationState は、上げ済みの動画を載せて公開した後に、state・run になった公開を作る。
func withPublicationState(f *publishFixture, state publication.State, run publication.RunID) *publication.Publication {
	return publication.Reconstruct(publication.Record{
		ProjectID: f.project.ID(), State: state, Scope: publication.ScopeAll, Viewer: publication.ViewerLink,
		Slug: "abcdefghijkl", RunID: run, MapRevision: 3, LastReflectedAt: publishNow,
	})
}

// addGoneAndHiddenUploads は、動画の行が消えた限定公開のアップロードと、非公開にしたアップロードを足す。
func (f *publishFixture) addGoneAndHiddenUploads() {
	for _, r := range []youtubeupload.Record{
		{ID: "gone00000001", VideoID: video.NewID(), Privacy: youtubeupload.PrivacyUnlisted, Current: true},
		{ID: "hidden000001", VideoID: f.uploaded.ID(), Privacy: youtubeupload.PrivacyPrivate},
	} {
		r.ProjectID, r.ContentRevision, r.UploadedAt = f.project.ID(), 1, publishNow
		f.uploads.uploads = append(f.uploads.uploads, youtubeupload.Reconstruct(r))
	}
}

// addHide は、run の、YouTube の動画 id を非公開にする依頼を state で足す。
func (f *publishFixture) addHide(run publication.RunID, id youtubeupload.ID, state request.State) *request.Request {
	r := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), Kind: request.KindYouTubeUpdate, State: state,
		YouTubeChange: request.YouTubeChange{YouTubeVideoID: id, Privacy: youtubeupload.PrivacyPrivate},
	})
	f.requests.requests = append(f.requests.requests, runRequest{request: r, run: run})

	return r
}

// checkUnpublishHides は、既にあった from 本より後に足した依頼が、want の YouTube の動画をこの順に非公開にする、run の待ちの依頼で、
// 待ちの最後（並び 8 から）にあり、動画の行があるものだけに動画の ID を付けたことを確かめる。
func checkUnpublishHides(t *testing.T, f *publishFixture, run publication.RunID, from int, want []youtubeupload.ID) {
	t.Helper()

	var hidden []youtubeupload.ID

	for i, rr := range f.requests.requests[from:] {
		r, c := rr.request, rr.request.YouTubeChange()
		wantVideo := video.ID("")

		switch c.YouTubeVideoID {
		case "uploaded0001":
			wantVideo = f.uploaded.ID()
		case "uploaded0002":
			wantVideo = f.ready.ID()
		}

		if !c.Hides() || rr.run != run || r.State() != request.StateWaiting || r.QueuePosition() != int64(8+i) ||
			r.VideoID() != wantVideo {
			t.Errorf("依頼 = %+v（run %s・並び %d・動画 %s）, want 非公開にする・run %s・並び %d・動画 %q",
				c, rr.run, r.QueuePosition(), r.VideoID(), run, 8+i, wantVideo)
		}

		hidden = append(hidden, c.YouTubeVideoID)
	}

	if !slices.Equal(hidden, want) {
		t.Errorf("非公開にした = %v, want %v", hidden, want)
	}
}

// settledCounts は、公開をやめる前からあった依頼 before のうち、取り消した数と、新しい run の依頼 inRun に移した数を返す。
func settledCounts(before []runRequest, inRun []*request.Request) (int, int) {
	canceled, adopted := 0, 0

	for _, rr := range before {
		switch {
		case rr.request.State() == request.StateCanceled:
			canceled++
		case slices.Contains(inRun, rr.request):
			adopted++
		}
	}

	return canceled, adopted
}

// checkUnpublishWoken は、作成の処理役と公開の処理役を1回ずつ起こし、公開と作成キューが変わったことを1回ずつ知らせたことを確かめる。
func checkUnpublishWoken(t *testing.T, f *publishFixture) {
	t.Helper()

	if f.queue.count() != 1 || f.publisher.count != 1 || len(f.notifier.changed) != 1 ||
		f.notifier.queueChangedCount() != 1 {
		t.Errorf("起こした回数 = 処理役 %d・公開の処理役 %d・知らせ %d・キューの知らせ %d, want 1・1・1・1",
			f.queue.count(), f.publisher.count, len(f.notifier.changed), f.notifier.queueChangedCount())
	}
}
