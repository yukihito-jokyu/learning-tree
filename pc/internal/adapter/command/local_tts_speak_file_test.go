//go:build !windows

package command

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestLocalTTSClient_SpeakFile(t *testing.T) {
	t.Parallel()

	const wrote = "printf 'RIFF-voice' > output.wav\nprintf '{\"audio_seconds\": 1.75, \"marks\": []}' > output.json\n"

	tests := []struct {
		name       string
		noLocalTTS bool
		uv         string // speakRecorder の後に続ける台本
		// exists なら、置く場所に前の WAV を置いておく（作り直しは上書きする）
		exists      bool
		want        float64
		wantErr     error
		wantStep    string // 空でなければ、*usecase.StepError の Output に含む文
		wantErrText string // 空でなければ、エラーの文に含む文
		stop        bool
		cause       error
	}{
		{
			name: "speak の WAV を足りない親のフォルダを作って置き、同じ名前の JSON の長さを返す",
			uv:   wrote, want: 1.75,
		},
		{
			name: "前の WAV があれば上書きする", uv: wrote, exists: true, want: 1.75,
		},
		{
			name:     "speak が失敗すれば、出力の末尾を持つ StepError にして WAV を置かない",
			uv:       "echo 'ERROR: model missing' >&2\nexit 1\n",
			wantStep: "local-tts speak: exit status 1: ERROR: model missing",
		},
		{
			name:     "取り消しで止めたら、止めた理由（context.Cause）を文に足し、WAV を置かない",
			uv:       "touch started\nsleep 30\n",
			stop:     true,
			cause:    usecase.ErrRequestCanceled,
			wantStep: "local-tts speak: signal: killed: usecase: request canceled",
		},
		{
			name:        "長さの JSON に audio_seconds が無ければ失敗にして、WAV を置かない",
			uv:          "printf 'RIFF' > output.wav\nprintf '{}' > output.json\n",
			wantErrText: "no audio_seconds",
		},
		{
			name:       "local-tts を展開していなければ失敗にする",
			noLocalTTS: true,
			wantErr:    usecase.ErrLocalTTSMissing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := t.TempDir()
			c := newTTSFixture(t, ttsFixture{noLocalTTS: tt.noLocalTTS, uv: speakRecorder(rec) + tt.uv})
			dst := speakFileDst(t, tt.exists)

			got, err := c.SpeakFile(
				stoppingContext(t, c, "speak-", tt.stop, tt.cause),
				usecase.TTSSpeech{Text: "こんにちは。", Engine: "voxcpm2"},
				dst,
			)

			// 一時のフォルダは、成功しても失敗しても返す前に消し、置く場所に書きかけの一時のファイルを残さない
			checkNoSpeakDir(t, c)
			checkOnlyWAV(t, dst, err == nil || tt.exists)

			if !matchSpeakFileErr(err, tt.wantErr, tt.wantStep, tt.wantErrText) {
				t.Fatalf(
					"SpeakFile() error = %v, want %v / StepError %q / %q",
					err,
					tt.wantErr,
					tt.wantStep,
					tt.wantErrText,
				)
			}

			if err == nil {
				checkPlacedWAV(t, dst, got, tt.want)
			}
		})
	}
}

// speakFileDst は、まだ無い親のフォルダの中の WAV の場所を返す。exists なら、その場所に前の WAV を置いておく。
func speakFileDst(t *testing.T, exists bool) string {
	t.Helper()

	dst := filepath.Join(t.TempDir(), "deck", "voice", "try.wav")
	if !exists {
		return dst
	}

	mkdirTTS(t, filepath.Dir(dst))

	if err := os.WriteFile(dst, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	return dst
}

// checkPlacedWAV は、返した長さと、置いた WAV の中身を確かめる。
func checkPlacedWAV(t *testing.T, dst string, got, want float64) {
	t.Helper()

	if got != want {
		t.Errorf("SpeakFile() = %v, want %v", got, want)
	}

	if wav, err := os.ReadFile(dst); err != nil || string(wav) != "RIFF-voice" {
		t.Errorf("置いた WAV = %q (%v), want RIFF-voice", wav, err)
	}
}

// matchSpeakFileErr は、step があれば Output に step を含む *usecase.StepError か、text があれば文に text を含むか、
// どちらも空なら errors.Is(err, want) かを返す。
func matchSpeakFileErr(err, want error, step, text string) bool {
	switch {
	case step != "":
		return matchPlanErr(err, nil, step)
	case text != "":
		return err != nil && strings.Contains(err.Error(), text)
	default:
		return errors.Is(err, want)
	}
}

// checkOnlyWAV は、置く場所のフォルダに、wav なら WAV だけがあり、そうでなければ何も無いことを確かめる。
func checkOnlyWAV(t *testing.T, dst string, wav bool) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Dir(dst))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}

	want := []string{}
	if wav {
		want = []string{filepath.Base(dst)}
	}

	if !slices.Equal(names, want) {
		t.Errorf("置く場所のファイル = %q, want %q", names, want)
	}
}
