package watchedrange

import "errors"

// 再生した範囲の集約のエラー。
var (
	ErrInvalidStartMs = errors.New("watched range: invalid start ms")
	ErrInvalidEndMs   = errors.New("watched range: invalid end ms")
)
