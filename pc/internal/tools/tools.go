// Package tools は作成の AI に渡すアプリの道具（IF040）を実行する。
// 基盤の検証では guide と、声の道具（voice_list・voice_plan・voice_speak）を持つ。
// 声の登録（クローン）は、録音した本人の同意を人が画面で示すものなので、道具にしない。
package tools

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"learningtree/pc/internal/tts"
)

//go:embed guide/*.md
var guideFS embed.FS

// Result は MCP の tools/call の結果の形。
type Result struct {
	Content []map[string]any `json:"content"`
	IsError bool             `json:"isError,omitempty"`
}

func Text(s string) Result { return Result{Content: []map[string]any{{"type": "text", "text": s}}} }

func jsonText(v any) Result {
	b, _ := json.MarshalIndent(v, "", "  ")
	return Text(string(b))
}

// Error はエラーの符号（IF040）を先頭に付けた isError の結果を返す。
func Error(code, msg string) Result {
	r := Text(code + ": " + msg)
	r.IsError = true
	return r
}

// Wait は 1 回の呼出しで待つ長さ。Codex の道具の呼出しの既定の待ち時間（60 秒）より短くする（IF040）。
var Wait = 40 * time.Second

// MaxSpeakChars は voice_speak の 1 回の文字数の上限（試しの読み上げ用。ナレーションは deck_voice で作る）。
const MaxSpeakChars = 300

// Request は 1 つの依頼について、道具が使う値。
type Request struct {
	Folder string        // 出力先のフォルダ（絶対パス）
	Voice  tts.Selection // プロジェクトの声
}

// Box は道具の実行に要る中核の部品。
type Box struct {
	TTS    tts.Runner
	Lookup func(requestID string) (Request, bool) // 依頼の ID から出力先と声を引く
	Rec    tts.Recommendation

	mu   sync.Mutex
	jobs map[string]*job // 40 秒で終わらなかった合成。同じ引数の呼び直しで同じ作業を待つ
}

type job struct {
	done chan struct{}
	res  Result
}

var sectionEnum = []string{"workflow", "style", "authoring", "narration"}

// Defs は tools/list で返す道具の定義。
var Defs = []map[string]any{
	{
		"name":        "guide",
		"description": "motion-deck のデッキの作り方を節ごとに返す。作り始める前に workflow・style・authoring・narration を読む。",
		"inputSchema": obj([]string{"section"}, map[string]any{"section": map[string]any{"type": "string", "enum": sectionEnum}}),
	},
	{
		"name":        "voice_list",
		"description": "この依頼で使う声（エンジンと声の名前、または VOICEVOX の話者）と、このPCで使えるエンジン・登録した声・VOICEVOX の話者を返す。声は学習者が決めるので、作成の AI は変えない。",
		"inputSchema": obj(nil, map[string]any{}),
	},
	{
		"name":        "voice_plan",
		"description": "SSML の原稿を、声を作らずに区切り・間・印へ分けて JSON で返す。読みと区切りを確かめるのに使う。すぐ終わる。",
		"inputSchema": obj([]string{"ssml"}, map[string]any{"ssml": map[string]any{"type": "string", "maxLength": 65536}}),
	},
	{
		"name": "voice_speak",
		"description": "短い文（" + fmt.Sprint(MaxSpeakChars) + "文字まで）を、この依頼の声で WAV にして出力先のフォルダに置き、長さを返す。読みを試すためのもの。" +
			"デッキのナレーションは deck_voice で作る。40 秒で終わらなければ「作成中」を返すので、同じ引数で呼び直す。",
		"inputSchema": obj([]string{"text", "out"}, map[string]any{
			"text": map[string]any{"type": "string", "maxLength": MaxSpeakChars},
			"out":  map[string]any{"type": "string", "description": "出力先のフォルダからの相対パス。.wav で終える。"},
		}),
	},
}

func obj(req []string, props map[string]any) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if len(req) > 0 {
		m["required"] = req
	}
	return m
}

// Call は道具の名前と引数で実行する。
func (b *Box) Call(ctx context.Context, requestID, name string, args json.RawMessage) Result {
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}
	switch name {
	case "guide":
		var a struct {
			Section string `json:"section"`
		}
		if json.Unmarshal(args, &a) != nil {
			return Error("INVALID_ARGUMENT", "引数の形が違う")
		}
		data, err := guideFS.ReadFile("guide/" + a.Section + ".md")
		if err != nil {
			return Error("INVALID_ARGUMENT", fmt.Sprintf("節 %q は無い（workflow・style・authoring・narration のどれか）", a.Section))
		}
		return Text(string(data))
	case "voice_list", "voice_plan", "voice_speak":
		req, ok := b.lookup(requestID)
		if !ok {
			return Error("NOT_RUNNING", "依頼が実行中でない")
		}
		switch name {
		case "voice_list":
			return b.voiceList(ctx, req)
		case "voice_plan":
			return b.voicePlan(ctx, args)
		default:
			return b.voiceSpeak(ctx, requestID, req, args)
		}
	}
	return Error("INVALID_ARGUMENT", "道具 "+name+" は無い")
}

func (b *Box) lookup(id string) (Request, bool) {
	if b.Lookup == nil {
		return Request{}, false
	}
	return b.Lookup(id)
}

