package voiceregistration

import "errors"

// 声の登録の集約のエラー。名前は設計書の「声を登録する（VoiceService.Add）」の要求の項目（name・transcript・consent）から作る。
// ErrInvalidName は、名前の形が違うときと、名前が既にあるとき（local-tts の声か、残す登録の行）の両方を表す。
var (
	ErrInvalidName       = errors.New("voiceregistration: invalid name")
	ErrInvalidTranscript = errors.New("voiceregistration: invalid transcript")
	ErrInvalidConsent    = errors.New("voiceregistration: invalid consent")
	ErrNotFound          = errors.New("voiceregistration: not found")
	ErrInvalidTransition = errors.New("voiceregistration: invalid transition")
)
