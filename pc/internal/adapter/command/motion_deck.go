package command

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// maxToolText は、道具が1回に返す文字の上限（設計書の「返す文字は1回64KiBまで」）。
	maxToolText = 64 << 10
	// stepOutputRoom は、命令の失敗の文で、出力の末尾の前に付ける理由の分として空けておく大きさ。
	stepOutputRoom = 1 << 10
)

var _ usecase.MotionDeckClient = (*Client)(nil)

// workflowGuide は、道具向けに書いた作り方。ほかの節は、同梱した motion-deck の文書をそのまま返す。
//
//go:embed guide/workflow.md
var workflowGuide string

// Guide は、作り方の説明の節を返す。workflow はアプリに組み込んだ文、ほかは同梱した motion-deck の文書。
func (c *Client) Guide(_ context.Context, section agentconnection.GuideSection) (string, error) {
	if section == agentconnection.GuideWorkflow {
		return workflowGuide, nil
	}

	name := guideFile(section)
	if name == "" {
		return "", agentconnection.ErrInvalidSection
	}

	data, err := os.ReadFile(filepath.Join(c.motionDeck, name))
	if err != nil {
		return "", &usecase.StepError{Output: "motion-deck の説明を読めない: " + err.Error()}
	}

	return head(string(data), maxToolText), nil
}

// InitDeck は、motion-deck の init で雛形を作る。index.html か script.json が既にあれば作らずに、そのことを返す。
func (c *Client) InitDeck(ctx context.Context, deck, title string) (string, error) {
	for _, name := range []string{"index.html", "script.json"} {
		if _, err := os.Stat(filepath.Join(deck, name)); err == nil {
			return "既にデッキがあるので、作らなかった（" + name + " がある）。", nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", &usecase.StepError{Output: "デッキのフォルダを読めない: " + err.Error()}
		}
	}

	return c.motion(ctx, "init", deck, "--title", title)
}

// CheckDeck は、motion-deck の check でデッキを検査する。
func (c *Client) CheckDeck(ctx context.Context, deck string) (string, error) {
	return c.motion(ctx, "check", deck)
}

// motion は、node <motion-deck>/scripts/motion.mjs <命令> <デッキ> [引数] を実行し、出力の末尾を返す。
// 0以外で終わったか起動できなかったときは、理由と出力の末尾を持つ *usecase.StepError を返す。
func (c *Client) motion(ctx context.Context, name, deck string, args ...string) (string, error) {
	script := filepath.Join(c.motionDeck, "scripts", "motion.mjs")
	if _, err := os.Stat(script); err != nil {
		return "", &usecase.StepError{Output: fmt.Sprintf("%v: %s", errNoMotionDeck, script)}
	}

	t, err := c.lookup(ctx)
	if err != nil {
		return "", &usecase.StepError{Output: err.Error()}
	}

	if t.node == "" {
		return "", &usecase.StepError{Output: errNoNode.Error()}
	}

	argv := append([]string{script, name, deck}, args...)
	cmd := exec.CommandContext(ctx, t.node, argv...) //nolint:gosec // G204: 見つけた node で motion-deck を、検査した引数で動かす
	cmd.Dir = c.motionDeck
	cmd.Env = setEnv(c.environ, "PATH", t.path)
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	out, runErr := cmd.CombinedOutput()

	text := tail(string(out), maxToolText-stepOutputRoom)

	if runErr != nil {
		if ctx.Err() != nil {
			runErr = fmt.Errorf("%w: %w", runErr, ctx.Err())
		}

		return "", &usecase.StepError{Output: fmt.Sprintf("motion %s: %v\n%s", name, runErr, text)}
	}

	return text, nil
}

// guideFile は、motion-deck の中の、説明の節の文書の場所を返す。motion-deck の文書でない節は空を返す。
func guideFile(section agentconnection.GuideSection) string {
	switch section {
	case agentconnection.GuideStyle:
		return filepath.Join("template", "default", "style.md")
	case agentconnection.GuideAuthoring:
		return filepath.Join("references", "authoring.md")
	case agentconnection.GuideNarration:
		return filepath.Join("references", "narration.md")
	case agentconnection.GuideWorkflow:
	}

	return ""
}

// head は、s の先頭 n バイトまでを、文字の途中で切らずに返す。
func head(s string, n int) string {
	if len(s) <= n {
		return s
	}

	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}

	return s[:cut]
}

// tail は、s の末尾 n バイトまでを、文字の途中で切らずに返す。
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}

	cut := len(s) - n
	for cut < len(s) && !utf8.RuneStart(s[cut]) {
		cut++
	}

	return s[cut:]
}
