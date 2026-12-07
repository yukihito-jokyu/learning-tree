package voice_test

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestNarrationHash(t *testing.T) {
	t.Parallel()

	const ssml = `<speak><mark name="c0"/><s>こんにちは</s><mark name="c0e"/></speak>`

	tests := []struct {
		name  string
		ssml  string
		ref   string
		joint string // SHA-256 にかける文字
	}{
		{
			name: "VOICEVOX の話者は、voice を声の参照、engine を voicevox にする", ssml: ssml, ref: "voicevox:3",
			joint: ssml + "\nlocal\nvoicevox:3\nvoicevox",
		},
		{
			name: "録音から作った声は、voice を声の参照にする", ssml: ssml, ref: "voxcpm2:learner",
			joint: ssml + "\nlocal\nvoxcpm2:learner\nvoxcpm2",
		},
		{
			name: "モデルの声は、声の名前の無い参照にする", ssml: ssml, ref: "omnivoice:",
			joint: ssml + "\nlocal\nomnivoice:\nomnivoice",
		},
		{
			name: "SSML の改行や空白もそのまま含める", ssml: ssml + "\n", ref: "voicevox:3",
			joint: ssml + "\n\nlocal\nvoicevox:3\nvoicevox",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sel, err := voice.NewSelectionFromRef(tt.ref, voice.DefaultVoicevoxURL)
			if err != nil {
				t.Fatal(err)
			}

			sum := sha256.Sum256([]byte(tt.joint))
			if got, want := voice.NarrationHash(tt.ssml, sel), hex.EncodeToString(sum[:])[:16]; got != want {
				t.Errorf("NarrationHash() = %q, want %q", got, want)
			}
		})
	}
}

func TestMissingMarks(t *testing.T) {
	t.Parallel()

	const ssml = `<speak><mark name="c0"/><s>一つ目</s><mark name="c0e"/><break time="350ms"/>` +
		`<mark name='c1' /><s>二つ目</s><mark name="c1e"/></speak>`

	tests := []struct {
		name  string
		ssml  string
		marks []string
		want  []string
	}{
		{name: "全ての印があれば空", ssml: ssml, marks: []string{"c0", "c0e", "c1", "c1e"}},
		{name: "順が違っても、そろっていれば空", ssml: ssml, marks: []string{"c1e", "c1", "c0e", "c0"}},
		{name: "足りない印を SSML の順に返す", ssml: ssml, marks: []string{"c0", "c1e"}, want: []string{"c0e", "c1"}},
		{name: "記録が無ければ全ての印", ssml: ssml, want: []string{"c0", "c0e", "c1", "c1e"}},
		{name: "印の無い SSML は空", ssml: "<speak><s>あ</s></speak>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := voice.MissingMarks(tt.ssml, tt.marks); !slices.Equal(got, tt.want) {
				t.Errorf("MissingMarks() = %q, want %q", got, tt.want)
			}
		})
	}
}
