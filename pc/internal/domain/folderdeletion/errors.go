package folderdeletion

import "errors"

// 後で消すフォルダの集約のエラー。
var (
	ErrInvalidPath     = errors.New("folder_deletion: invalid path")
	ErrInvalidAttempts = errors.New("folder_deletion: invalid attempts")
	ErrNotFound        = errors.New("folder_deletion: not found")
)
