// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestProjectRepository_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name  string
		saved int // 先に同じ作業フォルダの下に作っておく数
	}{
		{name: "行を1つ足し、すべての列を読み直せる"},
		{name: "同じ作業フォルダの下に2つ目を足せる", saved: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)

			for range tt.saved {
				if err := repo.Create(t.Context(), newProject(t, "先の", now)); err != nil {
					t.Fatalf("Create() error = %v", err)
				}
			}

			p := newProject(t, "線形代数", now)
			if err := repo.Create(t.Context(), p); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			want := projectRow{
				name: "線形代数", description: "行列", folderPath: p.FolderPath(), voice: "voicevox:3",
				revision: 0, createdAt: now.UnixMilli(), updatedAt: now.UnixMilli(), openedAt: now.UnixMilli(),
			}
			if got := readProjectRow(t, db, p.ID()); got != want {
				t.Errorf("行 = %+v, want %+v", got, want)
			}
		})
	}
}

func TestProjectRepository_List(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		opened []time.Duration                     // 作るプロジェクトごとの、base からの開いた時刻
		want   func(ids []project.ID) []project.ID // 作った順の ID から、返す順を作る
	}{
		{name: "1つも無ければ空", want: func([]project.ID) []project.ID { return []project.ID{} }},
		{
			name:   "最近開いたものから並べる",
			opened: []time.Duration{0, 2 * time.Hour, time.Hour},
			want:   func(ids []project.ID) []project.ID { return []project.ID{ids[1], ids[2], ids[0]} },
		},
		{
			name:   "開いた時刻が同じなら id の順に並べる",
			opened: []time.Duration{0, 0, 0},
			want:   func(ids []project.ID) []project.ID { return slices.Sorted(slices.Values(ids)) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)

			ids := make([]project.ID, 0, len(tt.opened))
			for _, d := range tt.opened {
				ids = append(ids, createProject(t, repo, base.Add(d)).ID())
			}

			got, err := repo.List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			if gotIDs, want := projectIDs(got), tt.want(ids); !slices.Equal(gotIDs, want) {
				t.Errorf("List() の順 = %v, want %v", gotIDs, want)
			}
		})
	}
}

func TestProjectRepository_FindByID(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		missing bool // 保存していない ID で探す
		wantErr error
	}{
		{name: "保存したプロジェクトのすべての値を読み直せる"},
		{name: "無い ID なら ErrNotFound", missing: true, wantErr: project.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)
			saved := createProject(t, repo, now)

			id := saved.ID()
			if tt.missing {
				id = project.NewID()
			}

			got, err := repo.FindByID(t.Context(), id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindByID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != saved.ID() || got.Name() != saved.Name() || got.Description() != saved.Description() ||
				got.FolderPath() != saved.FolderPath() || got.Voice() != saved.Voice() || got.Revision() != 0 ||
				!got.CreatedAt().Equal(now) || !got.UpdatedAt().Equal(now) || !got.OpenedAt().Equal(now) {
				t.Errorf("FindByID() = %+v, want 保存した値", got)
			}
		})
	}
}

func TestProjectRepository_Update(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	tests := []struct {
		name    string
		stale   bool // 取った後に別の変更を先に保存しておく
		wantErr error
	}{
		{name: "名前・説明・版・最後に変えた時刻を書き換え、ほかの列は変えない"},
		{
			name:    "取った後に別の変更が保存されていたら ErrRevisionConflict で、行を変えない",
			stale:   true,
			wantErr: usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)
			saved := createProject(t, repo, created)

			p := findProject(t, repo, saved.ID())
			if tt.stale {
				updateProject(t, repo, findProject(t, repo, saved.ID()), "先の変更", created)
			}

			before := readProjectRow(t, db, saved.ID())

			if err := repo.Update(t.Context(), updated(t, p, "微分積分", "極限", now)); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			want := projectRow{
				name: "微分積分", description: "極限", folderPath: saved.FolderPath(), voice: "voicevox:3",
				revision: 1, createdAt: created.UnixMilli(), updatedAt: now.UnixMilli(), openedAt: created.UnixMilli(),
			}
			if tt.wantErr != nil {
				want = before
			}

			if got := readProjectRow(t, db, saved.ID()); got != want {
				t.Errorf("行 = %+v, want %+v", got, want)
			}
		})
	}
}

