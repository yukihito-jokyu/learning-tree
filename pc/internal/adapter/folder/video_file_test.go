// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package folder

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_StatFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"v1.mp4": "0123456789"})

	at := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(dir, "v1.mp4"), at, at); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		file    string
		want    usecase.FileStat
		wantErr error
	}{
		{name: "大きさと最後に書いた時刻を返す", file: "v1.mp4", want: usecase.FileStat{Size: 10, ModifiedAt: at}},
		{name: "無ければ ErrFileMissing", file: "none.mp4", wantErr: usecase.ErrFileMissing},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := (&Client{}).StatFile(t.Context(), filepath.Join(dir, tt.file))
			if !errors.Is(err, tt.wantErr) || got.Size != tt.want.Size || !got.ModifiedAt.Equal(tt.want.ModifiedAt) {
				t.Fatalf("StatFile() = %+v, %v, want %+v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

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

// backupCase は、TestClient_Backup_atomic の1件。
type backupCase struct {
	name        string
	unreadable  bool              // 動画のフォルダの b.txt を読めなくし、Backup を途中で失敗させる
	existing    map[string]string // 同じ依頼の写しがもうあれば、その中身
	wantRestore bool              // 続けて RestoreBackup を呼んだときに戻すか
	wantFolder  []string          // RestoreBackup の後の動画のフォルダ
}

// 写しは一時の名前に写し終えてから写しの名前にする。途中で失敗しても途中までの写しを残さないので、失敗の後始末が
// 途中の写しで動画のフォルダを置き換えない（PR #220 の2回目の見直しの1）。
func TestClient_Backup_atomic(t *testing.T) {
	t.Parallel()

	tests := []backupCase{
		{
			name:       "読めないファイルで途中で失敗したら、写しも一時の写しも残さず、動画のフォルダは戻さない",
			unreadable: true,
			wantFolder: []string{"a.txt=a", "b.txt=b", "c.txt=c"},
		},
		{
			name:        "同じ依頼の写しがもうあれば、それが始める前の中身なので作り直さない（もう一度試すとき）",
			existing:    map[string]string{"a.txt": "前"},
			wantRestore: true,
			wantFolder:  []string{"a.txt=前"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkBackupThenRestore(t, tt)
		})
	}
}

// 写しを作る途中で止まった一時の写しは、写しの一覧に出さずに消す（起動の回復が途中の写しで戻さない）。
func TestClient_ListBackups_removesPartial(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), ".lt-backup")
	writeFiles(t, filepath.Join(root, "r1"), map[string]string{"a.txt": "前"})
	writeFiles(t, filepath.Join(root, "r2"+backupTempSuffix), map[string]string{"a.txt": "途中"})

	names, err := (&Client{}).ListBackups(t.Context(), root)
	if err != nil || !slices.Equal(names, []string{"r1"}) {
		t.Fatalf("ListBackups() = %v %v, want [r1]", names, err)
	}

	if _, err = os.Stat(filepath.Join(root, "r2"+backupTempSuffix)); !os.IsNotExist(err) {
		t.Errorf("一時の写しが残っている: %v", err)
	}
}

// checkBackupThenRestore は、tt の動画のフォルダで Backup と RestoreBackup を続けて呼び、残る中身を確かめる。
func checkBackupThenRestore(t *testing.T, tt backupCase) {
	t.Helper()

	root := t.TempDir()
	folder := filepath.Join(root, "videos", "v1")
	backup := filepath.Join(root, ".lt-backup", "r1")
	unreadable := filepath.Join(folder, "b.txt")

	writeFiles(t, folder, map[string]string{"a.txt": "a", "b.txt": "b", "c.txt": "c"})

	if tt.existing != nil {
		writeFiles(t, backup, tt.existing)
	}

	if tt.unreadable {
		chmod(t, unreadable, 0o000)
	}

	c := &Client{}
	if err := c.Backup(t.Context(), folder, backup); (err != nil) != tt.unreadable {
		t.Fatalf("Backup() error = %v, want error %v", err, tt.unreadable)
	}

	if tt.unreadable {
		names, err := os.ReadDir(filepath.Dir(backup))
		if err != nil || len(names) > 0 {
			t.Errorf("写しの置き場 = %v %v, want 空", names, err)
		}
	}

	restored, err := c.RestoreBackup(t.Context(), backup, folder)
	if err != nil || restored != tt.wantRestore {
		t.Fatalf("RestoreBackup() = %v %v, want %v nil", restored, err, tt.wantRestore)
	}

	if tt.unreadable {
		chmod(t, unreadable, 0o600)
	}

	if got := readFiles(t, folder); !slices.Equal(got, tt.wantFolder) {
		t.Errorf("folder = %v, want %v", got, tt.wantFolder)
	}
}

// chmod は、path の権限を mode にする。
func chmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()

	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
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
