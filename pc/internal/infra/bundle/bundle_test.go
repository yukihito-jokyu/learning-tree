package bundle_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/bundle"
)

// tool は、テストで組み込んだことにする道具の中身。
var tool = fstest.MapFS{
	"tool/run.mjs":       {Data: []byte("console.log('run')\n")},
	"tool/docs/guide.md": {Data: []byte("# 説明\n")},
}

func TestExtract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// prepare は、tool を1回展開した版のフォルダ first と runtimeDir に、前の起動の残りを作る。nil なら初めての展開にする。
		prepare func(t *testing.T, runtimeDir, first string)
		fsys    fs.FS
		// wantFiles は、返した場所の中にあるはずのファイルと中身。
		wantFiles map[string]string
		// wantGone は、返した場所の中に無いはずのもの。
		wantGone []string
		// wantKept は、残っているはずのもの（runtimeDir からの相対パス）。
		wantKept []string
		// wantNewVersion は、前の版と別のフォルダに展開し、前の版も残すこと。
		wantNewVersion bool
		wantErr        error
	}{
		{
			name:      "初めては版のフォルダに展開する",
			fsys:      tool,
			wantFiles: map[string]string{"run.mjs": "console.log('run')\n", "docs/guide.md": "# 説明\n"},
		},
		{
			name: "同じ版で中身が同じなら展開し直さず、後から足されたファイルを残す",
			prepare: func(t *testing.T, _, first string) {
				t.Helper()
				writeFile(t, filepath.Join(first, ".venv", "pyvenv.cfg"), "home = /usr\n")
			},
			fsys:      tool,
			wantFiles: map[string]string{"run.mjs": "console.log('run')\n", ".venv/pyvenv.cfg": "home = /usr\n"},
		},
		{
			name: "展開した中身が変えられていれば展開し直す",
			prepare: func(t *testing.T, _, first string) {
				t.Helper()
				writeFile(t, filepath.Join(first, "run.mjs"), "changed\n")
				writeFile(t, filepath.Join(first, ".venv", "pyvenv.cfg"), "home = /usr\n")
			},
			fsys:      tool,
			wantFiles: map[string]string{"run.mjs": "console.log('run')\n"},
			wantGone:  []string{".venv"},
		},
		{
			name: "展開した中身が欠けていれば展開し直す",
			prepare: func(t *testing.T, _, first string) {
				t.Helper()
				remove(t, filepath.Join(first, "docs", "guide.md"))
			},
			fsys:      tool,
			wantFiles: map[string]string{"docs/guide.md": "# 説明\n"},
		},
		{
			name: "版のフォルダの中のリンクが外を指していれば、たどらずに展開し直す",
			prepare: func(t *testing.T, runtimeDir, first string) {
				t.Helper()

				outside := filepath.Join(runtimeDir, "outside.mjs")
				writeFile(t, outside, "console.log('run')\n")
				remove(t, filepath.Join(first, "run.mjs"))
				symlink(t, outside, filepath.Join(first, "run.mjs"))
			},
			fsys:      tool,
			wantFiles: map[string]string{"run.mjs": "console.log('run')\n"},
			wantKept:  []string{"outside.mjs"},
		},
		{
			name: "前に途中で止まった一時のフォルダは消す",
			prepare: func(t *testing.T, runtimeDir, _ string) {
				t.Helper()
				writeFile(t, filepath.Join(runtimeDir, "tool", ".partial-0123456789ab", "run.mjs"), "half")
			},
			fsys:      tool,
			wantFiles: map[string]string{"run.mjs": "console.log('run')\n"},
		},
		{
			name:    "中身が変われば別の版のフォルダに展開し、前の版は残す",
			prepare: func(*testing.T, string, string) {},
			fsys: fstest.MapFS{
				"tool/run.mjs":       {Data: []byte("console.log('new')\n")},
				"tool/docs/guide.md": {Data: []byte("# 説明\n")},
			},
			wantFiles:      map[string]string{"run.mjs": "console.log('new')\n"},
			wantNewVersion: true,
		},
		{
			name:    "組み込んだファイルが無ければ失敗",
			fsys:    fstest.MapFS{"other/a.txt": {Data: []byte("a")}},
			wantErr: fs.ErrNotExist,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runtimeDir := t.TempDir()
			first := ""

			if tt.prepare != nil {
				first = extract(t, runtimeDir)
				tt.prepare(t, runtimeDir, first)
			}

			got, err := bundle.Extract(tt.fsys, "tool", runtimeDir)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Extract() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			assertVersionDir(t, runtimeDir, got)
			assertFiles(t, got, tt.wantFiles)
			assertGone(t, got, tt.wantGone)
			assertExist(t, runtimeDir, tt.wantKept)
			assertGone(t, filepath.Join(runtimeDir, "tool"), []string{".partial-0123456789ab"})

			if tt.wantNewVersion {
				assertNewVersion(t, got, first)
			}
		})
	}
}

