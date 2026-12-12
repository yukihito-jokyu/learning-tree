package wails

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// EmbedPathPrefix は、YouTube の埋め込みだけのページの住所の頭。/embed/<YouTube の動画の ID> で配る。
// main.go が 127.0.0.1 の受け口でこの頭の要求を EmbedHandler に回す。
const EmbedPathPrefix = "/embed/"

// youtubeIframeAPI は、YouTube の IFrame Player API の台本の住所。
const youtubeIframeAPI = "https://www.youtube.com/iframe_api"

// youtubeBridge は、再生の枠と YouTube の埋め込みの再生の部品を postMessage でつなぐ台本。埋め込みのページに入れる。
// 画面へ送る知らせは motion-bridge.js と同じなので、画面は HTML の動画と同じ手順で再生の枠を動かせる。
//
//go:embed youtube-bridge.js
var youtubeBridge string

// embedPageHead と embedPageTail は、埋め込みのページの HTML の前と後ろ。間に YouTube の動画の ID を入れる。
// ID は youtubeupload.ParseID で英数字・「-」・「_」だけと確かめてから入れる。
const (
	embedPageHead = `<!DOCTYPE html>
<html lang="ja">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>YouTube</title>
<style>` + embedStyle + `</style>
</head>
<body>
<div id="player" data-api="` + youtubeIframeAPI + `" data-video-id="`
	embedPageTail = `"></div>
<script>`
	embedPageEnd = `</script>
</body>
</html>
`
)

// embedStyle は、埋め込みのページの <style> の中身。CSP の style-src に、この中身のハッシュを入れる。
const embedStyle = `
html,body{margin:0;width:100%;height:100%;overflow:hidden;background:#000}
#player{width:100%;height:100%;border:0}
`

// desktopAncestors は、埋め込みのページを枠に入れてよい PC の画面のオリジン（下の embedCSP の frame-ancestors）。
const desktopAncestors = "wails://localhost wails://localhost:* http://wails.localhost http://wails.localhost:*"

// embedCSP は、埋め込みのページの Content-Security-Policy。台本は書き込んだ台本（ハッシュ）と YouTube のものだけ、枠は YouTube の
// 埋め込みだけ、このページを枠に入れてよいのは PC の画面のオリジン（macOS の wails://localhost と Windows の
// http://wails.localhost。wails3 dev の開発の画面はポートを付けるので、ポート付きも許す）だけにする。sandbox の指示は
// 入れない（YouTube が allow-same-origin を要るため）。server のタグで作ったときだけ、frame-ancestors に serverModeAncestors を足す。
// 人が決めた（2026-12-09、PR #246 の質問で答えた）。macOS の WKWebView で YouTube が動くかは確かめていない。
var embedCSP = "default-src 'none'; " +
	"script-src " + cspHash(youtubeBridge) + " https://www.youtube.com https://s.ytimg.com; " +
	"style-src " + cspHash(embedStyle) + "; " +
	"frame-src https://www.youtube.com https://www.youtube-nocookie.com; " +
	"frame-ancestors " + desktopAncestors + serverModeAncestors + "; " +
	"base-uri 'none'; form-action 'none'"

// EmbedHandler は、YouTube の動画を IFrame Player API で出すだけのページを配る（設計書の判断 D014 の、中核がこの PC の中だけで配る
// 埋め込みだけのページ）。YouTube は wails:// の画面では Referer が無くエラー153になるので、127.0.0.1 の受け口で配り、
// 画面はこのページを再生の枠の iframe で開く。
type EmbedHandler struct{}

// NewEmbedHandler は EmbedHandler を作る。
func NewEmbedHandler() *EmbedHandler {
	return &EmbedHandler{}
}

// ServeHTTP は、/embed/<YouTube の動画の ID> にページを返す。GET と HEAD のほかは 405、ID の形が違うか、ほかの住所なら 404 にする。
// YouTube は埋め込みに送り元の Referer を求めるので、Referrer-Policy は送り元のオリジンを送る形にする。
func (*EmbedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

		return
	}

	rest, ok := strings.CutPrefix(r.URL.Path, EmbedPathPrefix)
	if !ok {
		http.NotFound(w, r)

		return
	}

	id, err := youtubeupload.ParseID(rest)
	if err != nil {
		http.NotFound(w, r)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("Content-Security-Policy", embedCSP)

	http.ServeContent(w, r, "", time.Time{}, strings.NewReader(embedPage(id)))
}

// embedPage は、YouTube の動画 id を出す埋め込みのページの HTML を返す。
func embedPage(id youtubeupload.ID) string {
	return embedPageHead + id.String() + embedPageTail + youtubeBridge + embedPageEnd
}

// embedURL は、埋め込みの根 root（http://127.0.0.1:<ポート>）の、YouTube の動画 id の埋め込みのページの住所を返す。
func embedURL(root, id string) string {
	return root + EmbedPathPrefix + id
}

// cspHash は、inline の中身 s の CSP のハッシュの値（'sha256-<base64>'）を返す。
func cspHash(s string) string {
	sum := sha256.Sum256([]byte(s))

	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}
