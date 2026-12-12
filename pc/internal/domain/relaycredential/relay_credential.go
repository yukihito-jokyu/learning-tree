// Package relaycredential は、PC が取り次ぎ役につなぐための資格情報（表 os_credentials の relay と relay_next）と、
// 配備の命令がそれを作る・使い続ける規則を表す。
package relaycredential

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

const (
	// maxHostLength と maxLabelLength は、DNS の住所の全体と1つの区切りの長さの上限。
	maxHostLength  = 253
	maxLabelLength = 63
	// minLabels は、住所の区切りの数の下限。ゾーンの中の住所なので、トップレベルドメインだけの住所は受けない。
	minLabels = 2

	// keyBytes は、PC の鍵の長さ（暗号の乱数の32バイト。設計書の「取り次ぎ役と画面を配備し、PCの鍵を作り直す」の2）。
	keyBytes = 32
	// uuidBytes は、pc_id の UUID の長さ。
	uuidBytes = 16

	// NamePCID は、取り次ぎ役の Worker の秘密の値の pc_id の名前（表 relay_secrets）。
	NamePCID = "PC_ID"
	// NamePCKeySHA256 は、取り次ぎ役の Worker の秘密の値の PC の鍵のハッシュの名前（表 relay_secrets）。
	NamePCKeySHA256 = "PC_KEY_SHA256"
	// NameFCMServiceAccount は、取り次ぎ役の Worker の秘密の値の FCM のサービスアカウントの鍵の名前（表 relay_secrets）。
	// 学習者が入れる値で、配備の命令は Worker に無いときだけ空の文字列を送る（表 relay_wrangler_config の secrets）。
	NameFCMServiceAccount = "FCM_SERVICE_ACCOUNT"

	urlScheme = "https://"

	// UUID の版4の印（RFC 9562）。7バイト目の上の4ビットに版を、9バイト目の上の2ビットに variant を入れる。
	uuidVersionMask = 0x0f
	uuidVersion4    = 0x40
	uuidVariantMask = 0x3f
	uuidVariantRFC  = 0x80
)

// Host は、検査した公開の住所。
type Host string

// Credential は、取り次ぎ役の住所と、PC を見分ける pc_id と PC の鍵の組。
type Credential struct {
	relayURL string
	pcID     string
	pcKey    string
}

// ParseHost は、公開の住所を検査して Host にする。小文字の英数字とハイフンの区切りをドットでつないだ住所だけを受ける。
func ParseHost(s string) (Host, error) {
	if s == "" || len(s) > maxHostLength {
		return "", ErrInvalidPublicHost
	}

	labels := strings.Split(s, ".")
	if len(labels) < minLabels {
		return "", ErrInvalidPublicHost
	}

	for _, label := range labels {
		if !validLabel(label) {
			return "", ErrInvalidPublicHost
		}
	}

	return Host(s), nil
}

// Generate は、host への新しい資格情報を作る。pc_id は UUID の版4、PC の鍵は32バイトの乱数の16進にする。乱数は random から読む。
func Generate(host Host, random io.Reader) (*Credential, error) {
	pcID, err := newUUID(random)
	if err != nil {
		return nil, err
	}

	pcKey, err := newKey(random)
	if err != nil {
		return nil, err
	}

	return &Credential{relayURL: host.URL(), pcID: pcID, pcKey: pcKey}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(relayURL, pcID, pcKey string) *Credential {
	return &Credential{relayURL: relayURL, pcID: pcID, pcKey: pcKey}
}

// Plan は、配備の命令が使う資格情報と、秘密の値（PC_ID・PC_KEY_SHA256）を Worker に送り直すかを決める。
// current は relay、next は relay_next で、無ければ nil。
//   - relay_next が同じ住所なら、それを使い続けて秘密の値を送り直す（前の配備が秘密の値を上げたか分からないため）
//   - relay_next が無く relay が同じ住所なら、それを使い続け、秘密の値は送らない（Cloudflare は秘密の値を版をまたいで残す）
//   - relay_next が別の住所で relay が同じ住所なら、relay を使い続けて秘密の値を送り直す（Worker が relay_next の値を持つことがある）
//   - どちらも同じ住所でなければ、初めての配備として新しく作る
//
// rekey なら、使い続けるものの pc_id のまま PC の鍵だけを作り直し、秘密の値を送る。
func Plan(host Host, current, next *Credential, rekey bool, random io.Reader) (*Credential, bool, error) {
	var base *Credential

	switch {
	case next != nil && next.Matches(host):
		base = next
	case current != nil && current.Matches(host):
		base = current
	default:
		cred, err := Generate(host, random)

		return cred, true, err
	}

	if !rekey {
		return base, next != nil, nil
	}

	pcKey, err := newKey(random)
	if err != nil {
		return nil, false, err
	}

	return &Credential{relayURL: base.relayURL, pcID: base.pcID, pcKey: pcKey}, true, nil
}

// URL は、公開の住所の https の住所を返す。
func (h Host) URL() string { return urlScheme + string(h) }

// String は住所を返す。
func (h Host) String() string { return string(h) }

// Equal は、c と other が同じ接続先・pc_id・PC の鍵かを返す。other が nil なら false。
func (c *Credential) Equal(other *Credential) bool {
	return other != nil && *c == *other
}

// Matches は、この資格情報の取り次ぎ役の住所が host かを返す。
func (c *Credential) Matches(host Host) bool { return c.relayURL == host.URL() }

// RelayURL は取り次ぎ役の住所（https://公開の住所）を返す。
func (c *Credential) RelayURL() string { return c.relayURL }

// PCID は pc_id を返す。
func (c *Credential) PCID() string { return c.pcID }

// PCKey は PC の鍵を返す。
func (c *Credential) PCKey() string { return c.pcKey }

// KeyHash は、PC の鍵の文字列の SHA-256 の16進を返す（表 relay_secrets の PC_KEY_SHA256。取り次ぎ役は鍵そのものを持たない）。
func (c *Credential) KeyHash() string {
	sum := sha256.Sum256([]byte(c.pcKey))

	return hex.EncodeToString(sum[:])
}

// Secrets は、Worker に入れる秘密の値（表 relay_secrets の PC_ID と PC_KEY_SHA256）を返す。
func (c *Credential) Secrets() map[string]string {
	return map[string]string{NamePCID: c.pcID, NamePCKeySHA256: c.KeyHash()}
}

func validLabel(label string) bool {
	if label == "" || len(label) > maxLabelLength || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}

	for _, r := range label {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}

	return true
}

func newKey(random io.Reader) (string, error) {
	b := make([]byte, keyBytes)
	if _, err := io.ReadFull(random, b); err != nil {
		return "", fmt.Errorf("read random for pc key: %w", err)
	}

	return hex.EncodeToString(b), nil
}

// newUUID は、random から UUID の版4（RFC 9562）を小文字のハイフン区切りで作る。
func newUUID(random io.Reader) (string, error) {
	b := make([]byte, uuidBytes)
	if _, err := io.ReadFull(random, b); err != nil {
		return "", fmt.Errorf("read random for pc id: %w", err)
	}

	b[6] = (b[6] & uuidVersionMask) | uuidVersion4
	b[8] = (b[8] & uuidVariantMask) | uuidVariantRFC

	h := hex.EncodeToString(b)

	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32], nil
}
