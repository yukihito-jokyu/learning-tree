// Package tts は、同梱した local-tts の命令と、学習者が起動した VOICEVOX ENGINE で声を扱う。
// 作成の AI には local-tts のスキルを読ませず、アプリの道具（voice_）としてだけ渡す。
// 声の登録（クローン）は人が同意して画面から行い、作成の AI には渡さない。
package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Runner は local-tts の命令を呼ぶ。Tools は同梱を展開した local-tts の tools フォルダ。
type Runner struct {
	Tools   string // <runtime>/local-tts/<ハッシュ>/tools
	WorkDir string // 一時のファイルを置く場所（アプリのデータのフォルダの tmp/tts）
}

// Selection は 1 回の合成に使うエンジンと声。
type Selection struct {
	Engine      string `json:"engine"`      // voxcpm2・omnivoice・voicevox
	Voice       string `json:"voice"`       // クローンの声の名前（voicevox では空）
	Speaker     int    `json:"speaker"`     // VOICEVOX の話者の ID（voicevox だけ）
	VoicevoxURL string `json:"voicevoxUrl"` // 既定 http://127.0.0.1:50021
}

// CloneEngines は録音から声を作れるエンジン。voicevox は用意された話者だけを使う。
var CloneEngines = map[string]bool{"voxcpm2": true, "omnivoice": true}

// DefaultVoicevoxURL は VOICEVOX ENGINE の既定の場所。
const DefaultVoicevoxURL = "http://127.0.0.1:50021"

// ErrNotReady は local-tts かエンジンが使える状態にないことを示す。
var ErrNotReady = errors.New("TTS_NOT_READY")

func (r Runner) cmd(ctx context.Context, dir string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, "uv", append([]string{"run", "--quiet", "--project", r.Tools, "local-tts"}, args...)...)
	c.Dir = dir
	// 学習者のプロキシを通さない（local-tts も自分の PC の中だけで話す）。
	c.Env = append(os.Environ(), "NO_PROXY=127.0.0.1,localhost")
	return c
}

func run(c *exec.Cmd) ([]byte, error) {
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("%w: %s", err, tail(errb.String()+out.String(), 1500))
	}
	return out.Bytes(), nil
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}

// Doctor は local-tts doctor の JSON のうち、アプリが使う項目。
type Doctor struct {
	Home struct {
		Path   string   `json:"path"`
		Voices []string `json:"voices"`
	} `json:"home"`
	Engine struct {
		Ready       bool   `json:"ready"`
		Accelerator string `json:"accelerator"`
	} `json:"engine"`
	Engines []EngineInfo `json:"engines"`
}

// EngineInfo は 1 つのエンジンの状態。
type EngineInfo struct {
	Engine    string `json:"engine"`
	Label     string `json:"label"`
	URL       string `json:"url"`
	License   string `json:"license"`
	Installed bool   `json:"installed"`
	Model     bool   `json:"model"`
	Listening bool   `json:"listening"`
}

// Doctor は local-tts の状態を読む。モデルを使わないので数秒で終わる。
func (r Runner) Doctor(ctx context.Context) (Doctor, error) {
	var d Doctor
	out, err := run(r.cmd(ctx, r.WorkDir, "doctor"))
	if err != nil {
		return d, fmt.Errorf("%w: %w", ErrNotReady, err)
	}
	if err := json.Unmarshal(out, &d); err != nil {
		return d, fmt.Errorf("local-tts doctor の出力を読めない: %w", err)
	}
	return d, nil
}

// Voice は登録した声（<home>/voices/<名前>.json と .wav）。
type Voice struct {
	Name       string  `json:"name"`
	Transcript string  `json:"transcript"`
	Seconds    float64 `json:"seconds"`
	Created    string  `json:"created"`
}

