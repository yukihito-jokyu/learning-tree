//go:build !server

package wails

// serverModeAncestors は、埋め込みのページの frame-ancestors に足すオリジン。窓の PC アプリ（server のタグなし）では何も足さない。
const serverModeAncestors = ""
