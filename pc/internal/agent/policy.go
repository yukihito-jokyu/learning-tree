// Package agent は作成の AI と Agent Client Protocol で話す（D003・D007・IF020〜IF022）。
package agent

import (
	"os"
	"path/filepath"
	"strings"

	"learningtree/pc/internal/agents"
)

// Request は許可の要求の判定に要る値（ACP の session/request_permission から取り出す）。
type Request struct {
	Kind      string   // edit・read・search・execute・other など
	Title     string   // 要求の題（Claude Code は道具の名前が入る）
	PrevTitle string   // 同じ toolCallId の直前の tool_call の題（Codex は要求に道具の名前が入らない）
	Locations []string // 触るファイルの場所
}

// Decide は許可するかと理由を返す（D003）。アプリの道具と、出力先のフォルダの中の読み書きだけを許す。
func Decide(kind agents.Kind, outDir string, r Request) (bool, string) {
	switch {
	case kind == agents.Claude && r.Kind == "other" && strings.HasPrefix(r.Title, "mcp__learning-tree__"):
		return true, "app tool"
	case kind == agents.Codex && strings.HasPrefix(r.PrevTitle, "mcp.learning-tree."):
		return true, "app tool (correlated)"
	case kind == agents.Claude && (r.Kind == "edit" || r.Kind == "read" || r.Kind == "search"):
		if len(r.Locations) == 0 {
			return false, "no locations"
		}
		for _, l := range r.Locations {
			if !Inside(outDir, l) {
				return false, "outside " + l
			}
		}
		return true, "inside"
	}
	return false, "policy"
}

// Inside は、p がシンボリックリンクを解いた実体で dir の中にあるかを返す。p がまだ無いときは、
// 一番深い既存の親で判定する（作る前のファイルを許すため）。
func Inside(dir, p string) bool {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return false
	}
	cur, rest := abs, ""
	for {
		real, err := filepath.EvalSymlinks(cur)
		if err == nil {
			full := filepath.Join(real, rest)
			rel, err := filepath.Rel(root, full)
			return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return false
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}
