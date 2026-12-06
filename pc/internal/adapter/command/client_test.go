//go:build !windows

package command

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// basePath は、GUI から起動したアプリの環境変数の PATH。ここには node も ffmpeg も無い。
const basePath = "PATH=/usr/bin:/bin:/usr/sbin:/sbin"

// fixture は、台本の命令を置いたフォルダ。シェルの台本は、node・ffmpeg・uv に置いた台本の場所を答える。
type fixture struct {
	dir     string
	browser string
}

func TestClient_MissingTools(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		node       string
		ffmpeg     string
		noBrowser  bool
		badShell   bool
		wantResult []string
		wantErr    error
	}{
		{name: "そろっていれば空", node: "echo v22.11.0\n", ffmpeg: "exit 0\n"},
		{name: "Node.js 21 は足りない", node: "echo v21.7.0\n", ffmpeg: "exit 0\n", wantResult: []string{missingNode}},
		{name: "Node.js 26 はそろっている", node: "echo v26.13.1\n", ffmpeg: "exit 0\n"},
		{
			name: "node・ffmpeg・ブラウザーが無ければ全部を返す", noBrowser: true,
			wantResult: []string{missingNode, missingFFmpeg, missingBrowser},
		},
		{name: "シェルが答えなければエラー", badShell: true, wantErr: errNoLookupMark},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": tt.node, "ffmpeg": tt.ffmpeg})
			if tt.badShell {
				writeScript(t, filepath.Join(f.dir, "shell"), "exit 1\n")
			}

			browsers := []string{filepath.Join(f.dir, "missing"), f.browser}
			if tt.noBrowser {
				browsers = browsers[:1]
			}

			got, err := f.client(browsers...).MissingTools(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("MissingTools() error = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(got, tt.wantResult) {
				t.Errorf("MissingTools() = %v, want %v", got, tt.wantResult)
			}
		})
	}
}

func TestClient_InspectVideo(t *testing.T) {
	t.Parallel()

	const timeline = "window.TIMELINE = {\n  \"fps\": 30,\n  \"totalFrames\": 5490,\n  \"scenes\": []\n};\n"

	// node の台本は、motion.mjs check を受けたら、決まった終了値で終わる。args は受けた引数を残す
	tests := []struct {
		name         string
		node         string
		noMotionDeck bool
		noFolder     bool
		timeline     string
		want         int64
		// wantErr か wantErrText（エラーの文に含む文）のどちらかで、失敗を確かめる
		wantErr     error
		wantErrText string
	}{
		{
			name: "check が通れば、totalFrames ÷ fps の長さを返す", node: "echo \"$@\" > args\nexit 0\n",
			timeline: timeline, want: 183000,
		},
		{
			name: "check が0以外で終わると、出力の最後の行を付けて失敗にする", node: "echo 'scene 2: 文字がはみ出す' >&2\nexit 1\n",
			timeline: timeline, wantErrText: "scene 2: 文字がはみ出す",
		},
		{
			name: "timeline.js に長さが無ければ失敗にする", node: "exit 0\n",
			timeline: "window.TIMELINE = {};\n", wantErr: errNoTimeline,
		},
		{name: "motion-deck が無ければ失敗にする", node: "exit 0\n", noMotionDeck: true, wantErr: errNoMotionDeck},
		{name: "動画のフォルダが無ければ失敗にする", node: "exit 0\n", noFolder: true, wantErr: errNotFolder},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": tt.node})
			folder := f.prepareVideo(t, !tt.noMotionDeck, !tt.noFolder, tt.timeline)

			got, err := f.client().InspectVideo(t.Context(), folder)
			if !matchErr(err, tt.wantErr, tt.wantErrText) {
				t.Fatalf("InspectVideo() error = %v, want %v %q", err, tt.wantErr, tt.wantErrText)
			}

			if err != nil {
				return
			}

			if got.DurationMs != tt.want {
				t.Errorf("InspectVideo() = %d, want %d", got.DurationMs, tt.want)
			}

			want := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs") + " check " + folder
			if args := readTrimmed(t, filepath.Join(folder, "args")); args != want {
				t.Errorf("node の引数 = %q, want %q", args, want)
			}
		})
	}
}

