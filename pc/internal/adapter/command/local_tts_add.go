package command

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// voiceAddTimeout は、local-tts の voice add を待つ上限（設計書の「声を登録する」の10分）。
	voiceAddTimeout = 10 * time.Minute

	// addRecording と addTranscript は、一時のフォルダに置く WAV にした録音と、話した内容の名前。
	addRecording  = "recording.wav"
	addTranscript = "transcript.txt"
	// addOutputs は、voice add が確認の文を書く、作業のフォルダの中のフォルダ（outputs/voice-<名前>.wav）。
	addOutputs = "outputs"

	// 打ち切ったときと確認の文が無いときの理由の文。local-tts の出力の末尾を続けて付ける。
	addTimeoutText = "声を作る処理が10分で終わらなかったため、打ち切りました。"
	// addNoOutputText は、出力を残さずに0以外で終わったときの理由。%d は終了値
	addNoOutputText = "local-tts が理由を出さずに終わりました（終了値 %d）。"
	// addNoStartText は、出力を残さず、終了値も無いまま終わったとき（起動できなかったなど）の理由
	addNoStartText  = "local-tts を動かせませんでした。"
	addNoSampleText = "声を作る処理は終わりましたが、確認の文ができませんでした。"
)

// AddVoice は、WAV にした録音と話した内容を tmp/tts の中の一時のフォルダに書き、そこで local-tts の voice add を動かして、
// 確認の文（outputs/voice-<名前>.wav）を返す（設計書の「声を登録する」「local-ttsの命令を呼ぶ」）。--no-preview で再生させない。
// 名前が - で始まっても引数と取り違えないよう、名前と録音は -- の後に渡す。一時のフォルダは返す前に消す。
// voice add が0以外で終わったとき、addTimeout で打ち切ったとき、確認の文が無いときは、出力の末尾を付けた *usecase.VoiceAddError を返す。
func (c *LocalTTSClient) AddVoice(ctx context.Context, addition usecase.TTSVoiceAddition) ([]byte, error) {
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

	dir, err := os.MkdirTemp(c.workDir, "voice-add-")
	if err != nil {
		return nil, fmt.Errorf("make voice add dir: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	if err = writeAddFiles(dir, addition); err != nil {
		return nil, err
	}

	runCtx, cancel := context.WithTimeout(ctx, c.addTimeout)
	defer cancel()

	args := append(
		localTTSArgs(
			project,
			"voice",
			"add",
			"--text-file",
			addTranscript,
			"--no-preview",
			"--engine",
			addition.Engine,
		),
		"--",
		addition.Name,
		addRecording,
	)

	cmd := exec.CommandContext(runCtx, uv, args...)
	cmd.Dir = dir
	cmd.Env = speakEnv(ttsEnv(c.environ, path))
	cmd.WaitDelay = ttsWaitDelay
	stopWithChildren(cmd)

	out := &cappedBuffer{limit: maxSpeakOutput}
	cmd.Stdout = out
	cmd.Stderr = out

	if err = cmd.Run(); err != nil {
		return nil, addError(ctx, runCtx, err, speakTail(out.Bytes()))
	}

	sample, err := readSpeakWAV(filepath.Join(dir, addOutputs, "voice-"+addition.Name+".wav"))
	if err != nil {
		return nil, fmt.Errorf("local-tts voice add: %w: %w", &usecase.VoiceAddError{
			Reason: joinReason(addNoSampleText, speakTail(out.Bytes())),
		}, err)
	}

	return sample, nil
}

// writeAddFiles は、一時のフォルダ dir に録音の WAV と話した内容を書く。
func writeAddFiles(dir string, addition usecase.TTSVoiceAddition) error {
	if err := os.WriteFile(filepath.Join(dir, addRecording), addition.WAV, ttsFilePerm); err != nil {
		return fmt.Errorf("write voice add recording: %w", err)
	}

	if err := os.WriteFile(filepath.Join(dir, addTranscript), []byte(addition.Transcript), ttsFilePerm); err != nil {
		return fmt.Errorf("write voice add transcript: %w", err)
	}

	return nil
}

// addError は、voice add の失敗を包む。呼び手が取り消したときは取り消しの誤りのまま返し、ほかは理由の文を持つ
// *usecase.VoiceAddError にする。理由は、0以外で終わったなら出力の末尾、打ち切ったならその文と出力の末尾。
func addError(ctx, runCtx context.Context, err error, tail string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("local-tts voice add: %w: %w", ctx.Err(), err)
	}

	reason := tail
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		reason = joinReason(addTimeoutText, tail)
	} else if reason == "" {
		reason = noOutputText(err)
	}

	return fmt.Errorf("local-tts voice add: %w: %w", &usecase.VoiceAddError{Reason: reason}, err)
}

// noOutputText は、出力を残さずに終わった voice add の理由を、終了値の分かる日本語の文にする（英語の誤りの文を残さない）。
func noOutputText(err error) string {
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return fmt.Sprintf(addNoOutputText, exit.ExitCode())
	}

	return addNoStartText
}

// joinReason は、理由の文に出力の末尾を改行でつなぐ。末尾が無ければ文だけにする。
func joinReason(text, tail string) string {
	if tail == "" {
		return text
	}

	return text + "\n" + tail
}
