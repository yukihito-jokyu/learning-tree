package voice

import "slices"

const (
	// MaxRecordingBytes は、録音の大きさの上限（設計書の「録音を確かめる（VoiceService.CheckRecording）」の20MiB）。
	MaxRecordingBytes = 20 << 20
	// minRecordingSeconds と maxRecordingSeconds は、受ける録音の長さ（等号を含む。local-tts の録音の目安）。
	minRecordingSeconds = 5
	maxRecordingSeconds = 30
)

// recordingExts は、受ける録音の拡張子（先頭の . を除く）。
var recordingExts = []string{"webm", "mp4", "m4a", "wav", "mp3", "ogg", "aac"}

// Recording は、声を作るために受けた録音のバイト列と、その拡張子。
type Recording struct {
	data []byte
	ext  string
}

// NewRecording は、拡張子・大きさの順に検証して録音を作る（設計書の「録音を確かめる」の検査順の前の2つ）。
// 大きさは1バイト以上 MaxRecordingBytes 以下にする。
func NewRecording(data []byte, ext string) (Recording, error) {
	if !slices.Contains(recordingExts, ext) {
		return Recording{}, ErrInvalidExt
	}

	if len(data) == 0 || len(data) > MaxRecordingBytes {
		return Recording{}, ErrInvalidRecording
	}

	return Recording{data: data, ext: ext}, nil
}

// Data は録音のバイト列を返す。
func (r Recording) Data() []byte { return r.data }

// Ext は録音の拡張子（先頭の . を除く）を返す。
func (r Recording) Ext() string { return r.ext }

// CheckSeconds は、WAV にした録音の長さが5秒以上30秒以下かを確かめる（設計書の「録音を確かめる」の検査順の最後）。
// 外れたら、測った長さを持つ *SecondsError を返す。
func CheckSeconds(seconds float64) error {
	if seconds < minRecordingSeconds || seconds > maxRecordingSeconds {
		return &SecondsError{Err: ErrInvalidRecording, Seconds: seconds}
	}

	return nil
}
