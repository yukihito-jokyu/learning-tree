package youtube

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// listedVideo は、videos.list が返す今の動画。変えない書ける項目（tags・embeddable）と、読むだけの項目（publishedAt・
// thumbnails・localized・uploadStatus・madeForKids など）と、公開の予約（publishAt）も持つ。
const listedVideo = `{"items":[{"id":"dQw4w9WgXcQ",` +
	`"snippet":{"publishedAt":"2026-12-01T00:00:00Z","channelId":"UC1","title":"前の題","description":"Go の並行",` +
	`"thumbnails":{"default":{"url":"https://i.ytimg.com/vi/dQw4w9WgXcQ/default.jpg"}},"channelTitle":"学習",` +
	`"categoryId":"27","tags":["go"],"liveBroadcastContent":"none","localized":{"title":"前の題"}},` +
	`"status":{"uploadStatus":"processed","failureReason":"","rejectionReason":"","privacyStatus":"unlisted",` +
	`"embeddable":true,"madeForKids":false,"selfDeclaredMadeForKids":false,"publishAt":"2027-01-01T00:00:00Z"}}]}`

// fakeVideos は、YouTube Data API の videos.list と videos.update の代わり。listStatus・listBody と updateStatus・updateBody で
// 答える（updateBody が空なら、届いた本文をそのまま返す）。dropUpdate が真なら、videos.update の本文を読んでから答えずに切る。
type fakeVideos struct {
	listStatus   int
	listBody     string
	updateStatus int
	updateBody   string
	dropUpdate   bool

	mu      sync.Mutex
	queries []string       // 届いた要求の「方法 part」を順に
	updated map[string]any // videos.update に届いた本文
}

func (v *fakeVideos) serve(t *testing.T) Endpoints {
	t.Helper()

	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	mux.HandleFunc("GET /youtube/v3/videos", func(w http.ResponseWriter, r *http.Request) {
		v.mu.Lock()
		defer v.mu.Unlock()

		v.queries = append(v.queries, "GET "+r.URL.Query().Get("part")+" "+r.URL.Query().Get("id"))
		reply(t, w, v.listStatus, v.listBody)
	})
	mux.HandleFunc("PUT /youtube/v3/videos", func(w http.ResponseWriter, r *http.Request) {
		v.mu.Lock()
		defer v.mu.Unlock()

		v.queries = append(v.queries, "PUT "+r.URL.Query().Get("part"))

		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Error(err)
		}

		if err := json.Unmarshal(raw, &v.updated); err != nil {
			t.Error(err)
		}

		if v.dropUpdate {
			dropConnection(t, w)

			return
		}

		body := v.updateBody
		if body == "" {
			body = string(raw)
		}

		reply(t, w, v.updateStatus, body)
	})

	return Endpoints{API: srv.URL + "/youtube/v3"}
}

