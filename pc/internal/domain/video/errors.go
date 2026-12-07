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
)
