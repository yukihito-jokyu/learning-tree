// Package voiceregistration は、録音から作る声の登録と、その同意の記録（表 voice_registrations の1行）を表す。
package voiceregistration

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const (
	// maxTranscriptLength は、話した内容の文字数の上限（設計書の「声を登録する」の transcript）。
	maxTranscriptLength = 500
	// maxErrorLength は、失敗の理由の文字数の上限（設計書の voice_registrations.error）。
	maxErrorLength = 2000

	// ConsentText は、学習者が確かめた同意の文。画面の同意の確認と同じ文で、行の consent_text に写す。
	ConsentText = "この録音は自分の声か、本人から使う許可を得た声です"
	// InterruptedReason は、起動の回復で声が見つからなかった登録の理由（設計書の確認条件「声の登録がregisteringの間に…」）。
	InterruptedReason = "PCアプリが止まったため中断した"
)

// namePattern は、声の名前の形（英数字・-・_の1〜40文字。local-tts の声の名前）。
var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// State は声の登録の状態。値は設計書の「声の登録の状態」と同じ文字列。
type State string

// 声の登録の状態。
const (
	StateRegistering State = "registering"
	StateRegistered  State = "registered"
	StateFailed      State = "failed"
)

// Submission は、検査に通った名前と話した内容。録音を WAV にする前に、同意・名前・話した内容の順で確かめるために分ける
// （設計書の「声を登録する」の検査順）。
type Submission struct {
	name       string
	transcript string
}

// VoiceRegistration は、声の登録の1行。
type VoiceRegistration struct {
	id               ID
	name             string
	engine           voice.Engine
	recordingSeconds float64
	transcript       string
	consentText      string
	consentedAt      time.Time
	state            State
	errorText        string
	createdAt        time.Time
	updatedAt        time.Time
}

// Record は、保存した1行の値。Reconstruct に渡す。
type Record struct {
	ID               ID
	Name             string
	Engine           voice.Engine
	RecordingSeconds float64
	Transcript       string
	ConsentText      string
	ConsentedAt      time.Time
	State            State
	Error            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewSubmission は、同意・名前・話した内容の順に検証する。同意が false なら ErrInvalidConsent、名前の形が違えば
// ErrInvalidName、話した内容が前後の空白を除いて空か500文字を超えれば ErrInvalidTranscript を返す。
func NewSubmission(name, transcript string, consent bool) (Submission, error) {
	if !consent {
		return Submission{}, ErrInvalidConsent
	}

	if !namePattern.MatchString(name) {
		return Submission{}, ErrInvalidName
	}

	transcript = strings.TrimSpace(transcript)
	if transcript == "" || utf8.RuneCountInString(transcript) > maxTranscriptLength {
		return Submission{}, ErrInvalidTranscript
	}

	return Submission{name: name, transcript: transcript}, nil
}

// Name は声の名前を返す。
func (s Submission) Name() string { return s.name }

// New は、検査に通った名前と話した内容に、確認の文を作るエンジンと WAV にした録音の長さを付けて、登録中の行を作る。
// 同意の文は ConsentText、同意の日時は now にする。エンジンが録音から声を作るもの（voxcpm2・omnivoice）でなければ
// voice.ErrInvalidSelectionEngine を、長さが5秒以上30秒以下でなければ voice.CheckSeconds の誤りを返す。
func New(s Submission, engine voice.Engine, seconds float64, now time.Time) (*VoiceRegistration, error) {
	if engine != voice.EngineVoxCPM2 && engine != voice.EngineOmniVoice {
		return nil, voice.ErrInvalidSelectionEngine
	}

	if err := voice.CheckSeconds(seconds); err != nil {
		return nil, err
	}

	return &VoiceRegistration{
		id:               NewID(),
		name:             s.name,
		engine:           engine,
		recordingSeconds: seconds,
		transcript:       s.transcript,
		consentText:      ConsentText,
		consentedAt:      now,
		state:            StateRegistering,
		createdAt:        now,
		updatedAt:        now,
	}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *VoiceRegistration {
	return &VoiceRegistration{
		id:               r.ID,
		name:             r.Name,
		engine:           r.Engine,
		recordingSeconds: r.RecordingSeconds,
		transcript:       r.Transcript,
		consentText:      r.ConsentText,
		consentedAt:      r.ConsentedAt,
		state:            r.State,
		errorText:        r.Error,
		createdAt:        r.CreatedAt,
		updatedAt:        r.UpdatedAt,
	}
}

// Complete は、登録中の行を登録済みにする（遷移「registering → registered」。voice add が終わり確認の文を読めたときと、
// 起動の回復で声のフォルダに声があったとき）。登録中でなければ ErrInvalidTransition を返す。
func (r *VoiceRegistration) Complete(now time.Time) error {
	if r.state != StateRegistering {
		return ErrInvalidTransition
	}

	r.state = StateRegistered
	r.updatedAt = now

	return nil
}

// Fail は、登録中の行を失敗にし、理由を残す（遷移「registering → failed」）。理由は前後の空白を除き、2000文字を超えれば
// 末尾の2000文字にする（local-tts の出力は末尾に理由がある）。登録中でなければ ErrInvalidTransition を返す。
func (r *VoiceRegistration) Fail(reason string, now time.Time) error {
	if r.state != StateRegistering {
		return ErrInvalidTransition
	}

	runes := []rune(strings.TrimSpace(reason))
	if len(runes) > maxErrorLength {
		runes = runes[len(runes)-maxErrorLength:]
	}

	r.state = StateFailed
	r.errorText = string(runes)
	r.updatedAt = now

	return nil
}

// Replaceable は、同じ名前で登録し直すときに、この行を消して新しい行を作ってよいかを返す（設計書の voice_registrations の
// 「削除の単位と順序」）。失敗の行と、声が local-tts に無くなった登録済みの行だけを消してよい。
func (r *VoiceRegistration) Replaceable(voiceExists bool) bool {
	return r.state == StateFailed || (r.state == StateRegistered && !voiceExists)
}

// ID は識別子を返す。
func (r *VoiceRegistration) ID() ID { return r.id }

// Name は声の名前を返す。
func (r *VoiceRegistration) Name() string { return r.name }

// Engine は確認の文を作ったエンジンを返す。
func (r *VoiceRegistration) Engine() voice.Engine { return r.engine }

// RecordingSeconds は WAV にした録音の長さ（秒）を返す。
func (r *VoiceRegistration) RecordingSeconds() float64 { return r.recordingSeconds }

// Transcript は話した内容を返す。
func (r *VoiceRegistration) Transcript() string { return r.transcript }

// ConsentText は学習者が確かめた同意の文を返す。
func (r *VoiceRegistration) ConsentText() string { return r.consentText }

// ConsentedAt は同意した日時を返す。
func (r *VoiceRegistration) ConsentedAt() time.Time { return r.consentedAt }

// State は状態を返す。
func (r *VoiceRegistration) State() State { return r.state }

// Reason は失敗の理由（列 error）を返す。失敗でなければ空。
func (r *VoiceRegistration) Reason() string { return r.errorText }

// CreatedAt は作った日時を返す。
func (r *VoiceRegistration) CreatedAt() time.Time { return r.createdAt }

// UpdatedAt は最後に変えた日時を返す。
func (r *VoiceRegistration) UpdatedAt() time.Time { return r.updatedAt }
