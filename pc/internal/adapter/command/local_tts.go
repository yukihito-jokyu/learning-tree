// Package command は、motion-deck・local-tts の命令と、PC の性能を読む OS の命令（sysctl・nvidia-smi）を子のプロセスとして実行する。
package command

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// ttsLookupBegin と ttsLookupEnd は、シェルの答えの uv の場所と PATH を囲む印。シェルの初期化が出す文字に混ざっても取り出せるようにする。
	ttsLookupBegin = "__LT_TTS__"
	ttsLookupEnd   = "__LT_TTS_END__"
	// ttsLookupCommand は、学習者のシェルで uv の場所と PATH を聞く命令。GUI から起動したアプリの PATH には
	// Homebrew などの場所が入っていないので、ターミナルと同じ PATH で探す。
	ttsLookupCommand = `printf '\n` + ttsLookupBegin + `%s\n%s` + ttsLookupEnd + `\n' "$(command -v uv)" "$PATH"`
	// ttsLookupTimeout は、シェルの答えを待つ上限。
	ttsLookupTimeout = 15 * time.Second
	// doctorTimeout は、local-tts の doctor を待つ上限。試作では1秒以内に返ったが、初めの呼出しは uv が Python と依存を入れる。
	doctorTimeout = 2 * time.Minute
	// ttsWaitDelay は、命令を止めた後に、標準入出力が閉じるのを待つ上限。
	ttsWaitDelay = 3 * time.Second
	// doctorConfig は、doctor に --config で渡す空の設定の名前。学習者の共有の設定（<home>/config.toml）は、ほかの local-tts と
	// 共有していて、同梱の版の知らない engine を持つことがある（#333）。doctor は --engine を受けないので、空の設定で読ませない。
	doctorConfig = "config.toml"
	// createdLayout は、local-tts が声の .json の created に書く時刻の形（PC の時刻で、時差を書かない）。
	createdLayout = "2006-01-02T15:04:05"
)

var _ usecase.LocalTTSClient = (*LocalTTSClient)(nil)

// voiceNamePattern は、local-tts が声として読む名前の形。
var voiceNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// LocalTTSClient は、アプリのデータのフォルダに展開した local-tts を uv で動かし、状態と登録した声を読み、文を読ませる。
type LocalTTSClient struct {
	shell    string
	environ  []string
	localTTS string
	workDir  string
	// addTimeout は voice add を待つ上限（voiceAddTimeout）。テストで短くする
	addTimeout time.Duration
}

// doctorResult は、local-tts の doctor の JSON のうち、声の画面で読む部分。
type doctorResult struct {
	Home    doctorHome     `json:"home"`
	Engines []doctorEngine `json:"engines"`
}

// doctorHome は、doctor の home。Path は学習者の local-tts のデータのフォルダ。
type doctorHome struct {
	Path string `json:"path"`
}

// doctorEngine は、doctor の engines の1つ。
type doctorEngine struct {
	Engine    string `json:"engine"`
	Label     string `json:"label"`
	Installed bool   `json:"installed"`
	Model     bool   `json:"model"`
	Listening bool   `json:"listening"`
}

// voiceMeta は、local-tts の voices の名前.json のうち、声の画面で読む部分。
type voiceMeta struct {
	Transcript string  `json:"transcript"`
	Seconds    float64 `json:"seconds"`
	Created    string  `json:"created"`
}

// NewLocalTTSClient は LocalTTSClient を作る。shell は uv を探す学習者のログインシェル、environ は命令に渡す環境変数の元、
// localTTS はアプリのデータのフォルダに展開した local-tts の場所、workDir は命令ごとの一時のフォルダを作る場所
// （アプリのデータのフォルダの tmp/tts。設計書の判断「local-ttsは、アプリの実行ファイルに同梱する…」）。
func NewLocalTTSClient(shell string, environ []string, localTTS, workDir string) *LocalTTSClient {
	return &LocalTTSClient{
		shell:      shell,
		environ:    environ,
		localTTS:   localTTS,
		workDir:    workDir,
		addTimeout: voiceAddTimeout,
	}
}

// localTTSArgs は、uv で同梱の local-tts（project のフォルダ）を動かす引数を返す。args は local-tts に渡す。
func localTTSArgs(project string, args ...string) []string {
	return append([]string{"run", "--quiet", "--project", project, "local-tts"}, args...)
}

