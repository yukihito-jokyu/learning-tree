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

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// Plan は、SSML を tmp/tts の中の一時のフォルダに書き、local-tts の plan で発話の区間・間・印の JSON にして返す
// （docs/detailed/voice の「声の道具：SSMLの区切りを確かめる（voice_plan）」）。声を作らないのでエンジンにつながない。
// plan は字下げした JSON を出すので、中身を変えずに空白を詰める。一時のフォルダは返す前に消す。
func (c *LocalTTSClient) Plan(ctx context.Context, ssml string) (string, error) {
	project := filepath.Join(c.localTTS, "tools")
	if _, err := os.Stat(project); errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%w: %s", usecase.ErrLocalTTSMissing, project)
	}

	uv, path, err := c.lookupUV(ctx)
	if err != nil {
		return "", err
	}

	if err = os.MkdirAll(c.workDir, ttsDirPerm); err != nil {
		return "", fmt.Errorf("make tts work dir: %w", err)
	}

	dir, err := os.MkdirTemp(c.workDir, "plan-")
	if err != nil {
		return "", fmt.Errorf("make plan dir: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	if err = os.WriteFile(filepath.Join(dir, speakInput), []byte(ssml), ttsFilePerm); err != nil {
		return "", fmt.Errorf("write plan ssml: %w", err)
	}

	cmd := exec.CommandContext(ctx, uv, localTTSArgs(project, "plan", speakInput)...)
	cmd.Dir = dir
	cmd.Env = ttsEnv(c.environ, path)
	cmd.WaitDelay = ttsWaitDelay
	stopWithChildren(cmd)

	stdout := &cappedBuffer{limit: maxSpeakOutput}
	stderr := &cappedBuffer{limit: maxSpeakOutput}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err = cmd.Run(); err != nil {
		// 打ち切り（40秒）か取り消しで止めたときは、signal: killed だけでは理由にならないので、止めた理由を足す
		if ctx.Err() != nil {
			err = fmt.Errorf("%w: %w", err, context.Cause(ctx))
		}

		return "", &usecase.StepError{Output: fmt.Sprintf("local-tts plan: %v: %s", err, speakTail(stderr.Bytes()))}
	}

	// 1MiB を超えて前を捨てた答えも、JSON として読めないのでここで断る
	var out bytes.Buffer
	if err = json.Compact(&out, stdout.Bytes()); err != nil {
		return "", &usecase.StepError{Output: "local-tts plan の答えが JSON でない: " + speakTail(stdout.Bytes())}
	}

	return out.String(), nil
}
