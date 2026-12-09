package usecase

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const (
	savedURL = "https://upload.example/saved"
	newURL   = "https://upload.example/new"
)

// uploadCase は、TestQueueWorker_drain_youtubeUpload の1つの場合。
type uploadCase struct {
	name string
	// mp4Revision は動画の最後に MP4 を書き出したときの内容の版（今の内容の版は 3）。0 はまだ書き出していない
	mp4Revision int64
	// noMP4 は、MP4 のファイルが無い（学習者が消した）
	noMP4 bool
	// voice は、動画を作った声（videos.voice）。空なら記録していない古い動画で、プロジェクトの声（voicevox:8）で代える
	voice string
	// wantDescription は、送った説明文（空なら「線形代数」と春日部つむぎの表記）
	wantDescription string
	// saved は、前に失敗したときに場所 savedURL へ送っていた MP4。nil なら場所を記録していない
	saved   *request.UploadFile
	prepare func(run *workerRun)
	// cancelAtSend は、送信の答えが返る前に依頼を取り消す
	cancelAtSend bool

	wantState   request.State
	wantSummary string
	wantURL     string
	// wantRows は youtube_uploads の行（「ID:今の行か:上げた内容の版」）
	wantRows []string
	// wantRenders は MP4 の書き出しの命令を呼んだ回数、wantStarts は新しく送信を始めた回数
	wantRenders int
	wantStarts  int
	// wantQueries は、本体を送らずに届き終えたかを問い合わせた場所。wantSavedRev は、記録が残る場所の MP4 の版（0 なら 3）
	wantQueries  []string
	wantSavedRev int64
}

// mp4At は、置いてある MP4 を最後に書いた時刻。描き直すと workerNow になる。
var mp4At = workerNow.Add(-24 * time.Hour)