// Status は、local-tts の doctor でエンジンの一覧とデータのフォルダを読み、そのフォルダの voices から登録した声を読む
// （設計書の判断「local-ttsは、アプリの実行ファイルに同梱する…」）。doctor は tmp/tts の中の一時のフォルダで、空の設定を
// --config で渡して動かし、学習者の共有の設定を読ませない（doctorConfig）。一時のフォルダは返す前に消す。
func (c *LocalTTSClient) Status(ctx context.Context) (*usecase.LocalTTSStatus, error) {
	project := filepath.Join(c.localTTS, "tools")
	if _, err := os.Stat(project); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", usecase.ErrLocalTTSMissing, project)
	}

	uv, path, err := c.lookupUV(ctx)
	if err != nil {
		return nil, err
	}

	if err = os.MkdirAll(c.workDir, ttsDirPerm); err != nil {
		return nil, fmt.Errorf("make tts work dir: %w", err)
	}

	dir, err := os.MkdirTemp(c.workDir, "doctor-")
	if err != nil {
		return nil, fmt.Errorf("make doctor dir: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	if err = os.WriteFile(filepath.Join(dir, doctorConfig), nil, ttsFilePerm); err != nil {
		return nil, fmt.Errorf("write doctor config: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, doctorTimeout)
	defer cancel()

	args := localTTSArgs(project, "--config", doctorConfig, "doctor")
	cmd := exec.CommandContext(ctx, uv, args...)
	cmd.Dir = dir
	cmd.Env = ttsEnv(c.environ, path)
	cmd.WaitDelay = ttsWaitDelay
	stopWithChildren(cmd)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("local-tts doctor: %w: %s", err, lastTTSLine(stderr.Bytes()))
	}

	var doctor doctorResult
	if err = json.Unmarshal(out, &doctor); err != nil {
		return nil, fmt.Errorf("decode local-tts doctor: %w", err)
	}

	status := &usecase.LocalTTSStatus{Engines: make([]usecase.TTSEngine, 0, len(doctor.Engines))}
	for _, e := range doctor.Engines {
		status.Engines = append(status.Engines, usecase.TTSEngine{
			Engine: e.Engine, Label: e.Label, Installed: e.Installed, Model: e.Model, Listening: e.Listening,
		})
	}

	status.Voices, err = readVoices(filepath.Join(doctor.Home.Path, "voices"))
	if err != nil {
		return nil, err
	}

	return status, nil
}

// lookupUV は、学習者のシェルを対話のログインシェル（-ilc）で起こし、uv の場所と PATH を聞く。
func (c *LocalTTSClient) lookupUV(ctx context.Context) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, ttsLookupTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.shell, "-ilc", ttsLookupCommand) //nolint:gosec // G204: 学習者のシェルに決まった命令を聞く
	cmd.Env = c.environ
	cmd.WaitDelay = ttsWaitDelay
	stopWithChildren(cmd)

	// 初期化が後ろに残したものが出力を閉じないときは、答えを出した後でも err が入る。答えが読めれば使う
	out, runErr := cmd.Output()

	_, rest, ok := strings.Cut(string(out), ttsLookupBegin)
	if ok {
		rest, _, ok = strings.Cut(rest, ttsLookupEnd)
	}

	uv, path, found := strings.Cut(rest, "\n")
	if !ok || !found || path == "" {
		return "", "", fmt.Errorf("%w: %s -ilc: %w", usecase.ErrShellNoAnswer, c.shell, runErr)
	}

	if uv == "" {
		return "", "", usecase.ErrUVMissing
	}

	return uv, path, nil
}

// readVoices は、dir の名前.wav と名前.json の組を、名前の順に声として読む。フォルダが無ければ空を返す。
// .json が壊れていても声は隠さず、読めた項目だけを入れる（local-tts の voice list と同じ扱い）。
func readVoices(dir string) ([]usecase.TTSVoice, error) {
	wavs, err := filepath.Glob(filepath.Join(dir, "*.wav"))
	if err != nil {
		return nil, fmt.Errorf("list voices: %w", err)
	}

	voices := []usecase.TTSVoice{}

	for _, wav := range wavs {
		name := strings.TrimSuffix(filepath.Base(wav), ".wav")
		if !voiceNamePattern.MatchString(name) {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, name+".json"))
		if err != nil {
			continue // .json の無い .wav は声ではない
		}

		var meta voiceMeta
		if json.Unmarshal(data, &meta) != nil {
			meta = voiceMeta{} // 壊れた .json でも声は出す
		}

		v := usecase.TTSVoice{Name: name, Seconds: meta.Seconds, Transcript: meta.Transcript}
		if created, err := time.ParseInLocation(createdLayout, meta.Created, time.Local); err == nil {
			v.CreatedAt = created.UTC()
		}

		voices = append(voices, v)
	}

	return voices, nil
}

// ttsEnv は、local-tts を動かす環境変数にする。PATH をシェルの PATH にし、開発の環境（Nix）の uv の設定で
// local-tts が Python 3.11 を見つけられないので、PYTHONPATH・PYTHONHASHSEED・UV_PYTHON_DOWNLOADS を外して
// UV_PYTHON_PREFERENCE=managed にする（#9 の試しで決めた4つ）。
func ttsEnv(environ []string, path string) []string {
	out := make([]string, 0, len(environ))

	for _, kv := range environ {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "PATH", "PYTHONPATH", "PYTHONHASHSEED", "UV_PYTHON_DOWNLOADS", "UV_PYTHON_PREFERENCE":
		default:
			out = append(out, kv)
		}
	}

	return append(out, "PATH="+path, "UV_PYTHON_PREFERENCE=managed")
}

func lastTTSLine(out []byte) string {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))

	return string(lines[len(lines)-1])
}
