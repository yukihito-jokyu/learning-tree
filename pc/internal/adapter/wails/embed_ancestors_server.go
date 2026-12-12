//go:build server

package wails

// serverModeAncestors は、server モード（-tags server）の埋め込みのページの frame-ancestors に足すオリジン。server モードの画面は
// http://localhost:<番号> か http://127.0.0.1:<番号>（WAILS_SERVER_PORT で番号が変わる）で配られ、これが無いと Chrome が再生の枠を断る（#330）。
const serverModeAncestors = " http://localhost:* http://127.0.0.1:*"
