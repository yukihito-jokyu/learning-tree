//go:build !windows

package command

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestFFmpegClient_Measure(t *testing.T) {
	t.Parallel()

	// 12秒の WAV。FFmpeg が data の前に別のチャンク（大きさが奇数）を書いても読めることも確かめる
	twelve := wavBytes(
		t,
		[]wavChunk{{id: "fmt ", size: 16}, {id: "LIST", size: 5}, {id: "data", size: 12 * recordingBytesPerSecond}},
	)

	// 台本の FFmpeg。受けた引数を1回ごとに1行で残し、出力が - なら $PCM バイトの PCM を標準出力へ流し、ほかは $WAV を写す
	script := `cat input.webm > "$ARGS_DIR/input"; echo "$@" >> "$ARGS_DIR/args"` + "\n" +
		`for a; do out=$a; done` + "\n" +
		`if [ "$out" = - ]; then head -c "$PCM" /dev/zero; else cp "$WAV" "$out"; fi` + "\n"
	measureArgs := "-nostdin -hide_banner -loglevel error -i input.webm -vn -map_metadata -1 " +
		"-ac 1 -ar 24000 -c:a pcm_s16le -f s16le -"
	wavArgs := "-nostdin -hide_banner -loglevel error -i input.webm -vn -map_metadata -1 " +
		"-ac 1 -ar 24000 -c:a pcm_s16le -t 30 -bitexact -f wav -y output.wav"

	tests := []struct {
		name        string
		shell       string // 空なら FFmpeg の台本の場所を答えるシェル
		ffmpeg      string // FFmpeg の台本の中身
		pcmSeconds  int    // 1回目に流す PCM の長さ（秒）
		want        float64
		wantWAV     bool     // 30 秒で切った WAV（台本が写した twelve）を返すか
		wantArgs    []string // FFmpeg が受けた引数（1回ごと）
		wantErr     error
		wantErrText string
	}{
		{
			name:       "先に長さを測り、範囲の中なら 30 秒で切った WAV の data の大きさから長さを返す",
			ffmpeg:     script,
			pcmSeconds: 12,
			want:       12,
			wantWAV:    true,
			wantArgs:   []string{measureArgs, wavArgs},
		},
		{
			name:       "測った長さが 30 秒を超えたら、WAV を作らずに測った長さを返す",
			ffmpeg:     script,
			pcmSeconds: 40,
			want:       40,
			wantArgs:   []string{measureArgs},
		},
		{
			name:        "FFmpeg が変換できなければ、出力の最後の行を付けて録音の誤りにする",
			ffmpeg:      "echo 'line 1' >&2\necho 'input.webm: Invalid data found when processing input' >&2\nexit 1\n",
			wantErr:     usecase.ErrRecordingUnreadable,
			wantErrText: "Invalid data found",
		},
		{
			name:    "FFmpeg が WAV でないものを書いたら、録音の誤りにする",
			ffmpeg:  `for a; do out=$a; done; [ "$out" = - ] || echo broken > "$out"` + "\n",
			wantErr: usecase.ErrRecordingUnreadable,
		},
		{
			name:    "FFmpeg が見つからなければ失敗にする",
			shell:   `printf '\n__LT_FFMPEG____LT_FFMPEG_END__\n'` + "\n",
			wantErr: usecase.ErrFFmpegMissing,
		},
		{
			name:    "シェルが答えなければ、local-tts と同じくシェルが答えないことにする",
			shell:   "exit 1\n",
			wantErr: usecase.ErrShellNoAnswer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, f := newFFmpegFixture(t, tt.shell, tt.ffmpeg, twelve, tt.pcmSeconds*recordingBytesPerSecond)

			got, err := c.Measure(t.Context(), []byte("recorded"), "webm", 30)
			if !errors.Is(err, tt.wantErr) || (tt.wantErrText != "" && !strings.Contains(err.Error(), tt.wantErrText)) {
				t.Fatalf("Measure() error = %v, want %v %q", err, tt.wantErr, tt.wantErrText)
			}

			// 一時のフォルダは、成功しても失敗しても返す前に消す
			f.assertCleaned(t)

			if tt.wantErr != nil {
				return
			}

			if got.Seconds != tt.want || (got.WAV != nil) != tt.wantWAV ||
				(tt.wantWAV && !slices.Equal(got.WAV, twelve)) {
				t.Errorf("Measure() = %v秒 WAV %dバイト, want %v秒 WAV %v", got.Seconds, len(got.WAV), tt.want, tt.wantWAV)
			}

			f.assertPassed(t, tt.wantArgs, "recorded")
		})
	}
}

