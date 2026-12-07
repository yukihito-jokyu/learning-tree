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
	// nodeBegin・pathBegin と markEnd は、シェルの答えの node の場所と PATH を囲む印。シェルの初期化が出す文字に混ざっても取り出せるようにする。
	nodeBegin = "__LT_NODE__"
	pathBegin = "__LT_PATH__"
	markEnd   = "__LT_END__"
	// findNodeCommand は、学習者のシェルで node の場所と PATH を聞く命令。GUI から起動したアプリの PATH には
	// Homebrew や nvm の場所が入っていないので、ターミナルと同じ PATH で探し、その PATH を npm と部品にも渡す。
	findNodeCommand = `printf '\n` + nodeBegin + `%s` + markEnd + `\n` + pathBegin + `%s` + markEnd + `\n'` +
		` "$(command -v node)" "$PATH"`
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
	errNoPathMark   = errors.New("no PATH mark in shell output")
)

// marked は、シェルの出力から begin と markEnd の印で囲んだ値を取り出す。印が無ければ ok は false。
func marked(out []byte, begin string) (string, bool) {
	_, rest, ok := strings.Cut(string(out), begin)
	if !ok {
		return "", false
	}

	value, _, ok := strings.Cut(rest, markEnd)

	return value, ok
}

// findNode は、学習者のシェルを対話のログインシェル（-ilc）で起こし、node の絶対パスと、そのシェルの PATH を聞く。
// nvm などは PATH を ~/.zshrc に書くので、対話のシェルにして ~/.zshrc も読ませる。
// シェルとその子は findNodeTimeout か ctx の終わりで止め、初期化が後ろに残したものが出力を閉じなくても waitDelay で戻る。
// 答えを読んだ後も、初期化が後ろに残したものをシェルのプロセスグループごと止める。
func (c *Client) findNode(ctx context.Context) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, findNodeTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.shell, "-ilc", findNodeCommand) //nolint:gosec // G204: 学習者のシェルに決まった命令を聞く
	cmd.Env = c.environ
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	// 初期化が後ろに残したものが出力を閉じないときは、答えを出した後でも err が入る。答えが読めれば使う
	out, runErr := cmd.Output()

	if err := stopGroup(cmd); err != nil {
		return "", "", fmt.Errorf("stop %s -ilc group: %w", c.shell, err)
	}

	node, ok := marked(out, nodeBegin)
	if !ok {
		return "", "", fmt.Errorf("%w: %s -ilc: %w", errNodeNotFound, c.shell, errors.Join(errNoNodeMark, runErr))
	}

	path, ok := marked(out, pathBegin)
	if !ok || path == "" {
		return "", "", fmt.Errorf("%w: %s -ilc: %w", errNodeNotFound, c.shell, errors.Join(errNoPathMark, runErr))
	}

	if !filepath.IsAbs(node) {
		return "", "", fmt.Errorf("%w: %q", errNodeNotFound, node)
	}

	if info, err := os.Stat(node); err != nil || info.IsDir() {
		return "", "", fmt.Errorf("%w: %s", errNodeNotFound, node)
	}

	return node, path, nil
}

// install は、アプリに入れた版の部品がまだ取り込まれていなければ、npm ci で取り込む。npm は node と同じフォルダのものを直に起動する
// （asdf・mise・Volta では npm が台本や実行ファイルなので、node の引数にしない）。PATH には、node を見つけたシェルの path を渡す
// （asdf の shim は asdf の本体を PATH で探すので、GUI の PATH では動かない）。
// 取り込みのスクリプトは動かさない（部品の実行ファイルは OS ごとの optionalDependencies で入る）。
// npm とその子は installTimeout か ctx の終わりで止める。
func (c *Client) install(ctx context.Context, node, path string) error {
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

	marker := filepath.Join(c.dirs.Agents, installedLockName)
	if installed, err := os.ReadFile(marker); err == nil && bytes.Equal(installed, lock) {
		return nil
	}

	if err := os.MkdirAll(c.dirs.Agents, dirPerm); err != nil {
		return fmt.Errorf("create agents dir: %w", err)
	}

	if err := os.Remove(marker); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove installed marker: %w", err)
	}

	for name, data := range map[string][]byte{"package.json": pkg, "package-lock.json": lock} {
		if err := os.WriteFile(filepath.Join(c.dirs.Agents, name), data, filePerm); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()

	npm := filepath.Join(filepath.Dir(node), "npm")

	cmd := exec.CommandContext(ctx, npm, "ci", "--ignore-scripts", "--no-audit", "--no-fund")
	cmd.Dir = c.dirs.Agents
	cmd.Env = setEnv(c.environ, "PATH", path)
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

// command は、agent の部品を起動する命令を作る。PATH には node を見つけたシェルの path を渡し、部品が node を子のプロセスで呼べるようにする。
// 部品は学習者の設定から分けて起動する（設計書の判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
func (c *Client) command(ctx context.Context, agent agentconnection.Agent, node, path string) (*exec.Cmd, error) {
	entry, ok := entries[agent]
	if !ok {
		return nil, agentconnection.ErrInvalidAgent
	}

	env := setEnv(c.environ, "PATH", path)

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

	entryPath := filepath.Join(c.dirs.Agents, entry)
	// 見つけた node で、決まった部品を起動する
	cmd := exec.CommandContext(ctx, node, entryPath)
	cmd.Dir = c.dirs.Agents
	cmd.Env = env
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	return cmd, nil
}

// prepareCodexHome は、Codex の CODEX_HOME と HOME にするフォルダを用意する。CODEX_HOME の auth.json だけを
// 学習者の ~/.codex/auth.json へのリンクにして、学習者のログインを共有する。
func (c *Client) prepareCodexHome() (string, string, error) {
	codexHome := filepath.Join(c.dirs.Agents, codexHomeName)
	emptyHome := filepath.Join(c.dirs.Agents, codexEmptyHomeName)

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
