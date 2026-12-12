package wails

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbedHandler_ServeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantPage   bool
	}{
		{
			name: "YouTube の動画の ID の埋め込みのページを返す", method: http.MethodGet, path: "/embed/abc_DEF-123",
			wantStatus: http.StatusOK, wantPage: true,
		},
		{name: "HEAD は本文を返さない", method: http.MethodHead, path: "/embed/abc", wantStatus: http.StatusOK},
		{name: "ID が空なら 404", method: http.MethodGet, path: "/embed/", wantStatus: http.StatusNotFound},
		{
			name: "ID に使えない文字があれば 404", method: http.MethodGet, path: "/embed/a%22onload%3D",
			wantStatus: http.StatusNotFound,
		},
		{name: "下の住所は 404", method: http.MethodGet, path: "/embed/abc/x", wantStatus: http.StatusNotFound},
		{name: "ほかの住所は 404", method: http.MethodGet, path: "/videos/abc", wantStatus: http.StatusNotFound},
		{
			name: "GET と HEAD のほかは 405", method: http.MethodPost, path: "/embed/abc",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	h := NewEmbedHandler()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			assertEmbedPage(t, rec, tt.wantPage)
		})
	}
}

// assertEmbedPage は、答えが埋め込みのページか（wantPage）を確かめ、ページなら動画の ID と台本と Referer の送り方を確かめる。
func assertEmbedPage(t *testing.T, rec *httptest.ResponseRecorder, wantPage bool) {
	t.Helper()

	body := rec.Body.String()
	if got := strings.Contains(body, youtubeBridge); got != wantPage {
		t.Fatalf("bridge in page = %v, want %v", got, wantPage)
	}

	if !wantPage {
		return
	}

	// CSP のハッシュは、<script> と <style> の中身そのものと合わなければ働かない
	inline := []string{"<script>" + youtubeBridge + "</script>", "<style>" + embedStyle + "</style>"}
	for _, want := range append(inline, `data-video-id="abc_DEF-123"`, `data-api="`+youtubeIframeAPI+`"`) {
		if !strings.Contains(body, want) {
			t.Errorf("page does not contain %q", want)
		}
	}

	if got := rec.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
		t.Errorf("Referrer-Policy = %q", got)
	}

	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'none'", "script-src " + cspHash(youtubeBridge) + " https://www.youtube.com",
		"style-src " + cspHash(embedStyle),
		"frame-ancestors wails://localhost wails://localhost:* http://wails.localhost http://wails.localhost:*" +
			serverModeAncestors + ";",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("Content-Security-Policy = %q, want %q を含む", csp, want)
		}
	}

	if strings.Contains(csp, "sandbox") || strings.Contains(body, "onerror=") {
		t.Errorf("CSP に sandbox があるか、inline の処理が残っている: %q", csp)
	}
}