// wavChunk は、試しの WAV に書くチャンクの名前と大きさ。中身は0で埋める。
type wavChunk struct {
	id   string
	size uint32
}

// wavBytes は、RIFF の見出しと chunks を並べた WAV のバイト列を作る。
func wavBytes(t *testing.T, chunks []wavChunk) []byte {
	t.Helper()

	out := []byte("RIFF\x00\x00\x00\x00WAVE")
	for _, c := range chunks {
		out = append(out, c.id...)
		out = binary.LittleEndian.AppendUint32(out, c.size)
		out = append(out, make([]byte, c.size+c.size%2)...)
	}

	return out
}

func writeTestFile(t *testing.T, path string, body []byte) {
	t.Helper()

	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
}

// ffmpegFixture は、台本の命令で作る FFmpeg の環境の場所。
type ffmpegFixture struct {
	argsDir string
	workDir string
}

// newFFmpegFixture は、t.TempDir() に FFmpeg の台本と、それを答えるシェルを置き、FFmpegClient を作る。
// shell が空なら、FFmpeg の台本の場所を答えるシェルにする。台本は $WAV（wav の中身）・$PCM（pcm のバイト数）・$ARGS_DIR を使える。
func newFFmpegFixture(t *testing.T, shell, ffmpegScript string, wav []byte, pcm int) (*FFmpegClient, ffmpegFixture) {
	t.Helper()

	dir := t.TempDir()
	f := ffmpegFixture{argsDir: filepath.Join(dir, "args"), workDir: filepath.Join(dir, "data", "tmp", "tts")}
	wavPath := filepath.Join(dir, "twelve.wav")
	ffmpeg := filepath.Join(dir, "bin", "ffmpeg")

	mkdirTTS(t, f.argsDir)
	mkdirTTS(t, filepath.Dir(ffmpeg))
	writeTestFile(t, wavPath, wav)
	writeTTSScript(t, ffmpeg, ffmpegScript)

	if shell == "" {
		// シェルの初期化が出す文字に混ざっても読めることも確かめる
		shell = "echo 'shell rc output'\nprintf '\\n__LT_FFMPEG__%s__LT_FFMPEG_END__\\n' '" + ffmpeg + "'\n"
	}

	writeTTSScript(t, filepath.Join(dir, "shell"), shell)

	environ := []string{
		ttsBasePath, "HOME=" + filepath.Join(dir, "home"), "WAV=" + wavPath, "ARGS_DIR=" + f.argsDir,
		"PCM=" + strconv.Itoa(pcm),
	}

	return NewFFmpegClient(filepath.Join(dir, "shell"), environ, filepath.Join(dir, "data", "tmp")), f
}

// assertCleaned は、一時のフォルダが、成功しても失敗しても返す前に消えていることを確かめる。
func (f ffmpegFixture) assertCleaned(t *testing.T) {
	t.Helper()

	left, err := filepath.Glob(filepath.Join(f.workDir, "*"))
	if err != nil || len(left) > 0 {
		t.Errorf("一時のフォルダが残っている: %v %v", left, err)
	}
}

// assertPassed は、FFmpeg の台本が1回ごとに受けた引数と、録音の中身を確かめる。
func (f ffmpegFixture) assertPassed(t *testing.T, wantArgs []string, wantInput string) {
	t.Helper()

	args, err := os.ReadFile(filepath.Join(f.argsDir, "args"))
	if err != nil {
		t.Fatal(err)
	}

	input, err := os.ReadFile(filepath.Join(f.argsDir, "input"))
	if err != nil {
		t.Fatal(err)
	}

	got := strings.Split(strings.TrimSpace(string(args)), "\n")
	if !slices.Equal(got, wantArgs) || string(input) != wantInput {
		t.Errorf("FFmpeg に渡したもの = %q %q, want %q %q", args, input, wantArgs, wantInput)
	}
}
