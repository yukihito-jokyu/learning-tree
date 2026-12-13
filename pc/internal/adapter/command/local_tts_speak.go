package command

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// speakTimeout は、local-tts の speak を待つ上限。同じエンジンで前の作業があれば、終わるまで待ってから作るので
	// （設計書の並行制御「local-ttsのエンジンのサーバー」）、声の登録（voice add）と同じ10分にする。
	speakTimeout = 10 * time.Minute
	// maxSpeakOutput は、speak の標準出力と標準エラーを読む上限（設計書の「local-ttsの命令を呼ぶ」の1MiB）。
	maxSpeakOutput = 1 << 20
	// speakTailRunes は、speak が失敗したときに理由として残す出力の末尾の文字数（設計書の「local-ttsの命令を呼ぶ」）。
	speakTailRunes = 1500
	// maxSpeakWAV は、返す WAV の上限（設計書の「試しに読む」の20MiB）。
	maxSpeakWAV = 20 << 20

	// speakInput・speakOutput・speakConfig は、一時のフォルダに置く SSML・WAV・VOICEVOX の設定の名前。
	speakInput  = "input.ssml"
	speakOutput = "output.wav"
	speakConfig = "config.toml"
	// modelVoice は、local-tts の --voice で「録音から作った声を使わない（モデルの声）」を表す名前
	modelVoice = "default"
	// speakResult は、speak が WAV と同じ名前で書く、長さ（audio_seconds）と印の JSON。
	speakResult = "output.json"
	// maxSpeakResult は、speakResult を読む上限。印の多い文でも収まる。
	maxSpeakResult = 1 << 20

	// ttsDirPerm と ttsFilePerm は、一時のフォルダとその中のファイルの権限。学習者だけが読み書きする。
	ttsDirPerm  = 0o750
	ttsFilePerm = 0o600
)

var (
	errSpeakTooLarge     = errors.New("command: speak wav too large")
	errSpeakNoSeconds    = errors.New("command: speak result has no audio_seconds")
	errSpeakResultTooBig = errors.New("command: speak result too large")
)

// Speak は、文を1つの SSML にし、tmp/tts の中の一時のフォルダで local-tts の speak を動かして、できた WAV を返す
// （設計書の「試しに読む」「local-ttsの命令を呼ぶ」）。voicevox のときは --voice を渡さず、話者と場所を書いた設定を
// --config で渡す（設計書の判断「VOICEVOXは…」）。一時のフォルダは返す前に消す。
func (c *LocalTTSClient) Speak(ctx context.Context, speech usecase.TTSSpeech) ([]byte, error) {
	var wav []byte

	err := c.speakIn(ctx, speech, speakSSML(speech.Text), func(dir string) error {
		read, readErr := readSpeakWAV(filepath.Join(dir, speakOutput))
		wav = read

		return readErr
	})
	if err != nil {
		return nil, err
	}

	return wav, nil
}

// SpeakFile は、Speak と同じく一時のフォルダで speak を動かし、できた WAV を path に置いて、speak が WAV と同じ名前の
// .json に書いた長さ（audio_seconds）を返す（docs/detailed/voice の「声の道具：短い文をこの依頼の声でWAVにする
// （voice_speak）」）。path の足りない親のフォルダは作る。WAV は path と同じフォルダの一時のファイルに写してから
// 名前を変えるので、途中で止まっても path に書きかけを残さない。speak が失敗したか止められたら *usecase.StepError を返す。
func (c *LocalTTSClient) SpeakFile(ctx context.Context, speech usecase.TTSSpeech, path string) (float64, error) {
	var seconds float64

	err := c.speakIn(ctx, speech, speakSSML(speech.Text), func(dir string) error {
		var readErr error
		if seconds, readErr = readSpeakSeconds(filepath.Join(dir, speakResult)); readErr != nil {
			return readErr
		}

		return placeWAV(filepath.Join(dir, speakOutput), path)
	})
	if run, ok := errors.AsType[*speakRunError](err); ok {
		return 0, &usecase.StepError{Output: run.Error()}
	}

	if err != nil {
		return 0, err
	}

	return seconds, nil
}

// SpeakSSML は、ssml を一時のフォルダで speech の声の local-tts の speak にかけ、できた WAV の場所と、同じ名前の時刻の JSON と
// その印の名前を use に渡す（docs/detailed/voice の判断「デッキのナレーションは…」。deck_voice）。一時のフォルダは use が
// 戻った後に消す。speak が失敗したか止められたら *usecase.StepError を返す。use の誤りはそのまま返す。
func (c *LocalTTSClient) SpeakSSML(
	ctx context.Context,
	speech usecase.TTSSpeech,
	ssml string,
	use func(usecase.TTSSpeechResult) error,
) error {
	err := c.speakIn(ctx, speech, ssml, func(dir string) error {
		result, marks, readErr := readSpeakMarks(filepath.Join(dir, speakResult))
		if readErr != nil {
			return readErr
		}

		return use(usecase.TTSSpeechResult{WAV: filepath.Join(dir, speakOutput), Result: result, Marks: marks})
	})
	if run, ok := errors.AsType[*speakRunError](err); ok {
		return &usecase.StepError{Output: run.Error()}
	}

	return err
}

