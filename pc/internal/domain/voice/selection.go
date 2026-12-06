// Package voice は、ナレーションの声の選び方（使うエンジンと既定の声）を表す。
// 保存は表 app_settings の default_voice（声の参照）と voicevox_url に分けて持つ（docs/detailed/voice/common.md の判断「声の参照は…」）。
package voice

import (
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// 使うエンジン。値は local-tts のエンジンの名前と同じにする。
const (
	EngineVoxCPM2   Engine = "voxcpm2"
	EngineOmniVoice Engine = "omnivoice"
	EngineVoicevox  Engine = "voicevox"
)

const (
	// FallbackRef は、既定の声をまだ保存していないときの声の参照。性能をまだ読めていないときは voicevox として扱う（設計書の判断「声の参照は…」）。
	FallbackRef = "voicevox:3"
	// DefaultVoicevoxURL は、VOICEVOX ENGINE の場所をまだ保存していないときの場所（設計書の判断「VOICEVOXは…」）。
	DefaultVoicevoxURL = "http://127.0.0.1:50021"

	// fallbackSpeaker は、VOICEVOX 以外の声の参照から読んだときの話者の ID。FallbackRef の話者にそろえる。
	fallbackSpeaker = 3
	// minSpeaker と maxSpeaker は、VOICEVOX の話者の ID の範囲。上限は VOICEVOX ENGINE の ID の型（32ビットの整数）に合わせる。
	minSpeaker = 0
	maxSpeaker = math.MaxInt32
	// minPort と maxPort は、VOICEVOX ENGINE の場所のポートの範囲。
	minPort = 1
	maxPort = 65535
)

// namePattern は、録音から作った声の名前の形（英数字・-・_の1〜40文字。設計書の「声を登録する」）。
var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// Engine は、ナレーションを作るエンジン。
type Engine string

// Selection は、使うエンジンと既定の声の選び方。
// voice は voxcpm2 と omnivoice で使う録音から作った声の名前で、空ならモデルの声。speaker は voicevox の話者の ID。
type Selection struct {
	engine      Engine
	voice       string
	speaker     int64
	voicevoxURL string
}

// NewSelection は、エンジン・声の名前・話者の ID・VOICEVOX ENGINE の場所を、この順に検証して選び方を作る
// （設計書の「使うエンジンと既定の声を保存する」の検査順）。
func NewSelection(engine, name string, speaker int64, voicevoxURL string) (Selection, error) {
	e := Engine(engine)
	if !e.valid() {
		return Selection{}, ErrInvalidSelectionEngine
	}

	if err := validateName(e, name); err != nil {
		return Selection{}, err
	}

	if speaker < minSpeaker || speaker > maxSpeaker {
		return Selection{}, ErrInvalidSelectionSpeaker
	}

	if err := ValidateVoicevoxURL(voicevoxURL); err != nil {
		return Selection{}, err
	}

	return Selection{engine: e, voice: name, speaker: speaker, voicevoxURL: voicevoxURL}, nil
}

// FromSettings は、保存した声の参照と VOICEVOX ENGINE の場所から選び方を読む。
// 保存していない（空）か形の合わない値は、FallbackRef と DefaultVoicevoxURL に置き換える。
func FromSettings(ref, voicevoxURL string) Selection {
	if ValidateVoicevoxURL(voicevoxURL) != nil {
		voicevoxURL = DefaultVoicevoxURL
	}

	if s, err := parseRef(ref, voicevoxURL); err == nil {
		return s
	}

	// FallbackRef と検証した場所は必ず通るので、誤りは起きない
	return Selection{engine: EngineVoicevox, speaker: fallbackSpeaker, voicevoxURL: voicevoxURL}
}

// ValidateRef は、声の参照の形を確かめる。「voxcpm2:名前」「omnivoice:名前」（名前は空でもよい）「voicevox:話者のID」のどれかでなければ、
// 形の合わない部分のエラーを返す。
func ValidateRef(ref string) error {
	_, err := parseRef(ref, DefaultVoicevoxURL)

	return err
}

// ValidateVoicevoxURL は、VOICEVOX ENGINE の場所が自分の PC の中の http かを、URL を解いて確かめる
// （http で、ホストが 127.0.0.1 か localhost で、ポートがあり、利用者の名前と経路と問い合わせが無い）。
func ValidateVoicevoxURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Opaque != "" ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return ErrInvalidSelectionVoicevoxURL
	}

	if host := u.Hostname(); host != "127.0.0.1" && host != "localhost" {
		return ErrInvalidSelectionVoicevoxURL
	}

	port, err := strconv.Atoi(u.Port())
	if err != nil || port < minPort || port > maxPort {
		return ErrInvalidSelectionVoicevoxURL
	}

	return nil
}

// Ref は、選び方を声の参照の文字列にする（「voxcpm2:名前」「omnivoice:名前」「voicevox:話者のID」）。
func (s Selection) Ref() string {
	if s.engine == EngineVoicevox {
		return string(s.engine) + ":" + strconv.FormatInt(s.speaker, 10)
	}

	return string(s.engine) + ":" + s.voice
}

// Engine は使うエンジンを返す。
func (s Selection) Engine() Engine { return s.engine }

// Voice は録音から作った声の名前を返す。空ならモデルの声。
func (s Selection) Voice() string { return s.voice }

// Speaker は VOICEVOX の話者の ID を返す。
func (s Selection) Speaker() int64 { return s.speaker }

// VoicevoxURL は VOICEVOX ENGINE の場所を返す。
func (s Selection) VoicevoxURL() string { return s.voicevoxURL }

func (e Engine) valid() bool {
	return e == EngineVoxCPM2 || e == EngineOmniVoice || e == EngineVoicevox
}

// validateName は、voxcpm2 と omnivoice では名前が空か声の名前の形かを、voicevox では空かを確かめる。
func validateName(e Engine, name string) error {
	if name == "" {
		return nil
	}

	if e == EngineVoicevox || !namePattern.MatchString(name) {
		return ErrInvalidSelectionVoice
	}

	return nil
}

// parseRef は、声の参照を NewSelection と同じ規則で読む。voicevox では話者の ID、ほかでは声の名前を取り出す。
func parseRef(ref, voicevoxURL string) (Selection, error) {
	engine, rest, ok := strings.Cut(ref, ":")
	if !ok {
		return Selection{}, ErrInvalidSelectionEngine
	}

	if Engine(engine) != EngineVoicevox {
		return NewSelection(engine, rest, fallbackSpeaker, voicevoxURL)
	}

	speaker, err := strconv.ParseInt(rest, 10, 64)
	if err != nil {
		return Selection{}, ErrInvalidSelectionSpeaker
	}

	return NewSelection(engine, "", speaker, voicevoxURL)
}