// Voices は <home>/voices の声を名前の順に返す。録音の無いものは数えない。
func Voices(home string) ([]Voice, error) {
	m, err := filepath.Glob(filepath.Join(home, "voices", "*.json"))
	if err != nil {
		return nil, err
	}
	var vs []Voice
	for _, p := range m {
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		if _, err := os.Stat(filepath.Join(home, "voices", name+".wav")); err != nil {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		v := Voice{Name: name}
		if json.Unmarshal(b, &v) != nil {
			continue
		}
		v.Name = name
		vs = append(vs, v)
	}
	return vs, nil
}

// VoiceName は登録できる声の名前（local-tts と同じく英数字・-・_）。
var VoiceName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// SSML は文を 1 つの SSML にする。&・<・> は文字参照にする。
func SSML(text string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<speak xmlns="http://www.w3.org/2001/10/synthesis" version="1.1" xml:lang="ja-JP"><s>`)
	for _, r := range text {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString("</s></speak>\n")
	return b.String()
}

// configFor は VOICEVOX のときだけ、話者と場所を書いた一時の設定を作る。
// local-tts は VOICEVOX の話者を設定の speaker からだけ読むため（命令の引数では渡せない）。
func (r Runner) configFor(sel Selection, dir string) (string, error) {
	if sel.Engine != "voicevox" {
		return "", nil
	}
	u := sel.VoicevoxURL
	if u == "" {
		u = DefaultVoicevoxURL
	}
	p := filepath.Join(dir, "voicevox.toml")
	body := fmt.Sprintf("engine = \"voicevox\"\nspeaker = %d\n\n[engines.voicevox]\nurl = %s\n", sel.Speaker, strconv.Quote(u))
	return p, os.WriteFile(p, []byte(body), 0o600)
}

// SpeakResult は合成の結果。
type SpeakResult struct {
	WAV     string  `json:"wav"`
	Seconds float64 `json:"seconds"`
}

// Speak は SSML を WAV にして out に置く。out は呼ぶ側が決めた場所。
func (r Runner) Speak(ctx context.Context, ssml string, sel Selection, out string) (SpeakResult, error) {
	dir, err := os.MkdirTemp(r.WorkDir, "speak-")
	if err != nil {
		return SpeakResult{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in := filepath.Join(dir, "in.ssml")
	if err := os.WriteFile(in, []byte(ssml), 0o600); err != nil {
		return SpeakResult{}, err
	}
	var args []string
	cfg, err := r.configFor(sel, dir)
	if err != nil {
		return SpeakResult{}, err
	}
	if cfg != "" {
		args = append(args, "--config", cfg)
	}
	tmpWav := filepath.Join(dir, "out.wav")
	args = append(args, "speak", in, "--output", tmpWav, "--force")
	if sel.Engine != "" {
		args = append(args, "--engine", sel.Engine)
	}
	if sel.Voice != "" && sel.Engine != "voicevox" {
		args = append(args, "--voice", sel.Voice)
	}
	if _, err := run(r.cmd(ctx, dir, args...)); err != nil {
		return SpeakResult{}, err
	}
	var timing struct {
		AudioSeconds float64 `json:"audio_seconds"`
	}
	if b, err := os.ReadFile(filepath.Join(dir, "out.json")); err == nil {
		_ = json.Unmarshal(b, &timing)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
		return SpeakResult{}, err
	}
	if err := moveFile(tmpWav, out); err != nil {
		return SpeakResult{}, err
	}
	return SpeakResult{WAV: out, Seconds: timing.AudioSeconds}, nil
}

// Plan は SSML の区切り・間・印をモデルを使わずに JSON で返す（読みの確認用）。
func (r Runner) Plan(ctx context.Context, ssml string) (json.RawMessage, error) {
	dir, err := os.MkdirTemp(r.WorkDir, "plan-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in := filepath.Join(dir, "in.ssml")
	if err := os.WriteFile(in, []byte(ssml), 0o600); err != nil {
		return nil, err
	}
	out, err := run(r.cmd(ctx, dir, "plan", in))
	if err != nil {
		return nil, err
	}
	if !json.Valid(out) {
		return nil, fmt.Errorf("local-tts plan の出力が JSON でない: %s", tail(string(out), 300))
	}
	return out, nil
}

// AddResult は声の登録の結果。Sample は確認の文の WAV（呼ぶ側が試聴に使う）。
type AddResult struct {
	Name   string `json:"name"`
	Sample string `json:"sample"`
	Log    string `json:"log"`
}

// AddVoice は録音（5〜30 秒の WAV）と文字起こしから声を登録する。確認の文は engine で作る。
// 録音の長さの確認と形式の変換は呼ぶ側（PrepareRecording）で済ませておく。
func (r Runner) AddVoice(ctx context.Context, name, wav, transcript, engine, sampleOut string) (AddResult, error) {
	if !VoiceName.MatchString(name) {
		return AddResult{}, fmt.Errorf("声の名前は英数字・-・_ の 1〜40 文字にする")
	}
	if !CloneEngines[engine] {
		return AddResult{}, fmt.Errorf("%s は録音から声を作れない", engine)
	}
	dir, err := os.MkdirTemp(r.WorkDir, "voice-")
	if err != nil {
		return AddResult{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	tf := filepath.Join(dir, "transcript.txt")
	if err := os.WriteFile(tf, []byte(transcript), 0o600); err != nil { //nolint:gosec // dir は MkdirTemp で作った一時のフォルダ、名前は固定

		return AddResult{}, err
	}
	// 確認の文は cwd の outputs/voice-<名前>.wav に書かれ、--no-preview で再生しない。
	out, err := run(r.cmd(ctx, dir, "voice", "add", name, wav, "--text-file", tf, "--no-preview", "--engine", engine))
	if err != nil {
		return AddResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(sampleOut), 0o750); err != nil {
		return AddResult{}, err
	}
	if err := moveFile(filepath.Join(dir, "outputs", "voice-"+name+".wav"), sampleOut); err != nil {
		return AddResult{}, fmt.Errorf("確認の文の音声が無い: %w", err)
	}
	return AddResult{Name: name, Sample: sampleOut, Log: tail(string(out), 2000)}, nil
}

// PrepareRecording は録音（webm・mp4・wav など）を FFmpeg で 24kHz・モノラルの WAV にし、長さ（秒）を返す。
// 5 秒未満と 30 秒を超えるものは断る（local-tts の録音の目安）。
func PrepareRecording(ctx context.Context, src, dst string) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", src, "-ac", "1", "-ar", "24000", "-c:a", "pcm_s16le", dst)
	if _, err := run(c); err != nil {
		return 0, fmt.Errorf("録音を WAV にできない: %w", err)
	}
	sec, err := wavSeconds(dst)
	if err != nil {
		return 0, err
	}
	if sec < 5 || sec > 30 {
		return sec, fmt.Errorf("録音は 5〜30 秒にする（いまは %.1f 秒）", sec)
	}
	return sec, nil
}

// wavSeconds は 16 ビット PCM の WAV の長さを、data の大きさから求める。
func wavSeconds(p string) (float64, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return 0, err
	}
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return 0, fmt.Errorf("WAV でない")
	}
	var rate, block uint32
	for i := 12; i+8 <= len(b); {
		id := string(b[i : i+4])
		n := int(uint32(b[i+4]) | uint32(b[i+5])<<8 | uint32(b[i+6])<<16 | uint32(b[i+7])<<24)
		body := i + 8
		switch id {
		case "fmt ":
			if body+16 > len(b) {
				return 0, fmt.Errorf("WAV の fmt が短い")
			}
			rate = uint32(b[body+4]) | uint32(b[body+5])<<8 | uint32(b[body+6])<<16 | uint32(b[body+7])<<24
			block = uint32(b[body+12]) | uint32(b[body+13])<<8
		case "data":
			if rate == 0 || block == 0 {
				return 0, fmt.Errorf("WAV の fmt が data より後にある")
			}
			if body+n > len(b) { // ffmpeg が書き終える前に止まったときなど
				n = len(b) - body
			}
			return float64(n) / float64(rate) / float64(block), nil
		}
		i = body + n + n%2
	}
	return 0, fmt.Errorf("WAV に data が無い")
}

func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o600) //nolint:gosec // dst は呼ぶ側が決めて確かめた場所（道具は Inside で確かめる）
}