// speakIn は、tmp/tts の中の一時のフォルダで SSML を local-tts の speak にかけ、終わったらそのフォルダを use に渡す。
// 一時のフォルダは返す前に消す。speak が0以外で終わったか起動できなかったか止められたら *speakRunError を返す。
func (c *LocalTTSClient) speakIn(
	ctx context.Context,
	speech usecase.TTSSpeech,
	ssml string,
	use func(dir string) error,
) error {
	project := filepath.Join(c.localTTS, "tools")
	if _, err := os.Stat(project); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", usecase.ErrLocalTTSMissing, project)
	}

	uv, path, err := c.lookupUV(ctx)
	if err != nil {
		return err
	}

	if err = os.MkdirAll(c.workDir, ttsDirPerm); err != nil {
		return fmt.Errorf("make tts work dir: %w", err)
	}

	dir, err := os.MkdirTemp(c.workDir, "speak-")
	if err != nil {
		return fmt.Errorf("make speak dir: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	args, err := writeSpeakFiles(dir, project, speech, ssml)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, speakTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, uv, args...)
	cmd.Dir = dir
	cmd.Env = speakEnv(ttsEnv(c.environ, path))
	cmd.WaitDelay = ttsWaitDelay
	stopWithChildren(cmd)

	out := &cappedBuffer{limit: maxSpeakOutput}
	cmd.Stdout = out
	cmd.Stderr = out

	if err = cmd.Run(); err != nil {
		// 打ち切りか取り消しで止めたときは、signal: killed だけでは理由にならないので、止めた理由を足す
		if ctx.Err() != nil {
			err = fmt.Errorf("%w: %w", err, context.Cause(ctx))
		}

		return &speakRunError{err: err, tail: speakTail(out.Bytes())}
	}

	return use(dir)
}

// speakRunError は、speak が0以外で終わったか起動できなかったか止められたことと、出力の末尾。
type speakRunError struct {
	err  error
	tail string
}

func (e *speakRunError) Error() string { return "local-tts speak: " + e.err.Error() + ": " + e.tail }

func (e *speakRunError) Unwrap() error { return e.err }

// writeSpeakFiles は、一時のフォルダ dir に SSML と（voicevox なら）設定を書き、uv に渡す引数を返す。
func writeSpeakFiles(dir, project string, speech usecase.TTSSpeech, ssml string) ([]string, error) {
	if err := os.WriteFile(filepath.Join(dir, speakInput), []byte(ssml), ttsFilePerm); err != nil {
		return nil, fmt.Errorf("write speak ssml: %w", err)
	}

	args := localTTSArgs(project)

	if speech.Engine == "voicevox" {
		config := []byte(voicevoxConfig(speech))
		if err := os.WriteFile(filepath.Join(dir, speakConfig), config, ttsFilePerm); err != nil {
			return nil, fmt.Errorf("write speak config: %w", err)
		}

		args = append(args, "--config", speakConfig)
	}

	args = append(args, "speak", speakInput, "--output", speakOutput, "--force", "--engine", speech.Engine)

	// 名前が空ならモデルの声なので、--voice default を渡す。渡さないと、local-tts は学習者の共有の設定
	// （<home>/config.toml）の voice を使う（#333）
	if speech.Engine != "voicevox" {
		args = append(args, "--voice", cmp.Or(speech.Voice, modelVoice))
	}

	return args, nil
}

// speakSSML は、文の <・>・&・引用符を XML の参照に書き換えて、1つの speak の要素にする。
func speakSSML(text string) string {
	return "<speak>" + html.EscapeString(text) + "</speak>\n"
}

// voicevoxConfig は、local-tts に VOICEVOX の話者と場所を渡す設定（TOML）。local-tts は話者を設定の speaker からだけ読む。
// 場所は usecase が自分の PC の http だと確かめた値なので、文字列の中で書き換えが要る文字は入らない。
func voicevoxConfig(speech usecase.TTSSpeech) string {
	return fmt.Sprintf(
		"engine = \"voicevox\"\nspeaker = %d\n\n[engines.voicevox]\nurl = %q\n",
		speech.Speaker,
		speech.VoicevoxURL,
	)
}

// speakEnv は、local-tts が自分の PC の中のエンジンのサーバーと VOICEVOX ENGINE へプロキシを通さずにつなぐよう、
// NO_PROXY に 127.0.0.1 と localhost を足す（設計書の「local-ttsの命令を呼ぶ」）。
func speakEnv(environ []string) []string {
	out := make([]string, 0, len(environ)+1)
	noProxy := []string{}

	for _, kv := range environ {
		if v, ok := strings.CutPrefix(kv, "NO_PROXY="); ok {
			if v != "" {
				noProxy = append(noProxy, v)
			}

			continue
		}

		out = append(out, kv)
	}

	return append(out, "NO_PROXY="+strings.Join(append(noProxy, "127.0.0.1", "localhost"), ","))
}

// readSpeakWAV は、speak が書いた WAV を、上限を超えないことを確かめてから読む。
func readSpeakWAV(path string) ([]byte, error) {
	return readCapped(path, "speak wav", maxSpeakWAV, errSpeakTooLarge)
}

// readCapped は、what のファイル path を、大きさが limit を超えれば tooLarge にして、超えなければ読む。
func readCapped(path, what string, limit int64, tooLarge error) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", what, err)
	}

	if info.Size() > limit {
		return nil, fmt.Errorf("%w: %d bytes", tooLarge, info.Size())
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", what, err)
	}

	return data, nil
}

