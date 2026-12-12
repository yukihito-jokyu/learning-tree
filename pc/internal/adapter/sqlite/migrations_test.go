// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"bytes"
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMigrations(t *testing.T) {
	// flow:#13/E5
	t.Parallel()

	db := openDB(t, 0)
	migrateApp(t, db)

	if got := userVersion(t, db); got != 21 {
		t.Errorf("user_version = %d, want 21", got)
	}

	want := []string{
		"app_settings",
		"collapsed_branches",
		"devices",
		"folder_deletions",
		"idx_pending_created",
		"idx_projects_default_derive_template",
		"idx_projects_default_root_template",
		"idx_projects_opened",
		"idx_requests_device_client",
		"idx_requests_project",
		"idx_requests_run",
		"idx_requests_state_position",
		"idx_requests_template",
		"idx_requests_video_state",
		"idx_templates_kind_state",
		"idx_videos_delete_group",
		"idx_videos_parent",
		"idx_videos_project_state",
		"idx_youtube_video",
		"pending_notifications",
		"projects",
		"publication_roots",
		"publications",
		"published_videos",
		"queue_control",
		"request_logs",
		"requests",
		"sqlite_autoindex_app_settings_1",
		"sqlite_autoindex_collapsed_branches_1",
		"sqlite_autoindex_devices_1",
		"sqlite_autoindex_folder_deletions_1",
		"sqlite_autoindex_pending_notifications_1",
		"sqlite_autoindex_projects_1",
		"sqlite_autoindex_projects_2",
		"sqlite_autoindex_publication_roots_1",
		"sqlite_autoindex_publications_1",
		"sqlite_autoindex_publications_2",
		"sqlite_autoindex_published_videos_1",
		"sqlite_autoindex_queue_control_1",
		"sqlite_autoindex_request_logs_1",
		"sqlite_autoindex_requests_1",
		"sqlite_autoindex_templates_1",
		"sqlite_autoindex_videos_1",
		"sqlite_autoindex_voice_registrations_1",
		"sqlite_autoindex_voice_registrations_2",
		"sqlite_autoindex_watched_ranges_1",
		"sqlite_autoindex_youtube_uploads_1",
		"templates",
		"videos",
		"voice_registrations",
		"watched_ranges",
		"youtube_uploads",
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
		{name: "Claude Code の既定のモデルは入る", key: "default_model_claude_code", value: "haiku"},
		{name: "Codex の既定のモデルは空の文字列（指定しない）でも入る", key: "default_model_codex", value: ""},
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

func TestMigrations_RebuildAppSettings(t *testing.T) {
	t.Parallel()

	db := openDB(t, 0)

	// 作り直しの前（版 11）の記録に行を入れてから、残りの移行を流す
	if err := Migrate(t.Context(), db, migrationsUpTo(t, 11)); err != nil {
		t.Fatalf("Migrate(11) error = %v", err)
	}

	const insert = "INSERT INTO app_settings (key, value) VALUES (?, ?), (?, ?)"
	if _, err := db.ExecContext(t.Context(), insert, "theme", "dark", "projects_root", "/Users/a/学習"); err != nil {
		t.Fatal(err)
	}

	migrateApp(t, db)

	got, err := NewAppSettingRepository(db).List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	values := map[string]string{}
	for _, s := range got {
		values[s.Key().String()] = s.Value()
	}

	if len(values) != 2 || values["theme"] != "dark" || values["projects_root"] != "/Users/a/学習" {
		t.Errorf("作り直した後の行 = %v, want theme=dark と projects_root=/Users/a/学習", values)
	}

	if tables := tableNames(t, db); slices.Contains(tables, "app_settings_new") {
		t.Errorf("tables = %v, 作り直しの一時の表が残った", tables)
	}
}

func TestMigrations_RequestsModelCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		kind     string
		agent    any
		model    any
		wantFail bool
	}{
		{name: "作成の AI がある依頼のモデルは入る", kind: "root_create", agent: "claude_code", model: "haiku"},
		{name: "モデルが NULL（指定しない）なら入る", kind: "root_create", agent: "codex", model: nil},
		{name: "空の文字列のモデルは入らない", kind: "root_create", agent: "claude_code", model: "", wantFail: true},
		{name: "作成の AI が無い依頼にモデルは入らない", kind: "export", agent: nil, model: "haiku", wantFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			// 参照の制約は見ない（PRAGMA foreign_keys を入れていない）ので、親の行は作らない
			const q = `
				INSERT INTO requests (id, project_id, kind, agent, instruction, queue_position, created_at, model)
				VALUES (?, 'p', ?, ?, 'x', 1, 0, ?)
			`

			_, err := db.ExecContext(t.Context(), q, strings.Repeat("a", 36), tt.kind, tt.agent, tt.model)
			if (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

func TestMigrations_SetContentRevision(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		state           string
		durationMs      any
		deletedAt       any
		deleteGroupID   any
		contentRevision int
		want            int
	}{
		{name: "内容の版が0の完了の行は1になる", state: "ready", durationMs: 1000, want: 1},
		{name: "内容の版が0の削除済みの行は1になる", state: "deleted", durationMs: 1000, deletedAt: 1, deleteGroupID: "g", want: 1},
		{name: "作成中の行は0のまま", state: "making", want: 0},
		{name: "内容の版が2の完了の行は2のまま", state: "ready", durationMs: 1000, contentRevision: 2, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)

			// 内容の版を入れる前（版 13）の記録に行を入れてから、残りの移行を流す
			if err := Migrate(t.Context(), db, migrationsUpTo(t, 13)); err != nil {
				t.Fatalf("Migrate(13) error = %v", err)
			}

			// 参照の制約は見ない（PRAGMA foreign_keys を入れていない）ので、親の行は作らない
			const insert = `
				INSERT INTO videos (
					id, project_id, title, folder_name, state, duration_ms, deleted_at, delete_group_id,
					content_revision, created_at, updated_at
				)
				VALUES (?, 'p', 't', 'videos/x', ?, ?, ?, ?, ?, 0, 0)
			`

			id := strings.Repeat("a", 36)
			args := []any{id, tt.state, tt.durationMs, tt.deletedAt, tt.deleteGroupID, tt.contentRevision}

			if _, err := db.ExecContext(t.Context(), insert, args...); err != nil {
				t.Fatal(err)
			}

			migrateApp(t, db)

			const query = "SELECT content_revision FROM videos WHERE id = ?"

			var got int
			if err := db.QueryRowContext(t.Context(), query, id).Scan(&got); err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf("content_revision = %d, want %d", got, tt.want)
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

// migrationsUpTo は、アプリに入れた移行のファイルのうち、番号が last 以下のものだけを置いた置き場を返す。
func migrationsUpTo(t *testing.T, last int) fs.FS {
	t.Helper()

	files, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}

	all, err := readMigrations(files)
	if err != nil {
		t.Fatal(err)
	}

	sub := fstest.MapFS{}
	for _, m := range all[:last] {
		sub[m.name] = &fstest.MapFile{Data: []byte(m.body)}
	}

	return sub
}
