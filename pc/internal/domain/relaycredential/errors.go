package relaycredential

import "errors"

// 取り次ぎ役への接続の資格情報の集約のエラー。
var (
	// ErrInvalidPublicHost は、公開の住所が小文字の英数字・ハイフン・ドットの住所でないことを表す（配備の命令の public_host）。
	ErrInvalidPublicHost = errors.New("relaycredential: invalid public host")
	// ErrNotFound は、資格情報の保管に relay か relay_next が無いことを表す。
	ErrNotFound = errors.New("relaycredential: not found")
)
