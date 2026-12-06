package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// CheckRecordingInput は、録音を確かめるときの入力（設計書の「録音を確かめる（VoiceService.CheckRecording）」の recording と ext）。
// Recording は録音のバイト列の base64。
type CheckRecordingInput struct {
	Recording string
	Ext       string
}

// CheckRecordingOutput は、WAV にした録音の長さ（秒）。
type CheckRecordingOutput struct {
	Seconds float64
}

// CheckRecording は、録音を拡張子・大きさ・変換・長さの順に確かめ、WAV にした長さを返す（設計書の「録音を確かめる」）。
// 状態は変えない。base64 として読めない録音は、空の録音と同じく断る。
func (uc *VoiceUsecase) CheckRecording(ctx context.Context, in CheckRecordingInput) (*CheckRecordingOutput, error) {
	data, err := base64.StdEncoding.DecodeString(in.Recording)
	if err != nil {
		data = nil
	}

	rec, err := voice.NewRecording(data, in.Ext)
	if err != nil {
		return nil, err
	}

	seconds, err := uc.recordings.Measure(ctx, rec.Data(), rec.Ext(), voice.MaxRecordingSeconds)
	if err != nil {
		if errors.Is(err, ErrRecordingUnreadable) {
			return nil, fmt.Errorf("measure recording: %w: %w", voice.ErrInvalidRecording, err)
		}

		return nil, fmt.Errorf("measure recording: %w", err)
	}

	if err = voice.CheckSeconds(seconds); err != nil {
		return nil, err
	}

	return &CheckRecordingOutput{Seconds: seconds}, nil
}
