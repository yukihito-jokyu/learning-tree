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

// TestPublicationUsecase_PublishYouTubeUpdates は、今の内容の版を上げ済みの動画には上げ直さず、非公開なら限定公開に戻す依頼を、
// 題だけを変えたなら題を変える依頼を、run の依頼として入れることを確かめる（公開の設計の「公開する・反映する・公開をやめる」の
// 3・7、確かめ方 C022・C055）。
func TestPublicationUsecase_PublishYouTubeUpdates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// privacy は上げ済みの動画の今のアップロードの公開の設定、published は最後に反映した題（空なら反映していない）、
		// sent は YouTube に送った題、title は上げ済みの動画の今の題、hiding は run の外の非公開にする依頼の状態（空なら無い）
		privacy   youtubeupload.Privacy
		published string
		sent      string
		title     string
		hiding    request.State
		// wantChange は上げ済みの動画への依頼で送る値（ゼロなら依頼を入れない）、wantHiding は非公開にする依頼の後の状態
		wantChange request.YouTubeChange
		wantHiding request.State
	}{
		{
			name: "公開をやめて非公開になった動画は、上げ直さずに限定公開に戻し、今の題もそろえる", privacy: "private",
			title: "select",
			wantChange: request.YouTubeChange{
				YouTubeVideoID: "uploaded0001", Privacy: youtubeupload.PrivacyUnlisted, Title: "select",
			},
		},
		{
			name: "題だけを変えた動画は、YouTube の題を変える（「<」と「>」は全角にする）", privacy: "unlisted",
			published: "select", sent: "select", title: "chan<- と <-ch",
			wantChange: request.YouTubeChange{YouTubeVideoID: "uploaded0001", Title: "chan＜- と ＜-ch"},
		},
		{
			name:    "題も設定も変わらない動画には依頼を入れない（送った題は「<」と「>」を全角にしたもの）",
			privacy: "unlisted", published: "chan＜- と ＜-ch", sent: "chan＜- と ＜-ch", title: "chan<- と <-ch",
		},
		{
			name:    "反映した題でなく YouTube に送った題と比べる（反映の前に題を変えた・まだ反映していない）",
			privacy: "unlisted", sent: "select", title: "ctx",
			wantChange: request.YouTubeChange{YouTubeVideoID: "uploaded0001", Title: "ctx"},
		},
		{
			name:    "非公開にする依頼が待っている動画を範囲に戻したら、その依頼を取り消し、限定公開のままにする",
			privacy: "unlisted", published: "select", title: "select",
			hiding: request.StateWaiting, wantHiding: request.StateCanceled,
		},
		{
			name: "非公開にする依頼が失敗のままなら取り消す（後から「もう一度」して隠さないように）", privacy: "unlisted",
			published: "select", title: "select", hiding: request.StateFailed, wantHiding: request.StateCanceled,
		},
		{
			name: "非公開にする依頼が作成中なら取り消せないので、その後で限定公開に戻す", privacy: "unlisted",
			published: "select", title: "select", hiding: request.StateRunning, wantHiding: request.StateRunning,
			wantChange: request.YouTubeChange{
				YouTubeVideoID: "uploaded0001", Privacy: youtubeupload.PrivacyUnlisted, Title: "select",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.prepareUploaded(tt.privacy, tt.published, tt.title, tt.hiding)

			f.uploads.uploads[0] = withTitle(f.uploads.uploads[0], tt.sent)

			out, err := f.usecase().Publish(t.Context(), PublishPublicationInput{
				ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link",
			})
			if err != nil {
				t.Fatal(err)
			}

			checkUploadedUpdate(t, f, out, tt.wantChange)

			for _, rr := range f.requests.requests {
				if rr.request.YouTubeChange().Hides() && rr.request.State() != tt.wantHiding {
					t.Errorf("非公開にする依頼の状態 = %s, want %s", rr.request.State(), tt.wantHiding)
				}
			}
		})
	}
}

// TestPublicationUsecase_PublishAdoptsUpdates は、前の run の失敗した設定を変える依頼を新しい run に移し、同じ動画に依頼を
// 作り直さないことを確かめる（古い依頼を後から「もう一度」して新しい題を古い題で上書きしないため。見直しの指摘1）。
func TestPublicationUsecase_PublishAdoptsUpdates(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	f.prepareUploaded(youtubeupload.PrivacyUnlisted, "A", "C", "")

	old := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.uploaded.ID(), Kind: request.KindYouTubeUpdate,
		State: request.StateFailed, QueuePosition: 5,
		YouTubeChange: request.YouTubeChange{YouTubeVideoID: "uploaded0001", Title: "B"},
	})
	f.requests.requests = append(f.requests.requests, runRequest{request: old, run: "run-0"})

	out, err := f.usecase().Publish(t.Context(), PublishPublicationInput{
		ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link",
	})
	if err != nil {
		t.Fatal(err)
	}

	var uploaded []runRequest

	for _, rr := range f.requests.requests {
		if rr.request.VideoID() == f.uploaded.ID() {
			uploaded = append(uploaded, rr)
		}
	}

	if len(uploaded) != 1 || uploaded[0].request.ID() != old.ID() || uploaded[0].run.String() != out.RunID ||
		out.RequestCount != 1 {
		t.Errorf("上げ済みの動画の依頼 = %+v（RequestCount %d）, want 前の依頼だけを run %s に移す・作るのは1本",
			uploaded, out.RequestCount, out.RunID)
	}
}