func TestMigrations_ProjectsCheck(t *testing.T) {
	t.Parallel()

	const (
		id1 = "00000000-0000-4000-8000-000000000001"
		id2 = "00000000-0000-4000-8000-000000000002"
	)

	tests := []struct {
		name        string
		id          string
		pname       string
		description string
		folderPath  string
		voice       string
		revision    int64
		wantFail    bool
	}{
		{name: "正しい行は入る", id: id2, pname: "a", folderPath: "/r/2", voice: "voxcpm2:"},
		{name: "名前が100文字なら入る", id: id2, pname: strings.Repeat("あ", 100), folderPath: "/r/2", voice: "voicevox:3"},
		{
			name:       "名前が101文字なら入らない",
			id:         id2,
			pname:      strings.Repeat("あ", 101),
			folderPath: "/r/2",
			voice:      "voicevox:3",
			wantFail:   true,
		},
		{name: "名前が空なら入らない", id: id2, pname: "", folderPath: "/r/2", voice: "voicevox:3", wantFail: true},
		{
			name:        "説明が1000文字なら入る",
			id:          id2,
			pname:       "a",
			description: strings.Repeat("あ", 1000),
			folderPath:  "/r/2",
			voice:       "voicevox:3",
		},
		{
			name:        "説明が1001文字なら入らない",
			id:          id2,
			pname:       "a",
			description: strings.Repeat("あ", 1001),
			folderPath:  "/r/2",
			voice:       "voicevox:3",
			wantFail:    true,
		},
		{name: "フォルダが先の行と同じなら入らない", id: id2, pname: "a", folderPath: "/r/1", voice: "voicevox:3", wantFail: true},
		{name: "声が決まった形でなければ入らない", id: id2, pname: "a", folderPath: "/r/2", voice: "VOICEVOX:3", wantFail: true},
		{name: "版が負なら入らない", id: id2, pname: "a", folderPath: "/r/2", voice: "voicevox:3", revision: -1, wantFail: true},
		{name: "ID が36文字でなければ入らない", id: "x", pname: "a", folderPath: "/r/2", voice: "voicevox:3", wantFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			const q = `
				INSERT INTO projects (
					id, name, description, folder_path, voice, revision, created_at, updated_at, opened_at
				)
				VALUES (?, ?, ?, ?, ?, ?, 0, 0, 0)
			`

			if _, err := db.ExecContext(t.Context(), q, id1, "先", "", "/r/1", "voicevox:3", 0); err != nil {
				t.Fatalf("先の行の INSERT error = %v", err)
			}

			_, err := db.ExecContext(
				t.Context(),
				q,
				tt.id,
				tt.pname,
				tt.description,
				tt.folderPath,
				tt.voice,
				tt.revision,
			)
			if (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

// projectRow は、読み直した projects の1行（ID を除く）。
type projectRow struct {
	name, description, folderPath, voice string
	revision, createdAt, updatedAt       int64
	openedAt                             int64
}

func newProject(t *testing.T, name string, now time.Time) *project.Project {
	t.Helper()

	p, err := project.New(name, "行列", "/Users/a/学習", "", now)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

// createProject は「線形代数」のプロジェクトを now に作って保存する。
func createProject(t *testing.T, repo *ProjectRepository, now time.Time) *project.Project {
	t.Helper()

	p := newProject(t, "線形代数", now)
	if err := repo.Create(t.Context(), p); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	return p
}

// findProject は id のプロジェクトを記録から取る。
func findProject(t *testing.T, repo *ProjectRepository, id project.ID) *project.Project {
	t.Helper()

	p, err := repo.FindByID(t.Context(), id)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	return p
}

// updateProject は p の名前を name に直して保存する。
func updateProject(t *testing.T, repo *ProjectRepository, p *project.Project, name string, now time.Time) {
	t.Helper()

	if err := repo.Update(t.Context(), updated(t, p, name, "", now)); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
}

// updated は p の名前と説明を直して返す。
func updated(t *testing.T, p *project.Project, name, description string, now time.Time) *project.Project {
	t.Helper()

	if err := p.Update(name, description, now); err != nil {
		t.Fatal(err)
	}

	return p
}

func projectIDs(projects []*project.Project) []project.ID {
	ids := make([]project.ID, 0, len(projects))
	for _, p := range projects {
		ids = append(ids, p.ID())
	}

	return ids
}

func readProjectRow(t *testing.T, db *sql.DB, id project.ID) projectRow {
	t.Helper()

	const q = `
		SELECT
			name,
			description,
			folder_path,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at
		FROM projects
		WHERE id = ?
	`

	var r projectRow

	err := db.QueryRowContext(t.Context(), q, id.String()).
		Scan(&r.name, &r.description, &r.folderPath, &r.voice, &r.revision, &r.createdAt, &r.updatedAt, &r.openedAt)
	if err != nil {
		t.Fatalf("SELECT error = %v", err)
	}

	return r
}
