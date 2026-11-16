package agent

import (
	"os"
	"path/filepath"
	"testing"

	"learningtree/pc/internal/agents"
)

func TestDecide(t *testing.T) {
	out := t.TempDir()
	outside := t.TempDir()
	os.Symlink(outside, filepath.Join(out, "escape"))
	cases := []struct {
		name  string
		kind  agents.Kind
		r     Request
		allow bool
	}{
		{"claude のアプリの道具", agents.Claude, Request{Kind: "other", Title: "mcp__learning-tree__guide"}, true},
		{"claude のほかの MCP", agents.Claude, Request{Kind: "other", Title: "mcp__claude_ai_Claude_Docs__guide"}, false},
		{"claude の命令", agents.Claude, Request{Kind: "execute", Title: "Bash"}, false},
		{"claude の中への書込み（まだ無いファイル）", agents.Claude, Request{Kind: "edit", Locations: []string{filepath.Join(out, "videos", "a", "index.html")}}, true},
		{"claude の外への書込み", agents.Claude, Request{Kind: "edit", Locations: []string{filepath.Join(outside, "x")}}, false},
		{"claude のリンク越しの書込み", agents.Claude, Request{Kind: "edit", Locations: []string{filepath.Join(out, "escape", "x")}}, false},
		{"claude の .. で外へ", agents.Claude, Request{Kind: "edit", Locations: []string{filepath.Join(out, "..", "x")}}, false},
		{"claude の場所の無い読み取り", agents.Claude, Request{Kind: "read"}, false},
		{"codex のアプリの道具（直前の題で対応付け）", agents.Codex, Request{Kind: "execute", PrevTitle: "mcp.learning-tree.guide"}, true},
		{"codex の権限を上げる実行", agents.Codex, Request{Kind: "execute", PrevTitle: "Run rm"}, false},
		{"codex の node_repl", agents.Codex, Request{Kind: "execute", PrevTitle: "mcp.node_repl.js"}, false},
	}
	for _, c := range cases {
		if got, why := Decide(c.kind, out, c.r); got != c.allow {
			t.Errorf("%s: allow=%v (%s)", c.name, got, why)
		}
	}
}
