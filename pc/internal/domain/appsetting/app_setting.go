// Package appsetting は、アプリ全体の設定（表 app_settings の1行）を表す。
package appsetting

import (
	"path/filepath"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// 受ける設定の名前。設計書の名前のうち、今受けるのはこの2つと、下の声の2つだけ。ほかの名前は、名前ごとの検査を作るときに足す。
const (
	// KeyTheme は、明暗の設定の名前。値は system・light・dark のどれか。
	KeyTheme Key = "theme"
	// KeyProjectsRoot は、プロジェクトのフォルダを置く場所（作業フォルダ）の設定の名前。値は絶対パス。
	KeyProjectsRoot Key = "projects_root"
)

// 声の設定の名前。値の形は domain/voice の規則で確かめる（設計書の「設定を保存する」の検査順）。
const (
	// KeyDefaultVoice は、既定の声の設定の名前。値は声の参照で、プロジェクトを作るときに読む。
	KeyDefaultVoice Key = "default_voice"
	// KeyVoicevoxURL は、VOICEVOX ENGINE の場所の設定の名前。値は自分の PC の中の http の URL。
	KeyVoicevoxURL Key = "voicevox_url"
)

// KeyDefaultAgent は、既定の作成の AI の設定の名前。値は claude_code か codex で、元の動画の作成を頼むときに読む。
// 保存はまだ受けない（設定の画面で既定の AI を選べるようにする issue で受ける名前に足す）。
const KeyDefaultAgent Key = "default_agent"

// 明暗の設定の値。system は端末の明暗に合わせる。
const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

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
	return k == KeyTheme || k == KeyProjectsRoot || k == KeyDefaultVoice || k == KeyVoicevoxURL
}

func validateValue(key Key, value string) error {
	if utf8.RuneCountInString(value) > maxValueLength {
		return ErrInvalidValue
	}

	switch key {
	case KeyTheme:
		if value != themeSystem && value != themeLight && value != themeDark {
			return ErrInvalidValue
		}

	case KeyProjectsRoot:
		if !filepath.IsAbs(value) {
			return ErrInvalidValue
		}

	case KeyDefaultVoice:
		if voice.ValidateRef(value) != nil {
			return ErrInvalidValue
		}

	case KeyVoicevoxURL:
		if voice.ValidateVoicevoxURL(value) != nil {
			return ErrInvalidValue
		}

	case KeyDefaultAgent:
		// まだ受けない名前なので、ここには来ない（accepted で断る）
	}

	return nil
}
