// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package folder

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_WriteFix(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"index.html": "前", "script.json": "前"})

	c := &Client{}
	fix := usecase.FixJournal{ContentRevision: 4, RemakesVoice: true}

	if err := c.WriteFix(t.Context(), dir, map[string][]byte{"index.html": []byte("後")}, fix); err != nil {
		t.Fatalf("WriteFix() error = %v", err)
	}

	if got := readFiles(t, dir); !slices.Equal(got, []string{
		".fix-journal=" + `{"contentRevision":4,"remakesVoice":true,"files":["index.html"]}`,
		"index.html=後",
		"script.json=前",
	}) {
		t.Errorf("files = %v", got)
	}

	got, ok, err := c.RecoverFix(t.Context(), dir)
	if err != nil || !ok || got != fix {
		t.Fatalf("RecoverFix() = %+v %v %v, want %+v true nil", got, ok, err, fix)
	}

	if err = c.FinishFix(t.Context(), dir); err != nil {
		t.Fatal(err)
	}

	if got := readFiles(t, dir); !slices.Equal(got, []string{"index.html=後", "script.json=前"}) {
		t.Errorf("after FinishFix = %v", got)
	}
}

func TestClient_RecoverFix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		files   map[string]string
		wantRev int64
		wantOK  bool
		want    []string
	}{
		{
			name: "記録があれば残った一時ファイルで置き換えを終えて記録の版を返す",
			files: map[string]string{
				".fix-journal": `{"contentRevision":5,"files":["index.html","script.json"]}`,
				"index.html":   "後", "script.json": "前", "script.json.fix-tmp": "後",
			},
			wantRev: 5, wantOK: true,
			want: []string{
				".fix-journal=" + `{"contentRevision":5,"files":["index.html","script.json"]}`,
				"index.html=後", "script.json=後",
			},
		},
		{
			name:  "記録が無ければ一時ファイル（記録の一時ファイルを含む）を消し、元のファイルは残す",
			files: map[string]string{"index.html": "前", "index.html.fix-tmp": "後", ".fix-journal.fix-tmp": "{}"},
			want:  []string{"index.html=前"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFiles(t, dir, tt.files)

			got, ok, err := (&Client{}).RecoverFix(t.Context(), dir)
			if err != nil || got.ContentRevision != tt.wantRev || ok != tt.wantOK {
				t.Fatalf("RecoverFix() = %+v %v %v, want %d %v nil", got, ok, err, tt.wantRev, tt.wantOK)
			}

			if got := readFiles(t, dir); !slices.Equal(got, tt.want) {
				t.Errorf("files = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClient_BackupAndRestore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		backup     bool // 写しを作ってから戻すか
		wantOK     bool
		wantFolder []string
	}{
		{
			name: "写しがあれば動画のフォルダを写しの中身に戻し、写しは消える", backup: true, wantOK: true,
			wantFolder: []string{"index.html=前", "narration/a.wav=声"},
		},
		{name: "写しが無ければ何もしない", wantFolder: []string{"index.html=直しかけ", "narration/a.wav=声"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			folder := filepath.Join(root, "videos", "v1")
			backup := filepath.Join(root, ".lt-backup", "r1")

			writeFiles(t, folder, map[string]string{"index.html": "前", "narration/a.wav": "声"})

			c := &Client{}
			if tt.backup {
				makeBackup(t, c, folder, backup)
			}

			writeFiles(t, folder, map[string]string{"index.html": "直しかけ"})

			ok, err := c.RestoreBackup(t.Context(), backup, folder)
			if err != nil || ok != tt.wantOK {
				t.Fatalf("RestoreBackup() = %v %v, want %v nil", ok, err, tt.wantOK)
			}

			if got := readFiles(t, folder); !slices.Equal(got, tt.wantFolder) {
				t.Errorf("folder = %v, want %v", got, tt.wantFolder)
			}

			if _, err = os.Stat(backup); !os.IsNotExist(err) {
				t.Errorf("backup が残っている: %v", err)
			}
		})
	}
}

func TestClient_ListBackups_missingRoot(t *testing.T) {
	t.Parallel()

	names, err := (&Client{}).ListBackups(t.Context(), filepath.Join(t.TempDir(), ".lt-backup"))
	if err != nil || len(names) != 0 {
		t.Errorf("ListBackups() = %v %v, want 空 nil", names, err)
	}
}

// makeBackup は、folder の写しを backup に作り、写しの一覧に出ることを確かめる。
func makeBackup(t *testing.T, c *Client, folder, backup string) {
	t.Helper()

	if err := c.Backup(t.Context(), folder, backup); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}

	names, err := c.ListBackups(t.Context(), filepath.Dir(backup))
	if err != nil || !slices.Equal(names, []string{"r1"}) {
		t.Fatalf("ListBackups() = %v %v, want [r1]", names, err)
	}
}

// writeFiles は、dir の中に files（相対の名前から中身）を書く。
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// readFiles は、dir の中のファイルを「相対の名前=中身」にして名前の順に返す。
func readFiles(t *testing.T, dir string) []string {
	t.Helper()

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = root.Close() })

	var names []string

	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, path)
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	got := make([]string, 0, len(names))

	for _, name := range names {
		b, err := root.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}

		got = append(got, name+"="+string(b))
	}

	slices.Sort(got)

	return got
}
