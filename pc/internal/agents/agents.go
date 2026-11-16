// Package agents は接続の部品（claude-agent-acp・codex-acp）を、版を固定したロックファイルから
// アプリのデータのフォルダの agents/ に npm ci で取り込む（D007・F021）。npx で毎回取りに行かない。
package agents

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed pkg/package.json pkg/package-lock.json
var pkg embed.FS

// Kind は作成の AI の種類。
type Kind string

const (
	Claude Kind = "claude_code"
	Codex  Kind = "codex"
)

// Bin は取り込んだ部品の実行ファイルの場所を返す。
func Bin(dir string, k Kind) string {
	name := map[Kind]string{Claude: "claude-agent-acp", Codex: "codex-acp"}[k]
	return filepath.Join(dir, "node_modules", ".bin", name)
}

func lockHash() (string, error) {
	b, err := pkg.ReadFile("pkg/package-lock.json")
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]), nil
}

// Installed は、取り込んだ部品が同梱のロックファイルと同じ版かを返す。
func Installed(dir string) bool {
	h, err := lockHash()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(filepath.Join(dir, ".installed"))
	return err == nil && string(b) == h && fileExists(Bin(dir, Claude)) && fileExists(Bin(dir, Codex))
}

// Ensure は、同じ版が取り込まれていなければ npm ci で取り込む。取り込みのスクリプトは動かさない。
func Ensure(ctx context.Context, dir string, log func(string)) error {
	if Installed(dir) {
		return nil
	}
	for _, f := range []string{"package.json", "package-lock.json"} {
		b, _ := pkg.ReadFile("pkg/" + f)
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o600); err != nil {
			return err
		}
	}
	cmd := exec.CommandContext(ctx, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if log != nil {
		log(string(out))
	}
	if err != nil {
		return fmt.Errorf("npm ci に失敗した: %w", err)
	}
	h, _ := lockHash()
	return os.WriteFile(filepath.Join(dir, ".installed"), []byte(h), 0o600)
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
