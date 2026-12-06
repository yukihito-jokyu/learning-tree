//go:build !windows

package acp

import (
	"os"
	"path/filepath"
	"testing"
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
		{name: "上へ戻る .. は整えてから解く", input: folder + "/../v1/a.md", want: folder + "/a.md"},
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
