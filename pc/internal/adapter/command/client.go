// Package command は、motion-deck・local-tts の命令を子のプロセスとして実行し、このPCに要る道具を確かめる。
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// lookupBegin と markEnd は、シェルの答えの道具の場所と PATH を囲む印。シェルの初期化が出す文字に混ざっても取り出せるようにする。
	lookupBegin = "__LT_TOOLS__"
	markEnd     = "__LT_END__"
	// lookupCommand は、学習者のシェルで node・ffmpeg・uv の場所と PATH を聞く命令。GUI から起動したアプリの PATH には
	// Homebrew や nvm の場所が入っていないので、ターミナルと同じ PATH で探す。
	lookupCommand = `printf '\n` + lookupBegin + `%s\n%s\n%s\n%s` + markEnd + `\n'` +
		` "$(command -v node)" "$(command -v ffmpeg)" "$(command -v uv)" "$PATH"`
	// lookupTimeout は、シェルの答えを待つ上限。
	lookupTimeout = 15 * time.Second
	// checkTimeout は、motion-deck の check を待つ上限。このPCで約2秒だったので、余裕を持たせる。
	checkTimeout = 2 * time.Minute
	// stopTimeout は、local-tts の音声のサーバーを止める命令を待つ上限。
	stopTimeout = time.Minute
	// waitDelay は、命令を止めた後に、標準入出力が閉じるのを待つ上限。
	waitDelay = 3 * time.Second

	// minNodeMajor は、motion-deck と接続の部品が要る Node.js の版の下限。
	minNodeMajor = 22
)

// 足りない道具の名前と入れ方（設計書の「作成の処理役が依頼を1本ずつ処理する」の2）。
const (
	missingNode    = "Node.js 22 以上（https://nodejs.org から入れてください）"
	missingFFmpeg  = "FFmpeg（https://ffmpeg.org から入れてください）"
	missingBrowser = "Chrome 系のブラウザー（Google Chrome を入れてください）"
)

var _ usecase.CommandRunner = (*Client)(nil)

var (
	totalFramesPattern = regexp.MustCompile(`"?totalFrames"?\s*:\s*(\d+)`)
	fpsPattern         = regexp.MustCompile(`"?fps"?\s*:\s*(\d+(?:\.\d+)?)`)
	nodeVersionPattern = regexp.MustCompile(`^v(\d+)\.`)
)

var (
	errNoLookupMark    = errors.New("command: no tools mark in shell output")
	errNoMotionDeck    = errors.New("command: motion-deck not found")
	errNoNode          = errors.New("command: node not found")
	errNoUV            = errors.New("command: uv not found")
	errNoTimeline      = errors.New("command: no totalFrames or fps in timeline.js")
	errNotFolder       = errors.New("command: video folder not found")
	errInvalidDuration = errors.New("command: invalid duration")
)

// Client は、motion-deck・local-tts の命令を実行する。命令と道具は、学習者のログインシェルの PATH で探す。
type Client struct {
	shell      string
	environ    []string
	motionDeck string
	localTTS   string
	browsers   []string
}

// tools は、学習者のシェルで見つけた道具の場所と PATH。見つからない道具は空。
type tools struct {
	node, ffmpeg, uv, path string
}

// NewClient は Client を作る。shell は道具を探す学習者のログインシェル、environ は命令に渡す環境変数の元、
// motionDeck と localTTS はアプリのデータのフォルダに展開した motion-deck と local-tts の場所、
// browsers は Chrome 系のブラウザーの実行ファイルの候補。
func NewClient(shell string, environ []string, motionDeck, localTTS string, browsers []string) *Client {
	return &Client{shell: shell, environ: environ, motionDeck: motionDeck, localTTS: localTTS, browsers: browsers}
}

