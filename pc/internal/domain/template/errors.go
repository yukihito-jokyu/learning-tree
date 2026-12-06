package template

import (
	"errors"
	"strings"
)

// テンプレートの集約のエラー。
var (
	ErrInvalidTemplateID  = errors.New("template: invalid template id")
	ErrInvalidKind        = errors.New("template: invalid kind")
	ErrInvalidName        = errors.New("template: invalid name")
	ErrInvalidDescription = errors.New("template: invalid description")
	ErrInvalidLengthLabel = errors.New("template: invalid length label")
	ErrInvalidBody        = errors.New("template: invalid body")
	ErrNotFound           = errors.New("template: not found")
	ErrInvalidTransition  = errors.New("template: invalid transition")
	ErrMissingPlaceholder = errors.New("template: missing placeholder")
	ErrUnknownPlaceholder = errors.New("template: unknown placeholder")
)

// PlaceholderError は、指示文の差し込む項目の誤りと、その名前の一覧（設計書の placeholder_error）。
// Err は ErrMissingPlaceholder か ErrUnknownPlaceholder で、errors.Is で見分ける。
type PlaceholderError struct {
	Err   error
	Names []string
}

func (e *PlaceholderError) Error() string {
	return e.Err.Error() + ": " + strings.Join(e.Names, ", ")
}

func (e *PlaceholderError) Unwrap() error { return e.Err }
