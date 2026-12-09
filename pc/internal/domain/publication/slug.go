package publication

import "crypto/rand"

const (
	// slugAlphabet と slugLength は、公開ページの住所の一部の形（英小文字と数字の12文字の乱数。設計書の表 publications の slug）。
	slugAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
	slugLength   = 12
	byteValues   = 256
)

// Slug は、公開ページの住所の一部。
type Slug string

// NewSlug は新しい slug を暗号の乱数で作る。
func NewSlug() Slug {
	return Slug(randomText(slugAlphabet, slugLength))
}

func (s Slug) String() string { return string(s) }

// PagePath は、公開ページでプロジェクトを開く住所の道（/p/<slug>）。取り次ぎ役の住所の後ろに付ける。
func (s Slug) PagePath() string { return "/p/" + string(s) }

// randomText は、alphabet の文字から n 文字を暗号の乱数で選ぶ。文字ごとの偏りが出ないよう、alphabet の長さの倍数に収まらない
// バイトは捨てて引き直す。
func randomText(alphabet string, n int) string {
	limit := byteValues - byteValues%len(alphabet)
	out := make([]byte, 0, n)
	buf := make([]byte, n)

	for len(out) < n {
		_, _ = rand.Read(buf) // crypto/rand.Read は失敗せず、いつも nil を返す（Go の資料）

		for _, b := range buf {
			if int(b) < limit && len(out) < n {
				out = append(out, alphabet[int(b)%len(alphabet)])
			}
		}
	}

	return string(out)
}