func TestClient_StopVoiceServer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		uv         string
		noLocalTTS bool
		wantRun    bool
		wantErr    error
	}{
		{
			name: "local-tts の server stop を、Python の設定を外した環境で呼ぶ",
			uv:   "echo \"$@\" > \"$HOME/args\"\nenv > \"$HOME/env\"\n", wantRun: true,
		},
		{name: "local-tts を展開していなければ何もしない", uv: "exit 1\n", noLocalTTS: true},
		{name: "uv が無ければエラー", wantErr: errNoUV},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"uv": tt.uv})
			if !tt.noLocalTTS {
				writeFile(t, filepath.Join(f.dir, "local-tts", "tools", "pyproject.toml"), "")
			}

			c := f.client()
			c.environ = append(
				c.environ,
				"PYTHONPATH=/nix/python",
				"PYTHONHASHSEED=0",
				"UV_PYTHON_DOWNLOADS=never",
				"UV_PYTHON_PREFERENCE=only-system",
			)

			err := c.StopVoiceServer(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("StopVoiceServer() error = %v, want %v", err, tt.wantErr)
			}

			if !tt.wantRun {
				return
			}

			wantArgs := "run --quiet --project " + filepath.Join(f.dir, "local-tts", "tools") + " local-tts server stop"
			if args := readTrimmed(t, filepath.Join(f.dir, "args")); args != wantArgs {
				t.Errorf("uv の引数 = %q, want %q", args, wantArgs)
			}

			checkVoiceEnv(t, strings.Split(readTrimmed(t, filepath.Join(f.dir, "env")), "\n"))
		})
	}
}

// checkVoiceEnv は、local-tts に渡した環境から Python の設定が外れ、UV_PYTHON_PREFERENCE=managed になったことを確かめる。
func checkVoiceEnv(t *testing.T, lines []string) {
	t.Helper()

	gone := []string{"PYTHONPATH=", "PYTHONHASHSEED=", "UV_PYTHON_DOWNLOADS=", "UV_PYTHON_PREFERENCE=only-system"}
	for _, g := range gone {
		if slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, g) }) {
			t.Errorf("環境に %s が残った", g)
		}
	}

	if !slices.Contains(lines, "UV_PYTHON_PREFERENCE=managed") {
		t.Errorf("環境に UV_PYTHON_PREFERENCE=managed が無い: %v", lines)
	}
}

// matchErr は、err が want（errors.Is）か、text を含む文のエラーかを返す。どちらも空なら err が nil かを返す。
func matchErr(err, want error, text string) bool {
	if text != "" {
		return err != nil && strings.Contains(err.Error(), text)
	}

	return errors.Is(err, want)
}

// newFixture は、台本のシェルと、指定の命令の台本を置く。scripts の値が空の命令は置かない（見つからない）。
func newFixture(t *testing.T, scripts map[string]string) fixture {
	t.Helper()

	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")

	if err := os.MkdirAll(bin, 0o750); err != nil {
		t.Fatal(err)
	}

	for name, body := range scripts {
		if body != "" {
			writeScript(t, filepath.Join(bin, name), body)
		}
	}

	// 学習者のシェルの代わり。初期化が文字を出しても、印で囲んだ答えを読む
	writeScript(
		t,
		filepath.Join(dir, "shell"),
		"echo 'welcome'\nPATH='"+bin+":/usr/bin:/bin'\nexport PATH\neval \"$2\"\n",
	)

	browser := filepath.Join(dir, "Google Chrome")
	writeScript(t, browser, "exit 0\n")

	return fixture{dir: dir, browser: browser}
}

func (f fixture) client(browsers ...string) *Client {
	return NewClient(filepath.Join(f.dir, "shell"), []string{basePath, "HOME=" + f.dir},
		filepath.Join(f.dir, "motion-deck"), filepath.Join(f.dir, "local-tts"), browsers)
}

// prepareVideo は、motion-deck の motion.mjs と、timeline.js のある動画のフォルダを置き、動画のフォルダを返す。
func (f fixture) prepareVideo(t *testing.T, motionDeck, folder bool, timeline string) string {
	t.Helper()

	dir := filepath.Join(f.dir, "project", "videos", "v1")

	if motionDeck {
		writeFile(t, filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs"), "")
	}

	if folder {
		writeFile(t, filepath.Join(dir, "timeline.js"), timeline)
	}

	return dir
}

// writeScript は、実行できる台本を書く。
func writeScript(t *testing.T, path, body string) {
	t.Helper()

	writeFile(t, path, "#!/bin/sh\n"+body)

	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readTrimmed(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSpace(string(data))
}
