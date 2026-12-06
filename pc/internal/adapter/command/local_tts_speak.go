package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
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

	// ttsDirPerm と ttsFilePerm は、一時のフォルダとその中のファイルの権限。学習者だけが読み書きする。
	ttsDirPerm  = 0o750
	ttsFilePerm = 0o600
)

var errSpeakTooLarge = errors.New("command: speak wav too large")

// Speak は、文を1つの SSML にし、tmp/tts の中の一時のフォルダで local-tts の speak を動かして、できた WAV を返す
// （設計書の「試しに読む」「local-ttsの命令を呼ぶ」）。voicevox のときは --voice を渡さず、話者と場所を書いた設定を
// --config で渡す（設計書の判断「VOICEVOXは…」）。一時のフォルダは返す前に消す。
func (c *LocalTTSClient) Speak(ctx context.Context, speech usecase.TTSSpeech) ([]byte, error) {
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

	dir, err := os.MkdirTemp(c.workDir, "speak-")
	if err != nil {
		return nil, fmt.Errorf("make speak dir: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	args, err := writeSpeakFiles(dir, project, speech)
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("local-tts speak: %w: %s", err, speakTail(out.Bytes()))
	}

	return readSpeakWAV(filepath.Join(dir, speakOutput))
}

// writeSpeakFiles は、一時のフォルダ dir に SSML と（voicevox なら）設定を書き、uv に渡す引数を返す。
func writeSpeakFiles(dir, project string, speech usecase.TTSSpeech) ([]string, error) {
	if err := os.WriteFile(filepath.Join(dir, speakInput), []byte(speakSSML(speech.Text)), ttsFilePerm); err != nil {
		return nil, fmt.Errorf("write speak ssml: %w", err)
	}

	args := []string{"run", "--quiet", "--project", project, "local-tts"}

	if speech.Engine == "voicevox" {
		config := []byte(voicevoxConfig(speech))
		if err := os.WriteFile(filepath.Join(dir, speakConfig), config, ttsFilePerm); err != nil {
			return nil, fmt.Errorf("write speak config: %w", err)
		}

		args = append(args, "--config", speakConfig)
	}

	args = append(args, "speak", speakInput, "--output", speakOutput, "--force", "--engine", speech.Engine)

	// 名前が空ならモデルの声なので、--voice を渡さない
	if speech.Engine != "voicevox" && speech.Voice != "" {
		args = append(args, "--voice", speech.Voice)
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
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat speak wav: %w", err)
	}

	if info.Size() > maxSpeakWAV {
		return nil, fmt.Errorf("%w: %d bytes", errSpeakTooLarge, info.Size())
	}

	wav, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read speak wav: %w", err)
	}

	return wav, nil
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
