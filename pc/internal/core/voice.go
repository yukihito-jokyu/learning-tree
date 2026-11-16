package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"learningtree/pc/internal/tools"
	"learningtree/pc/internal/tts"
)

// 声の設定は app_settings の default_voice と voicevox_url に置く（T014・声 D005）。
// default_voice は声の参照「voxcpm2:名前」「omnivoice:名前」「voicevox:話者の ID」。名前が空ならモデルの声。
const (
	keyDefaultVoice = "default_voice"
	keyVoicevox     = "voicevox_url"
)

func (c *Core) setting(ctx context.Context, k string) (string, error) {
	var v string
	err := c.DB.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = ?`, k).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// VoiceRef は声の設定を声の参照の文字列にする。
func VoiceRef(s tts.Selection) string {
	if s.Engine == "voicevox" {
		return "voicevox:" + strconv.Itoa(s.Speaker)
	}
	return s.Engine + ":" + s.Voice
}

// ParseVoiceRef は声の参照の文字列を声の設定に戻す。形が違えば誤りを返す。
func ParseVoiceRef(ref string) (tts.Selection, error) {
	engine, rest, ok := strings.Cut(ref, ":")
	if !ok {
		return tts.Selection{}, fmt.Errorf("声の参照 %q の形が違う（エンジン:名前）", ref)
	}
	s := tts.Selection{Engine: engine}
	switch engine {
	case "voxcpm2", "omnivoice":
		if rest != "" && !tts.VoiceName.MatchString(rest) {
			return s, fmt.Errorf("声の名前が正しくない")
		}
		s.Voice = rest
	case "voicevox":
		n, err := strconv.Atoi(rest)
		if err != nil || n < 0 {
			return s, fmt.Errorf("VOICEVOX の話者の ID が正しくない")
		}
		s.Speaker = n
	default:
		return s, fmt.Errorf("エンジン %q は使えない", engine)
	}
	return s, nil
}

// LocalVoicevoxURL は、VOICEVOX ENGINE の場所が自分の PC の中の http かを確かめる（声 D004）。
// 文字列の前方一致ではなく、URL を解いてホスト名とポートだけを見る（http://127.0.0.1:1@外の住所/ を通さない）。
func LocalVoicevoxURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Port() == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" {
		return fmt.Errorf("VOICEVOX ENGINE は自分の PC の中（http://127.0.0.1:<ポート>）にする")
	}
	if h := u.Hostname(); h != "127.0.0.1" && h != "localhost" {
		return fmt.Errorf("VOICEVOX ENGINE は自分の PC の中（http://127.0.0.1:<ポート>）にする")
	}
	return nil
}

// Selection は保存した声の設定を返す。未保存なら、性能から勧めたエンジンのモデルの声
// （VOICEVOX を勧めたときは話者 3）にする。
func (c *Core) Selection(ctx context.Context) (tts.Selection, error) {
	ref, err := c.setting(ctx, keyDefaultVoice)
	if err != nil {
		return tts.Selection{}, err
	}
	var s tts.Selection
	if ref == "" {
		s = tts.Selection{Engine: c.recommended().Engine, Speaker: 3} // 3 は local-tts の既定の話者
	} else if s, err = ParseVoiceRef(ref); err != nil {
		return s, err
	}
	if s.Engine == "" {
		s.Engine = "voicevox"
	}
	if s.Engine != "voicevox" && s.Speaker == 0 {
		s.Speaker = 3 // 画面で VOICEVOX に切り替えたときの初めの話者
	}
	if s.VoicevoxURL, err = c.setting(ctx, keyVoicevox); err != nil {
		return s, err
	}
	if s.VoicevoxURL == "" {
		s.VoicevoxURL = tts.DefaultVoicevoxURL
	}
	return s, nil
}

// SaveSelection は声の設定を検査し（声 IF005 の順：エンジン、声を作れる PC か、声の名前、話者、VOICEVOX の場所）、
// default_voice と voicevox_url を 1 つのトランザクションで保存する。
func (c *Core) SaveSelection(ctx context.Context, s tts.Selection) error {
	// 性能をまだ読めていない（勧めが空）ときは断らない。読めた後に声を作れない PC と分かったときだけ断る。
	if rec := c.recommended(); tts.CloneEngines[s.Engine] && rec.Engine != "" && !rec.Clone {
		return fmt.Errorf("この PC では録音から声を作るエンジンを使えない（VOICEVOX を使う）")
	}
	if _, err := ParseVoiceRef(VoiceRef(s)); err != nil {
		return err
	}
	if s.VoicevoxURL != "" {
		if err := LocalVoicevoxURL(s.VoicevoxURL); err != nil {
			return err
		}
	}
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	kv := map[string]string{keyDefaultVoice: VoiceRef(s)}
	if s.VoicevoxURL != "" {
		kv[keyVoicevox] = s.VoicevoxURL
	}
	for k, v := range kv {
		if _, err := tx.ExecContext(ctx, `INSERT INTO app_settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// VoicePage は声の画面に出す値。
type VoicePage struct {
	Spec            tts.Spec           `json:"spec"`
	Recommended     tts.Recommendation `json:"recommended"`
	Selection       tts.Selection      `json:"selection"`
	Engines         []tts.EngineInfo   `json:"engines"`
	Voices          []tts.Voice        `json:"voices"`
	VoicevoxVersion string             `json:"voicevoxVersion"`
	VoicevoxSpeaker []tts.Speaker      `json:"voicevoxSpeakers"`
	Error           string             `json:"error"`
}

// VoicePage は声の画面の値を集める。local-tts が使えなくても画面は開けるよう、理由を Error に入れる。
func (c *Core) VoicePage(ctx context.Context) (VoicePage, error) {
	c.mu.Lock()
	p := VoicePage{Spec: c.status.TTS.Spec, Recommended: c.status.TTS.Recommended}
	c.mu.Unlock()
	var err error
	if p.Selection, err = c.Selection(ctx); err != nil {
		return p, err
	}
	d, err := c.TTS.Doctor(ctx)
	if err != nil {
		p.Error = err.Error()
		return p, nil
	}
	p.Engines = d.Engines
	if p.Voices, err = tts.Voices(d.Home.Path); err != nil {
		p.Error = err.Error()
	}
	if v, sp, err := tts.VoicevoxSpeakers(ctx, p.Selection.VoicevoxURL); err == nil {
		p.VoicevoxVersion, p.VoicevoxSpeaker = v, sp
	}
	return p, nil
}

// MaxTryChars は試しの読み上げの文字数の上限。
const MaxTryChars = 200

// Try は文を指定の声で読み、WAV のバイト列を返す（画面で試聴する）。
func (c *Core) Try(ctx context.Context, text string, sel tts.Selection) ([]byte, error) {
	if strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > MaxTryChars {
		return nil, fmt.Errorf("試しの文は 1〜%d 文字にする", MaxTryChars)
	}
	out := filepath.Join(c.Layout.Tmp(), "tts", "try-"+randHex()+".wav")
	defer func() { _ = os.Remove(out) }()
	if _, err := c.TTS.Speak(ctx, tts.SSML(text), sel, out); err != nil {
		return nil, err
	}
	return os.ReadFile(out)
}

// AddVoiceInput は声の登録の画面の入力。
type AddVoiceInput struct {
	Name       string `json:"name"`
	Transcript string `json:"transcript"`
	Recording  []byte `json:"recording"` // 録音か選んだファイルの中身
	Ext        string `json:"ext"`       // webm・mp4・wav・m4a・mp3 など
	Consent    bool   `json:"consent"`   // 自分の声か、本人の許可を得た声であることを確かめた
}

// AddVoiceResult は登録の結果。Sample は確認の文の WAV。
type AddVoiceResult struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
	Engine  string  `json:"engine"`
	Sample  []byte  `json:"sample"`
}