// MissingTools は、このPCに足りない道具の名前と入れ方を返す（Node.js 22 以上・FFmpeg・Chrome 系のブラウザー）。
// local-tts のエンジンと声の確かめは、声の画面の issue（エンジンと既定の声を選ぶ）で足す。
func (c *Client) MissingTools(ctx context.Context) ([]string, error) {
	t, err := c.lookup(ctx)
	if err != nil {
		return nil, err
	}

	var missing []string

	if !c.nodeReady(ctx, t) {
		missing = append(missing, missingNode)
	}

	if t.ffmpeg == "" {
		missing = append(missing, missingFFmpeg)
	}

	if !c.browserReady() {
		missing = append(missing, missingBrowser)
	}

	return missing, nil
}

// InspectVideo は、folder で motion-deck の check を動かして動画がそろっているかを確かめ、
// timeline.js の totalFrames ÷ fps で長さを、script.json の title でデッキの題を読む。
func (c *Client) InspectVideo(ctx context.Context, folder string) (*usecase.VideoInspection, error) {
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%w: %s", errNotFolder, folder)
	}

	script := filepath.Join(c.motionDeck, "scripts", "motion.mjs")
	if _, err := os.Stat(script); err != nil {
		return nil, fmt.Errorf("%w: %s", errNoMotionDeck, script)
	}

	t, err := c.lookup(ctx)
	if err != nil {
		return nil, err
	}

	if t.node == "" {
		return nil, errNoNode
	}

	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	args := []string{script, "check", folder}
	cmd := exec.CommandContext(ctx, t.node, args...) //nolint:gosec // G204: 見つけた node で motion-deck を動かす
	cmd.Dir = folder
	cmd.Env = setEnv(c.environ, "PATH", t.path)
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	if out, runErr := cmd.CombinedOutput(); runErr != nil {
		return nil, fmt.Errorf("motion check: %w: %s", runErr, lastLine(out))
	}

	duration, err := readDuration(filepath.Join(folder, "timeline.js"))
	if err != nil {
		return nil, err
	}

	return &usecase.VideoInspection{DurationMs: duration, Title: readDeckTitle(folder)}, nil
}

// StopVoiceServer は、local-tts の音声のサーバーを server stop で止める。local-tts を展開していなければ何もしない。
// 開発の環境（Nix）の uv の設定で local-tts が Python 3.11 を見つけられないので、子のプロセスの環境から
// PYTHONPATH・PYTHONHASHSEED・UV_PYTHON_DOWNLOADS を外し、UV_PYTHON_PREFERENCE=managed にする（#9 の試し）。
func (c *Client) StopVoiceServer(ctx context.Context) error {
	project := filepath.Join(c.localTTS, "tools")
	if _, err := os.Stat(project); errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	t, err := c.lookup(ctx)
	if err != nil {
		return err
	}

	if t.uv == "" {
		return errNoUV
	}

	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()

	args := localTTSArgs(project, "server", "stop")
	cmd := exec.CommandContext(ctx, t.uv, args...) //nolint:gosec // G204: 見つけた uv で同梱の local-tts を動かす
	cmd.Dir = os.TempDir()
	cmd.Env = voiceEnv(setEnv(c.environ, "PATH", t.path))
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("local-tts server stop: %w: %s", err, lastLine(out))
	}

	return nil
}

// lookup は、学習者のシェルを対話のログインシェル（-ilc）で起こし、node・ffmpeg・uv の場所と PATH を聞く。
func (c *Client) lookup(ctx context.Context) (tools, error) {
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.shell, "-ilc", lookupCommand) //nolint:gosec // G204: 学習者のシェルに決まった命令を聞く
	cmd.Env = c.environ
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	// 初期化が後ろに残したものが出力を閉じないときは、答えを出した後でも err が入る。答えが読めれば使う
	out, runErr := cmd.Output()

	_, rest, ok := strings.Cut(string(out), lookupBegin)
	if ok {
		rest, _, ok = strings.Cut(rest, markEnd)
	}

	f := strings.Split(rest, "\n")
	if !ok || len(f) != 4 || f[3] == "" {
		return tools{}, fmt.Errorf("%w: %s -ilc: %w", errNoLookupMark, c.shell, runErr)
	}

	return tools{node: f[0], ffmpeg: f[1], uv: f[2], path: f[3]}, nil
}