// TestPublicationUsecase_List は、公開の設定がまだ無いプロジェクトにも、Web公開の管理を開いたときに公開の設定の行と slug を作り、
// 公開する前から同じ公開リンクを返すことを確かめる（初めて公開する確かめの画面にリンクの行を出すため。見直しの指摘5）。
func TestPublicationUsecase_List(t *testing.T) {
	t.Parallel()

	f := newPublishFixture()
	uc := f.usecase()

	first, err := uc.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	pub := f.publications.find(f.project.ID())
	if pub == nil || pub.State() != publication.StateUnpublished {
		t.Fatalf("公開の設定 = %+v, want 公開していない行を作る", pub)
	}

	want := testRelayCredential.RelayURL() + pub.Slug().PagePath()
	if len(first.Items) != 1 || first.Items[0].PageURL != want || first.Items[0].State != "unpublished" {
		t.Fatalf("一覧 = %+v, want 公開していない・公開リンク %s", first.Items, want)
	}

	second, err := uc.List(t.Context())
	if err != nil || second.Items[0].PageURL != want || len(f.publications.pubs) != 1 {
		t.Errorf("2回目の一覧 = %+v, %v（行 %d）, want 同じ公開リンク・行は1つ", second, err, len(f.publications.pubs))
	}

	// 一覧で作った行に公開すると、行を足さずに同じ slug のまま準備中にする（確かめの画面のリンクと同じページになる）
	_, err = uc.Publish(t.Context(), PublishPublicationInput{
		ProjectID: f.project.ID().String(), Scope: "all", Viewer: "link",
	})
	if err != nil {
		t.Fatal(err)
	}

	got := f.publications.find(f.project.ID())
	if len(f.publications.pubs) != 1 || got.Slug() != pub.Slug() || got.State() != publication.StatePreparing {
		t.Errorf("公開した後 = %+v（行 %d）, want 同じ slug で準備中・行は1つ", got, len(f.publications.pubs))
	}
}

// TestPublicationUsecase_ListStopStalled は、公開をやめている公開の run に、取り消しか失敗の依頼（非公開にする依頼か、移した
// 上げる依頼）があるときだけ、公開をやめるのが止まっていると返すことを確かめる（「公開をやめる」でやり直せるときだけ出すため。
// 人が決めた（2026-12-09、PR #257 の質問で答えた））。
func TestPublicationUsecase_ListStopStalled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		state  publication.State
		hide   request.State   // run-2 の非公開にする依頼の状態
		upload []request.State // run-2 に移した上げる依頼の状態
		want   bool
	}{
		{name: "非公開にする依頼が待ち", state: publication.StateStopping, hide: request.StateWaiting},
		{name: "非公開にする依頼が完了", state: publication.StateStopping, hide: request.StateDone},
		{name: "非公開にする依頼が失敗", state: publication.StateStopping, hide: request.StateFailed, want: true},
		{name: "非公開にする依頼が取り消し", state: publication.StateStopping, hide: request.StateCanceled, want: true},
		{
			name: "移した上げる依頼が取り消し", state: publication.StateStopping, hide: request.StateWaiting,
			upload: []request.State{request.StateCanceled}, want: true,
		},
		{name: "準備中なら止まっているとしない", state: publication.StatePreparing, hide: request.StateFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.publications.pubs = []*publication.Publication{withPublicationState(f, tt.state, "run-2")}
			f.addHide("run-2", "uploaded0001", tt.hide)
			f.addRunRequests("run-2", tt.upload)

			out, err := f.usecase().List(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			if out.Items[0].StopStalled != tt.want {
				t.Errorf("StopStalled = %v, want %v", out.Items[0].StopStalled, tt.want)
			}
		})
	}
}

