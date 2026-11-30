// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"testing/fstest"

	_ "modernc.org/sqlite" // database/sql に "sqlite" の名前で SQLite の部品を登録する
)

// 0001 は2つの文を持ち、1つのファイルの文がすべて流れることも確かめる。
var threeMigrations = fstest.MapFS{
	"0001_create_a.sql": {
		Data: []byte("CREATE TABLE a (id INTEGER NOT NULL) STRICT;\nCREATE INDEX idx_a_id ON a (id);\n"),
	},
	"0002_create_b.sql": {Data: []byte("CREATE TABLE b (id INTEGER NOT NULL) STRICT;\n")},
	"0003_create_c.sql": {Data: []byte("CREATE TABLE c (id INTEGER NOT NULL) STRICT;\n")},
}

func TestMigrate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		startVersion int
		files        fstest.MapFS
		wantVersion  int
		wantTables   []string // 表と索引の名前
		wantFail     bool     // エラーが返ること（種類は問わない）
		wantErr      error    // errors.Is で確かめるエラー
	}{
		{
			// flow:#12/E2
			name:         "版0の記録に 0001〜0003 を流すと、3つを順に流して版3になる",
			startVersion: 0,
			files:        threeMigrations,
			wantVersion:  3,
			wantTables:   []string{"a", "b", "c", "idx_a_id"},
		},
		{
			// flow:#12/E3
			name:         "版2の記録には 0003 だけを流し、0001・0002 はもう一度流さない",
			startVersion: 2,
			files:        threeMigrations,
			wantVersion:  3,
			wantTables:   []string{"c"},
		},
		{
			// flow:#12/E4
			name:         "版3の記録には何も流さず、版3のまま",
			startVersion: 3,
			files:        threeMigrations,
			wantVersion:  3,
			wantTables:   []string{},
		},
		{
			// flow:#12/E5
			name:         "0002 の SQL が失敗すると、エラーを返し、版0のまま 0001 の表も残らない",
			startVersion: 0,
			files: fstest.MapFS{
				"0001_create_a.sql": threeMigrations["0001_create_a.sql"],
				"0002_create_b.sql": {Data: []byte("CREATE TABLE b (")},
				"0003_create_c.sql": threeMigrations["0003_create_c.sql"],
			},
			wantVersion: 0,
			wantTables:  []string{},
			wantFail:    true,
		},
		{
			// flow:#12/E6
			name:         "番号が飛んでいる（0001 と 0003）と、何も流さずに ErrMigrationGap を返す",
			startVersion: 0,
			files: fstest.MapFS{
				"0001_create_a.sql": threeMigrations["0001_create_a.sql"],
				"0003_create_c.sql": threeMigrations["0003_create_c.sql"],
			},
			wantVersion: 0,
			wantTables:  []string{},
			wantFail:    true,
			wantErr:     ErrMigrationGap,
		},
		{
			name:         "番号が重なっている（0002 が2つ）と、何も流さずに ErrMigrationGap を返す",
			startVersion: 0,
			files: fstest.MapFS{
				"0001_create_a.sql": threeMigrations["0001_create_a.sql"],
				"0002_create_b.sql": threeMigrations["0002_create_b.sql"],
				"0002_create_c.sql": threeMigrations["0003_create_c.sql"],
			},
			wantVersion: 0,
			wantTables:  []string{},
			wantFail:    true,
			wantErr:     ErrMigrationGap,
		},
		{
			// flow:#12/E7
			name:         "版5の記録（アプリより新しい版）には何も流さず、版5のまま",
			startVersion: 5,
			files:        threeMigrations,
			wantVersion:  5,
			wantTables:   []string{},
		},
		{
			// flow:#12/E8
			name:         "移行のファイルが1つもないと、何も流さず版0のまま",
			startVersion: 0,
			files:        fstest.MapFS{},
			wantVersion:  0,
			wantTables:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, tt.startVersion)

			err := Migrate(t.Context(), db, tt.files)
			if (err != nil) != tt.wantFail || (tt.wantErr != nil && !errors.Is(err, tt.wantErr)) {
				t.Fatalf("Migrate() error = %v, wantFail %v, wantErr %v", err, tt.wantFail, tt.wantErr)
			}

			if got := userVersion(t, db); got != tt.wantVersion {
				t.Errorf("user_version = %d, want %d", got, tt.wantVersion)
			}

			if got := tableNames(t, db); !slices.Equal(got, tt.wantTables) {
				t.Errorf("tables = %v, want %v", got, tt.wantTables)
			}
		})
	}
}

// openDB は、一時フォルダに SQLite の記録を作り、版を version にして返す。
func openDB(t *testing.T, version int) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})

	// PRAGMA は値をプレースホルダで渡せない。version はテストの表の整数である
	if _, err := db.ExecContext(t.Context(), "PRAGMA user_version = "+strconv.Itoa(version)); err != nil {
		t.Fatalf("set user_version: %v", err)
	}

	return db
}

func userVersion(t *testing.T, db *sql.DB) int {
	t.Helper()

	var version int
	if err := db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}

	return version
}

// tableNames は、記録にある表と索引の名前を名前の順に返す。
func tableNames(t *testing.T, db *sql.DB) []string {
	t.Helper()

	const q = `
		SELECT
			name
		FROM sqlite_master
		WHERE type IN ('table', 'index')
		ORDER BY name
	`

	rows, err := db.QueryContext(t.Context(), q)
	if err != nil {
		t.Fatalf("select tables: %v", err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("rows.Close() error = %v", err)
		}
	}()

	names := []string{}

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table: %v", err)
		}

		names = append(names, name)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}

	return names
}
