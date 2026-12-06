package acp

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

const (
	// nodeBegin と nodeEnd は、シェルの答えの node の場所を囲む印。シェルの初期化が出す文字に混ざっても取り出せるようにする。
	nodeBegin = "__LT_NODE__"
	nodeEnd   = "__LT_END__"
	// findNodeCommand は、学習者のシェルで node の場所を聞く命令。GUI から起動したアプリの PATH には
	// Homebrew や nvm の場所が入っていないので、ターミナルと同じ PATH で探す。
	findNodeCommand = `printf '\n` + nodeBegin + `%s` + nodeEnd + `\n' "$(command -v node)"`
	// findNodeTimeout は、シェルの答えを待つ上限。過ぎたらシェルとその子を止める。
	findNodeTimeout = 15 * time.Second
	// installTimeout は、npm ci の取り込み（約800MB）を待つ上限。過ぎたら npm とその子を止める。
	installTimeout = 20 * time.Minute

	// installedLockName は、取り込みが終わったときに写す package-lock.json の名前。
	// アプリに入れた版と同じなら、取り込み直さない。
	installedLockName = ".installed-package-lock.json"

	// codexHomeName と codexEmptyHomeName は、Codex を学習者の設定から分けて起動するための、取り込む場所の中のフォルダ。
	codexHomeName      = "codex-home"
	codexEmptyHomeName = "codex-empty-home"

	dirPerm  = 0o750
	filePerm = 0o600
)

// agentFiles は、接続の部品の版を固定した package.json と package-lock.json。
//
//go:embed agents/package.json agents/package-lock.json
var agentFiles embed.FS

var (
	errNodeNotFound = errors.New("node not found in login shell")
	errNoNodeMark   = errors.New("no node mark in shell output")
)

// markedNode は、シェルの出力から印で囲んだ node の場所を取り出す。印が無ければ ok は false。
func markedNode(out []byte) (string, bool) {
	_, rest, ok := strings.Cut(string(out), nodeBegin)
	if !ok {
		return "", false
	}

	node, _, ok := strings.Cut(rest, nodeEnd)

	return node, ok
}

// findNode は、学習者のシェルを対話のログインシェル（-ilc）で起こし、node の絶対パスを聞く。
// nvm などは PATH を ~/.zshrc に書くので、対話のシェルにして ~/.zshrc も読ませる。
// シェルとその子は findNodeTimeout か ctx の終わりで止め、初期化が後ろに残したものが出力を閉じなくても waitDelay で戻る。
func (c *Client) findNode(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, findNodeTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.shell, "-ilc", findNodeCommand) //nolint:gosec // G204: 学習者のシェルに決まった命令を聞く
	cmd.Env = c.environ
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	// 初期化が後ろに残したものが出力を閉じないときは、答えを出した後でも err が入る。答えが読めれば使う
	out, runErr := cmd.Output()

	node, ok := markedNode(out)
	if !ok {
		return "", fmt.Errorf("%w: %s -ilc: %w", errNodeNotFound, c.shell, errors.Join(errNoNodeMark, runErr))
	}

	if !filepath.IsAbs(node) {
		return "", fmt.Errorf("%w: %q", errNodeNotFound, node)
	}

	if info, err := os.Stat(node); err != nil || info.IsDir() {
		return "", fmt.Errorf("%w: %s", errNodeNotFound, node)
	}

	return node, nil
}

