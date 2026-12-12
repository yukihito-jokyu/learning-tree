//go:build server

package wails

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// server モード（-tags server）の画面は http://localhost:<番号> で配られる。埋め込みのページの frame-ancestors にそのオリジンが
// 無いと、Chrome は再生の枠を断り、台本の知らせ（motion:hello など）が画面に届かない（#330）。
// go test -tags server ./internal/adapter/wails/ で動かす。
func TestEmbedHandler_ServeHTTP_serverModeAncestors(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	NewEmbedHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/embed/abc", http.NoBody))

	csp := rec.Header().Get("Content-Security-Policy")

	want := "frame-ancestors wails://localhost wails://localhost:* http://wails.localhost http://wails.localhost:* " +
		"http://localhost:* http://127.0.0.1:*;"
	if !strings.Contains(csp, want) {
		t.Errorf("Content-Security-Policy = %q, want %q を含む", csp, want)
	}
}
