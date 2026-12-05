package project

import "errors"

// プロジェクトの集約のエラー。
var (
	ErrInvalidProjectID   = errors.New("project: invalid project id")
	ErrInvalidName        = errors.New("project: invalid name")
	ErrInvalidDescription = errors.New("project: invalid description")
	ErrNotFound           = errors.New("project: not found")
)