// TestPendingCount は、範囲に入る動画のうち、最後に反映した一覧に無いか、反映したときと内容の版か題が違う本数を数え、題は YouTube に
// 送った形（「<」と「>」を全角にしたもの）で比べることを確かめる。
func TestPendingCount(t *testing.T) {
	t.Parallel()

	same := video.Reconstruct(video.Record{ID: video.NewID(), Title: "chan<- と <-ch", ContentRevision: 2})
	retitled := video.Reconstruct(video.Record{ID: video.NewID(), Title: "ctx", ContentRevision: 1})
	fixed := video.Reconstruct(video.Record{ID: video.NewID(), Title: "select", ContentRevision: 3})
	added := video.Reconstruct(video.Record{ID: video.NewID(), Title: "new", ContentRevision: 1})
	published := []publication.PublishedVideo{
		{VideoID: same.ID(), Title: "chan＜- と ＜-ch", ContentRevision: 2},
		{VideoID: retitled.ID(), Title: "context", ContentRevision: 1},
		{VideoID: fixed.ID(), Title: "select", ContentRevision: 2},
	}

	tests := []struct {
		name    string
		targets []*video.Video
		want    int
	}{
		{name: "題を全角にした形で同じなら数えない", targets: []*video.Video{same}, want: 0},
		{name: "題・内容の版が違うか、載っていなければ数える", targets: []*video.Video{same, retitled, fixed, added}, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := pendingCount(tt.targets, published); got != tt.want {
				t.Errorf("pendingCount() = %d, want %d", got, tt.want)
			}
		})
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

// prepareUploaded は、上げ済みの動画の今のアップロードを privacy にし、題を title に変える。published が空でなければ、その題で
// 公開中にして最後に反映した一覧に載せる。hiding が空でなければ、そのアップロードを非公開にする hiding の状態の依頼を run の外に置く。
func (f *publishFixture) prepareUploaded(
	privacy youtubeupload.Privacy, published, title string, hiding request.State,
) {
	f.uploaded = video.Reconstruct(video.Record{
		ID: f.uploaded.ID(), ProjectID: f.project.ID(), Title: title, State: video.StateReady, ContentRevision: 2,
		DurationMs: 30_000,
	})
	f.videos.videos[1] = f.uploaded
	f.uploads.uploads[0] = youtubeupload.Reconstruct(youtubeupload.Record{
		ID: "uploaded0001", VideoID: f.uploaded.ID(), ProjectID: f.project.ID(), ContentRevision: 2,
		Privacy: privacy, Current: true, UploadedAt: publishNow,
	})

	if published != "" {
		f.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
			ProjectID: f.project.ID(), State: publication.StatePublished, Scope: publication.ScopeAll,
			Viewer: publication.ViewerLink, Slug: "abcdefghijkl", MapRevision: 1,
		})}
		f.publications.published = map[project.ID][]publication.PublishedVideo{f.project.ID(): {{
			VideoID: f.uploaded.ID(), YouTubeVideoID: "uploaded0001", Title: published, ContentRevision: 2,
			ReflectedAt: publishNow,
		}}}
	}

	if hiding == "" {
		return
	}

	hide := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.uploaded.ID(), Kind: request.KindYouTubeUpdate,
		State: hiding, QueuePosition: 7,
		YouTubeChange: request.YouTubeChange{YouTubeVideoID: "uploaded0001", Privacy: youtubeupload.PrivacyPrivate},
	})
	f.requests.requests = append(f.requests.requests, runRequest{request: hide})
}

// checkUploadedUpdate は、公開の処理 out の run で、上げ済みの動画に want を送る設定を変える依頼を待ちの最後に1本だけ入れたこと
// （want がゼロなら入れなかったこと）と、上げていない動画の YouTube に上げる依頼と合わせた本数を返したことを確かめる。
func checkUploadedUpdate(t *testing.T, f *publishFixture, out *PublishPublicationOutput, want request.YouTubeChange) {
	t.Helper()

	var got []*request.Request

	for _, rr := range f.requests.requests {
		if rr.request.VideoID() == f.uploaded.ID() && rr.run.String() == out.RunID {
			got = append(got, rr.request)
		}
	}

	wantCount := 0
	if want != (request.YouTubeChange{}) {
		wantCount = 1
	}

	if len(got) != wantCount || out.RequestCount != 1+wantCount {
		t.Fatalf("上げ済みの動画の依頼 = %d 本（RequestCount %d）, want %d 本", len(got), out.RequestCount, wantCount)
	}

	if wantCount == 0 {
		return
	}

	if r := got[0]; r.Kind() != request.KindYouTubeUpdate || r.YouTubeChange() != want || r.QueuePosition() <= 8 {
		t.Errorf("依頼 = %s %+v（並び %d）, want YouTube の設定を変える %+v・待ちの最後",
			r.Kind(), r.YouTubeChange(), r.QueuePosition(), want)
	}
}

// withTitle は、u の YouTube に送った題を title にした写しを返す（空なら記録していない）。
func withTitle(u *youtubeupload.YouTubeUpload, title string) *youtubeupload.YouTubeUpload {
	rec := youtubeUploadRecord(u)
	rec.Title = title

	return youtubeupload.Reconstruct(rec)
}