// install は、アプリに入れた版の部品がまだ取り込まれていなければ、npm ci で取り込む。npm は node と同じフォルダのものを直に起動する
// （asdf・mise・Volta では npm が台本や実行ファイルなので、node の引数にしない）。PATH の先頭には node のフォルダを入れる。
// 取り込みのスクリプトは動かさない（部品の実行ファイルは OS ごとの optionalDependencies で入る）。
// npm とその子は installTimeout か ctx の終わりで止める。
func (c *Client) install(ctx context.Context, node string) error {
	c.installMu.Lock()
	defer c.installMu.Unlock()

	pkg, err := agentFiles.ReadFile("agents/package.json")
	if err != nil {
		return fmt.Errorf("read package.json: %w", err)
	}

	lock, err := agentFiles.ReadFile("agents/package-lock.json")
	if err != nil {
		return fmt.Errorf("read package-lock.json: %w", err)
	}

	marker := filepath.Join(c.dir, installedLockName)
	if installed, err := os.ReadFile(marker); err == nil && bytes.Equal(installed, lock) {
		return nil
	}

	if err := os.MkdirAll(c.dir, dirPerm); err != nil {
		return fmt.Errorf("create agents dir: %w", err)
	}

	if err := os.Remove(marker); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove installed marker: %w", err)
	}

	for name, data := range map[string][]byte{"package.json": pkg, "package-lock.json": lock} {
		if err := os.WriteFile(filepath.Join(c.dir, name), data, filePerm); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()

	npm := filepath.Join(filepath.Dir(node), "npm")

	cmd := exec.CommandContext(ctx, npm, "ci", "--ignore-scripts", "--no-audit", "--no-fund")
	cmd.Dir = c.dir
	cmd.Env = withNodePath(c.environ, node)
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("npm ci: %w: %s", err, lastLine(out))
	}

	if err := os.WriteFile(marker, lock, filePerm); err != nil {
		return fmt.Errorf("write installed marker: %w", err)
	}

	return nil
}

// command は、agent の部品を起動する命令を作る。部品は学習者の設定から分けて起動する
// （設計書の判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
func (c *Client) command(ctx context.Context, agent agentconnection.Agent, node string) (*exec.Cmd, error) {
	entry, ok := entries[agent]
	if !ok {
		return nil, agentconnection.ErrInvalidAgent
	}

	env := withNodePath(c.environ, node)

	switch agent {
	case agentconnection.AgentClaudeCode:
		// claude.ai のコネクターを読み込ませない
		env = setEnv(env, "ENABLE_CLAUDEAI_MCP_SERVERS", "false")
	case agentconnection.AgentCodex:
		codexHome, emptyHome, err := c.prepareCodexHome()
		if err != nil {
			return nil, err
		}

		env = setEnv(setEnv(env, "CODEX_HOME", codexHome), "HOME", emptyHome)
	}

	cmd := exec.CommandContext(ctx, node, filepath.Join(c.dir, entry)) //nolint:gosec // G204: 見つけた node で決まった部品を起動する
	cmd.Dir = c.dir
	cmd.Env = env
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	return cmd, nil
}

// prepareCodexHome は、Codex の CODEX_HOME と HOME にするフォルダを用意する。CODEX_HOME の auth.json だけを
// 学習者の ~/.codex/auth.json へのリンクにして、学習者のログインを共有する。
func (c *Client) prepareCodexHome() (string, string, error) {
	codexHome := filepath.Join(c.dir, codexHomeName)
	emptyHome := filepath.Join(c.dir, codexEmptyHomeName)

	for _, dir := range []string{codexHome, emptyHome} {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return "", "", fmt.Errorf("create %s: %w", dir, err)
		}
	}

	link := filepath.Join(codexHome, "auth.json")
	target := filepath.Join(c.homeDir, ".codex", "auth.json")

	if current, err := os.Readlink(link); err == nil && current == target {
		return codexHome, emptyHome, nil
	}

	if err := os.Remove(link); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", "", fmt.Errorf("remove auth.json link: %w", err)
	}

	if err := os.Symlink(target, link); err != nil {
		return "", "", fmt.Errorf("link auth.json: %w", err)
	}

	return codexHome, emptyHome, nil
}

// withNodePath は、environ の PATH の先頭に node のフォルダを足す。部品が node を子のプロセスで呼べるようにする。
func withNodePath(environ []string, node string) []string {
	path := filepath.Dir(node)
	if current := getEnv(environ, "PATH"); current != "" {
		path += string(os.PathListSeparator) + current
	}

	return setEnv(environ, "PATH", path)
}

func getEnv(environ []string, key string) string {
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v
		}
	}

	return ""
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
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	return lines[len(lines)-1]
}
