package video

import "errors"

// 動画の集約のエラー。
var (
	ErrInvalidVideoID       = errors.New("video: invalid video id")
	ErrInvalidTitle         = errors.New("video: invalid title")
	ErrInvalidDurationMs    = errors.New("video: invalid duration ms")
	ErrInvalidTransition    = errors.New("video: invalid transition")
	ErrNotFound             = errors.New("video: not found")
	ErrInvalidParentVideoID = errors.New("video: invalid parent video id")
	ErrInvalidCutTimeMs     = errors.New("video: invalid cut time ms")
	ErrInvalidTerm          = errors.New("video: invalid term")
	ErrInvalidDeleteGroupID = errors.New("video: invalid delete group id")
	ErrInvalidImageKind     = errors.New("video: invalid image kind")
	// ErrExpired は、削除から30日を過ぎて元に戻せないことを表す（設計書の「削除した動画を元に戻す」の EXPIRED）。
	ErrExpired = errors.New("video: expired")
)
