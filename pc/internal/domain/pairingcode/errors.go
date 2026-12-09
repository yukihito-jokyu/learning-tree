package pairingcode

import "errors"

// つなぎ込みのコードの集約のエラー。
var (
	ErrInvalidCode      = errors.New("pairingcode: invalid code")
	ErrInvalidExpiresAt = errors.New("pairingcode: invalid expires at")
)
