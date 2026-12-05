package folderdeletion

import "errors"

// 後で消すフォルダの集約のエラー。
var (
	ErrInvalidPath = errors.New("folder_deletion: invalid path")
	ErrNotFound    = errors.New("folder_deletion: not found")
)
