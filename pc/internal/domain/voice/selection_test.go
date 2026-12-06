package voice_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const localURL = "http://127.0.0.1:50021"

// spoofedURL は、設計書の「使うエンジンと既定の声を保存する」にある、前方一致をごまかす場所の例。
const spoofedURL = "http://127.0.0.1:1@example.com/" //nolint:gosec // G101: 利用者の名前の形をした試しの値で、資格情報ではない

func TestNewSelection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		engine      string
		voiceName   string
		speaker     int64
		voicevoxURL string
		wantRef     string
		wantErr     error
	}{
		{
			name:        "voxcpm2 と登録した声の名前なら作れる",
			engine:      "voxcpm2",
			voiceName:   "my-voice",
			voicevoxURL: localURL,
			wantRef:     "voxcpm2:my-voice",
		},
		{name: "omnivoice で名前が空ならモデルの声になる", engine: "omnivoice", voicevoxURL: localURL, wantRef: "omnivoice:"},
		{name: "voicevox と話者3なら作れる", engine: "voicevox", speaker: 3, voicevoxURL: localURL, wantRef: "voicevox:3"},
		{name: "localhost の場所でも作れる", engine: "voicevox", voicevoxURL: "http://localhost:50021/", wantRef: "voicevox:0"},
		{
			name:        "声の名前がちょうど40文字なら作れる",
			engine:      "voxcpm2",
			voiceName:   strings.Repeat("a", 40),
			voicevoxURL: localURL,
			wantRef:     "voxcpm2:" + strings.Repeat("a", 40),
		},
		{
			name:        "話者の ID が上限ちょうどなら作れる",
			engine:      "voicevox",
			speaker:     math.MaxInt32,
			voicevoxURL: localURL,
			wantRef:     "voicevox:2147483647",
		},
		{
			name:        "エンジンが s2 なら ErrInvalidSelectionEngine",
			engine:      "s2",
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionEngine,
		},
		{
			name:        "エンジンが空なら ErrInvalidSelectionEngine",
			engine:      "",
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionEngine,
		},
		{
			name:        "エンジンの誤りは声の名前の誤りより先に返す",
			engine:      "x",
			voiceName:   "あ",
			speaker:     -1,
			voicevoxURL: "",
			wantErr:     voice.ErrInvalidSelectionEngine,
		},
		{
			name:        "声の名前が41文字なら ErrInvalidSelectionVoice",
			engine:      "voxcpm2",
			voiceName:   strings.Repeat("a", 41),
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionVoice,
		},
		{
			name:        "声の名前に空白があれば ErrInvalidSelectionVoice",
			engine:      "omnivoice",
			voiceName:   "my voice",
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionVoice,
		},
		{
			name:        "voicevox で声の名前があれば ErrInvalidSelectionVoice",
			engine:      "voicevox",
			voiceName:   "my-voice",
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionVoice,
		},
		{
			name:        "話者の ID が負なら ErrInvalidSelectionSpeaker",
			engine:      "voicevox",
			speaker:     -1,
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionSpeaker,
		},
		{
			name:        "話者の ID が上限 + 1 なら ErrInvalidSelectionSpeaker",
			engine:      "voicevox",
			speaker:     math.MaxInt32 + 1,
			voicevoxURL: localURL,
			wantErr:     voice.ErrInvalidSelectionSpeaker,
		},
		{
			name:        "場所が https なら ErrInvalidSelectionVoicevoxURL",
			engine:      "voicevox",
			voicevoxURL: "https://127.0.0.1:50021",
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:        "場所が外の住所なら ErrInvalidSelectionVoicevoxURL",
			engine:      "voicevox",
			voicevoxURL: "http://example.com:50021",
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:        "利用者の名前で前方一致をごまかした場所は ErrInvalidSelectionVoicevoxURL",
			engine:      "voicevox",
			voicevoxURL: spoofedURL,
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:        "ポートの無い場所は ErrInvalidSelectionVoicevoxURL",
			engine:      "voicevox",
			voicevoxURL: "http://127.0.0.1",
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:        "ポートが 65536 なら ErrInvalidSelectionVoicevoxURL",
			engine:      "voicevox",
			voicevoxURL: "http://127.0.0.1:65536",
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:        "経路のある場所は ErrInvalidSelectionVoicevoxURL",
			engine:      "voicevox",
			voicevoxURL: "http://127.0.0.1:50021/speakers",
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:        "場所が空なら ErrInvalidSelectionVoicevoxURL",
			engine:      "voxcpm2",
			voicevoxURL: "",
			wantErr:     voice.ErrInvalidSelectionVoicevoxURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := voice.NewSelection(tt.engine, tt.voiceName, tt.speaker, tt.voicevoxURL)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSelection() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Ref() != tt.wantRef || got.VoicevoxURL() != tt.voicevoxURL {
				t.Errorf(
					"NewSelection() = (%s, %s), want (%s, %s)",
					got.Ref(),
					got.VoicevoxURL(),
					tt.wantRef,
					tt.voicevoxURL,
				)
			}
		})
	}
}

func TestFromSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		ref         string
		voicevoxURL string
		wantEngine  voice.Engine
		wantVoice   string
		wantSpeaker int64
		wantURL     string
	}{
		{
			name:        "録音から作った声の参照を読む",
			ref:         "omnivoice:my-voice",
			voicevoxURL: "http://localhost:50022",
			wantEngine:  voice.EngineOmniVoice,
			wantVoice:   "my-voice",
			wantSpeaker: 3,
			wantURL:     "http://localhost:50022",
		},
		{
			name:        "モデルの声の参照を読む",
			ref:         "voxcpm2:",
			voicevoxURL: localURL,
			wantEngine:  voice.EngineVoxCPM2,
			wantSpeaker: 3,
			wantURL:     localURL,
		},
		{
			name:        "VOICEVOX の話者の参照を読む",
			ref:         "voicevox:8",
			voicevoxURL: localURL,
			wantEngine:  voice.EngineVoicevox,
			wantSpeaker: 8,
			wantURL:     localURL,
		},
		{name: "保存していなければ voicevox:3 と既定の場所にする", wantEngine: voice.EngineVoicevox, wantSpeaker: 3, wantURL: localURL},
		{
			name:        "話者が数でない参照は voicevox:3 にする",
			ref:         "voicevox:a",
			voicevoxURL: localURL,
			wantEngine:  voice.EngineVoicevox,
			wantSpeaker: 3,
			wantURL:     localURL,
		},
		{
			name:        "外の場所は既定の場所にする",
			ref:         "voicevox:1",
			voicevoxURL: "http://example.com:1",
			wantEngine:  voice.EngineVoicevox,
			wantSpeaker: 1,
			wantURL:     localURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := voice.FromSettings(tt.ref, tt.voicevoxURL)
			if got.Engine() != tt.wantEngine || got.Voice() != tt.wantVoice || got.Speaker() != tt.wantSpeaker ||
				got.VoicevoxURL() != tt.wantURL {
				t.Errorf(
					"FromSettings() = (%s, %s, %d, %s), want (%s, %s, %d, %s)",
					got.Engine(),
					got.Voice(),
					got.Speaker(),
					got.VoicevoxURL(),
					tt.wantEngine,
					tt.wantVoice,
					tt.wantSpeaker,
					tt.wantURL,
				)
			}
		})
	}
}

func TestValidateRef(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ref     string
		wantErr error
	}{
		{name: "voicevox の話者の参照は通る", ref: "voicevox:3"},
		{name: "モデルの声の参照は通る", ref: "omnivoice:"},
		{name: "区切りの無い参照は ErrInvalidSelectionEngine", ref: "voicevox", wantErr: voice.ErrInvalidSelectionEngine},
		{name: "負の話者は ErrInvalidSelectionSpeaker", ref: "voicevox:-1", wantErr: voice.ErrInvalidSelectionSpeaker},
		{name: "形の違う名前は ErrInvalidSelectionVoice", ref: "voxcpm2:あ", wantErr: voice.ErrInvalidSelectionVoice},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := voice.ValidateRef(tt.ref); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateRef() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
