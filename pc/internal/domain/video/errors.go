package video

import "errors"

// 動画の集約のエラー。
var (
	ErrInvalidTitle = errors.New("video: invalid title")
)