func TestQueueWorker_drain_youtubeUpload(t *testing.T) {
	t.Parallel()

	done := []fakeSend{{id: "dQw4w9WgXcQ"}}
	sendDone := func(run *workerRun) { run.youtube.sends = done }

	tests := []uploadCase{
		{
			name:        "MP4 が今の版なら書き出さずに送信を始め、場所を記録してから送り、上げた行を記録して完了にする",
			mp4Revision: 3, prepare: sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
		},
		{
			name:    "MP4 が古ければ先に書き出してから上げる",
			prepare: sendDone, wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantRenders: 1, wantStarts: 1,
		},
		{
			name:        "版が今の版でも MP4 のファイルが無ければ描き直してから上げる",
			mp4Revision: 3, noMP4: true, prepare: sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantRenders: 1, wantStarts: 1,
		},
		{
			name:        "記録した場所が今の MP4 と同じなら続きから送り、新しく始めない（終わっていたときも同じ）",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 3, Size: 10, ModifiedAt: mp4At},
			prepare:   sendDone,
			wantState: request.StateDone, wantURL: savedURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
		},
		{
			name:        "同じ版で描き直して大きさが同じでも、時刻が違えば前の場所を使わずに新しく始める",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 3, Size: 10, ModifiedAt: mp4At.Add(-time.Hour)},
			prepare:   sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantStarts: 1, wantQueries: []string{savedURL},
		},
		{
			name:        "同じ版でも大きさが違えば前の場所を使わずに新しく始める",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 3, Size: 9, ModifiedAt: mp4At},
			prepare:   sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantStarts: 1, wantQueries: []string{savedURL},
		},
		{
			name:        "捨てる場所で送信が終わっていたら、その動画を前の版で記録してから新しく上げる",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 2, Size: 10, ModifiedAt: mp4At.Add(-time.Hour)},
			prepare: func(run *workerRun) {
				run.youtube.sends = done
				run.youtube.statusID = "prevVideo01"
			},
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"prevVideo01:0:2", "dQw4w9WgXcQ:1:3"},
			wantStarts: 1, wantQueries: []string{savedURL},
		},
		{
			name:        "同じ版で描き直した後に捨てる場所で送信が終わっていたら、その動画を上げた結果にして新しく上げない",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 3, Size: 10, ModifiedAt: mp4At.Add(-time.Hour)},
			prepare: func(run *workerRun) {
				run.youtube.sends = done
				run.youtube.statusID = "dQw4w9WgXcQ"
			},
			wantState: request.StateDone, wantURL: savedURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantQueries: []string{savedURL},
		},
		{
			name:        "捨てる場所がもう失効していれば、記録せずに新しく始める",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 2, Size: 10, ModifiedAt: mp4At.Add(-time.Hour)},
			prepare: func(run *workerRun) {
				run.youtube.sends = done
				run.youtube.statusErr = ErrYouTubeUploadExpired
			},
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantStarts: 1, wantQueries: []string{savedURL},
		},
		{
			name:        "捨てる場所に問い合わせられなければ、新しく始めずに失敗にする（2本上げないため）",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 2, Size: 10, ModifiedAt: mp4At.Add(-time.Hour)},
			prepare:   func(run *workerRun) { run.youtube.statusErr = ErrYouTubeResultUnknown },
			wantState: request.StateFailed, wantSummary: summaryYouTubeUnknown, wantURL: savedURL, wantSavedRev: 2,
			wantQueries: []string{savedURL},
		},
		{
			name:        "MP4 を書き出し直したら、前の場所を使わずに新しく始める",
			mp4Revision: 1, saved: &request.UploadFile{Revision: 1, Size: 10, ModifiedAt: mp4At.Add(-time.Hour)},
			prepare:   sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantRenders: 1, wantStarts: 1, wantQueries: []string{savedURL},
		},
		{
			name:        "記録した場所が失効していれば新しく始めて場所を記録し直す",
			mp4Revision: 3, saved: &request.UploadFile{Revision: 3, Size: 10, ModifiedAt: mp4At},
			prepare: func(run *workerRun) {
				run.youtube.sends = []fakeSend{{err: ErrYouTubeUploadExpired}, {id: "dQw4w9WgXcQ"}}
			},
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
		},
		{
			name:        "前に上げた行があれば、前の行は今の行でなくなる",
			mp4Revision: 3,
			prepare: func(run *workerRun) {
				run.youtube.sends = done
				run.uploads.uploads = []*youtubeupload.YouTubeUpload{mustUpload(t, "old", run.videos.videos[0], 1)}
			},
			wantState:  request.StateDone,
			wantURL:    newURL,
			wantRows:   []string{"old:0:1", "dQw4w9WgXcQ:1:3"},
			wantStarts: 1,
		},
		{
			name:        "アカウントをつないでいなければ、書き出さずに失敗にする",
			mp4Revision: 1,
			prepare:     func(run *workerRun) { run.credentials.account = nil },
			wantState:   request.StateFailed, wantSummary: summaryYouTubeNotConnected,
		},
		{
			name:        "許可が失効していれば失敗にし、つなぎ直すよう示す",
			mp4Revision: 3,
			prepare:     func(run *workerRun) { run.youtube.refreshErr = ErrYouTubeAuthRequired },
			wantState:   request.StateFailed, wantSummary: summaryYouTubeAuth,
		},
		{
			name:        "1日の上限なら失敗にし、場所は記録しない",
			mp4Revision: 3,
			prepare:     func(run *workerRun) { run.youtube.startErr = ErrYouTubeQuotaExceeded },
			wantState:   request.StateFailed, wantSummary: summaryYouTubeQuota, wantStarts: 1,
		},
		{
			name:        "題か説明文を受けなければ失敗にし、題を直すよう示す",
			mp4Revision: 3,
			prepare:     func(run *workerRun) { run.youtube.startErr = ErrYouTubeInvalidMetadata },
			wantState:   request.StateFailed, wantSummary: summaryYouTubeMetadata, wantStarts: 1,
		},
		{
			name:        "送った後に答えが届かなければ失敗にし、場所は残す（もう一度試すと確かめる）",
			mp4Revision: 3,
			prepare:     func(run *workerRun) { run.youtube.sends = []fakeSend{{err: ErrYouTubeResultUnknown}} },
			wantState:   request.StateFailed, wantSummary: summaryYouTubeUnknown, wantURL: newURL, wantStarts: 1,
		},
		{
			name:        "ほかの送れなかった理由は、理由を付けて失敗にする",
			mp4Revision: 3,
			prepare: func(run *workerRun) {
				run.youtube.sends = []fakeSend{{err: &YouTubeError{Reason: "upload: status 403"}}}
			},
			wantState: request.StateFailed, wantSummary: "YouTubeに送れない: usecase: youtube failed: upload: status 403",
			wantURL: newURL, wantStarts: 1,
		},
		{
			name:        "動画を作った声が VOICEVOX の別の話者なら、その話者の表記を付ける",
			mp4Revision: 3, voice: "voicevox:3", prepare: sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
			wantDescription: "線形代数\n\nVOICEVOX:ずんだもん",
		},
		{
			name:        "動画を作った声が VOICEVOX でなければ、プロジェクトの声が VOICEVOX でも表記を付けない",
			mp4Revision: 3, voice: "omnivoice:jp", prepare: sendDone,
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
			wantDescription: "線形代数",
		},
		{
			name:        "公開の設定と取り次ぎ役の資格情報があれば、説明文の2行目に公開ページの住所を入れる",
			mp4Revision: 3,
			prepare: func(run *workerRun) {
				sendDone(run)
				publishWith(run, testRelayCredential)
			},
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
			wantDescription: "線形代数\nhttps://study.example.com/p/abcdefghijkl\n\nVOICEVOX:春日部つむぎ",
		},
		{
			name:        "公開の設定があっても取り次ぎ役の資格情報が無ければ、住所を入れない",
			mp4Revision: 3,
			prepare: func(run *workerRun) {
				sendDone(run)
				publishWith(run, nil)
			},
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
		},
		{
			name:        "VOICEVOX ENGINE が答えなければ、描く前に失敗にする",
			mp4Revision: 1,
			prepare:     func(run *workerRun) { run.voicevox.err = errors.New("connection refused") },
			wantState:   request.StateFailed, wantSummary: summaryVoicevoxSpeaker,
		},
		{
			name:        "送信の間に取り消しても上げ終えていれば、取り消し済みにして上げた行は記録する",
			mp4Revision: 3, cancelAtSend: true, prepare: sendDone,
			wantState: request.StateCanceled, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
		},
		{
			name:        "本体の送信中に取り消したら場所に問い合わせ、届き終えていれば取り消し済みにして行を記録する",
			mp4Revision: 3, cancelAtSend: true,
			prepare: func(run *workerRun) {
				run.youtube.sends = []fakeSend{{err: ErrYouTubeCanceled}}
				run.youtube.statusID = "dQw4w9WgXcQ"
			},
			wantState: request.StateCanceled, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantStarts: 1, wantQueries: []string{newURL},
		},
		{
			name:        "本体の送信中に取り消して、まだ届き終えていなければ記録せずに取り消し済みにする",
			mp4Revision: 3, cancelAtSend: true,
			prepare:   func(run *workerRun) { run.youtube.sends = []fakeSend{{err: ErrYouTubeCanceled}} },
			wantState: request.StateCanceled, wantURL: newURL,
			wantStarts: 1, wantQueries: []string{newURL},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, r := newUploadRun(t, tt)

			run.w.drain(t.Context())

			tt.check(t, run, r)
		})
	}
}

