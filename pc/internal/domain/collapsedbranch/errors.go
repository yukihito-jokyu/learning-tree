package collapsedbranch

import "errors"

// 折りたたんでいる枝の集約のエラー。
var (
	ErrInvalidVideoID = errors.New("collapsed branch: invalid video id")
	ErrNotFound       = errors.New("collapsed branch: not found")
)
