package request

import "errors"

// 作成の依頼の集約のエラー。
var (
	ErrInvalidKind        = errors.New("request: invalid kind")
	ErrInvalidTemplateID  = errors.New("request: invalid template id")
	ErrInvalidDescription = errors.New("request: invalid description")
	ErrInvalidAgent       = errors.New("request: invalid agent")
)
