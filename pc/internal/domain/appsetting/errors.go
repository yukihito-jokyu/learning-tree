package appsetting

import "errors"

// アプリの設定の集約のエラー。
var (
	ErrInvalidKey   = errors.New("appsetting: invalid key")
	ErrInvalidValue = errors.New("appsetting: invalid value")
)
