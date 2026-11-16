// Package datadir はアプリのデータのフォルダ（D005・T025）の場所と中身を決める。
package datadir

import (
	"fmt"
	"os"
	"path/filepath"
)

// AppName はデータのフォルダの名前。検証のコードは本番と混ざらないよう別の名前にする。
const AppName = "learning-tree-foundation"

// Layout はデータのフォルダの中の場所を返す。
type Layout struct{ Root string }

// Default は OS ごとの既定の場所を返す（macOS は ~/Library/Application Support、Windows は %AppData%）。
// 試験のために環境変数 LT_DATA_DIR で変えられる。
func Default() (string, error) {
	if v := os.Getenv("LT_DATA_DIR"); v != "" {
		return v, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("データのフォルダの場所が分からない: %w", err)
	}
	return filepath.Join(base, AppName), nil
}

func (l Layout) DB() string        { return filepath.Join(l.Root, "learning-tree.db") }
func (l Layout) Runtime() string   { return filepath.Join(l.Root, "runtime") }
func (l Layout) Agents() string    { return filepath.Join(l.Root, "agents") }
func (l Layout) Deploy() string    { return filepath.Join(l.Root, "deploy") }
func (l Layout) CodexHome() string { return filepath.Join(l.Root, "codex-home") }
func (l Layout) AgentHome() string { return filepath.Join(l.Root, "agent-home") }
func (l Layout) Logs() string      { return filepath.Join(l.Root, "logs") }
func (l Layout) AppLog() string    { return filepath.Join(l.Root, "logs", "app.log") }
func (l Layout) RequestLog(id string) string {
	return filepath.Join(l.Root, "logs", "requests", id+".log")
}
func (l Layout) Tmp() string { return filepath.Join(l.Root, "tmp") }

// Ensure は無いフォルダを作り、tmp/ の中身を消す（F021）。
func Ensure(root string) (Layout, error) {
	l := Layout{Root: root}
	if err := os.RemoveAll(l.Tmp()); err != nil {
		return l, fmt.Errorf("tmp を消せない: %w", err)
	}
	for _, d := range []string{l.Runtime(), l.Agents(), l.CodexHome(), l.AgentHome(), filepath.Join(l.Logs(), "requests"), l.Tmp()} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return l, fmt.Errorf("%s を作れない: %w", d, err)
		}
	}
	return l, nil
}
