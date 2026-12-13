//go:build !windows

package command

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// ttsBasePath は、GUI から起動したアプリの環境変数の PATH。ここには uv が無い。
const ttsBasePath = "PATH=/usr/bin:/bin:/usr/sbin:/sbin"

func TestLocalTTSClient_Status(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.November, 8, 10, 0, 0, 0, time.Local).UTC()

	tests := []struct {
		name        string
		noLocalTTS  bool
		shell       string // 空なら uv の台本の場所を答えるシェル
		uv          string // uv の台本の中身。HOME は t.TempDir() の学習者のホーム
		voices      map[string]string
		want        *usecase.LocalTTSStatus
		wantErr     error
		wantErrText string
	}{
		{
			name: "doctor のエンジンと、データのフォルダの声を返す",
			uv: `cat <<JSON
{"home": {"path": "$HOME/local-tts"}, "engines": [
  {"engine": "voxcpm2", "label": "VoxCPM2", "installed": true, "model": true, "listening": false},
  {"engine": "voicevox", "label": "VOICEVOX ENGINE", "listening": true}
]}
JSON
`,
			voices: map[string]string{
				"my-voice.wav":  "",
				"my-voice.json": `{"transcript": "今日は", "seconds": 10.08, "created": "2026-11-08T10:00:00"}`,
				"broken.wav":    "",
				"broken.json":   "{",
				"no-meta.wav":   "",
				"bad name.wav":  "",
				"bad name.json": "{}",
			},
			want: &usecase.LocalTTSStatus{
				Engines: []usecase.TTSEngine{
					{Engine: "voxcpm2", Label: "VoxCPM2", Installed: true, Model: true},
					{Engine: "voicevox", Label: "VOICEVOX ENGINE", Listening: true},
				},
				Voices: []usecase.TTSVoice{
					{Name: "broken"},
					{Name: "my-voice", Seconds: 10.08, CreatedAt: created, Transcript: "今日は"},
				},
			},
		},
		{
			name: "声のフォルダが無ければ、声は空",
			uv:   `echo '{"home": {"path": "'"$HOME"'/none"}, "engines": []}'` + "\n",
			want: &usecase.LocalTTSStatus{Engines: []usecase.TTSEngine{}, Voices: []usecase.TTSVoice{}},
		},
		{name: "local-tts を展開していなければ失敗にする", noLocalTTS: true, uv: "exit 0\n", wantErr: usecase.ErrLocalTTSMissing},
		{name: "シェルが答えなければ失敗にする", shell: "exit 1\n", uv: "exit 0\n", wantErr: usecase.ErrShellNoAnswer},
		{
			name:    "uv が無ければ失敗にする",
			shell:   `printf '\n__LT_TTS__\n/usr/bin__LT_TTS_END__\n'` + "\n",
			wantErr: usecase.ErrUVMissing,
		},
		{
			// 学習者の共有の設定（~/.local/share/local-tts/config.toml）は、同梱の版の知らない engine を持つことがある（#333）。
			// 台本の uv は、--config で空の設定を渡されたときだけ答え、渡されなければ共有の設定を読んで落ちる
			name: "共有の設定の engine を同梱の版が知らなくても、doctor は共有の設定を読まずに答える",
			uv: `cfg=""
while [ $# -gt 0 ]; do
  case "$1" in
    --config) cfg="$2"; shift 2 ;;
    doctor) break ;;
    *) shift ;;
  esac
done
[ "$1" = doctor ] || exit 3
if [ -z "$cfg" ] || [ ! -f "$cfg" ] || [ -s "$cfg" ]; then
  echo 'ERROR: Unknown engine: qwen3-tts (choose from omnivoice, voxcpm2, s2, voicevox)' >&2
  exit 2
fi
echo '{"home": {"path": "'"$HOME"'/none"}, "engines": [{"engine": "voxcpm2", "label": "VoxCPM2", "installed": true}]}'
`,
			want: &usecase.LocalTTSStatus{
				Engines: []usecase.TTSEngine{{Engine: "voxcpm2", Label: "VoxCPM2", Installed: true}},
				Voices:  []usecase.TTSVoice{},
			},
		},
		{
			name: "doctor が失敗すれば、出力の最後の行を付けて失敗にする",
			uv:   "echo 'ERROR: Voices are still in the old folder' >&2\nexit 2\n", wantErrText: "old folder",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := newTTSFixture(t, ttsFixture{
				noLocalTTS: tt.noLocalTTS, shell: tt.shell, uv: tt.uv, voices: tt.voices,
			})

			got, err := c.Status(t.Context())
			if !matchTTSErr(err, tt.wantErr, tt.wantErrText) {
				t.Fatalf("Status() error = %v, want %v %q", err, tt.wantErr, tt.wantErrText)
			}

			if err != nil {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Status() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLocalTTSClient_Status_stopsChildren(t *testing.T) {
	t.Parallel()

	// uv の台本は子を起こして待つ。初めの呼出しで uv が Python と依存を入れている間に止める場面にあたる
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	c := newTTSFixture(t, ttsFixture{uv: "sleep 30 &\necho $! > '" + pidFile + "'\nsleep 30\n"})

	// 子が起きた（pid を書いた）ところで取り消す
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	go func() {
		for ctx.Err() == nil {
			if _, statErr := os.Stat(pidFile); statErr == nil {
				cancel()

				return
			}

			time.Sleep(20 * time.Millisecond)
		}
	}()

	_, statusErr := c.Status(ctx)
	if statusErr == nil {
		t.Fatal("Status() error = nil, want 止めた誤り")
	}

	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err, statusErr)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}

	// グループごと止めていれば、子もすぐ消える（親を失った子は OS が片付ける）
	deadline := time.Now().Add(3 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			killErr := syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("uv が起こした子 %d が残っている（止めた結果：%v）", pid, killErr)
		}

		time.Sleep(50 * time.Millisecond)
	}
}

