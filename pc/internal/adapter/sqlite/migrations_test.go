// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMigrations(t *testing.T) {
	// flow:#13/E5
	t.Parallel()

	db := openDB(t, 0)
	migrateApp(t, db)

	if got := userVersion(t, db); got != 11 {
		t.Errorf("user_version = %d, want 11", got)
	}

	want := []string{
		"app_settings",
		"folder_deletions",
		"idx_projects_default_derive_template",
		"idx_projects_default_root_template",
		"idx_projects_opened",
		"idx_requests_project",
		"idx_requests_run",
		"idx_requests_state_position",
		"idx_requests_template",
		"idx_requests_video_state",
		"idx_templates_kind_state",
		"idx_videos_delete_group",
		"idx_videos_parent",
		"idx_videos_project_state",
		"projects",
		"queue_control",
		"request_logs",
		"requests",
		"sqlite_autoindex_app_settings_1",
		"sqlite_autoindex_folder_deletions_1",
		"sqlite_autoindex_projects_1",
		"sqlite_autoindex_projects_2",
		"sqlite_autoindex_queue_control_1",
		"sqlite_autoindex_request_logs_1",
		"sqlite_autoindex_requests_1",
		"sqlite_autoindex_templates_1",
		"sqlite_autoindex_videos_1",
		"sqlite_autoindex_voice_registrations_1",
		"sqlite_autoindex_voice_registrations_2",
		"sqlite_autoindex_watched_ranges_1",
		"templates",
		"videos",
		"voice_registrations",
		"watched_ranges",
	}
	if got := tableNames(t, db); !slices.Equal(got, want) {
		t.Errorf("tables = %v, want %v", got, want)
	}
}

func TestMigrations_AppSettingsCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		key      string
		value    string
		wantFail bool
	}{
		{name: "決まった名前と短い値は入る", key: "projects_root", value: "/Users/a/学習"},
		{name: "値がちょうど1000文字なら入る", key: "theme", value: strings.Repeat("あ", 1000)},
		{name: "値が1001文字なら入らない", key: "voicevox_url", value: strings.Repeat("あ", 1001), wantFail: true},
		{name: "決まった名前にない foo は入らない", key: "foo", value: "x", wantFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			const q = "INSERT INTO app_settings (key, value) VALUES (?, ?)"

			if _, err := db.ExecContext(t.Context(), q, tt.key, tt.value); (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

func TestMigrate_BrokenFile(t *testing.T) {
	// flow:#13/E6
	t.Parallel()

	path := filepath.Join(t.TempDir(), "learning-tree.db")
	broken := []byte("this is not a sqlite database file, just some text.")

	if err := os.WriteFile(path, broken, 0o600); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() {
		if cerr := db.Close(); cerr != nil {
			t.Errorf("Close() error = %v", cerr)
		}
	})

	files, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}

	if merr := Migrate(t.Context(), db, files); merr == nil {
		t.Fatal("Migrate() error = nil, want error")
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, broken) {
		t.Errorf("ファイルが変わった: %q", got)
	}
}

// migrateApp は、アプリに入れた移行のファイルで db を移行する。
func migrateApp(t *testing.T, db *sql.DB) {
	t.Helper()

	files, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}

	if err := Migrate(t.Context(), db, files); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
}