// check は、依頼の状態と記録した場所、上げた行、書き出しと送信の回数、送った題と説明文を確かめる。
func (tt uploadCase) check(t *testing.T, run *workerRun, r *request.Request) {
	t.Helper()

	got := run.requests.get(r.ID())
	if got.State() != tt.wantState || got.ErrorSummary() != tt.wantSummary || got.Upload().URL != tt.wantURL {
		t.Fatalf("依頼 = %q %q %q, want %q %q %q",
			got.State(), got.ErrorSummary(), got.Upload().URL, tt.wantState, tt.wantSummary, tt.wantURL)
	}

	wantID := youtubeupload.ID("")
	if tt.wantState == request.StateDone {
		wantID = "dQw4w9WgXcQ"
	}

	wantRev := tt.wantSavedRev
	if wantRev == 0 {
		wantRev = 3
	}

	if tt.wantURL != "" && got.Upload().File.Revision != wantRev {
		t.Errorf("記録した場所の MP4 の版 = %d, want %d", got.Upload().File.Revision, wantRev)
	}

	tt.checkCalls(t, run)

	if got.Upload().YouTubeVideoID != wantID {
		t.Errorf("上げた ID = %q, want %q", got.Upload().YouTubeVideoID, wantID)
	}

	if rows := uploadRows(run.uploads); !slices.Equal(rows, tt.wantRows) {
		t.Errorf("youtube_uploads = %v, want %v", rows, tt.wantRows)
	}

	if tt.wantState == request.StateDone {
		checkSentTitle(t, run, wantID)
	}

	wantDesc := tt.wantDescription
	if wantDesc == "" {
		wantDesc = "線形代数\n\nVOICEVOX:春日部つむぎ"
	}

	for _, s := range run.youtube.started {
		title, desc := s.Metadata.Title(), s.Metadata.Description()

		if title != "chan＜- と ＜-ch" || desc != wantDesc ||
			!strings.HasSuffix(s.File, "/videos/v1/out/v1.mp4") {
			t.Errorf("始めた送信 = %q %q %s", title, desc, s.File)
		}
	}

	// 上げても動画の中身は変わらないので、画面の画像を撮るよう頼まない
	if wanted := run.images.list(); len(wanted) != 0 {
		t.Errorf("画面の画像を頼んだ = %v, want 頼まない", wanted)
	}
}

