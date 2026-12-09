// Package pairingcode は、取り次ぎ役が作ったつなぎ込みのコード（設計書の「つなぎ込みのコードを作る」の issued）を表す。
// コードと期限は取り次ぎ役が決めて持ち、PC は画面に示すために受けるだけで保存しない。
package pairingcode

import "time"

const (
	// codeLength は、コードのけた数（000000〜999999 の6けたの数字の文字列）。
	codeLength = 6
	// minExpiresAtMs と maxExpiresAtMs は、期限（取り次ぎ役の時計の UTC ミリ秒）の下限と上限。
	// 上限は 9999-12-31T23:59:59.999Z とする。
	minExpiresAtMs = 1
	maxExpiresAtMs = 253402300799999
)

// PairingCode は、取り次ぎ役が作ったつなぎ込みのコードと、その期限。
type PairingCode struct {
	code      string
	expiresAt time.Time
}

// New は、取り次ぎ役の答えのコードと期限（UTC ミリ秒）を検証して作る。
func New(code string, expiresAtMs int64) (*PairingCode, error) {
	if !validCode(code) {
		return nil, ErrInvalidCode
	}

	if expiresAtMs < minExpiresAtMs || expiresAtMs > maxExpiresAtMs {
		return nil, ErrInvalidExpiresAt
	}

	return &PairingCode{code: code, expiresAt: time.UnixMilli(expiresAtMs).UTC()}, nil
}

// Code は6けたの数字のコードを返す。
func (p *PairingCode) Code() string { return p.code }

// ExpiresAt は期限を返す。取り次ぎ役は、この時刻とその後に届いたコードを受けない。
func (p *PairingCode) ExpiresAt() time.Time { return p.expiresAt }

func validCode(code string) bool {
	if len(code) != codeLength {
		return false
	}

	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