func TestClient_UpdateVideo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		videos      *fakeVideos
		change      usecase.YouTubeVideoChange
		want        string
		wantQueries []string
		// wantSnippet と wantStatus は、videos.update に届いた snippet と status（nil なら送らない）
		wantSnippet map[string]any
		wantStatus  map[string]any
		wantErr     error
		wantReason  string
	}{
		{
			name: "公開の設定だけなら、今の status の書ける項目をそろえて privacyStatus と selfDeclaredMadeForKids=false を送り、" +
				"読むだけの項目と公開の予約は送らない",
			videos:      &fakeVideos{listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusOK},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			want:        "private",
			wantQueries: []string{"GET status dQw4w9WgXcQ", "PUT status"},
			wantStatus: map[string]any{
				"privacyStatus": "private", "embeddable": true,
				"selfDeclaredMadeForKids": false,
			},
		},
		{
			name:        "題だけなら、今の snippet の説明文・分類・タグを残して題を送り、読むだけの項目は送らず、公開の設定は返さない",
			videos:      &fakeVideos{listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusOK},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Title: "chan＜- と ＜-ch"},
			wantQueries: []string{"GET snippet dQw4w9WgXcQ", "PUT snippet"},
			wantSnippet: map[string]any{
				"title": "chan＜- と ＜-ch", "description": "Go の並行", "categoryId": "27", "tags": []any{"go"},
			},
		},
		{
			name:        "両方なら part=snippet,status で一度に送る",
			videos:      &fakeVideos{listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusOK},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "unlisted", Title: "題"},
			want:        "unlisted",
			wantQueries: []string{"GET snippet,status dQw4w9WgXcQ", "PUT snippet,status"},
			wantSnippet: map[string]any{
				"title": "題", "description": "Go の並行", "categoryId": "27", "tags": []any{"go"},
			},
			wantStatus: map[string]any{
				"privacyStatus": "unlisted", "embeddable": true,
				"selfDeclaredMadeForKids": false,
			},
		},
		{
			name:        "videos.list の items が空なら、送らずに ErrYouTubeVideoNotFound",
			videos:      &fakeVideos{listStatus: http.StatusOK, listBody: `{"items":[]}`},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ"},
			wantErr:     usecase.ErrYouTubeVideoNotFound,
		},
		{
			name: "videos.update が 404 なら ErrYouTubeVideoNotFound",
			videos: &fakeVideos{
				listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusNotFound,
				updateBody: `{"error":{"errors":[{"reason":"videoNotFound"}]}}`,
			},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ", "PUT status"},
			wantStatus: map[string]any{
				"privacyStatus": "private", "embeddable": true,
				"selfDeclaredMadeForKids": false,
			},
			wantErr: usecase.ErrYouTubeVideoNotFound,
		},
		{
			name: "1日の上限なら ErrYouTubeQuotaExceeded",
			videos: &fakeVideos{
				listStatus: http.StatusForbidden, listBody: `{"error":{"errors":[{"reason":"quotaExceeded"}]}}`,
			},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ"},
			wantErr:     usecase.ErrYouTubeQuotaExceeded,
		},
		{
			name:        "許可が失効していれば ErrYouTubeAuthRequired",
			videos:      &fakeVideos{listStatus: http.StatusUnauthorized, listBody: `{"error":{"code":401}}`},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ"},
			wantErr:     usecase.ErrYouTubeAuthRequired,
		},
		{
			name: "題を受けなければ ErrYouTubeInvalidMetadata",
			videos: &fakeVideos{
				listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusBadRequest,
				updateBody: `{"error":{"errors":[{"reason":"invalidTitle"}]}}`,
			},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Title: "題"},
			wantQueries: []string{"GET snippet dQw4w9WgXcQ", "PUT snippet"},
			wantSnippet: map[string]any{
				"title": "題", "description": "Go の並行", "categoryId": "27", "tags": []any{"go"},
			},
			wantErr: usecase.ErrYouTubeInvalidMetadata,
		},
		{
			name: "videos.update が 403 forbidden（持ち主でない）なら ErrYouTubeNotOwner",
			videos: &fakeVideos{
				listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusForbidden,
				updateBody: `{"error":{"errors":[{"reason":"forbidden"}]}}`,
			},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ", "PUT status"},
			wantStatus: map[string]any{
				"privacyStatus": "private", "embeddable": true,
				"selfDeclaredMadeForKids": false,
			},
			wantErr: usecase.ErrYouTubeNotOwner,
		},
		{
			name: "videos.update のほかの 403 は持ち主でないとしない",
			videos: &fakeVideos{
				listStatus: http.StatusOK, listBody: listedVideo, updateStatus: http.StatusForbidden,
				updateBody: `{"error":{"errors":[{"reason":"forbiddenPrivacySetting"}]}}`,
			},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ", "PUT status"},
			wantStatus: map[string]any{
				"privacyStatus": "private", "embeddable": true,
				"selfDeclaredMadeForKids": false,
			},
			wantReason: "videos.update: status 403 (forbiddenPrivacySetting)",
		},
		{
			name:        "videos.update を送った後に答えが届かなければ ErrYouTubeResultUnknown",
			videos:      &fakeVideos{listStatus: http.StatusOK, listBody: listedVideo, dropUpdate: true},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ", "PUT status"},
			wantStatus: map[string]any{
				"privacyStatus": "private", "embeddable": true,
				"selfDeclaredMadeForKids": false,
			},
			wantErr: usecase.ErrYouTubeResultUnknown,
		},
		{
			name: "ほかの断りは理由を付けて失敗にする",
			videos: &fakeVideos{
				listStatus: http.StatusForbidden, listBody: `{"error":{"errors":[{"reason":"forbidden"}]}}`,
			},
			change:      usecase.YouTubeVideoChange{ID: "dQw4w9WgXcQ", Privacy: "private"},
			wantQueries: []string{"GET status dQw4w9WgXcQ"},
			wantReason:  "videos.list: status 403 (forbidden)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := NewClient(http.DefaultClient, tt.videos.serve(t), nil)

			got, err := c.UpdateVideo(t.Context(), "access", tt.change)

			assertYouTubeErr(t, err, tt.wantErr, tt.wantReason)

			tt.videos.mu.Lock()
			defer tt.videos.mu.Unlock()

			if !slices.Equal(tt.videos.queries, tt.wantQueries) {
				t.Errorf("届いた要求 = %v, want %v", tt.videos.queries, tt.wantQueries)
			}

			if err == nil && got != tt.want {
				t.Errorf("UpdateVideo() = %q, want %q", got, tt.want)
			}

			assertUpdated(t, tt.videos.updated, tt.wantSnippet, tt.wantStatus)
		})
	}
}

// assertUpdated は、videos.update に届いた本文の id・snippet・status を確かめる。wantSnippet と wantStatus がどちらも nil なら、
// videos.update に送っていないことを確かめる。
func assertUpdated(t *testing.T, updated, wantSnippet, wantStatus map[string]any) {
	t.Helper()

	var want map[string]any
	if wantSnippet != nil || wantStatus != nil {
		want = map[string]any{"id": "dQw4w9WgXcQ"}
	}

	if wantSnippet != nil {
		want["snippet"] = wantSnippet
	}

	if wantStatus != nil {
		want["status"] = wantStatus
	}

	gotJSON, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}

	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	if string(gotJSON) != string(wantJSON) {
		t.Errorf("videos.update に送った = %s, want %s", gotJSON, wantJSON)
	}
}

// dropConnection は、答えずに接続を切る（送った後に答えが届かないことにする）。
func dropConnection(t *testing.T, w http.ResponseWriter) {
	t.Helper()

	hj, ok := w.(http.Hijacker)
	if !ok {
		t.Error("hijack not supported")

		return
	}

	conn, _, err := hj.Hijack()
	if err != nil {
		t.Error(err)

		return
	}

	if err = conn.Close(); err != nil {
		t.Error(err)
	}
}
