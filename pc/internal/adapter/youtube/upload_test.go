package youtube

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// mp4Body は、送る MP4 の代わりの中身（10 バイト）。
const mp4Body = "0123456789"

// fakeUpload は、YouTube の再開できる送信の窓口の代わり。arrived は、送信先の場所に前に届いていたバイトの数。
// queryStatus が 0 でなければ、問い合わせ（Content-Range: bytes */…）にその状態で答える。putStatus が 0 でなければ、
// 本体の送信にその状態で答える。dropBody が真なら、本体を読んでから答えずに接続を切る。
type fakeUpload struct {
	startStatus int
	startBody   string
	queryStatus int
	queryBody   string
	putStatus   int
	putBody     string
	arrived     int
	dropBody    bool

	mu       sync.Mutex
	insert   map[string]any // videos.insert に届いた本文
	headers  http.Header    // videos.insert に届いた見出し
	ranges   []string       // 送信先の場所に届いた Content-Range を順に
	uploaded string         // 本体として届いた中身
}

func (u *fakeUpload) serve(t *testing.T) (Endpoints, string) {
	t.Helper()

	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	session := srv.URL + "/session/abc"

	mux.HandleFunc("POST /upload/youtube/v3/videos", func(w http.ResponseWriter, r *http.Request) {
		u.mu.Lock()
		defer u.mu.Unlock()

		u.headers = r.Header.Clone()
		if err := json.NewDecoder(r.Body).Decode(&u.insert); err != nil {
			t.Error(err)
		}

		if u.startStatus == http.StatusOK {
			w.Header().Set("Location", session)
		}

		reply(t, w, u.startStatus, u.startBody)
	})
	mux.HandleFunc("PUT /session/abc", func(w http.ResponseWriter, r *http.Request) {
		u.handlePut(t, w, r)
	})

	return Endpoints{Upload: srv.URL + "/upload/youtube/v3"}, session
}

// received は、送信先の場所に届いた Content-Range と本体の中身を返す。
func (u *fakeUpload) received() ([]string, string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	return slices.Clone(u.ranges), u.uploaded
}

func (u *fakeUpload) handlePut(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()

	u.mu.Lock()
	defer u.mu.Unlock()

	contentRange := r.Header.Get("Content-Range")
	u.ranges = append(u.ranges, contentRange)

	if strings.HasPrefix(contentRange, "bytes */") {
		if u.queryStatus != 0 {
			reply(t, w, u.queryStatus, u.queryBody)

			return
		}

		if u.arrived > 0 {
			w.Header().Set("Range", fmt.Sprintf("bytes=0-%d", u.arrived-1))
		}

		w.WriteHeader(statusResumeIncomplete)

		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Error(err)
	}

	u.uploaded = string(body)

	if u.dropBody {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("hijack not supported")
		}

		conn, _, err := hj.Hijack()
		if err != nil {
			t.Fatal(err)
		}

		_ = conn.Close()

		return
	}

	reply(t, w, u.putStatus, u.putBody)
}

