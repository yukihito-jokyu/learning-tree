package database_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/database"
)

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
		dir     func(t *testing.T) string
		want    state
		wantErr bool
	}{
		{
			// flow:#12/E1
			name: "まだファイルのない場所を指すと、WAL・外部キーあり・待ち5000ミリ秒・接続1本の記録ができる",
			dir:  func(t *testing.T) string { t.Helper(); return t.TempDir() },
			want: state{journalMode: "wal", foreignKeys: 1, busyTimeout: 5000, maxOpen: 1},
		},
		{
			name:    "フォルダがない場所を指すと、エラーを返す",
			dir:     func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "missing") },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(tt.dir(t), "learning-tree.db")

			db, err := database.Open(t.Context(), path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Open() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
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
