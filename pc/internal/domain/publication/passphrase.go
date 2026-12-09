package publication

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
)

const (
	// passphraseAlphabet は、合言葉に使う31種の文字。紛らわしい 0・o・1・l・i を除いた英小文字と数字
	// （設計書の判断「合言葉はPCアプリが自動で作る」）。
	passphraseAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	passphraseLength   = 12
	// Iterations は PBKDF2（SHA-256）の反復回数。Workers の Web Crypto が受ける上限の 100,000 回（設計書）。
	Iterations = 100_000
	saltBytes  = 16
	hashBytes  = 32
)

// Passphrase は、合言葉の塩付きのハッシュ（表 publications の passphrase_salt・passphrase_iterations・passphrase_hash）。
// 合言葉そのものは持たない（設計書の判断「合言葉はPCアプリが自動で作る」）。
type Passphrase struct {
	salt       []byte
	iterations int
	hash       []byte
}

// NewPassphrase は、合言葉を暗号の乱数で作り、塩付きのハッシュと一緒に返す。合言葉は呼び手が画面で1度だけ示す。
func NewPassphrase() (string, Passphrase, error) {
	plain := randomText(passphraseAlphabet, passphraseLength)

	salt := make([]byte, saltBytes)
	_, _ = rand.Read(salt) // crypto/rand.Read は失敗せず、いつも nil を返す（Go の資料）

	hash, err := pbkdf2.Key(sha256.New, plain, salt, Iterations, hashBytes)
	if err != nil {
		return "", Passphrase{}, fmt.Errorf("publication: hash passphrase: %w", err)
	}

	return plain, Passphrase{salt: salt, iterations: Iterations, hash: hash}, nil
}

// ReconstructPassphrase は保存したものからの復元専用。
func ReconstructPassphrase(salt []byte, iterations int, hash []byte) Passphrase {
	return Passphrase{salt: salt, iterations: iterations, hash: hash}
}

// Salt は塩（16バイト）を返す。
func (p Passphrase) Salt() []byte { return p.salt }

// Iterations は反復回数を返す。
func (p Passphrase) Iterations() int { return p.iterations }

// Hash はハッシュ（32バイト）を返す。
func (p Passphrase) Hash() []byte { return p.hash }

// Matches は、plain が合言葉と合うかを返す（テストと確かめのため）。比べる時間から一致した長さが漏れないよう、定数時間で比べる。
func (p Passphrase) Matches(plain string) bool {
	hash, err := pbkdf2.Key(sha256.New, plain, p.salt, p.iterations, hashBytes)

	return err == nil && subtle.ConstantTimeCompare(hash, p.hash) == 1
}