// checkCalls は、MP4 の書き出しと、新しく始めた送信と、届き終えたかの問い合わせの回数を確かめる。
func (tt uploadCase) checkCalls(t *testing.T, run *workerRun) {
	t.Helper()

	if n := len(run.commands.renders()); n != tt.wantRenders {
		t.Errorf("MP4 の書き出し = %d 回, want %d", n, tt.wantRenders)
	}

	if n := len(run.youtube.started); n != tt.wantStarts {
		t.Errorf("送信を始めた = %d 回, want %d", n, tt.wantStarts)
	}

	if !slices.Equal(run.youtube.queried, tt.wantQueries) {
		t.Errorf("問い合わせた場所 = %v, want %v", run.youtube.queried, tt.wantQueries)
	}
}

// 記録した場所を書けなければ、同じ動画を2本上げないよう本体を送らずに失敗にする。
func TestQueueWorker_drain_youtubeUploadParamsFailed(t *testing.T) {
	t.Parallel()

	run, r := newUploadRun(t, uploadCase{mp4Revision: 3})
	run.youtube.sends = []fakeSend{{id: "dQw4w9WgXcQ"}}
	run.w.records.Params = failingParams{}

	run.w.drain(t.Context())

	got := run.requests.get(r.ID())
	if got.State() != request.StateFailed || len(run.youtube.sent) != 0 {
		t.Fatalf("依頼 = %q %q、送った = %v, want 失敗で送らない", got.State(), got.ErrorSummary(), run.youtube.sent)
	}
}

// failingParams は、依頼の引数を書けない記録。
type failingParams struct{}

func (failingParams) UpdateParams(context.Context, *request.Request) error { return errVideoStore }

// 資格情報の保管を読めなければ、理由を付けて失敗にする（つないでいないこととは分ける）。
func TestQueueWorker_youtubeAccessToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		store       *fakeCredentialStore
		wantSummary string
	}{
		{name: "クライアントが無ければつないでいない", store: &fakeCredentialStore{}, wantSummary: summaryYouTubeNotConnected},
		{
			name:        "保管を読めなければ理由を付ける",
			store:       &fakeCredentialStore{findErr: errVideoStore},
			wantSummary: "資格情報の保管を読めない: " + errVideoStore.Error(),
		},
		{
			name: "クライアントがあってアカウントが無ければつないでいない",
			store: &fakeCredentialStore{
				client: youtubeaccount.ReconstructClient("id", "secret"), accountErr: youtubeaccount.ErrNotFound,
			},
			wantSummary: summaryYouTubeNotConnected,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, _ := newWorkerRun(t)
			run.w.clients.Credentials = tt.store

			_, o := run.w.youtubeAccessToken(t.Context())
			if o == nil || o.kind != outcomeFailed || o.summary != tt.wantSummary {
				t.Fatalf("youtubeAccessToken() = %+v, want 失敗 %q", o, tt.wantSummary)
			}
		})
	}
}

