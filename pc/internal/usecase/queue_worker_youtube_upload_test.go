package usecase

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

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
	// savedURL と savedRevision は、前に失敗したときに記録した送信先の場所と、その場所に送っていた MP4 の内容の版
	savedURL      string
	savedRevision int64
	prepare       func(run *workerRun)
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
}

func TestQueueWorker_drain_youtubeUpload(t *testing.T) {
	t.Parallel()

	done := []fakeSend{{id: "dQw4w9WgXcQ"}}

	tests := []uploadCase{
		{
			name:        "MP4 が今の版なら書き出さずに送信を始め、場所を記録してから送り、上げた行を記録して完了にする",
			mp4Revision: 3,
			prepare:     func(run *workerRun) { run.youtube.sends = done },
			wantState:   request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
		},
		{
			name:      "MP4 が古ければ先に書き出してから上げる",
			prepare:   func(run *workerRun) { run.youtube.sends = done },
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantRenders: 1, wantStarts: 1,
		},
		{
			name:        "記録した場所があれば続きから送り、新しく始めない（終わっていたときも同じ）",
			mp4Revision: 3, savedURL: savedURL, savedRevision: 3,
			prepare:   func(run *workerRun) { run.youtube.sends = done },
			wantState: request.StateDone, wantURL: savedURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
		},
		{
			name:        "記録した場所でも、MP4 を書き出し直したら前の場所を使わずに新しく始める",
			mp4Revision: 1, savedURL: savedURL, savedRevision: 1,
			prepare:   func(run *workerRun) { run.youtube.sends = done },
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"},
			wantRenders: 1, wantStarts: 1,
		},
		{
			name:        "記録した場所が前の MP4 の版のもの（別の書き出しで MP4 が変わった）なら使わずに新しく始める",
			mp4Revision: 3, savedURL: savedURL, savedRevision: 2,
			prepare:   func(run *workerRun) { run.youtube.sends = done },
			wantState: request.StateDone, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
		},
		{
			name:        "記録した場所が失効していれば新しく始めて場所を記録し直す",
			mp4Revision: 3, savedURL: savedURL, savedRevision: 3,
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
				run.uploads.uploads = []*youtubeupload.YouTubeUpload{
					youtubeupload.New("old", run.videos.videos[0].ID(), run.project.ID(), 1, workerNow),
				}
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
			name:        "VOICEVOX ENGINE が答えなければ、表記を作れないので送らずに失敗にする",
			mp4Revision: 3,
			prepare:     func(run *workerRun) { run.voicevox.err = errors.New("connection refused") },
			wantState:   request.StateFailed, wantSummary: summaryVoicevoxSpeaker,
		},
		{
			name:        "送信の間に取り消しても上げ終えていれば、取り消し済みにして上げた行は記録する",
			mp4Revision: 3, cancelAtSend: true,
			prepare:   func(run *workerRun) { run.youtube.sends = done },
			wantState: request.StateCanceled, wantURL: newURL, wantRows: []string{"dQw4w9WgXcQ:1:3"}, wantStarts: 1,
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

	if wantRev := int64(3); tt.wantURL != "" && got.Upload().Revision != wantRev {
		t.Errorf("記録した場所の MP4 の版 = %d, want %d", got.Upload().Revision, wantRev)
	}

	if got.Upload().YouTubeVideoID != wantID {
		t.Errorf("上げた ID = %q, want %q", got.Upload().YouTubeVideoID, wantID)
	}

	if rows := uploadRows(run.uploads); !slices.Equal(rows, tt.wantRows) {
		t.Errorf("youtube_uploads = %v, want %v", rows, tt.wantRows)
	}

	if n := len(run.commands.renders()); n != tt.wantRenders {
		t.Errorf("MP4 の書き出し = %d 回, want %d", n, tt.wantRenders)
	}

	if n := len(run.youtube.started); n != tt.wantStarts {
		t.Errorf("送信を始めた = %d 回, want %d", n, tt.wantStarts)
	}

	for _, s := range run.youtube.started {
		want := youtubeupload.Metadata{Title: "chan＜- と ＜-ch", Description: "線形代数\n\nVOICEVOX:春日部つむぎ"}
		if s.Metadata != want || !strings.HasSuffix(s.File, "/videos/v1/out/v1.mp4") {
			t.Errorf("始めた送信 = %+v, want %+v", s, want)
		}
	}

	// 上げても動画の中身は変わらないので、画面の画像を撮るよう頼まない
	if wanted := run.images.list(); len(wanted) != 0 {
		t.Errorf("画面の画像を頼んだ = %v, want 頼まない", wanted)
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
	}
	if tt.mp4Revision > 0 {
		record.MP4Revision = &tt.mp4Revision
	}

	v := video.Reconstruct(record)

	r, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: 1}, workerNow)
	if err != nil {
		t.Fatal(err)
	}

	rec := recordOf(r)
	rec.Upload.URL = tt.savedURL
	rec.Upload.Revision = tt.savedRevision
	r = request.Reconstruct(rec)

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
