package main

import (
	"context"

	"learningtree/pc/internal/core"
	"learningtree/pc/internal/tts"
)

// VoiceService は声の画面（設定 › 声）から呼ぶ窓口。中核は CoreService が用意したものを使う。
type VoiceService struct{ cs *CoreService }

// Page は性能・勧めるエンジン・保存した設定・エンジンの状態・登録した声・VOICEVOX の話者を返す。
func (s *VoiceService) Page(ctx context.Context) (core.VoicePage, error) {
	return s.cs.c.VoicePage(ctx)
}

// Save は使うエンジンと声を保存する。
func (s *VoiceService) Save(ctx context.Context, sel tts.Selection) error {
	return s.cs.c.SaveSelection(ctx, sel)
}

// Try は文を指定の声で読み、WAV を返す（画面では base64 の文字列で受ける）。
func (s *VoiceService) Try(ctx context.Context, text string, sel tts.Selection) ([]byte, error) {
	return s.cs.c.Try(ctx, text, sel)
}

// Add は録音から声を登録し、確認の文の WAV を返す。録音は base64 の文字列で受ける。
func (s *VoiceService) Add(ctx context.Context, in core.AddVoiceInput) (core.AddVoiceResult, error) {
	return s.cs.c.AddVoice(ctx, in)
}

// CheckRecording は録音を WAV にして長さ（秒）を返す。5〜30 秒でなければエラーにする（登録の前に画面で確かめる）。
func (s *VoiceService) CheckRecording(ctx context.Context, recording []byte, ext string) (float64, error) {
	return s.cs.c.CheckRecording(ctx, recording, ext)
}
