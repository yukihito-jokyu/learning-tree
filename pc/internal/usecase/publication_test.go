package usecase

import (
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

var publishNow = time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)

func TestPublicationUsecase_Publish(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()

	out, err := f.usecase().Publish(t.Context(), PublishPublicationInput{
		ProjectID: f.project.ID().String(), Scope: "all", Viewer: "passphrase",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 上げていない完了の動画にだけ依頼を作り、作成中と上げ済みの動画には作らない
	if out.RequestCount != 1 || len(f.requests.requests) != 1 {
		t.Fatalf("RequestCount = %d（依頼 %d 本）, want 1", out.RequestCount, len(f.requests.requests))
	}

	rr := f.requests.requests[0]
	if rr.request.VideoID() != f.ready.ID() || rr.request.Kind() != request.KindYouTubeUpload ||
		rr.request.QueuePosition() != 8 || rr.run.String() != out.RunID {
		t.Errorf("依頼 = %+v（run %s）, want 上げていない動画・YouTube に上げる・並び 8・run %s", rr.request, rr.run, out.RunID)
	}

	pub := f.publications.find(f.project.ID())
	if pub == nil || pub.State() != publication.StatePreparing || pub.RunID().String() != out.RunID {
		t.Fatalf("保存した公開 = %+v, want 準備中で run %s", pub, out.RunID)
	}

	if phrase, ok := pub.Passphrase(); out.Passphrase == "" || !ok || !phrase.Matches(out.Passphrase) {
		t.Errorf("合言葉 %q が保存したハッシュと合わない", out.Passphrase)
	}

	if f.queue.count() != 1 || f.publisher.count != 1 || len(f.notifier.changed) != 1 {
		t.Errorf("起こした回数 = 処理役 %d・公開の処理役 %d・知らせ %d, want 1・1・1",
			f.queue.count(), f.publisher.count, len(f.notifier.changed))
	}
}

func TestPublicationUsecase_PublishRejected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      func(f *publishFixture) PublishPublicationInput
		prepare func(f *publishFixture)
		wantErr error
		// wantState は STATE_CONFLICT の今の状態
		wantState string
	}{
		{
			name: "範囲の値が違えば ErrInvalidScope",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: f.project.ID().String(), Scope: "x", Viewer: "link"}
			},
			wantErr: publication.ErrInvalidScope,
		},
		{
			name: "選んだ元の動画が無ければ ErrInvalidRootVideoIDs",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: f.project.ID().String(), Scope: "selected", Viewer: "link"}
			},
			wantErr: publication.ErrInvalidRootVideoIDs,
		},
		{
			name: "選んだ元の動画がこのプロジェクトに無ければ ErrInvalidRootVideoIDs",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{
					ProjectID: f.project.ID().String(), Scope: "selected", Viewer: "link",
					RootVideoIDs: []string{video.NewID().String()},
				}
			},
			wantErr: publication.ErrInvalidRootVideoIDs,
		},
		{
			name: "範囲の誤りと YouTube の許可が無いのが同時なら、先の範囲で断る",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: f.project.ID().String(), Scope: "x", Viewer: "link"}
			},
			prepare: func(f *publishFixture) { f.credentials.accountErr = youtubeaccount.ErrNotFound },
			wantErr: publication.ErrInvalidScope,
		},
		{
			name: "YouTube のアカウントの許可が無ければ ErrYouTubeNotConnected",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link"}
			},
			prepare: func(f *publishFixture) { f.credentials.accountErr = youtubeaccount.ErrNotFound },
			wantErr: ErrYouTubeNotConnected,
		},
		{
			name: "無いプロジェクトなら ErrNotFound",
			in: func(*publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: project.NewID().String(), Scope: "all", Viewer: "link"}
			},
			wantErr: project.ErrNotFound,
		},
		{
			name: "準備中で取り消した依頼が無ければ STATE_CONFLICT",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link"}
			},
			prepare: func(f *publishFixture) {
				f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}
			},
			wantState: "preparing",
		},
		{
			name: "公開をやめているなら STATE_CONFLICT",
			in: func(f *publishFixture) PublishPublicationInput {
				return PublishPublicationInput{ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link"}
			},
			prepare: func(f *publishFixture) {
				f.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
					ProjectID: f.project.ID(), State: publication.StateStopping, Scope: publication.ScopeAll,
					Viewer: publication.ViewerLink, Slug: "abcdefghijkl",
				})}
			},
			wantState: "stopping",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			if tt.prepare != nil {
				tt.prepare(f)
			}

			_, err := f.usecase().Publish(t.Context(), tt.in(f))

			want := tt.wantErr
			if tt.wantState != "" {
				want = &StateConflictError{CurrentState: tt.wantState}
			}

			checkStateErr(t, err, want)

			if len(f.requests.requests) != 0 || f.publications.saved != 0 {
				t.Errorf("断ったのに記録を変えた（依頼 %d 本・保存 %d 回）", len(f.requests.requests), f.publications.saved)
			}
		})
	}
}

