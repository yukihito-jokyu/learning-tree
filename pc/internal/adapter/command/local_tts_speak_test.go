//go:build !windows

package command

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestLocalTTSClient_Speak(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		noLocalTTS  bool
		uv          string // speakRecorder の後に続ける台本
		speech      usecase.TTSSpeech
		want        string
		wantArgs    []string // "run --quiet --project <展開先>/tools local-tts" の後の引数
		wantSSML    string
		wantConfig  string // 空なら設定を渡さない
		wantErr     error
		wantErrText string
	}{
		{
			name:   "録音から作った声で読ませ、できた WAV を返す。文は XML の決まりで書き換える",
			uv:     "printf 'RIFF-omnivoice' > output.wav\n",
			speech: usecase.TTSSpeech{Text: "a < b & c", Engine: "omnivoice", Voice: "my-voice", Speaker: 3},
			want:   "RIFF-omnivoice",
			wantArgs: []string{
				"speak",
				"input.ssml",
				"--output",
				"output.wav",
				"--force",
				"--engine",
				"omnivoice",
				"--voice",
				"my-voice",
			},
			wantSSML: "<speak>a &lt; b &amp; c</speak>\n",
		},
		{
			// 共有の設定（<home>/config.toml）の voice を使わせない（#333）。local-tts は default を「録音の声を使わない」と読む
			name:   "モデルの声（名前が空）なら --voice default を渡す",
			uv:     "printf 'RIFF' > output.wav\n",
			speech: usecase.TTSSpeech{Text: "こんにちは。", Engine: "voxcpm2"},
			want:   "RIFF",
			wantArgs: []string{
				"speak",
				"input.ssml",
				"--output",
				"output.wav",
				"--force",
				"--engine",
				"voxcpm2",
				"--voice",
				"default",
			},
			wantSSML: "<speak>こんにちは。</speak>\n",
		},
		{
			name: "VOICEVOX なら話者と場所を書いた設定を --config で渡し、--voice を渡さない",
			uv:   "printf 'RIFF-voicevox' > output.wav\n",
			speech: usecase.TTSSpeech{
				Text:        "こんにちは。",
				Engine:      "voicevox",
				Speaker:     8,
				VoicevoxURL: "http://127.0.0.1:50021",
			},
			want: "RIFF-voicevox",
			wantArgs: []string{
				"--config",
				"config.toml",
				"speak",
				"input.ssml",
				"--output",
				"output.wav",
				"--force",
				"--engine",
				"voicevox",
			},
			wantSSML:   "<speak>こんにちは。</speak>\n",
			wantConfig: "engine = \"voicevox\"\nspeaker = 8\n\n[engines.voicevox]\nurl = \"http://127.0.0.1:50021\"\n",
		},
		{
			name:        "speak が失敗すれば、出力の末尾を付けて失敗にする",
			uv:          "echo 'loading model' \necho 'ERROR: voice not found: ghost' >&2\nexit 2\n",
			speech:      usecase.TTSSpeech{Text: "こんにちは。", Engine: "voxcpm2", Voice: "ghost"},
			wantErrText: "voice not found: ghost",
		},
		{
			name:    "WAV が20MiBを超えれば失敗にする",
			uv:      "dd if=/dev/zero of=output.wav bs=1 count=0 seek=20971521 2>/dev/null\n",
			speech:  usecase.TTSSpeech{Text: "こんにちは。", Engine: "voxcpm2"},
			wantErr: errSpeakTooLarge,
		},
		{
			name:       "local-tts を展開していなければ失敗にする",
			noLocalTTS: true,
			speech:     usecase.TTSSpeech{Text: "こんにちは。", Engine: "voxcpm2"},
			wantErr:    usecase.ErrLocalTTSMissing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := t.TempDir()
			c := newTTSFixture(t, ttsFixture{noLocalTTS: tt.noLocalTTS, uv: speakRecorder(rec) + tt.uv})

			got, err := c.Speak(t.Context(), tt.speech)
			if !matchTTSErr(err, tt.wantErr, tt.wantErrText) {
				t.Fatalf("Speak() error = %v, want %v %q", err, tt.wantErr, tt.wantErrText)
			}

			// 一時のフォルダは、成功しても失敗しても返す前に消す
			checkNoSpeakDir(t, c)

			if err != nil {
				return
			}

			if string(got) != tt.want {
				t.Errorf("Speak() = %q, want %q", got, tt.want)
			}

			checkSpeakRun(t, c, rec, speakRecord{args: tt.wantArgs, ssml: tt.wantSSML, config: tt.wantConfig})
		})
	}
}