var allowedExt = map[string]bool{"webm": true, "mp4": true, "m4a": true, "wav": true, "mp3": true, "ogg": true, "aac": true}

// MaxRecordingBytes は録音の大きさの上限（30 秒の非圧縮 48kHz ステレオでも約 5.8MB）。
const MaxRecordingBytes = 20 << 20

// CheckRecording は録音を WAV にして長さを確かめる。
func (c *Core) CheckRecording(ctx context.Context, rec []byte, ext string) (float64, error) {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	if !allowedExt[ext] {
		return 0, fmt.Errorf("録音の形式 %q は使えない", ext)
	}
	if len(rec) == 0 || len(rec) > MaxRecordingBytes {
		return 0, fmt.Errorf("録音は 20MiB までにする")
	}
	dir := filepath.Join(c.Layout.Tmp(), "tts", "check-"+randHex())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := filepath.Join(dir, "rec."+ext)
	if err := os.WriteFile(src, rec, 0o600); err != nil {
		return 0, err
	}
	return tts.PrepareRecording(ctx, src, filepath.Join(dir, "rec.wav"))
}

// AddVoice は録音から声を登録する。同意が無いもの・クローンのできないエンジンでは断る。
func (c *Core) AddVoice(ctx context.Context, in AddVoiceInput) (AddVoiceResult, error) {
	if !in.Consent {
		return AddVoiceResult{}, fmt.Errorf("自分の声か、本人の許可を得た声であることを確かめてから登録する")
	}
	if !tts.VoiceName.MatchString(in.Name) {
		return AddVoiceResult{}, fmt.Errorf("声の名前は英数字・-・_ の 1〜40 文字にする")
	}
	t := strings.TrimSpace(in.Transcript)
	if t == "" || utf8.RuneCountInString(t) > 500 {
		return AddVoiceResult{}, fmt.Errorf("録音で話した内容を 1〜500 文字で書く")
	}
	if len(in.Recording) == 0 || len(in.Recording) > MaxRecordingBytes {
		return AddVoiceResult{}, fmt.Errorf("録音は 20MiB までにする")
	}
	ext := strings.ToLower(strings.TrimPrefix(in.Ext, "."))
	if !allowedExt[ext] {
		return AddVoiceResult{}, fmt.Errorf("録音の形式 %q は使えない", in.Ext)
	}
	sel, err := c.Selection(ctx)
	if err != nil {
		return AddVoiceResult{}, err
	}
	rec := c.recommended()
	engine := sel.Engine
	if !tts.CloneEngines[engine] {
		engine = rec.Engine
	}
	if !tts.CloneEngines[engine] {
		return AddVoiceResult{}, fmt.Errorf("この PC の性能では録音から声を作れない（%s）。VOICEVOX の話者を使う", rec.Reason)
	}
	for _, v := range c.voiceNames() {
		if v == in.Name {
			return AddVoiceResult{}, fmt.Errorf("声 %s は既にある。別の名前にする", in.Name)
		}
	}
	dir := filepath.Join(c.Layout.Tmp(), "tts", "add-"+randHex())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return AddVoiceResult{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := filepath.Join(dir, "rec."+ext)
	if err := os.WriteFile(src, in.Recording, 0o600); err != nil {
		return AddVoiceResult{}, err
	}
	wav := filepath.Join(dir, "rec-24k.wav")
	sec, err := tts.PrepareRecording(ctx, src, wav)
	if err != nil {
		return AddVoiceResult{}, err
	}
	// 同意の記録（本体では表に残す。基盤ではログに残す）。
	c.Log.Info("voice consent", "name", in.Name, "seconds", sec, "engine", engine)
	sample := filepath.Join(dir, "sample.wav")
	r, err := c.TTS.AddVoice(ctx, in.Name, wav, t, engine, sample)
	if err != nil {
		return AddVoiceResult{}, err
	}
	c.Log.Info("voice added", "name", r.Name, "log", r.Log)
	b, err := os.ReadFile(sample)
	if err != nil {
		return AddVoiceResult{}, err
	}
	return AddVoiceResult{Name: in.Name, Seconds: sec, Engine: engine, Sample: b}, nil
}

func (c *Core) voiceNames() []string {
	d, err := c.TTS.Doctor(context.Background())
	if err != nil {
		return nil
	}
	return d.Home.Voices
}

// RegisterRequest は依頼の出力先と声を道具に渡せるようにする（本体では依頼の開始で呼ぶ）。
func (c *Core) RegisterRequest(id string, r tools.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.requests == nil {
		c.requests = map[string]tools.Request{}
	}
	c.requests[id] = r
}

func (c *Core) lookupRequest(id string) (tools.Request, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.requests[id]
	return r, ok
}

func (c *Core) recommended() tts.Recommendation {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status.TTS.Recommended
}

func randHex() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
