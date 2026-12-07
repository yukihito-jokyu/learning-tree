package voice_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestNewTrial(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		text      string
		engine    string
		voiceName string
		speaker   int64
		wantRef   string
		wantErr   error
	}{
		{name: "文と登録した声なら作れる", text: "こんにちは。", engine: "voxcpm2", voiceName: "my-voice", wantRef: "voxcpm2:my-voice"},
		{name: "VOICEVOX の話者でも作れる", text: "こんにちは。", engine: "voicevox", speaker: 3, wantRef: "voicevox:3"},
		{name: "文がちょうど200文字なら作れる", text: strings.Repeat("あ", 200), engine: "omnivoice", wantRef: "omnivoice:"},
		{name: "文が201文字なら断る", text: strings.Repeat("あ", 201), engine: "omnivoice", wantErr: voice.ErrInvalidText},
		{name: "文が空なら断る", text: "", engine: "omnivoice", wantErr: voice.ErrInvalidText},
		{name: "文が空白だけなら断る", text: " 　\n", engine: "omnivoice", wantErr: voice.ErrInvalidText},
		{name: "選べないエンジンなら断る", text: "こんにちは。", engine: "s2", wantErr: voice.ErrInvalidSelectionEngine},
		{
			name:    "文と選び方の両方が違えば、文の誤りを先に返す",
			text:    "",
			engine:  "s2",
			wantErr: voice.ErrInvalidText,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := voice.NewTrial(tt.text, tt.engine, tt.voiceName, tt.speaker, localURL)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewTrial() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Text() != tt.text || got.Selection().Ref() != tt.wantRef {
				t.Errorf("NewTrial() = %q %q, want %q %q", got.Text(), got.Selection().Ref(), tt.text, tt.wantRef)
			}
		})
	}
}
