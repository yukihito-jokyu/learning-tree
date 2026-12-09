package wails

import (
	"context"
	"errors"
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

// GetImage は、testVideoID の始まりの画像だけを返す。
func (fakeVideoUsecase) GetImage(_ context.Context, in usecase.GetVideoImageInput) (*usecase.VideoImageOutput, error) {
	if in.Kind != "start" && in.Kind != "cut" {
		return nil, video.ErrInvalidImageKind
	}

	if in.VideoID != testVideoID || in.Kind != "start" {
		return nil, video.ErrNotFound
	}

	return &usecase.VideoImageOutput{JPEG: []byte("jpeg")}, nil
}

func (fakeVideoUsecase) List(context.Context, usecase.ListVideoInput) (*usecase.VideoListOutput, error) {
	return &usecase.VideoListOutput{}, nil
}

func (fakeVideoUsecase) PreviewDelete(
	context.Context, usecase.PreviewDeleteVideoInput,
) (*usecase.PreviewDeleteVideoOutput, error) {
	return &usecase.PreviewDeleteVideoOutput{}, nil
}

func (fakeVideoUsecase) Delete(context.Context, usecase.DeleteVideoInput) (*usecase.DeleteVideoOutput, error) {
	return &usecase.DeleteVideoOutput{}, nil
}

func (fakeVideoUsecase) Restore(context.Context, usecase.RestoreVideoInput) (*usecase.RestoreVideoOutput, error) {
	return &usecase.RestoreVideoOutput{}, nil
}

func (fakeVideoUsecase) ListDeleted(
	context.Context, usecase.ListDeletedVideoInput,
) (*usecase.DeletedVideoListOutput, error) {
	return &usecase.DeletedVideoListOutput{}, nil
}

func (fakeVideoUsecase) Export(context.Context, usecase.ExportVideoInput) (*usecase.ExportVideoOutput, error) {
	return &usecase.ExportVideoOutput{}, nil
}

func (fakeVideoUsecase) Rename(context.Context, usecase.RenameVideoInput) (*usecase.VideoOutput, error) {
	return &usecase.VideoOutput{}, nil
}

func (fakeVideoUsecase) Reparent(context.Context, usecase.ReparentVideoInput) (*usecase.VideoOutput, error) {
	return &usecase.VideoOutput{}, nil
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
			name:   "画面自身の中核の呼び出し（same-origin の見出し付きの POST）は通す",
			method: http.MethodPost,
			path:   "/wails/runtime",
			header: map[string]string{
				"Origin":            "wails://localhost",
				"Sec-Fetch-Site":    "same-origin",
				"x-wails-client-id": "client",
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "Origin も Sec-Fetch-Site も無い見出し付きの POST（WKWebView の画面）は通す",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{"x-wails-client-id": "client"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "見出しの無い GET（img・link・枠の移動）は断る",
			method:     http.MethodGet,
			path:       "/wails/runtime?object=0&method=0&args=%7B%7D",
			header:     map[string]string{},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "見出しを付けた GET も断る",
			method:     http.MethodGet,
			path:       "/wails/runtime?object=0&method=0",
			header:     map[string]string{"x-wails-client-id": "client"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "見出しの無い POST（no-cors の fetch・sendBeacon）は断る",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "sandbox の枠の CORS の fetch（Origin: null の見出し付きの POST）は断る",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{"Origin": "null", "x-wails-client-id": "client"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Sec-Fetch-Site が cross-site の見出し付きの POST は断る",
			method:     http.MethodPost,
			path:       "/wails/runtime",
			header:     map[string]string{"Sec-Fetch-Site": "cross-site", "x-wails-client-id": "client"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "runtime.js などの受け口の外の Wails のファイルは見出しの無い GET でも通す",
			method:     http.MethodGet,
			path:       "/wails/runtime.js",
			header:     map[string]string{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "受け口の外の Wails のファイルも sandbox の枠からは断る",
			method:     http.MethodGet,
			path:       "/wails/runtime.js",
			header:     map[string]string{"Origin": "null"},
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

func TestWithMotionBridge(t *testing.T) {
	t.Parallel()

	script := "<script>\n" + string(motionBridge) + "</script>\n"

	tests := []struct {
		name string
		page string
		want string
	}{
		{
			name: "最後の body の閉じタグの前に差し込む",
			page: "<html><body><p>a</p></body></html>",
			want: "<html><body><p>a</p>" + script + "</body></html>",
		},
		{
			name: "大文字の閉じタグも見つける",
			page: "<HTML><BODY>a</BODY></HTML>",
			want: "<HTML><BODY>a" + script + "</BODY></HTML>",
		},
		{
			name: "小文字にすると長さの変わる Ω（U+2126）と K（U+212A）があっても位置がずれない",
			page: "<body><section><p>抵抗 1kΩ と 300K</p></section>\n</body></html>",
			want: "<body><section><p>抵抗 1kΩ と 300K</p></section>\n" + script + "</body></html>",
		},
		{
			name: "閉じタグが2つあれば最後のものの前に差し込む",
			page: "<body><pre></body></pre></body>",
			want: "<body><pre></body></pre>" + script + "</body>",
		},
		{
			name: "閉じタグが無ければ末尾に足す",
			page: "<p>a</p>",
			want: "<p>a</p>" + script,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := string(withMotionBridge([]byte(tt.page))); got != tt.want {
				t.Fatalf("withMotionBridge() = %q, want %q", got, tt.want)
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

func TestVideoService_GetImage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		req      GetVideoImageRequest
		want     string
		wantCode string
	}{
		{name: "画像を Base64 で返す", req: GetVideoImageRequest{VideoID: testVideoID, Kind: "start"}, want: "anBlZw=="},
		{
			name:     "まだ無い画像は VIDEO_NOT_FOUND",
			req:      GetVideoImageRequest{VideoID: testVideoID, Kind: "cut"},
			wantCode: "VIDEO_NOT_FOUND",
		},
		{
			name: "種類の誤りは VIDEO_INVALID_IMAGE_KIND", req: GetVideoImageRequest{VideoID: testVideoID, Kind: "end"},
			wantCode: "VIDEO_INVALID_IMAGE_KIND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewVideoService(fakeVideoUsecase{}, nil, "").GetImage(t.Context(), tt.req)
			if tt.wantCode != "" {
				var appErr *AppError
				if !errors.As(err, &appErr) || appErr.Code != tt.wantCode {
					t.Fatalf("GetImage() error = %v, want %s", err, tt.wantCode)
				}

				return
			}

			if err != nil || got.JPEG != tt.want {
				t.Fatalf("GetImage() = %+v, %v, want %s", got, err, tt.want)
			}
		})
	}
}
