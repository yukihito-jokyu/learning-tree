package wails

import (
	"context"
	"encoding/base64"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// voiceUsecase は VoiceService が使う声の画面の操作。
type voiceUsecase interface {
	Page(ctx context.Context) (*usecase.VoicePageOutput, error)
	Save(ctx context.Context, in usecase.SaveVoiceInput) error
	Try(ctx context.Context, in usecase.TryVoiceInput) (*usecase.TryVoiceOutput, error)
}

// VoiceService は画面から呼ぶ声の画面の操作。
type VoiceService struct {
	uc voiceUsecase
}

// NewVoiceService は VoiceService を作る。
func NewVoiceService(uc voiceUsecase) *VoiceService {
	return &VoiceService{uc: uc}
}

// Page は声の画面の値を読む（設計書の「声の画面の値を読む（VoiceService.Page）」）。
func (s *VoiceService) Page(ctx context.Context) (*VoicePageResponse, error) {
	out, err := s.uc.Page(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	// 画面には学習者向けの文（out.Error）だけを渡し、誤りの中身はログにだけ残す
	if out.Cause != nil {
		slog.WarnContext(ctx, "local-tts status", "reason", out.Error, "error", out.Cause)
	}

	// 性能を読めなかった誤りの中身もログにだけ残す。画面は勧めるエンジンの理由の文を示す
	if out.SpecCause != nil {
		slog.WarnContext(ctx, "machine spec", "reason", out.Recommended.Reason, "error", out.SpecCause)
	}

	res := newVoicePageResponse(out)

	return &res, nil
}

// Save は使うエンジンと既定の声を保存する（設計書の「使うエンジンと既定の声を保存する（VoiceService.Save）」）。
func (s *VoiceService) Save(ctx context.Context, req SaveVoiceRequest) error {
	err := s.uc.Save(ctx, usecase.SaveVoiceInput{
		Engine:      req.Selection.Engine,
		Voice:       req.Selection.Voice,
		Speaker:     req.Selection.Speaker,
		VoicevoxURL: req.Selection.VoicevoxURL,
	})
	if err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}

// Try は試しに読む（設計書の「試しに読む（VoiceService.Try）」）。画面にはコードだけを返し、誤りの中身（local-tts の
// 出力の末尾・パス・VOICEVOX ENGINE につながらない理由）はログにだけ残す。表にない誤りは toAppError がログに残す。
func (s *VoiceService) Try(ctx context.Context, req TryVoiceRequest) (*TryVoiceResponse, error) {
	out, err := s.uc.Try(ctx, usecase.TryVoiceInput{
		Text:        req.Text,
		Engine:      req.Selection.Engine,
		Voice:       req.Selection.Voice,
		Speaker:     req.Selection.Speaker,
		VoicevoxURL: req.Selection.VoicevoxURL,
	})
	if err != nil {
		if _, known := usecase.DescribeError(err, fallbackInternal); known {
			slog.WarnContext(ctx, "voice try", "error", err)
		}

		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return &TryVoiceResponse{Wav: base64.StdEncoding.EncodeToString(out.WAV)}, nil
}
