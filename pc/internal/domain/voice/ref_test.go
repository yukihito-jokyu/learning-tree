package voice_test

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestNewSelectionFromRef(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ref     string
		wantRef string
		wantErr error
	}{
		{name: "録音から作った声の参照を読む", ref: "voxcpm2:my-voice", wantRef: "voxcpm2:my-voice"},
		{name: "名前が空ならモデルの声として読む", ref: "omnivoice:", wantRef: "omnivoice:"},
		{name: "VOICEVOX の話者の参照を読む", ref: "voicevox:8", wantRef: "voicevox:8"},
		{name: "区切りの無い参照は ErrInvalidSelectionEngine", ref: "voicevox", wantErr: voice.ErrInvalidSelectionEngine},
		{name: "知らないエンジンは ErrInvalidSelectionEngine", ref: "s2:a", wantErr: voice.ErrInvalidSelectionEngine},
		{
			name:    "声の名前に空白があれば ErrInvalidSelectionVoice",
			ref:     "voxcpm2:my voice",
			wantErr: voice.ErrInvalidSelectionVoice,
		},
		{name: "話者が数でなければ ErrInvalidSelectionSpeaker", ref: "voicevox:a", wantErr: voice.ErrInvalidSelectionSpeaker},
		{name: "話者が空なら ErrInvalidSelectionSpeaker", ref: "voicevox:", wantErr: voice.ErrInvalidSelectionSpeaker},
		{name: "話者が負なら ErrInvalidSelectionSpeaker", ref: "voicevox:-1", wantErr: voice.ErrInvalidSelectionSpeaker},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := voice.NewSelectionFromRef(tt.ref, localURL)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSelectionFromRef() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && got.Ref() != tt.wantRef {
				t.Errorf("NewSelectionFromRef() = %s, want %s", got.Ref(), tt.wantRef)
			}
		})
	}
}
