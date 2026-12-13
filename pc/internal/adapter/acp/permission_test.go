//go:build !windows

package acp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestResolvePath(t *testing.T) {
	t.Parallel()

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(dir, "videos", "v1")
	outside := filepath.Join(dir, "outside")

	for _, d := range []string{folder, outside} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Symlink(outside, filepath.Join(folder, "link")); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(folder, "dangling")); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "あるフォルダはそのまま", input: folder, want: folder},
		{name: "まだ無いファイルは、今ある一番深い親を解いて残りをつなぐ", input: folder + "/deck/a.md", want: folder + "/deck/a.md"},
		{name: "リンクを通したパスは、リンクの先の実体にする", input: folder + "/link/a.md", want: outside + "/a.md"},
		{name: "リンクの後ろの .. は、リンクの先の親へ戻りうるので解けない（空）", input: folder + "/link/../x.md", want: ""},
		{name: "リンクの無い .. も解けない（空）", input: folder + "/../v1/a.md", want: ""},
		{name: "先の無いリンクを通すパスは、解けないので空", input: folder + "/dangling/a.md", want: ""},
		{name: "相対パスはそのまま", input: "deck/a.md", want: "deck/a.md"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := resolvePath(tt.input); got != tt.want {
				t.Errorf("resolvePath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestResolvePath_linkThenParent は、出力先の中に外の深いフォルダを指すリンクがあるとき、
// <出力先>/link/../x.md への書き込みが許されないことを確かめる（OS はリンクの先の親へ書くため）。
func TestResolvePath_linkThenParent(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	folder := filepath.Join(dir, "videos", "v1")
	secret := filepath.Join(t.TempDir(), "secret", "a", "b")

	for _, d := range []string{folder, secret} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Symlink(secret, filepath.Join(folder, "link")); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "リンクの後ろの ..", input: filepath.Join(folder, "link") + "/../x.md"},
		{name: "リンクの無い ..", input: folder + "/../v1/x.md"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := agentconnection.RespondPermission(agentconnection.PermissionRequest{
				Kind:   agentconnection.ToolKindEdit,
				Paths:  []string{resolvePath(tt.input)},
				Folder: resolvePath(folder),
			})
			if got.Allowed {
				t.Errorf("RespondPermission(%q) = 許した, want 断る", tt.input)
			}
		})
	}
}

// TestPermissionRequest_editCommand は、作成の AI の sed -i ” の命令の許可の要求を、命令の文から読んだ書き換える先の
// リンクを解いた実体で判定することを確かめる（#299 で断られた派生の作成の書き換え）。
func TestPermissionRequest_editCommand(t *testing.T) {
	t.Parallel()

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(dir, "videos", "v1")
	outside := filepath.Join(dir, "outside")

	for _, d := range []string{folder, outside} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Symlink(outside, filepath.Join(folder, "link")); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(filepath.Join(outside, "theme.css"), filepath.Join(folder, "theme.css")); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		command string
		allowed bool
	}{
		{
			name: "#299 の形を絶対パスにしたものは許す",
			command: "sed -i '' -e 's/ data-stagger=\"6\"//g' " + folder + "/index.html && " +
				"grep -n 'stagger\\|140' " + folder + "/index.html | head",
			allowed: true,
		},
		{name: "cd で出力先に入った後の相対パスは許す", command: "cd " + folder + " && sed -i '' 's/a/b/' index.html", allowed: true},
		{name: "#299 の形のまま（cd の無い相対パス）は断る", command: "sed -i '' 's/a/b/' index.html", allowed: false},
		{name: "外へのリンクのフォルダを通すパスは断る", command: "sed -i '' 's/a/b/' " + folder + "/link/a.md", allowed: false},
		{name: "外を指すリンクのファイルは断る", command: "sed -i '' 's/a/b/' " + folder + "/theme.css", allowed: false},
		{name: "cd の先が外へのリンクなら断る", command: "cd " + folder + "/link && sed -i '' 's/a/b/' a.md", allowed: false},
		{name: "外のファイルは断る", command: "sed -i '' 's/a/b/' " + outside + "/a.md", allowed: false},
		{name: "python3 は断る", command: "python3 -I - <<'EOF'\nopen('index.html','w')\nEOF", allowed: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newActiveSession("s1", folder, make(chan struct{}), nil)

			got := agentconnection.RespondPermission(s.permissionRequest(executeToolCall(t, tt.command)))
			if got.Allowed != tt.allowed {
				t.Errorf("許したか = %v（%s）, want %v", got.Allowed, got.Reason, tt.allowed)
			}
		})
	}
}

// executeToolCall は、Claude Code の Bash の許可の要求の toolCall（kind=execute と rawInput.command）を作る。
func executeToolCall(t *testing.T, command string) sdk.ToolCallUpdate {
	t.Helper()

	raw, err := json.Marshal(map[string]any{
		"toolCallId": "t1", "kind": "execute", "title": command,
		"rawInput": map[string]any{"command": command, "description": "Edit"},
	})
	if err != nil {
		t.Fatal(err)
	}

	var tc sdk.ToolCallUpdate
	if err := json.Unmarshal(raw, &tc); err != nil {
		t.Fatal(err)
	}

	return tc
}
