// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package folder

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// errAny は、種類を問わずエラーが返ることを期待する印。
var errAny = errors.New("any error")

func TestClient_CheckWritable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    func(t *testing.T) string
		wantErr error // nil のときは書き込めること。errAny は種類を問わないエラー
	}{
		{
			name: "書き込める既存のフォルダなら nil を返し、確かめに作ったファイルは残らない",
			path: func(t *testing.T) string { t.Helper(); return t.TempDir() },
		},
		{
			// flow:#13/E11
			name:    "ないフォルダのパスなら、os.ErrNotExist を包んで返す",
			path:    func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "missing") },
			wantErr: os.ErrNotExist,
		},
		{
			// flow:#13/E12
			name:    "フォルダではなくファイルのパスなら、ErrNotDir を返す",
			path:    filePath,
			wantErr: ErrNotDir,
		},
		{
			// flow:#13/E13
			name:    "書き込めないフォルダなら、エラーを返す",
			path:    readonlyPath,
			wantErr: errAny,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := tt.path(t)

			err := NewClient().CheckWritable(t.Context(), path)
			if !matchErr(err, tt.wantErr) {
				t.Fatalf("CheckWritable() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			left, err := filepath.Glob(filepath.Join(path, checkPattern))
			if err != nil || len(left) != 0 {
				t.Errorf("確かめのファイルが残った: %v, %v", left, err)
			}
		})
	}
}

func TestClient_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    func(t *testing.T) string
		wantErr error // nil のときは作れること。errAny は種類を問わないエラー
	}{
		{
			name: "書き込めるフォルダの下に新しいフォルダを作れる",
			path: func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "p") },
		},
		{
			name:    "もうあるフォルダなら、os.ErrExist を包んで返す",
			path:    func(t *testing.T) string { t.Helper(); return t.TempDir() },
			wantErr: os.ErrExist,
		},
		{
			name:    "親のフォルダが無ければ、os.ErrNotExist を包んで返す",
			path:    func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "missing", "p") },
			wantErr: os.ErrNotExist,
		},
		{
			name:    "書き込めないフォルダの下なら、os.ErrPermission を包んで返す",
			path:    func(t *testing.T) string { t.Helper(); return filepath.Join(readonlyPath(t), "p") },
			wantErr: os.ErrPermission,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := tt.path(t)

			err := NewClient().Create(t.Context(), path)
			if !matchErr(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				t.Errorf("フォルダができていない: %v", err)
			}
		})
	}
}

func TestClient_Remove(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		withFile bool // フォルダの中にファイルを置くか
		wantErr  error
	}{
		{name: "空のフォルダを消せる"},
		{
			// 中核は、この理由のときだけ後で消すフォルダに入れない（利用者のファイルを消さないため）
			name:     "中身があるフォルダは消さずに、fs.ErrExist として見分けられるエラーを返す",
			withFile: true,
			wantErr:  fs.ErrExist,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := folderPath(t, tt.withFile)

			err := NewClient().Remove(t.Context(), path)
			if !matchErr(err, tt.wantErr) {
				t.Fatalf("Remove() error = %v, wantErr %v", err, tt.wantErr)
			}

			_, statErr := os.Stat(path)
			if gone := errors.Is(statErr, os.ErrNotExist); gone != (tt.wantErr == nil) {
				t.Errorf("フォルダが消えたか = %v, want %v", gone, tt.wantErr == nil)
			}
		})
	}
}

func TestClient_RemoveAll(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path func(t *testing.T) string
	}{
		{name: "中身があるフォルダを中身ごと消す", path: func(t *testing.T) string { t.Helper(); return folderPath(t, true) }},
		{name: "空のフォルダを消す", path: func(t *testing.T) string { t.Helper(); return folderPath(t, false) }},
		{
			name: "無いフォルダなら何もせず nil を返す",
			path: func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "missing") },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := tt.path(t)

			if err := NewClient().RemoveAll(t.Context(), path); err != nil {
				t.Fatalf("RemoveAll() error = %v", err)
			}

			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("フォルダが残った: Stat() error = %v", err)
			}
		})
	}
}

func TestClient_ResolveInside(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// rel は、出力先のフォルダ（root/out）からの相対パス。inner は中へ、link は外へ、broken は先の無いリンク
		rel     string
		want    string // root からの期待するパス
		wantErr error
	}{
		{name: "空なら出力先のフォルダそのもの", rel: "", want: "out"},
		{name: "まだ無いデッキも中なら、実体のパスを返す", rel: "deck/a", want: "out/deck/a"},
		{name: "中を指す内側のリンクは解く", rel: "inner/x", want: "out/deck/x"},
		{name: "外へのリンクの先は断る", rel: "link/x", wantErr: usecase.ErrOutsideFolder},
		{name: "外へのリンクそのものも断る", rel: "link", wantErr: usecase.ErrOutsideFolder},
		{name: "先の無いリンクは断る", rel: "broken", wantErr: usecase.ErrOutsideFolder},
		{name: ".. を含めば断る", rel: "deck/../../outside", wantErr: usecase.ErrOutsideFolder},
		{name: "絶対パスは断る", rel: "/tmp", wantErr: usecase.ErrOutsideFolder},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := linkedFolders(t)

			got, err := NewClient().ResolveInside(t.Context(), filepath.Join(root, "out"), tt.rel)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ResolveInside() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if want := filepath.Join(root, tt.want); got != want {
				t.Errorf("ResolveInside() = %q, want %q", got, want)
			}
		})
	}
}

// filePath は、フォルダではなくファイルのパスを作る。
func filePath(t *testing.T) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	return p
}

// readonlyPath は、読めるが書き込めないフォルダを作る。
func readonlyPath(t *testing.T) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "readonly")
	if err := os.Mkdir(p, 0o500); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		// 一時フォルダを消せるように、書き込める形に戻す
		if err := os.Chmod(p, 0o700); err != nil {
			t.Errorf("Chmod() error = %v", err)
		}
	})

	return p
}

// matchErr は、err が want に合うかを返す。want が errAny なら、エラーであれば合う。
func matchErr(err, want error) bool {
	if want == nil || errors.Is(want, errAny) {
		return (err != nil) == (want != nil)
	}

	return errors.Is(err, want)
}

// folderPath は、フォルダを作り、withFile なら中にファイルを1つ置く。
func folderPath(t *testing.T, withFile bool) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "p")
	if err := os.Mkdir(p, 0o700); err != nil {
		t.Fatal(err)
	}

	if withFile {
		if err := os.WriteFile(filepath.Join(p, "note.txt"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return p
}

// linkedFolders は、出力先のフォルダ root/out（中に deck と、inner・link・broken のリンク）と、その外の root/outside を作り、
// シンボリックリンクを解いた root を返す。
func linkedFolders(t *testing.T) string {
	t.Helper()

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(root, "out")
	for _, dir := range []string{filepath.Join(out, "deck"), filepath.Join(root, "outside")} {
		if mkErr := os.MkdirAll(dir, 0o750); mkErr != nil {
			t.Fatal(mkErr)
		}
	}

	links := map[string]string{
		"inner":  filepath.Join(out, "deck"),
		"link":   filepath.Join(root, "outside"),
		"broken": filepath.Join(root, "missing"),
	}
	for name, target := range links {
		if linkErr := os.Symlink(target, filepath.Join(out, name)); linkErr != nil {
			t.Fatal(linkErr)
		}
	}

	return root
}
