package voice_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestNewRecording(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    []byte
		ext     string
		wantErr error
	}{
		{name: "webm の録音なら作れる", data: []byte("rec"), ext: "webm"},
		{name: "aac の録音なら作れる", data: []byte("rec"), ext: "aac"},
		{name: "ちょうど20MiBなら作れる", data: make([]byte, voice.MaxRecordingBytes), ext: "wav"},
		{
			name:    "20MiBを1バイト超えたら断る",
			data:    make([]byte, voice.MaxRecordingBytes+1),
			ext:     "wav",
			wantErr: voice.ErrInvalidRecording,
		},
		{name: "空の録音は断る", data: nil, ext: "mp3", wantErr: voice.ErrInvalidRecording},
		{name: "受けない拡張子は断る", data: []byte("rec"), ext: "flac", wantErr: voice.ErrInvalidExt},
		{name: "先頭の . が付いた拡張子は断る", data: []byte("rec"), ext: ".wav", wantErr: voice.ErrInvalidExt},
		{name: "大文字の拡張子は断る", data: []byte("rec"), ext: "WAV", wantErr: voice.ErrInvalidExt},
		{name: "拡張子と大きさの両方が違えば、拡張子の誤りを先に返す", data: nil, ext: "", wantErr: voice.ErrInvalidExt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := voice.NewRecording(tt.data, tt.ext)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewRecording() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !bytes.Equal(got.Data(), tt.data) || got.Ext() != tt.ext {
				t.Errorf(
					"NewRecording() = %d bytes %q, want %d bytes %q",
					len(got.Data()),
					got.Ext(),
					len(tt.data),
					tt.ext,
				)
			}
		})
	}
}

func TestCheckSeconds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		seconds float64
		wantErr bool
	}{
		{name: "ちょうど5秒なら受ける", seconds: 5},
		{name: "ちょうど30秒なら受ける", seconds: 30},
		{name: "5秒に足りなければ断る", seconds: 4.99, wantErr: true},
		{name: "30秒を超えたら断る", seconds: 30.01, wantErr: true},
		{name: "0秒は断る", seconds: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := voice.CheckSeconds(tt.seconds)
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("CheckSeconds() error = %v, want nil", err)
				}

				return
			}

			secondsErr, ok := errors.AsType[*voice.SecondsError](err)
			if !ok || !errors.Is(err, voice.ErrInvalidRecording) || secondsErr.Seconds != tt.seconds {
				t.Errorf("CheckSeconds() error = %v, want ErrInvalidRecording with %v seconds", err, tt.seconds)
			}
		})
	}
}
