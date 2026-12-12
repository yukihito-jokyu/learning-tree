//go:build !server

package wails

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 窓の PC アプリ（server のタグなし）では、埋め込みのページを枠に入れてよいのは PC の画面のオリジンだけにする。
// server モードのための localhost は足さない（#330）。
func TestEmbedHandler_ServeHTTP_desktopAncestors(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	NewEmbedHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/embed/abc", http.NoBody))

	csp := rec.Header().Get("Content-Security-Policy")

	want := "frame-ancestors wails://localhost wails://localhost:* http://wails.localhost http://wails.localhost:*;"
	if !strings.Contains(csp, want) {
		t.Errorf("Content-Security-Policy = %q, want %q を含む", csp, want)
	}
}
