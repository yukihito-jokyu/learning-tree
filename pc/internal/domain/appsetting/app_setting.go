// Package appsetting は、アプリ全体の設定（表 app_settings の1行）を表す。
package appsetting

import (
	"path/filepath"
	"unicode/utf8"
)

// KeyProjectsRoot は、プロジェクトのフォルダを置く場所（作業フォルダ）の設定の名前。値は絶対パス。
// 設計書の名前のうち、今受けるのはこれだけ。ほかの名前は、名前ごとの検査を作るときに足す。
const KeyProjectsRoot Key = "projects_root"

// maxValueLength は、値の文字数の上限（設計書の「設定を保存する」の最大サイズ）。
const maxValueLength = 1000

// Key は設定の名前。
type Key string

// AppSetting は、アプリ全体の設定の1つ。
type AppSetting struct {
	key   Key
	value string
}

// New は、名前と値の形を検証して設定を作る。
// 名前が受ける名前でなければ ErrInvalidKey、値が1000文字を超えるか名前ごとの形に合わなければ ErrInvalidValue を返す。
func New(key, value string) (*AppSetting, error) {
	k := Key(key)
	if !k.accepted() {
		return nil, ErrInvalidKey
	}

	if err := validateValue(k, value); err != nil {
		return nil, err
	}

	return &AppSetting{key: k, value: value}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(key, value string) *AppSetting {
	return &AppSetting{key: Key(key), value: value}
}

// Key は設定の名前を返す。
func (s *AppSetting) Key() Key { return s.key }

// Value は設定の値を返す。
func (s *AppSetting) Value() string { return s.value }

// String は名前を文字列で返す。
func (k Key) String() string { return string(k) }

func (k Key) accepted() bool {
	return k == KeyProjectsRoot
}

func validateValue(key Key, value string) error {
	if utf8.RuneCountInString(value) > maxValueLength {
		return ErrInvalidValue
	}

	if key == KeyProjectsRoot && !filepath.IsAbs(value) {
		return ErrInvalidValue
	}

	return nil
}
