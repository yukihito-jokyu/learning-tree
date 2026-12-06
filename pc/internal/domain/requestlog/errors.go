package requestlog

import "errors"

// 依頼のログの集約のエラー。
var (
	ErrInvalidLevel   = errors.New("requestlog: invalid level")
	ErrInvalidMessage = errors.New("requestlog: invalid message")
)