// nodeReady は、node があり、版が 22 以上かを返す。
func (c *Client) nodeReady(ctx context.Context, t tools) bool {
	if t.node == "" {
		return false
	}

	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, t.node, "--version") //nolint:gosec // G204: 見つけた node の版を聞く
	cmd.Env = setEnv(c.environ, "PATH", t.path)
	cmd.WaitDelay = waitDelay

	out, err := cmd.Output()
	if err != nil {
		return false
	}

	m := nodeVersionPattern.FindStringSubmatch(strings.TrimSpace(string(out)))
	if m == nil {
		return false
	}

	major, err := strconv.Atoi(m[1])

	return err == nil && major >= minNodeMajor
}

func (c *Client) browserReady() bool {
	for _, b := range c.browsers {
		if info, err := os.Stat(b); err == nil && !info.IsDir() {
			return true
		}
	}

	return false
}

// DefaultBrowsers は、この OS で Chrome 系のブラウザー（Chrome・Chromium・Edge・Brave）の実行ファイルがある場所の候補を返す。
// homeDir は学習者のホームのフォルダ（macOS では ~/Applications にも入れられる）。
func DefaultBrowsers(homeDir string) []string {
	if runtime.GOOS == "windows" {
		var out []string

		for _, base := range []string{`C:\Program Files`, `C:\Program Files (x86)`} {
			out = append(out,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			)
		}

		return out
	}

	apps := []string{
		"Google Chrome.app/Contents/MacOS/Google Chrome",
		"Chromium.app/Contents/MacOS/Chromium",
		"Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		"Brave Browser.app/Contents/MacOS/Brave Browser",
	}

	bases := []string{"/Applications", filepath.Join(homeDir, "Applications")}

	out := make([]string, 0, len(apps)*len(bases))
	for _, base := range bases {
		for _, a := range apps {
			out = append(out, filepath.Join(base, a))
		}
	}

	return out
}

// readDuration は、timeline.js の totalFrames と fps から長さ（ミリ秒）を読む。
func readDuration(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read timeline.js: %w", err)
	}

	frames := totalFramesPattern.FindSubmatch(data)
	fps := fpsPattern.FindSubmatch(data)

	if frames == nil || fps == nil {
		return 0, errNoTimeline
	}

	n, err := strconv.ParseInt(string(frames[1]), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: totalFrames %s", errInvalidDuration, frames[1])
	}

	rate, err := strconv.ParseFloat(string(fps[1]), 64)
	if err != nil || rate <= 0 {
		return 0, fmt.Errorf("%w: fps %s", errInvalidDuration, fps[1])
	}

	ms := int64(math.Round(float64(n) * 1000 / rate))
	if ms < 1 {
		return 0, fmt.Errorf("%w: %d ms", errInvalidDuration, ms)
	}

	return ms, nil
}

// voiceEnv は、local-tts を動かす環境変数にする（#9 の試しで決めた4つ）。
func voiceEnv(environ []string) []string {
	out := make([]string, 0, len(environ)+1)

	for _, kv := range environ {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "PYTHONPATH", "PYTHONHASHSEED", "UV_PYTHON_DOWNLOADS", "UV_PYTHON_PREFERENCE":
		default:
			out = append(out, kv)
		}
	}

	return append(out, "UV_PYTHON_PREFERENCE=managed")
}

// setEnv は、environ の key を value にした写しを返す。元の environ は変えない。
func setEnv(environ []string, key, value string) []string {
	out := make([]string, 0, len(environ)+1)
	for _, kv := range environ {
		if k, _, _ := strings.Cut(kv, "="); k != key {
			out = append(out, kv)
		}
	}

	return append(out, key+"="+value)
}

func lastLine(out []byte) string {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))

	return string(lines[len(lines)-1])
}