func (b *Box) voiceList(ctx context.Context, req Request) Result {
	type engine struct {
		Name  string `json:"name"`
		Ready bool   `json:"ready"`
		Clone bool   `json:"clone"`
		Note  string `json:"note,omitempty"`
	}
	out := struct {
		Current     tts.Selection      `json:"current"`
		Recommended tts.Recommendation `json:"recommended"`
		Engines     []engine           `json:"engines"`
		Voices      []tts.Voice        `json:"voices"`
		Voicevox    []tts.Speaker      `json:"voicevoxSpeakers,omitempty"`
		Notes       []string           `json:"notes,omitempty"`
	}{Current: req.Voice, Recommended: b.Rec}
	d, err := b.TTS.Doctor(ctx)
	if err != nil {
		return Error("TTS_NOT_READY", err.Error())
	}
	for _, e := range d.Engines {
		switch e.Engine {
		case "voxcpm2", "omnivoice":
			out.Engines = append(out.Engines, engine{e.Engine, e.Installed && e.Model, true, ""})
		case "voicevox":
			out.Engines = append(out.Engines, engine{e.Engine, e.Listening, false, "学習者が VOICEVOX ENGINE を起動して使う。動画の説明に「VOICEVOX:キャラクター名」を書く"})
		}
	}
	if out.Voices, err = tts.Voices(d.Home.Path); err != nil {
		return Error("TTS_NOT_READY", err.Error())
	}
	for i := range out.Voices { // 文字起こしは長いので先頭だけ
		if t := out.Voices[i].Transcript; utf8.RuneCountInString(t) > 40 {
			out.Voices[i].Transcript = string([]rune(t)[:40]) + "…"
		}
	}
	if _, sp, err := tts.VoicevoxSpeakers(ctx, req.Voice.VoicevoxURL); err == nil {
		out.Voicevox = sp
	} else {
		out.Notes = append(out.Notes, "VOICEVOX ENGINE は動いていない")
	}
	return jsonText(out)
}

func (b *Box) voicePlan(ctx context.Context, args json.RawMessage) Result {
	var a struct {
		SSML string `json:"ssml"`
	}
	if json.Unmarshal(args, &a) != nil || strings.TrimSpace(a.SSML) == "" {
		return Error("INVALID_ARGUMENT", "ssml が要る")
	}
	if len(a.SSML) > 64<<10 {
		return Error("INVALID_ARGUMENT", "ssml は 64KiB まで")
	}
	p, err := b.TTS.Plan(ctx, a.SSML)
	if err != nil {
		return Error("STEP_FAILED", err.Error())
	}
	return Text(string(p))
}

func (b *Box) voiceSpeak(ctx context.Context, requestID string, req Request, args json.RawMessage) Result {
	var a struct {
		Text string `json:"text"`
		Out  string `json:"out"`
	}
	if json.Unmarshal(args, &a) != nil || strings.TrimSpace(a.Text) == "" || a.Out == "" {
		return Error("INVALID_ARGUMENT", "text と out が要る")
	}
	if utf8.RuneCountInString(a.Text) > MaxSpeakChars {
		return Error("INVALID_ARGUMENT", fmt.Sprintf("text は %d 文字まで", MaxSpeakChars))
	}
	if !strings.HasSuffix(strings.ToLower(a.Out), ".wav") {
		return Error("INVALID_ARGUMENT", "out は .wav で終える")
	}
	dst, err := Inside(req.Folder, a.Out)
	if err != nil {
		return Error("OUTSIDE_FOLDER", err.Error())
	}
	h := sha256.Sum256([]byte(requestID + "\x00" + dst + "\x00" + a.Text))
	key := hex.EncodeToString(h[:])
	b.mu.Lock()
	if b.jobs == nil {
		b.jobs = map[string]*job{}
	}
	j, running := b.jobs[key]
	if !running {
		j = &job{done: make(chan struct{})}
		b.jobs[key] = j
		// 呼出しが終わっても作業は中核で続ける（IF040）。依頼の取り消しで止めるのは本体の実装で行う。
		go func() {
			defer close(j.done)
			res, err := b.TTS.Speak(context.WithoutCancel(ctx), tts.SSML(a.Text), req.Voice, dst)
			if err != nil {
				j.res = Error("STEP_FAILED", err.Error())
				return
			}
			rel, _ := filepath.Rel(req.Folder, res.WAV)
			j.res = jsonText(map[string]any{"out": filepath.ToSlash(rel), "seconds": res.Seconds, "engine": req.Voice.Engine, "voice": req.Voice.Voice, "speaker": req.Voice.Speaker})
		}()
	}
	b.mu.Unlock()
	select {
	case <-j.done:
		b.mu.Lock()
		delete(b.jobs, key)
		b.mu.Unlock()
		return j.res
	case <-time.After(Wait):
		return Text("作成中: 声を作っている（初めはエンジンの起動に時間がかかる）。同じ引数で voice_speak をもう一度呼ぶ。")
	case <-ctx.Done():
		return Error("STEP_FAILED", "呼出しが取り消された（作業は続いている。同じ引数で呼び直す）")
	}
}

// Inside は出力先のフォルダからの相対パスを絶対パスにする。フォルダの外（.. や絶対パス、
// フォルダの外へのシンボリックリンク）を指すものは断る。足りないフォルダは、確かめた後に作る。
func Inside(folder, rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if rel == "" || filepath.IsAbs(clean) || strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") ||
		clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("出力先のフォルダの中の相対パスにする")
	}
	root, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", err
	}
	parent := filepath.Dir(filepath.Join(root, clean))
	// 今ある一番深い祖先の実体が、フォルダの中にあるかを確かめる。
	exist := parent
	for {
		if _, err := os.Lstat(exist); err == nil {
			break
		}
		exist = filepath.Dir(exist)
	}
	real, err := filepath.EvalSymlinks(exist)
	if err != nil {
		return "", err
	}
	if r, err := filepath.Rel(root, real); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", errors.New("出力先のフォルダの外を指している")
	}
	if err := os.MkdirAll(parent, 0o750); err != nil {
		return "", err
	}
	p := filepath.Join(parent, filepath.Base(clean))
	if fi, err := os.Lstat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("出力の場所がシンボリックリンクになっている")
	}
	return p, nil
}