// TestPublicationUsecase_PublishRerun は、準備中で取り消した依頼があるとき、新しい run で足りない依頼だけを作り直し、
// 前の run の続きの依頼を新しい run に移すことを確かめる（設計書の「公開する・反映する」の許可状態）。
func TestPublicationUsecase_PublishRerun(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	other := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: f.project.ID(), Title: "map", State: video.StateReady, ContentRevision: 1,
	})
	f.videos.videos = append(f.videos.videos, other)
	f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}

	canceled := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(), Kind: request.KindYouTubeUpload,
		State: request.StateCanceled,
	})
	failed := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: other.ID(), Kind: request.KindYouTubeUpload,
		State: request.StateFailed,
	})
	f.requests.requests = []runRequest{{request: canceled, run: "run-1"}, {request: failed, run: "run-1"}}

	out, err := f.usecase().Publish(t.Context(), PublishPublicationInput{
		ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link",
	})
	if err != nil {
		t.Fatal(err)
	}

	if out.RunID == "run-1" || out.RequestCount != 1 || out.Passphrase != "" {
		t.Fatalf("Publish = %+v, want 新しい run・依頼1本・合言葉なし", out)
	}

	// 取り消した動画には新しい依頼を作り、失敗の依頼は新しい run に移す
	runs := map[video.ID]publication.RunID{}

	for _, rr := range f.requests.requests {
		if rr.request.State() != request.StateCanceled {
			runs[rr.request.VideoID()] = rr.run
		}
	}

	if runs[f.ready.ID()].String() != out.RunID || runs[other.ID()].String() != out.RunID {
		t.Errorf("新しい run の依頼 = %v, want 2本とも %s", runs, out.RunID)
	}

	if pub := f.publications.find(f.project.ID()); pub.State() != publication.StatePreparing {
		t.Errorf("状態 = %s, want 準備中のまま", pub.State())
	}
}

// TestPublicationUsecase_PublishInProgressSettings は、準備中に範囲・見られる人・合言葉を変えて送ると、取り消した依頼が
// あっても始め直さずに STATE_CONFLICT で断り、記録も依頼も変えないことを確かめる（入力を黙って捨てない。PR #253 の見直しの指摘）。
func TestPublicationUsecase_PublishInProgressSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   PublishPublicationInput
	}{
		{name: "範囲を変える", in: PublishPublicationInput{Scope: "selected", Viewer: "link"}},
		{name: "見られる人を変える", in: PublishPublicationInput{Scope: "all", Viewer: "passphrase"}},
		{name: "合言葉を作り直す", in: PublishPublicationInput{Scope: "all", Viewer: "link", RenewPassphrase: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.publications.pubs = []*publication.Publication{inProgress(f.project.ID(), "run-1")}
			canceled := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(), Kind: request.KindYouTubeUpload,
				State: request.StateCanceled,
			})
			f.requests.requests = []runRequest{{request: canceled, run: "run-1"}}

			in := tt.in
			in.ProjectID = f.project.ID().String()

			if in.Scope == "selected" {
				in.RootVideoIDs = []string{f.ready.ID().String()}
			}

			_, err := f.usecase().Publish(t.Context(), in)

			checkStateErr(t, err, &StateConflictError{CurrentState: "preparing"})

			pub := f.publications.find(f.project.ID())
			if pub.RunID() != "run-1" || pub.Scope() != publication.ScopeAll {
				t.Errorf("公開 = run %s・範囲 %s, want run-1・all のまま", pub.RunID(), pub.Scope())
			}

			if len(f.requests.requests) != 1 {
				t.Errorf("依頼 = %d本, want 1本のまま", len(f.requests.requests))
			}
		})
	}
}

