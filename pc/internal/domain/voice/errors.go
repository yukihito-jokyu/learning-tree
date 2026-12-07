package voice

import (
	"errors"
	"fmt"
)

// 声の選び方のエラー。名前は設計書の「使うエンジンと既定の声を保存する」の要求の項目（selection.engine など）から作る。
var (
	ErrInvalidSelectionEngine      = errors.New("voice: invalid selection engine")
	ErrInvalidSelectionVoice       = errors.New("voice: invalid selection voice")
	ErrInvalidSelectionSpeaker     = errors.New("voice: invalid selection speaker")
	ErrInvalidSelectionVoicevoxURL = errors.New("voice: invalid selection voicevox url")
	// ErrInvalidText は、試しに読む文（設計書の「試しに読む」の text）が空か長すぎることを表す。
	ErrInvalidText = errors.New("voice: invalid text")
)

// 読んだ PC の性能のエラー。名前は検証する値（cpu・memory・gpu・vram。memory と vram はバイト数）から作る。
// 画面には返さず、使う側が「性能を読めなかった」として扱う。
var (
	ErrInvalidSpecCPU    = errors.New("voice: invalid spec cpu")
	ErrInvalidSpecMemory = errors.New("voice: invalid spec memory")
	ErrInvalidSpecGPU    = errors.New("voice: invalid spec gpu")
	ErrInvalidSpecVRAM   = errors.New("voice: invalid spec vram")
)

// 録音のエラー。名前は設計書の「録音を確かめる（VoiceService.CheckRecording）」の要求の項目（recording・ext）から作る。
var (
	ErrInvalidRecording = errors.New("voice: invalid recording")
	ErrInvalidExt       = errors.New("voice: invalid ext")
)

// SecondsError は、録音の長さが受ける範囲の外にあることと、測った長さ（設計書の「録音を確かめる」の「長さの誤りの文には
// 測った長さを入れる」）。Err は ErrInvalidRecording で、errors.Is で見分ける。
type SecondsError struct {
	Err     error
	Seconds float64
}

func (e *SecondsError) Error() string {
	return fmt.Sprintf("%s: %.2f seconds", e.Err, e.Seconds)
}

func (e *SecondsError) Unwrap() error { return e.Err }