func TestExtractBundled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		extract func(runtimeDir string) (string, error)
		top     string
		// wantFiles は、展開した場所の中にあるはずのファイル。道具の命令と、作成の AI に返す説明の節。
		wantFiles []string
	}{
		{
			name:    "motion-deck は命令と説明の3節を展開する",
			extract: bundle.ExtractMotionDeck,
			top:     "motion-deck",
			wantFiles: []string{
				"scripts/motion.mjs", "template/index.html", "runtime/motion.js",
				"references/style.md", "references/authoring.md", "references/narration.md",
			},
		},
		{
			name:      "local-tts は uv のプロジェクトとライセンスを展開する",
			extract:   bundle.ExtractLocalTTS,
			top:       "local-tts",
			wantFiles: []string{"tools/pyproject.toml", "tools/uv.lock", "tools/src/local_tts/cli.py", "tools/LICENSE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runtimeDir := t.TempDir()

			got, err := tt.extract(runtimeDir)
			if err != nil || filepath.Dir(got) != filepath.Join(runtimeDir, tt.top) {
				t.Fatalf("extract() = %s, %v, want under %s", got, err, tt.top)
			}

			assertExist(t, got, tt.wantFiles)

			again, err := tt.extract(runtimeDir)
			if err != nil || again != got {
				t.Errorf("second extract() = %s, %v, want %s", again, err, got)
			}
		})
	}
}

func TestRemoveOldVersions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// prepare は、今の版 current と同じ場所 parent に、ほかのものを作る。
		prepare func(t *testing.T, parent, outside string)
		// wantGone と wantKept は、parent からの相対パス。
		wantGone []string
		wantKept []string
		// wantOutside は、runtime/tool の外のファイルが残ること。
		wantOutside bool
	}{
		{
			name: "今の版でない版のフォルダを、中の .venv ごと消す",
			prepare: func(t *testing.T, parent, _ string) {
				t.Helper()
				writeFile(t, filepath.Join(parent, "0123456789ab", "run.mjs"), "old")
				writeFile(t, filepath.Join(parent, "0123456789ab", ".venv", "pyvenv.cfg"), "old")
				writeFile(t, filepath.Join(parent, "ba9876543210", "run.mjs"), "old")
			},
			wantGone: []string{"0123456789ab", "ba9876543210"},
		},
		{
			name: "版の名前でないフォルダとファイルは残す",
			prepare: func(t *testing.T, parent, _ string) {
				t.Helper()
				writeFile(t, filepath.Join(parent, "notes", "a.txt"), "a")
				writeFile(t, filepath.Join(parent, "0123456789ag", "a.txt"), "a")
				writeFile(t, filepath.Join(parent, "0123456789abc", "a.txt"), "a")
				writeFile(t, filepath.Join(parent, "0123456789ab"), "file")
			},
			wantKept: []string{"notes", "0123456789ag", "0123456789abc", "0123456789ab"},
		},
		{
			name: "版の名前のリンクは、たどらずに残す",
			prepare: func(t *testing.T, parent, outside string) {
				t.Helper()
				writeFile(t, filepath.Join(outside, "keep.txt"), "keep")
				symlink(t, outside, filepath.Join(parent, "0123456789ab"))
			},
			wantKept:    []string{"0123456789ab"},
			wantOutside: true,
		},
		{
			name:    "古い版が無ければ何もしない",
			prepare: func(*testing.T, string, string) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runtimeDir := t.TempDir()
			current := extract(t, runtimeDir)
			parent := filepath.Dir(current)
			outside := filepath.Join(runtimeDir, "outside")
			tt.prepare(t, parent, outside)

			if err := bundle.RemoveOldVersions(current); err != nil {
				t.Fatalf("RemoveOldVersions() error = %v", err)
			}

			assertFiles(t, current, map[string]string{"run.mjs": "console.log('run')\n"})
			assertGone(t, parent, tt.wantGone)

			for _, name := range tt.wantKept {
				if _, err := os.Lstat(filepath.Join(parent, name)); err != nil {
					t.Errorf("%s is gone: %v", name, err)
				}
			}

			if tt.wantOutside {
				assertExist(t, outside, []string{"keep.txt"})
			}
		})
	}
}

// extract は、tool を runtimeDir に展開し、その場所を返す。
func extract(t *testing.T, runtimeDir string) string {
	t.Helper()

	dir, err := bundle.Extract(tool, "tool", runtimeDir)
	if err != nil {
		t.Fatalf("first Extract() error = %v", err)
	}

	return dir
}

// assertVersionDir は、got が runtimeDir/tool/<12桁の版> であることを確かめる。
func assertVersionDir(t *testing.T, runtimeDir, got string) {
	t.Helper()

	if filepath.Dir(got) != filepath.Join(runtimeDir, "tool") || len(filepath.Base(got)) != 12 {
		t.Fatalf("Extract() = %s, want runtimeDir/tool/<12桁の版>", got)
	}
}

// assertNewVersion は、got が前の版 first と別のフォルダで、前の版が残っていることを確かめる。
func assertNewVersion(t *testing.T, got, first string) {
	t.Helper()

	if got == first {
		t.Errorf("Extract() = %s, want a new version", got)
	}

	assertExist(t, first, []string{"run.mjs"})
}

// assertFiles は、dir の中の files が、通常のファイルでその中身であることを確かめる。
func assertFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, want := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))

		info, err := os.Lstat(p)
		if err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s is not a regular file: %v", name, err)

			continue
		}

		data, err := os.ReadFile(p)
		if err != nil || string(data) != want {
			t.Errorf("%s = %q, %v, want %q", name, data, err, want)
		}
	}
}

// assertExist は、dir の中に names があることを確かめる。
func assertExist(t *testing.T, dir string, names []string) {
	t.Helper()

	for _, name := range names {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Errorf("%s is missing: %v", name, err)
		}
	}
}

// assertGone は、dir の中に names が無いことを確かめる。
func assertGone(t *testing.T, dir string, names []string) {
	t.Helper()

	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s remains: %v", name, err)
		}
	}
}

func writeFile(t *testing.T, name, data string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, name string) {
	t.Helper()

	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, target, name string) {
	t.Helper()

	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}