func TestTTSEnv(t *testing.T) {
	t.Parallel()

	got := ttsEnv(
		[]string{
			"PATH=/usr/bin",
			"HOME=/h",
			"PYTHONPATH=/nix",
			"PYTHONHASHSEED=0",
			"UV_PYTHON_DOWNLOADS=never",
			"UV_PYTHON_PREFERENCE=only-system",
		},
		"/opt/bin:/usr/bin",
	)

	want := []string{"HOME=/h", "PATH=/opt/bin:/usr/bin", "UV_PYTHON_PREFERENCE=managed"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ttsEnv() = %v, want %v", got, want)
	}
}

// ttsFixture は、台本の命令で作る local-tts の環境の中身。shell が空なら、uv の台本の場所を答えるシェルにする。
type ttsFixture struct {
	noLocalTTS bool
	shell      string
	uv         string
	voices     map[string]string
}

// newTTSFixture は、t.TempDir() に学習者のホーム・展開した local-tts・台本の命令を置き、それを使う LocalTTSClient を作る。
func newTTSFixture(t *testing.T, f ttsFixture) *LocalTTSClient {
	t.Helper()

	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	localTTS := filepath.Join(dir, "runtime", "local-tts")
	uv := filepath.Join(dir, "bin", "uv")

	mkdirTTS(t, home)
	mkdirTTS(t, filepath.Dir(uv))
	writeScript(t, uv, f.uv)

	if !f.noLocalTTS {
		mkdirTTS(t, filepath.Join(localTTS, "tools"))
	}

	shell := f.shell
	if shell == "" {
		// シェルの初期化が出す文字に混ざっても読めることも確かめる
		path := filepath.Dir(uv) + ":/usr/bin:/bin"
		answer := `printf '\n__LT_TTS__%s\n%s__LT_TTS_END__\n' "` + uv + `" "` + path + `"`
		shell = "echo 'shell rc output'\n" + answer + "\n"
	}

	writeScript(t, filepath.Join(dir, "shell"), shell)

	voicesDir := filepath.Join(home, "local-tts", "voices")
	for name, body := range f.voices {
		mkdirTTS(t, voicesDir)

		if err := os.WriteFile(filepath.Join(voicesDir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	environ := []string{ttsBasePath, "HOME=" + home, "PYTHONPATH=/nix"}

	return NewLocalTTSClient(filepath.Join(dir, "shell"), environ, localTTS, filepath.Join(dir, "tmp", "tts"))
}

// matchTTSErr は、err が want か、text を含む文のエラーかを返す。text が空なら want だけで比べる。
func matchTTSErr(err, want error, text string) bool {
	if text != "" {
		return err != nil && strings.Contains(err.Error(), text)
	}

	return errors.Is(err, want)
}

func mkdirTTS(t *testing.T, dir string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
}