// TestPublicationUsecase_PublishNarrowedScope は、範囲を狭めて反映すると、狭めた範囲の外の動画の続きの依頼（失敗）を新しい run に
// 移さず、新しい run が範囲の外の失敗で止まらないことを確かめる（PR #253 の見直しの指摘）。
func TestPublicationUsecase_PublishNarrowedScope(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	f.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
		ProjectID: f.project.ID(), State: publication.StatePublished, Scope: publication.ScopeAll,
		Viewer: publication.ViewerLink, Slug: "abcdefghijkl", MapRevision: 1,
	})}
	inside := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(), Kind: request.KindYouTubeUpload,
		State: request.StateFailed,
	})
	outside := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.uploaded.ID(), Kind: request.KindYouTubeUpload,
		State: request.StateFailed,
	})
	f.requests.requests = []runRequest{{request: inside, run: "run-0"}, {request: outside, run: "run-0"}}

	out, err := f.usecase().Publish(t.Context(), PublishPublicationInput{
		ProjectID: f.project.ID().String(), Scope: "selected", RootVideoIDs: []string{f.ready.ID().String()},
		Viewer: "link",
	})
	if err != nil {
		t.Fatal(err)
	}

	runs := map[video.ID]publication.RunID{}
	for _, rr := range f.requests.requests {
		runs[rr.request.VideoID()] = rr.run
	}

	if runs[f.ready.ID()].String() != out.RunID || runs[f.uploaded.ID()] != "run-0" {
		t.Errorf("依頼の run = %v, want 範囲の中だけ %s・範囲の外は run-0 のまま", runs, out.RunID)
	}
}

func inProgress(id project.ID, run publication.RunID) *publication.Publication {
	return publication.Reconstruct(publication.Record{
		ProjectID: id, State: publication.StatePreparing, Scope: publication.ScopeAll,
		Viewer: publication.ViewerLink, Slug: "abcdefghijkl", RunID: run,
	})
}

// publishFixture は、完了の動画2本（1本は今の版を上げ済み）と作成中の動画1本があるプロジェクト（設計書の確認 C020 に近い形）。
type publishFixture struct {
	project      *project.Project
	ready        *video.Video // まだ上げていない完了の動画
	uploaded     *video.Video // 今の版を限定公開で上げ済みの完了の動画
	publications *fakePublicationRepository
	requests     *fakePublishRequests
	videos       *fakeVideoRepository
	uploads      *fakeYouTubeUploadRepository
	credentials  *fakeCredentialStore
	queue        *fakeQueueWaker
	publisher    *fakePublicationWaker
	notifier     *fakePublicationNotifier
}

func newPublishFixture() *publishFixture {
	p := reconstructProject(project.NewID(), "Go", publishNow, publishNow)
	ready := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "chan", State: video.StateReady, ContentRevision: 1,
		DurationMs: 60_000,
	})
	uploaded := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "select", State: video.StateReady, ContentRevision: 2,
		DurationMs: 30_000,
	})
	making := video.Reconstruct(
		video.Record{ID: video.NewID(), ProjectID: p.ID(), Title: "ctx", State: video.StateMaking},
	)

	return &publishFixture{
		project:      p,
		ready:        ready,
		uploaded:     uploaded,
		publications: &fakePublicationRepository{},
		requests:     &fakePublishRequests{maxPosition: 7},
		videos:       &fakeVideoRepository{videos: []*video.Video{ready, uploaded, making}},
		uploads: &fakeYouTubeUploadRepository{uploads: []*youtubeupload.YouTubeUpload{
			youtubeupload.Reconstruct(youtubeupload.Record{
				ID: "uploaded0001", VideoID: uploaded.ID(), ProjectID: p.ID(), ContentRevision: 2,
				Privacy: youtubeupload.PrivacyUnlisted, Current: true, UploadedAt: publishNow,
			}),
		}},
		credentials: &fakeCredentialStore{account: youtubeaccount.Reconstruct("refresh", "UC1", "学習")},
		queue:       &fakeQueueWaker{},
		publisher:   &fakePublicationWaker{},
		notifier:    &fakePublicationNotifier{},
	}
}

func (f *publishFixture) usecase() *PublicationUsecase {
	uc := NewPublicationUsecase(
		PublicationRecords{
			Publications: f.publications,
			Requests:     f.requests,
			Projects:     &fakeProjectRepository{projects: []*project.Project{f.project}},
			Videos:       f.videos,
			Uploads:      f.uploads,
		},
		PublicationClients{
			YouTube:   f.credentials,
			Relay:     &fakeRelayCredentials{current: testRelayCredential},
			Queue:     f.queue,
			Publisher: f.publisher,
			Notifier:  f.notifier,
		},
		fakeTxManager{},
	)
	uc.now = func() time.Time { return publishNow }

	return uc
}

// addRunRequests は、上げていない動画を YouTube に上げる、run の依頼を states の状態で足す。
func (f *publishFixture) addRunRequests(run publication.RunID, states []request.State) {
	for _, s := range states {
		f.requests.requests = append(f.requests.requests, runRequest{
			request: request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(),
				Kind: request.KindYouTubeUpload, State: s,
			}),
			run: run,
		})
	}
}
