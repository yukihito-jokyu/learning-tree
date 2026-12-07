package wails

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const testVideoID = "11111111-1111-4111-8111-111111111111"

// fakeVideoUsecase は、testVideoID の動画を folder にある完了の動画として返す。
type fakeVideoUsecase struct {
	folder string
}

func (f fakeVideoUsecase) Get(_ context.Context, in usecase.GetVideoInput) (*usecase.VideoOutput, error) {
	if in.VideoID != testVideoID {
		return nil, video.ErrNotFound
	}

	return &usecase.VideoOutput{ID: testVideoID, Folder: f.folder}, nil
}

func (fakeVideoUsecase) List(context.Context, usecase.ListVideoInput) (*usecase.VideoListOutput, error) {
	return &usecase.VideoListOutput{}, nil
}

func TestGuardRuntime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		path       string
		header     map[string]string
		wantStatus int
	}{
		{
			name:       "画面自身の中核の呼び出し（same-origin）は通す",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{"Origin": "wails://localhost", "Sec-Fetch-Site": "same-origin"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "Sec-Fetch-Site の無い要求は通す",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "sandbox の枠の no-cors の fetch（Origin: null）は断る",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{"Origin": "null", "Sec-Fetch-Site": "cross-site"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Origin が null だけでも断る",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{"Origin": "null"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Sec-Fetch-Site が cross-site だけでも断る（sendBeacon）",
			method:     http.MethodPost,
			path:       "/wails/runtime?object=0&method=0",
			header:     map[string]string{"Sec-Fetch-Site": "cross-site"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "受け口の外（動画のファイル）は sandbox の枠からでも通す",
			method:     http.MethodGet,
			path:       "/videos/" + testVideoID + "/motion/boot.js",
			header:     map[string]string{"Origin": "null", "Sec-Fetch-Site": "cross-site"},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)

			for k, v := range tt.header {
				req.Header.Set(k, v)
			}

			rec := httptest.NewRecorder()
			GuardRuntime(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestVideoFileHandler_Middleware(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "index.html"), []byte("<body></body>"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(folder, "a.js"), []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBridge bool
	}{
		{
			name:       "入口の HTML はつなぎを差し込んで配る",
			path:       "/videos/" + testVideoID + "/index.html",
			wantStatus: http.StatusOK,
			wantBridge: true,
		},
		{name: "ほかのファイルはそのまま配る", path: "/videos/" + testVideoID + "/a.js", wantStatus: http.StatusOK},
		{name: "フォルダの外は 404", path: "/videos/" + testVideoID + "/../x", wantStatus: http.StatusNotFound},
		{
			name:       "無い動画は 404",
			path:       "/videos/22222222-2222-4222-8222-222222222222/index.html",
			wantStatus: http.StatusNotFound,
		},
	}

	h := NewVideoFileHandler(fakeVideoUsecase{folder: folder})
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			h.Middleware(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if got := rec.Header().Get("Content-Security-Policy"); got != videoSecurityPolicy {
				t.Fatalf("Content-Security-Policy = %q, want %q", got, videoSecurityPolicy)
			}

			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
			}

			if got := strings.Contains(rec.Body.String(), string(motionBridge)); got != tt.wantBridge {
				t.Fatalf("bridge injected = %v, want %v", got, tt.wantBridge)
			}
		})
	}
}
