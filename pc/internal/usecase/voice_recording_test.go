package usecase

import (
	"encoding/base64"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestVoiceUsecase_CheckRecording(t *testing.T) {
	t.Parallel()

	rec := base64.StdEncoding.EncodeToString([]byte("recording"))
	unreadable := fmt.Errorf("ffmpeg: %w", ErrRecordingUnreadable)

	tests := []struct {
		name         string
		converter    *fakeRecordingConverter
		input        CheckRecordingInput
		want         CheckRecordingOutput
		wantMeasured []string
		wantErr      error
		wantSeconds  float64
	}{
		{
			name:         "WAV にした長さを返す",
			converter:    &fakeRecordingConverter{seconds: 12.5},
			input:        CheckRecordingInput{Recording: rec, Ext: "webm"},
			want:         CheckRecordingOutput{Seconds: 12.5},
			wantMeasured: []string{"webm 9 30"},
		},
		{
			name:         "ちょうど5秒なら受ける",
			converter:    &fakeRecordingConverter{seconds: 5},
			input:        CheckRecordingInput{Recording: rec, Ext: "m4a"},
			want:         CheckRecordingOutput{Seconds: 5},
			wantMeasured: []string{"m4a 9 30"},
		},
		{
			name:         "5秒に足りなければ、測った長さを付けて断る",
			converter:    &fakeRecordingConverter{seconds: 3.2},
			input:        CheckRecordingInput{Recording: rec, Ext: "mp4"},
			wantMeasured: []string{"mp4 9 30"},
			wantErr:      voice.ErrInvalidRecording,
			wantSeconds:  3.2,
		},
		{
			name:         "30秒を超えたら、測った長さを付けて断る",
			converter:    &fakeRecordingConverter{seconds: 30.5},
			input:        CheckRecordingInput{Recording: rec, Ext: "wav"},
			wantMeasured: []string{"wav 9 30"},
			wantErr:      voice.ErrInvalidRecording,
			wantSeconds:  30.5,
		},
		{
			name:      "受けない拡張子なら、FFmpeg を呼ばずに断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input:     CheckRecordingInput{Recording: rec, Ext: "flac"},
			wantErr:   voice.ErrInvalidExt,
		},
		{
			name:      "空の録音なら、FFmpeg を呼ばずに断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input:     CheckRecordingInput{Recording: "", Ext: "wav"},
			wantErr:   voice.ErrInvalidRecording,
		},
		{
			name:      "base64 として読めない録音は、空の録音と同じく断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input:     CheckRecordingInput{Recording: "not base64!", Ext: "wav"},
			wantErr:   voice.ErrInvalidRecording,
		},
		{
			name:      "20MiBを超えたら、FFmpeg を呼ばずに断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input: CheckRecordingInput{
				Recording: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", voice.MaxRecordingBytes+1))),
				Ext:       "wav",
			},
			wantErr: voice.ErrInvalidRecording,
		},
		{
			name:         "FFmpeg が変換できなければ、録音の誤りにする",
			converter:    &fakeRecordingConverter{err: unreadable},
			input:        CheckRecordingInput{Recording: rec, Ext: "ogg"},
			wantMeasured: []string{"ogg 9 30"},
			wantErr:      ErrRecordingUnreadable,
		},
		{
			name:         "FFmpeg が無ければ、そのことを包んで返す",
			converter:    &fakeRecordingConverter{err: ErrFFmpegMissing},
			input:        CheckRecordingInput{Recording: rec, Ext: "aac"},
			wantMeasured: []string{"aac 9 30"},
			wantErr:      ErrFFmpegMissing,
		},
		{
			name:         "シェルが答えなければ、録音の誤りにせずそのことを包んで返す",
			converter:    &fakeRecordingConverter{err: ErrShellNoAnswer},
			input:        CheckRecordingInput{Recording: rec, Ext: "webm"},
			wantMeasured: []string{"webm 9 30"},
			wantErr:      ErrShellNoAnswer,
		},
		{
			name:         "30秒を超えて測った長さは、WAV にしなくてもその長さで断る",
			converter:    &fakeRecordingConverter{seconds: 3600},
			input:        CheckRecordingInput{Recording: rec, Ext: "webm"},
			wantMeasured: []string{"webm 9 30"},
			wantErr:      voice.ErrInvalidRecording,
			wantSeconds:  3600,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewVoiceUsecase(
				&fakeAppSettingRepository{settings: map[string]string{}},
				fakeTxManager{},
				&fakeLocalTTSClient{err: errFake},
				&fakeVoicevoxClient{err: errFake},
				tt.converter,
			)

			got, err := uc.CheckRecording(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CheckRecording() error = %v, want %v", err, tt.wantErr)
			}

			if !reflect.DeepEqual(tt.converter.measured, tt.wantMeasured) {
				t.Errorf("measured = %+v, want %+v", tt.converter.measured, tt.wantMeasured)
			}

			if tt.wantErr != nil {
				assertRecordingErr(t, err, tt.wantSeconds)

				return
			}

			if *got != tt.want {
				t.Errorf("CheckRecording() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// assertRecordingErr は、変換できなかった誤りも録音の誤りとして見分けられることと、長さの誤りに測った長さが付くことを確かめる。
func assertRecordingErr(t *testing.T, err error, wantSeconds float64) {
	t.Helper()

	if errors.Is(err, ErrShellNoAnswer) && errors.Is(err, voice.ErrInvalidRecording) {
		t.Errorf("CheckRecording() error = %v, want 録音の誤りにしない", err)
	}

	if errors.Is(err, ErrRecordingUnreadable) && !errors.Is(err, voice.ErrInvalidRecording) {
		t.Errorf("CheckRecording() error = %v, want ErrInvalidRecording も包む", err)
	}

	secondsErr, ok := errors.AsType[*voice.SecondsError](err)
	if wantSeconds == 0 {
		if ok {
			t.Errorf("CheckRecording() error = %v, want 長さなし", err)
		}

		return
	}

	if !ok || secondsErr.Seconds != wantSeconds {
		t.Errorf("CheckRecording() error = %v, want %v 秒の長さ", err, wantSeconds)
	}
}
