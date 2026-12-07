package voice_test

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestEngines(t *testing.T) {
	t.Parallel()

	want := []voice.Engine{voice.EngineVoxCPM2, voice.EngineOmniVoice, voice.EngineVoicevox}
	if got := voice.Engines(); !slices.Equal(got, want) {
		t.Errorf("Engines() = %v, want %v", got, want)
	}
}

func TestEngine_Clones(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input voice.Engine
		want  bool
	}{
		{name: "voxcpm2 は録音から声を作れる", input: voice.EngineVoxCPM2, want: true},
		{name: "omnivoice は録音から声を作れる", input: voice.EngineOmniVoice, want: true},
		{name: "voicevox は録音から声を作れない", input: voice.EngineVoicevox, want: false},
		{name: "知らないエンジンは録音から声を作れない", input: voice.Engine("s2"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.input.Clones(); got != tt.want {
				t.Errorf("Clones() = %v, want %v", got, tt.want)
			}
		})
	}
}
