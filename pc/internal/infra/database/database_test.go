package database_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/database"
)

// errAny は、種類を問わずエラーが返ることを期待する印。
var errAny = errors.New("any error")

// state は、開いた記録の設定。
type state struct {
	journalMode string
	foreignKeys int
	busyTimeout int
	maxOpen     int
}

func TestOpen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    func(t *testing.T) string
		want    state
		wantErr error // nil のときは開けること。errAny は種類を問わないエラー
	}{
		{
			// flow:#12/E1
			name: "まだファイルのない場所を指すと、WAL・外部キーあり・待ち5000ミリ秒・接続1本の記録ができる",
			path: func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "learning-tree.db") },
			want: state{journalMode: "wal", foreignKeys: 1, busyTimeout: 5000, maxOpen: 1},
		},
		{
			name: "フォルダがない場所を指すと、エラーを返す",
			path: func(t *testing.T) string {
				t.Helper()
				return filepath.Join(t.TempDir(), "missing", "learning-tree.db")
			},
			wantErr: errAny,
		},
		{
			name:    "空のパスは、何も開かずに ErrInvalidPath を返す",
			path:    func(t *testing.T) string { t.Helper(); return "" },
			wantErr: database.ErrInvalidPath,
		},
		{
			name: "「?」を含むパスは、何も開かずに ErrInvalidPath を返す",
			path: func(t *testing.T) string {
				t.Helper()
				return filepath.Join(t.TempDir(), "a?b", "learning-tree.db")
			},
			wantErr: database.ErrInvalidPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := tt.path(t)

			db, err := database.Open(t.Context(), path)
			if !matchErr(err, tt.wantErr) {
				t.Fatalf("Open() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Errorf("Close() error = %v", err)
				}
			})

			checkDB(t, db, path, tt.want)
		})
	}
}

// checkDB は、記録のファイルがあり、開いた記録の設定が want と同じかを確かめる。
func checkDB(t *testing.T, db *sql.DB, path string, want state) {
	t.Helper()

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("記録のファイルがない: %v", err)
	}

	got := readState(t, db)
	if got != want {
		t.Errorf("設定 = %+v, want %+v", got, want)
	}

	if got.maxOpen != want.maxOpen {
		t.Errorf("接続の上限 = %d, want %d", got.maxOpen, want.maxOpen)
	}
}

// readState は、開いた記録の PRAGMA の値と接続の上限を読む。
func readState(t *testing.T, db *sql.DB) state {
	t.Helper()

	s := state{maxOpen: db.Stats().MaxOpenConnections}

	for name, dest := range map[string]any{
		"journal_mode": &s.journalMode,
		"foreign_keys": &s.foreignKeys,
		"busy_timeout": &s.busyTimeout,
	} {
		if err := db.QueryRowContext(t.Context(), "PRAGMA "+name).Scan(dest); err != nil {
			t.Fatalf("PRAGMA %s: %v", name, err)
		}
	}

	return s
}

// matchErr は、err が want に合うかを返す。want が errAny なら、エラーであれば合う。
func matchErr(err, want error) bool {
	if want == nil || errors.Is(want, errAny) {
		return (err != nil) == (want != nil)
	}

	return errors.Is(err, want)
}