// newUploadRun は、今の内容の版が 3 の完了の動画と、それを YouTube に上げる待ちの依頼を置いた処理役を作る。
func newUploadRun(t *testing.T, tt uploadCase) (*workerRun, *request.Request) {
	t.Helper()

	run, _ := newWorkerRun(t)
	run.youtube.startURL = newURL

	record := video.Record{
		ID: video.NewID(), ProjectID: run.project.ID(), Title: "chan<- と <-ch", FolderName: "videos/v1",
		State: video.StateReady, DurationMs: 183000, ContentRevision: 3, CreatedAt: workerNow, UpdatedAt: workerNow,
		Voice: tt.voice,
	}
	if tt.mp4Revision > 0 {
		record.MP4Revision = &tt.mp4Revision
	}

	v := video.Reconstruct(record)

	r, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: 1}, workerNow)
	if err != nil {
		t.Fatal(err)
	}

	if tt.saved != nil {
		rec := recordOf(r)
		rec.Upload = request.Upload{URL: savedURL, File: *tt.saved}
		r = request.Reconstruct(rec)
	}

	// 置いてある MP4 は 10 バイトで mp4At に書いたもの。書き出しの命令は、同じ 10 バイトを workerNow に描き直す
	file := filepath.Join(run.project.FolderPath(), "videos", "v1", "out", "v1.mp4")
	if !tt.noMP4 {
		putFileStat(run.files, file, FileStat{Size: 10, ModifiedAt: mp4At})
	}

	run.commands.renderHook = func(context.Context) {
		putFileStat(run.files, file, FileStat{Size: 10, ModifiedAt: workerNow})
	}

	run.videos.videos = []*video.Video{v}
	run.requests.requests = []*request.Request{r}

	if tt.prepare != nil {
		tt.prepare(run)
	}

	if tt.cancelAtSend {
		run.youtube.sendHook = func() { cancelWhileRunning(t, run, r.ID()) }
	}

	return run, r
}

// uploadRows は、記録した行を「ID:今の行か（1か0）」の形で加えた順に返す。
func uploadRows(r *fakeYouTubeUploadRepository) []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	var out []string

	for _, u := range r.uploads {
		current := "0"
		if u.Current() {
			current = "1"
		}

		out = append(out, u.ID().String()+":"+current+":"+strconv.FormatInt(u.ContentRevision(), 10))
	}

	return out
}

// mustUpload は、動画 v の内容の版 revision を上げた行を作る。
func mustUpload(t *testing.T, id youtubeupload.ID, v *video.Video, revision int64) *youtubeupload.YouTubeUpload {
	t.Helper()

	u, err := youtubeupload.New(id, v.ID(), v.ProjectID(), revision, workerNow)
	if err != nil {
		t.Fatal(err)
	}

	return u
}

// publishWith は、プロジェクトの公開の設定（slug abcdefghijkl）と、取り次ぎ役の資格情報 cred（nil なら無い）を置く。
func publishWith(run *workerRun, cred *relaycredential.Credential) {
	run.publications.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
		ProjectID: run.project.ID(), State: publication.StatePreparing, Scope: publication.ScopeAll,
		Viewer: publication.ViewerLink, Slug: "abcdefghijkl", RunID: "run-1",
	})}
	run.relay.current = cred
}

// checkSentTitle は、上げ終えた id の行に、YouTube に送った題を記録したことを確かめる（反映で今の題と比べるため）。
func checkSentTitle(t *testing.T, run *workerRun, id youtubeupload.ID) {
	t.Helper()

	if u, err := run.uploads.FindByID(t.Context(), id); err != nil || u.Title() != "chan＜- と ＜-ch" {
		t.Errorf("記録した題 = %+v, %v, want 送った題", u, err)
	}
}