func TestClient_StartUpload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		upload     *fakeUpload
		wantErr    error
		wantReason string
	}{
		{name: "限定公開で始めて送信先の場所を返す", upload: &fakeUpload{startStatus: http.StatusOK}},
		{
			name: "1日の上限なら ErrYouTubeQuotaExceeded",
			upload: &fakeUpload{
				startStatus: http.StatusForbidden,
				startBody:   `{"error":{"errors":[{"reason":"quotaExceeded"}]}}`,
			},
			wantErr: usecase.ErrYouTubeQuotaExceeded,
		},
		{
			name: "上げる本数の上限なら ErrYouTubeQuotaExceeded",
			upload: &fakeUpload{
				startStatus: http.StatusBadRequest,
				startBody:   `{"error":{"errors":[{"reason":"uploadLimitExceeded"}]}}`,
			},
			wantErr: usecase.ErrYouTubeQuotaExceeded,
		},
		{
			name: "題を受けなければ ErrYouTubeInvalidMetadata",
			upload: &fakeUpload{
				startStatus: http.StatusBadRequest,
				startBody:   `{"error":{"errors":[{"reason":"invalidTitle"}]}}`,
			},
			wantErr: usecase.ErrYouTubeInvalidMetadata,
		},
		{
			name: "説明文を受けなければ ErrYouTubeInvalidMetadata",
			upload: &fakeUpload{
				startStatus: http.StatusBadRequest, startBody: `{"error":{"errors":[{"reason":"invalidDescription"}]}}`,
			},
			wantErr: usecase.ErrYouTubeInvalidMetadata,
		},
		{
			name:    "許可が失効していれば ErrYouTubeAuthRequired",
			upload:  &fakeUpload{startStatus: http.StatusUnauthorized, startBody: `{"error":{"code":401}}`},
			wantErr: usecase.ErrYouTubeAuthRequired,
		},
		{
			name: "ほかの断りは理由を付けて失敗にする",
			upload: &fakeUpload{
				startStatus: http.StatusForbidden,
				startBody:   `{"error":{"errors":[{"reason":"forbidden"}]}}`,
			},
			wantReason: "videos.insert: status 403 (forbidden)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			up := tt.upload
			endpoints, session := up.serve(t)
			c := NewClient(http.DefaultClient, endpoints, nil)

			got, err := c.StartUpload(t.Context(), "access", usecase.YouTubeUploadStart{
				File:     writeMP4(t),
				Metadata: youtubeupload.NewMetadata("chan<- と <-ch", "Go の並行", "", nil),
			})

			assertYouTubeErr(t, err, tt.wantErr, tt.wantReason)

			up.mu.Lock()
			defer up.mu.Unlock()

			assertInsert(t, up)

			if err == nil && got != session {
				t.Errorf("StartUpload() = %q, want %q", got, session)
			}
		})
	}
}

func TestClient_UploadStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		upload  *fakeUpload
		want    string
		wantErr error
	}{
		{
			name:   "届き終えていれば ID を返す",
			upload: &fakeUpload{queryStatus: http.StatusCreated, queryBody: `{"id":"dQw4w9WgXcQ"}`},
			want:   "dQw4w9WgXcQ",
		},
		{name: "途中なら空を返し、本体は送らない", upload: &fakeUpload{arrived: 4}},
		{
			name:    "失効していれば ErrYouTubeUploadExpired",
			upload:  &fakeUpload{queryStatus: http.StatusNotFound},
			wantErr: usecase.ErrYouTubeUploadExpired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			endpoints, session := tt.upload.serve(t)
			c := NewClient(http.DefaultClient, endpoints, nil)

			got, err := c.UploadStatus(t.Context(), "access", session, int64(len(mp4Body)))

			ranges, uploaded := tt.upload.received()
			if got != tt.want || !errors.Is(err, tt.wantErr) || strings.Join(ranges, ",") != "bytes */10" ||
				uploaded != "" {
				t.Errorf(
					"UploadStatus() = %q, %v ranges=%v uploaded=%q, want %q, %v",
					got,
					err,
					ranges,
					uploaded,
					tt.want,
					tt.wantErr,
				)
			}
		})
	}
}