func TestSpeakEnv(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		environ []string
		want    []string
	}{
		{
			name:    "NO_PROXY が無ければ、127.0.0.1 と localhost だけにする",
			environ: []string{"HOME=/h"},
			want:    []string{"HOME=/h", "NO_PROXY=127.0.0.1,localhost"},
		},
		{
			name:    "学習者の NO_PROXY があれば、残したまま足す",
			environ: []string{"NO_PROXY=.corp.example", "HOME=/h"},
			want:    []string{"HOME=/h", "NO_PROXY=.corp.example,127.0.0.1,localhost"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := speakEnv(tt.environ); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("speakEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSpeakTail(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("あ", speakTailRunes) + "い"

	tests := []struct {
		name string
		out  string
		want string
	}{
		{name: "短ければ、前後の空白を除いてそのまま", out: "  ERROR: failed\n", want: "ERROR: failed"},
		{name: "長ければ、末尾の1500文字にする", out: "前" + long, want: long[len("あ"):]},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := speakTail([]byte(tt.out)); got != tt.want {
				t.Errorf("speakTail() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCappedBuffer(t *testing.T) {
	t.Parallel()

	b := &cappedBuffer{limit: 4}
	for _, s := range []string{"ab", "cd", "efg"} {
		if n, err := b.Write([]byte(s)); n != len(s) || err != nil {
			t.Fatalf("Write(%q) = %d, %v", s, n, err)
		}
	}

	if got := string(b.Bytes()); got != "defg" {
		t.Errorf("Bytes() = %q, want %q", got, "defg")
	}
}

// speakRecord は、uv の台本が受けると期待するもの。args は "run --quiet --project <展開先>/tools local-tts" の後の引数で、
// config が空なら設定を渡さない。
type speakRecord struct {
	args   []string
	ssml   string
	config string
}

// checkSpeakRun は、uv の台本が rec に書き残した引数・SSML・設定・NO_PROXY・作業のフォルダを確かめる。
func checkSpeakRun(t *testing.T, c *LocalTTSClient, rec string, want speakRecord) {
	t.Helper()

	args := strings.Split(strings.TrimSuffix(readRecord(t, rec, "args"), "\n"), "\n")
	fullArgs := append(
		[]string{"run", "--quiet", "--project", filepath.Join(c.localTTS, "tools"), "local-tts"},
		want.args...)

	if !reflect.DeepEqual(args, fullArgs) {
		t.Errorf("uv の引数 = %q, want %q", args, fullArgs)
	}

	if ssml := readRecord(t, rec, "ssml"); ssml != want.ssml {
		t.Errorf("SSML = %q, want %q", ssml, want.ssml)
	}

	if config := readRecord(t, rec, "config"); config != want.config {
		t.Errorf("設定 = %q, want %q", config, want.config)
	}

	if noProxy := readRecord(t, rec, "noproxy"); noProxy != "127.0.0.1,localhost" {
		t.Errorf("NO_PROXY = %q, want 127.0.0.1,localhost", noProxy)
	}

	// 命令は tmp/tts の中の一時のフォルダで動かす（そのフォルダは消えているので、親で比べる）
	pwd := strings.TrimSpace(readRecord(t, rec, "pwd"))

	parent, err := filepath.EvalSymlinks(filepath.Dir(pwd))
	if err != nil {
		t.Fatal(err)
	}

	workDir, err := filepath.EvalSymlinks(c.workDir)
	if err != nil {
		t.Fatal(err)
	}

	if parent != workDir || !strings.HasPrefix(filepath.Base(pwd), "speak-") {
		t.Errorf("作業のフォルダ = %s, want %s の中", pwd, workDir)
	}
}

// checkNoSpeakDir は、tmp/tts の中に一時のフォルダが残っていないことを確かめる。
func checkNoSpeakDir(t *testing.T, c *LocalTTSClient) {
	t.Helper()

	left, err := os.ReadDir(c.workDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	if len(left) != 0 {
		t.Errorf("一時のフォルダが残っている: %v", left)
	}
}

// readRecord は、台本が rec に書き残した name のファイルを読む。無ければ空。
func readRecord(t *testing.T, rec, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(rec, name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	return string(data)
}

// speakRecorder は、uv の台本が受けた引数・SSML・設定・NO_PROXY・作業のフォルダを rec のフォルダに書き残す sh の行。
func speakRecorder(rec string) string {
	return `printf '%s\n' "$@" > '` + rec + `/args'
cat input.ssml > '` + rec + `/ssml'
if [ -f config.toml ]; then cat config.toml > '` + rec + `/config'; fi
printf '%s' "$NO_PROXY" > '` + rec + `/noproxy'
pwd > '` + rec + `/pwd'
`
}
