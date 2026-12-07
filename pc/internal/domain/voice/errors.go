package voice

import "errors"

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
