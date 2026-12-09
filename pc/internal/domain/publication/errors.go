package publication

import "errors"

// プロジェクトの公開の集約のエラー。
var (
	ErrInvalidScope        = errors.New("publication: invalid scope")
	ErrInvalidViewer       = errors.New("publication: invalid viewer")
	ErrInvalidRootVideoIDs = errors.New("publication: invalid root video ids")
	ErrNotFound            = errors.New("publication: not found")
	ErrInvalidTransition   = errors.New("publication: invalid transition")
)