// speakMarks は、speak が書いた時刻の JSON のうち、印の名前。
type speakMarks struct {
	Marks []speakMark `json:"marks"`
}

// speakMark は、speak が記録した印1つ。
type speakMark struct {
	Name string `json:"name"`
}

// readSpeakMarks は、speak が書いた時刻の JSON の中身と、そこに記録した印（marks の name）を読む。
func readSpeakMarks(path string) ([]byte, []string, error) {
	data, err := readSpeakResult(path)
	if err != nil {
		return nil, nil, err
	}

	var result speakMarks
	if err = json.Unmarshal(data, &result); err != nil {
		return nil, nil, fmt.Errorf("parse speak result: %w", err)
	}

	marks := make([]string, 0, len(result.Marks))
	for _, m := range result.Marks {
		marks = append(marks, m.Name)
	}

	return data, marks, nil
}

// readSpeakResult は、speak が書いた時刻の JSON を、上限を超えないことを確かめてから読む。
func readSpeakResult(path string) ([]byte, error) {
	return readCapped(path, "speak result", maxSpeakResult, errSpeakResultTooBig)
}

// readSpeakSeconds は、speak が書いた JSON から長さ（audio_seconds）を読む。
func readSpeakSeconds(path string) (float64, error) {
	data, err := readSpeakResult(path)
	if err != nil {
		return 0, err
	}

	// local-tts の名前（snake_case）のまま読むので、構造体のタグではなくキーで引く
	var result map[string]json.RawMessage
	if err = json.Unmarshal(data, &result); err != nil {
		return 0, fmt.Errorf("parse speak result: %w", err)
	}

	raw, ok := result["audio_seconds"]
	if !ok {
		return 0, errSpeakNoSeconds
	}

	var seconds float64
	if err = json.Unmarshal(raw, &seconds); err != nil {
		return 0, fmt.Errorf("parse audio_seconds: %w", err)
	}

	return seconds, nil
}

// placeWAV は、src の WAV を dst と同じフォルダの一時のファイルに写し、閉じてから dst に名前を変える。
// dst の足りない親のフォルダは作る。失敗したら一時のファイルを消す。
func placeWAV(src, dst string) (err error) {
	if err = os.MkdirAll(filepath.Dir(dst), ttsDirPerm); err != nil {
		return fmt.Errorf("make wav dir: %w", err)
	}

	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open speak wav: %w", err)
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), ".voice_speak-*.wav")
	if err != nil {
		return fmt.Errorf("create wav: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err = io.Copy(tmp, in); err != nil {
		return fmt.Errorf("copy wav: %w", err)
	}

	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close wav: %w", err)
	}

	if err = os.Rename(tmp.Name(), dst); err != nil {
		return fmt.Errorf("rename wav: %w", err)
	}

	return nil
}

// speakTail は、出力の末尾 speakTailRunes 文字を返す。
func speakTail(out []byte) string {
	runes := []rune(strings.TrimSpace(string(out)))
	if len(runes) > speakTailRunes {
		runes = runes[len(runes)-speakTailRunes:]
	}

	return string(runes)
}

// cappedBuffer は、書かれたものの末尾 limit バイトだけを残す書き込み先。理由に使うのは出力の末尾なので、前から捨てる。
type cappedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	b.buf.Write(p)

	if over := b.buf.Len() - b.limit; over > 0 {
		b.buf.Next(over)
	}

	return len(p), nil
}

// Bytes は残した出力を返す。
func (b *cappedBuffer) Bytes() []byte { return b.buf.Bytes() }