func TestClient_SendUpload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		upload       *fakeUpload
		want         string
		wantErr      error
		wantReason   string
		wantRanges   []string
		wantUploaded string
	}{
		{
			name:         "初めての送信は全部を送って ID を返す",
			upload:       &fakeUpload{putStatus: http.StatusOK, putBody: `{"id":"dQw4w9WgXcQ"}`},
			want:         "dQw4w9WgXcQ",
			wantRanges:   []string{"bytes */10", "bytes 0-9/10"},
			wantUploaded: mp4Body,
		},
		{
			name:         "途中まで届いていれば続きから送る",
			upload:       &fakeUpload{arrived: 4, putStatus: http.StatusCreated, putBody: `{"id":"dQw4w9WgXcQ"}`},
			want:         "dQw4w9WgXcQ",
			wantRanges:   []string{"bytes */10", "bytes 4-9/10"},
			wantUploaded: "456789",
		},
		{
			name:       "届き終えていれば送らずに ID を返す",
			upload:     &fakeUpload{queryStatus: http.StatusCreated, queryBody: `{"id":"dQw4w9WgXcQ"}`},
			want:       "dQw4w9WgXcQ",
			wantRanges: []string{"bytes */10"},
		},
		{
			name:       "送信先の場所が失効していれば ErrYouTubeUploadExpired",
			upload:     &fakeUpload{queryStatus: http.StatusNotFound},
			wantErr:    usecase.ErrYouTubeUploadExpired,
			wantRanges: []string{"bytes */10"},
		},
		{
			name:       "問い合わせで許可が失効していれば ErrYouTubeAuthRequired",
			upload:     &fakeUpload{queryStatus: http.StatusUnauthorized},
			wantErr:    usecase.ErrYouTubeAuthRequired,
			wantRanges: []string{"bytes */10"},
		},
		{
			name:         "本体を送った後に接続が切れたら ErrYouTubeResultUnknown",
			upload:       &fakeUpload{dropBody: true},
			wantErr:      usecase.ErrYouTubeResultUnknown,
			wantRanges:   []string{"bytes */10", "bytes 0-9/10"},
			wantUploaded: mp4Body,
		},
		{
			name:         "本体に 5xx が返ったら ErrYouTubeResultUnknown",
			upload:       &fakeUpload{putStatus: http.StatusServiceUnavailable},
			wantErr:      usecase.ErrYouTubeResultUnknown,
			wantRanges:   []string{"bytes */10", "bytes 0-9/10"},
			wantUploaded: mp4Body,
		},
		{
			name:         "本体の後も 308 なら途中で終わったとして失敗にする",
			upload:       &fakeUpload{putStatus: statusResumeIncomplete},
			wantReason:   "upload: ended before the whole file arrived",
			wantRanges:   []string{"bytes */10", "bytes 0-9/10"},
			wantUploaded: mp4Body,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			up := tt.upload
			endpoints, session := up.serve(t)
			c := NewClient(http.DefaultClient, endpoints, nil)

			got, err := c.SendUpload(t.Context(), "access", session, writeMP4(t))

			assertYouTubeErr(t, err, tt.wantErr, tt.wantReason)

			ranges, uploaded := up.received()
			if got != tt.want || strings.Join(ranges, ",") != strings.Join(tt.wantRanges, ",") ||
				uploaded != tt.wantUploaded {
				t.Errorf("SendUpload() = %q ranges=%v uploaded=%q, want %q %v %q",
					got, ranges, uploaded, tt.want, tt.wantRanges, tt.wantUploaded)
			}
		})
	}
}

func writeMP4(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "v.mp4")
	if err := os.WriteFile(path, []byte(mp4Body), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

// assertInsert は、videos.insert に、題・説明文・限定公開・子ども向けではないことと、送る MP4 の種類と大きさが届いたかを確かめる。
func assertInsert(t *testing.T, up *fakeUpload) {
	t.Helper()

	want := `{"snippet":{"description":"Go の並行","title":"chan＜- と ＜-ch"},` +
		`"status":{"privacyStatus":"unlisted","selfDeclaredMadeForKids":false}}`

	got, err := json.Marshal(up.insert)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != want {
		t.Errorf("videos.insert body = %s, want %s", got, want)
	}

	if up.headers.Get("Authorization") != "Bearer access" || up.headers.Get("X-Upload-Content-Type") != "video/mp4" ||
		up.headers.Get("X-Upload-Content-Length") != strconv.Itoa(len(mp4Body)) {
		t.Errorf("videos.insert headers = %v", up.headers)
	}
}
