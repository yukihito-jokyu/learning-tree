// Package appsetting は、アプリ全体の設定（表 app_settings の1行）を表す。
package appsetting

import (
	"path/filepath"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// 受ける設定の名前。設計書の名前のうち、今受けるのは明暗・作業フォルダ・作成の AI ごとの既定のモデル・既定の作成の AI・
// 既定の書き出し・キューを自動で進めるだけ。ほかの名前は、名前ごとの検査を作るときに足す。
const (
	// KeyTheme は、明暗の設定の名前。値は system・light・dark のどれか。
	KeyTheme Key = "theme"
	// KeyProjectsRoot は、プロジェクトのフォルダを置く場所（作業フォルダ）の設定の名前。値は絶対パス。
	KeyProjectsRoot Key = "projects_root"
	// KeyDefaultModelClaudeCode は、Claude Code の既定のモデルの設定の名前。値はモデルの一覧の値か、「指定しない」を表す空の文字列。
	KeyDefaultModelClaudeCode Key = "default_model_claude_code"
	// KeyDefaultModelCodex は、Codex の既定のモデルの設定の名前。値は KeyDefaultModelClaudeCode と同じ形。
	KeyDefaultModelCodex Key = "default_model_codex"
	// KeyDefaultAgent は、既定の作成の AI の設定の名前。値は claude_code か codex で、作成を頼むときに読む。
	KeyDefaultAgent Key = "default_agent"
	// KeyDefaultExport は、既定の書き出しの設定の名前。値は mp4 か mp4,pptx で、画面の書き出しの枠の初めの選択に使う。
	KeyDefaultExport Key = "default_export"
	// KeyAutoAdvanceQueue は、キューを自動で進めるの設定の名前。値は 0 か 1 で、処理役が依頼を取り出すときに読む。
	KeyAutoAdvanceQueue Key = "auto_advance_queue"
)

// modelKeys は、作成の AI（値は default_agent と同じ）ごとの既定のモデルの設定の名前。
var modelKeys = map[string]Key{
	"claude_code": KeyDefaultModelClaudeCode,
	"codex":       KeyDefaultModelCodex,
}

// 声の設定の名前。汎用の New では受けず、声の画面の保存（NewVoiceSettings）だけで作る。
// 登録した声か・話者があるかの確かめは、声の画面の保存の手順にしかないため。
const (
	// KeyDefaultVoice は、既定の声の設定の名前。値は声の参照で、プロジェクトを作るときに読む。
	KeyDefaultVoice Key = "default_voice"
	// KeyVoicevoxURL は、VOICEVOX ENGINE の場所の設定の名前。値は自分の PC の中の http の URL。
	KeyVoicevoxURL Key = "voicevox_url"
)

// KeyAddOriginScene は、派生の最初に「どこから来たか」の場面を入れるかの設定の名前。値は 0 か 1 で、派生の作成を頼むときに読む。
// 保存はまだ受けない（設定の画面でこの設定を選べるようにする issue で受ける名前に足す）。
const KeyAddOriginScene Key = "add_origin_scene"

// 明暗の設定の値。system は端末の明暗に合わせる。
const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

// 既定の書き出しの値（設計書の app_settings.default_export の「mp4かmp4,pptx」）。
const (
	exportMP4     = "mp4"
	exportMP4PPTX = "mp4,pptx"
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

// NewVoiceSettings は、検査した声の選び方から、既定の声（default_voice）と VOICEVOX ENGINE の場所（voicevox_url）の
// 2つの設定を作る。値の形は voice.NewSelection で確かめ済み。
func NewVoiceSettings(sel voice.Selection) (*AppSetting, *AppSetting) {
	return &AppSetting{
		key:   KeyDefaultVoice,
		value: sel.Ref(),
	}, &AppSetting{
		key:   KeyVoicevoxURL,
		value: sel.VoicevoxURL(),
	}
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(key, value string) *AppSetting {
	return &AppSetting{key: Key(key), value: value}
}

// Key は設定の名前を返す。
func (s *AppSetting) Key() Key { return s.key }

// Value は設定の値を返す。
func (s *AppSetting) Value() string { return s.value }

// AutoAdvanceQueue は、キューを自動で進めるの設定の値から、1本終えた後も続けて取り出すかを返す。
// 保存していない（空）か 1 なら続け、0 なら1本ごとに止める（設計書の app_settings.auto_advance_queue）。
func AutoAdvanceQueue(value string) bool {
	return value != "0"
}

// AddOriginScene は、「どこから来たか」の場面の設定の値から、派生の最初にその場面を入れるかを返す。
// 保存していない（空）か 1 なら入れ、0 なら入れない（設計書の app_settings.add_origin_scene。デザインの設定の画面の初めの値は入れる）。
func AddOriginScene(value string) bool {
	return value != "0"
}

// DefaultModelKey は、作成の AI（claude_code か codex）の既定のモデルの設定の名前を返す。ほかの名前なら空を返す。
func DefaultModelKey(agent string) Key {
	return modelKeys[agent]
}

// ModelAgent は、既定のモデルの設定なら、その作成の AI（claude_code か codex）と true を返す。ほかの設定なら false を返す。
// 値がその AI の今のモデルの一覧にあるかは、一覧を持つ usecase が確かめる（設計書の「設定を保存する」の検査順）。
func (s *AppSetting) ModelAgent() (string, bool) {
	for agent, key := range modelKeys {
		if key == s.key {
			return agent, true
		}
	}

	return "", false
}

// String は名前を文字列で返す。
func (k Key) String() string { return string(k) }

func (k Key) accepted() bool {
	switch k {
	case KeyTheme, KeyProjectsRoot, KeyDefaultModelClaudeCode, KeyDefaultModelCodex,
		KeyDefaultAgent, KeyDefaultExport, KeyAutoAdvanceQueue:
		return true
	case KeyDefaultVoice, KeyVoicevoxURL, KeyAddOriginScene:
		return false
	}

	return false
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

	case KeyDefaultModelClaudeCode, KeyDefaultModelCodex:
		// モデルの値の形は作成の AI が決める。空の文字列は「指定しない」で、一覧にあるかは usecase が確かめる
		return nil
	case KeyDefaultAgent:
		if _, ok := modelKeys[value]; !ok {
			return ErrInvalidValue
		}

	case KeyDefaultExport:
		if value != exportMP4 && value != exportMP4PPTX {
			return ErrInvalidValue
		}

	case KeyAutoAdvanceQueue:
		if value != "0" && value != "1" {
			return ErrInvalidValue
		}

	case KeyDefaultVoice, KeyVoicevoxURL, KeyAddOriginScene:
		// New では受けない名前なので、ここには来ない（accepted で断る）
	}

	return nil
}
