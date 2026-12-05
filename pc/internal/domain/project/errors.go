package project

import "errors"

// プロジェクトの集約のエラー。
var (
	ErrInvalidName        = errors.New("project: invalid name")
	ErrInvalidDescription = errors.New("project: invalid description")
)
