//go:build !windows

package acp

import (
	"os"
	"path/filepath"
	"testing"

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
