package device

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// codePattern は、つなぎ込みのコード（設計書の「コードでスマホをつなぐ」の code）の形。
	codePattern = regexp.MustCompile(`^\d{6}$`)
	// deviceIDPattern は、取り次ぎ役が作るスマホの ID（UUID v4 の小文字）の形。
	deviceIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	// deviceTokenPattern は、スマホの鍵（32バイトの乱数の base64url、詰め物なしの43文字）の形。
	deviceTokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	// pushTokenPattern は、FCM の登録トークン（設計書の「知らせの受け取りを登録する」の fcm_token）に使える文字（英数字と
	// :・.・-・_）。Go の正規表現は繰り返しを1000までしか書けないので、長さは pushTokenMinLen・pushTokenMaxLen で見る。
	pushTokenPattern = regexp.MustCompile(`^[A-Za-z0-9:._-]+$`)
)

const (
	pushTokenMinLen = 20
	pushTokenMaxLen = 4096
)

// Code は、PC に出た6けたのつなぎ込みのコード。
type Code string

// Device は、このスマホのつなぎ込み。取り次ぎ役から受けたスマホの ID と鍵と、知らせの届け先を持つ。
type Device struct {
	id        string
	token     string
	pushToken string
}

// ParseCode は、入れた値から前後と間の空白を除き、6けたの数字かを確かめてコードにする（設計書の C026）。
func ParseCode(s string) (Code, error) {
	code := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}

		return r
	}, s)
	if !codePattern.MatchString(code) {
		return "", ErrInvalidCode
	}

	return Code(code), nil
}

// New は、取り次ぎ役から受けたスマホの ID と鍵を確かめてつなぎ込みを作る。知らせの届け先はまだ無い。
func New(id, token string) (*Device, error) {
	if !deviceIDPattern.MatchString(id) {
		return nil, ErrInvalidDeviceID
	}

	if !deviceTokenPattern.MatchString(token) {
		return nil, ErrInvalidDeviceToken
	}

	return &Device{id: id, token: token}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(id, token, pushToken string) *Device {
	return &Device{id: id, token: token, pushToken: pushToken}
}

// ID はスマホの ID を返す。
func (d *Device) ID() string { return d.id }

// Token はスマホの鍵を返す。
func (d *Device) Token() string { return d.token }

// PushToken は、取り次ぎ役に置いた知らせの届け先（FCM のトークン）を返す。まだ置いていなければ空。
func (d *Device) PushToken() string { return d.pushToken }

// ParsePushToken は、FCM から受けたトークンの形を確かめる。形が違えば ErrInvalidPushToken を返す。
func ParsePushToken(token string) (string, error) {
	if len(token) < pushTokenMinLen || len(token) > pushTokenMaxLen || !pushTokenPattern.MatchString(token) {
		return "", ErrInvalidPushToken
	}

	return token, nil
}

// RegisterPush は、取り次ぎ役に置いた知らせの届け先（FCM のトークン）を覚える。形が違えば ErrInvalidPushToken を返す。
func (d *Device) RegisterPush(pushToken string) error {
	token, err := ParsePushToken(pushToken)
	if err != nil {
		return err
	}

	d.pushToken = token

	return nil
}

// UnregisterPush は、取り次ぎ役に置いた知らせの届け先を忘れる。スイッチを切り替えた後、今の値で置き直すまで、
// 置けていない（準備中）として扱うために使う（#293）。
func (d *Device) UnregisterPush() {
	d.pushToken = ""
}

// String は Code を文字列にする。
func (c Code) String() string { return string(c) }
