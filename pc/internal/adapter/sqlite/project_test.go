// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fallbackVoice は、試しに作るプロジェクトの声（既定の声を保存していないときの voicevox:3）。
var fallbackVoice = voice.FromSettings("", "")

func TestProjectRepository_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		saved    int  // 先に同じ作業フォルダの下に作っておく数
		defaults bool // 種類ごとの既定のテンプレートを選んで作る
	}{
		{name: "行を1つ足し、すべての列を読み直せる。既定のテンプレートを選ばなければ NULL"},
		{name: "同じ作業フォルダの下に2つ目を足せる", saved: 1},
		{name: "既定のテンプレートを選べば、その ID を書く", defaults: true},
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

			defaults := maybeSaveDefaultTemplates(t, db, tt.defaults, now)

			p := newProjectWith(t, "線形代数", defaults, now)
			if err := repo.Create(t.Context(), p); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			want := projectRow{
				name: "線形代数", description: "行列", folderPath: p.FolderPath(),
				defaultRoot: nullTemplateID(defaults.Root()), defaultDerive: nullTemplateID(defaults.Derive()),
				voice: "voicevox:3", revision: 0,
				createdAt: now.UnixMilli(), updatedAt: now.UnixMilli(), openedAt: now.UnixMilli(),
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

func TestProjectRepository_ListNamesByDefaultTemplate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		target func(d project.DefaultTemplates) template.ID
		want   []string
	}{
		{
			name:   "元の動画の既定にしているプロジェクトの名前を、名前の順に返す",
			target: func(d project.DefaultTemplates) template.ID { return d.Root() },
			want:   []string{"線形代数", "量子力学"},
		},
		{
			name:   "派生の既定にしているプロジェクトの名前も返す",
			target: func(d project.DefaultTemplates) template.ID { return d.Derive() },
			want:   []string{"線形代数", "量子力学"},
		},
		{
			name:   "どれの既定でもなければ空",
			target: func(project.DefaultTemplates) template.ID { return template.NewID() },
			want:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)
			defaults := saveDefaultTemplates(t, db, now)

			createProjectsInMixedOrder(t, repo, defaults, now)

			got, err := repo.ListNamesByDefaultTemplate(t.Context(), tt.target(defaults))
			if err != nil {
				t.Fatalf("ListNamesByDefaultTemplate() error = %v", err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("ListNamesByDefaultTemplate() = %v, want %v", got, tt.want)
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

			saved := createProjectWith(t, repo, saveDefaultTemplates(t, db, now), now)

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

			if !sameProject(got, saved) {
				t.Errorf("FindByID() = %+v, want 保存した値 %+v", got, saved)
			}
		})
	}
}

func TestProjectRepository_UpdateOpenedAt(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	opened := base.Add(48 * time.Hour)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewProjectRepository(db)
	p := createProject(t, repo, base)

	if err := repo.UpdateOpenedAt(t.Context(), p.ID(), opened); err != nil {
		t.Fatalf("UpdateOpenedAt() error = %v", err)
	}

	got, err := repo.FindByID(t.Context(), p.ID())
	if err != nil {
		t.Fatal(err)
	}

	if !got.OpenedAt().Equal(opened) || got.Revision() != p.Revision() || !got.UpdatedAt().Equal(p.UpdatedAt()) {
		t.Errorf("開いた後 = 開いた %v・版 %d・変えた %v, want 開いた %v で、版と変えた時刻はそのまま",
			got.OpenedAt(), got.Revision(), got.UpdatedAt(), opened)
	}

	if err := repo.UpdateOpenedAt(t.Context(), project.NewID(), opened); !errors.Is(err, project.ErrNotFound) {
		t.Errorf("無いプロジェクトの UpdateOpenedAt() error = %v, want %v", err, project.ErrNotFound)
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
		{name: "名前・説明・既定のテンプレート・版・最後に変えた時刻を書き換え、ほかの列は変えない"},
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

			defaults := saveDefaultTemplates(t, db, created)

			p := findProject(t, repo, saved.ID())
			if tt.stale {
				updateProject(t, repo, findProject(t, repo, saved.ID()), "先の変更", created)
			}

			before := readProjectRow(t, db, saved.ID())

			c := project.Content{Name: "微分積分", Description: "極限", DefaultTemplates: defaults}
			if err := repo.Update(t.Context(), updated(t, p, c, now)); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			want := projectRow{
				name: "微分積分", description: "極限", folderPath: saved.FolderPath(),
				defaultRoot: nullTemplateID(defaults.Root()), defaultDerive: nullTemplateID(defaults.Derive()),
				voice: "voicevox:3", revision: 1,
				createdAt: created.UnixMilli(), updatedAt: now.UnixMilli(), openedAt: created.UnixMilli(),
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

func TestMigrations_ProjectsDefaultTemplates(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		stmts    func(d project.DefaultTemplates) []statement // 順に流す SQL
		wantFail bool
	}{
		{
			name: "既定にしているテンプレートは消せない（ON DELETE RESTRICT）",
			stmts: func(d project.DefaultTemplates) []statement {
				return []statement{{q: "DELETE FROM templates WHERE id = ?", args: []any{d.Derive().String()}}}
			},
			wantFail: true,
		},
		{
			name: "無いテンプレートを既定にはできない",
			stmts: func(project.DefaultTemplates) []statement {
				return []statement{
					{q: "UPDATE projects SET default_root_template_id = ?", args: []any{template.NewID().String()}},
				}
			},
			wantFail: true,
		},
		{
			name: "既定から外したテンプレートは消せる",
			stmts: func(d project.DefaultTemplates) []statement {
				return []statement{
					{q: "UPDATE projects SET default_root_template_id = NULL"},
					{q: "DELETE FROM templates WHERE id = ?", args: []any{d.Root().String()}},
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDBWithForeignKeys(t)
			migrateApp(t, db)

			defaults := saveDefaultTemplates(t, db, now)

			createProjectWith(t, NewProjectRepository(db), defaults, now)

			if err := execAll(t, db, tt.stmts(defaults)); (err != nil) != tt.wantFail {
				t.Errorf("error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

// createProjectsInMixedOrder は、名前の順と作る順を変えて、defaults を既定にした「量子力学」「線形代数」と、
// 既定を持たない「解析」を作って保存する。
func createProjectsInMixedOrder(
	t *testing.T, repo *ProjectRepository, defaults project.DefaultTemplates, now time.Time,
) {
	t.Helper()

	for i, c := range []project.Content{
		{Name: "量子力学", DefaultTemplates: defaults},
		{Name: "解析"},
		{Name: "線形代数", DefaultTemplates: defaults},
	} {
		p, err := project.New(c, "/Users/a/学習"+strconv.Itoa(i), fallbackVoice, now)
		if err != nil {
			t.Fatal(err)
		}

		if err := repo.Create(t.Context(), p); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
}

// statement は、テストで流す1つの SQL とその値。
type statement struct {
	q    string
	args []any
}

// execAll は、stmts を順に流し、最初の失敗を返す。
func execAll(t *testing.T, db *sql.DB, stmts []statement) error {
	t.Helper()

	for _, st := range stmts {
		if _, err := db.ExecContext(t.Context(), st.q, st.args...); err != nil {
			return fmt.Errorf("exec %q: %w", st.q, err)
		}
	}

	return nil
}

// projectRow は、読み直した projects の1行（ID を除く）。
type projectRow struct {
	name, description, folderPath, voice string
	defaultRoot, defaultDerive           sql.Null[string]
	revision, createdAt, updatedAt       int64
	openedAt                             int64
}

func newProject(t *testing.T, name string, now time.Time) *project.Project {
	t.Helper()

	return newProjectWith(t, name, project.DefaultTemplates{}, now)
}

// newProjectWith は、既定のテンプレートを defaults にしたプロジェクトを作る（記録にはまだ書かない）。
func newProjectWith(t *testing.T, name string, defaults project.DefaultTemplates, now time.Time) *project.Project {
	t.Helper()

	p, err := project.New(
		project.Content{Name: name, Description: "行列", DefaultTemplates: defaults},
		"/Users/a/学習",
		fallbackVoice,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

// maybeSaveDefaultTemplates は、want なら saveDefaultTemplates の値を、そうでなければ選んでいない値を返す。
func maybeSaveDefaultTemplates(t *testing.T, db *sql.DB, want bool, now time.Time) project.DefaultTemplates {
	t.Helper()

	if !want {
		return project.DefaultTemplates{}
	}

	return saveDefaultTemplates(t, db, now)
}

// sameProject は、読み直したプロジェクトが保存したものとすべての値で同じかを返す。
func sameProject(got, want *project.Project) bool {
	return got.ID() == want.ID() && got.Name() == want.Name() && got.Description() == want.Description() &&
		got.FolderPath() == want.FolderPath() && got.DefaultTemplates() == want.DefaultTemplates() &&
		got.Voice() == want.Voice() && got.Revision() == want.Revision() &&
		got.CreatedAt().Equal(want.CreatedAt()) && got.UpdatedAt().Equal(want.UpdatedAt()) &&
		got.OpenedAt().Equal(want.OpenedAt())
}

// saveDefaultTemplates は、種類ごとに保存済みのテンプレートを1つずつ記録に足し、それを既定にした値を返す。
func saveDefaultTemplates(t *testing.T, db *sql.DB, now time.Time) project.DefaultTemplates {
	t.Helper()

	repo := NewTemplateRepository(db)
	saved := make(map[template.Kind]*template.Template, 2)

	for _, kind := range []template.Kind{template.KindRoot, template.KindDerive} {
		tp := template.Reconstruct(template.Record{
			ID: template.NewID(), Kind: kind, Name: "既定", State: template.StateSaved, CreatedAt: now, UpdatedAt: now,
		})
		if err := repo.Create(t.Context(), tp); err != nil {
			t.Fatalf("テンプレートの Create() error = %v", err)
		}

		saved[kind] = tp
	}

	d, err := project.NewDefaultTemplates(saved[template.KindRoot], saved[template.KindDerive])
	if err != nil {
		t.Fatal(err)
	}

	return d
}

// createProject は「線形代数」のプロジェクトを now に作って保存する。
func createProject(t *testing.T, repo *ProjectRepository, now time.Time) *project.Project {
	t.Helper()

	return createProjectWith(t, repo, project.DefaultTemplates{}, now)
}

// createProjectWith は、既定のテンプレートを defaults にした「線形代数」のプロジェクトを now に作って保存する。
func createProjectWith(
	t *testing.T, repo *ProjectRepository, defaults project.DefaultTemplates, now time.Time,
) *project.Project {
	t.Helper()

	p := newProjectWith(t, "線形代数", defaults, now)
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

	if err := repo.Update(t.Context(), updated(t, p, project.Content{Name: name}, now)); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
}

// updated は p の中身を c に直して返す。
func updated(t *testing.T, p *project.Project, c project.Content, now time.Time) *project.Project {
	t.Helper()

	if err := p.Update(c, now); err != nil {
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
			default_root_template_id,
			default_derive_template_id,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at
		FROM projects
		WHERE id = ?
	`

	var r projectRow

	err := db.QueryRowContext(t.Context(), q, id.String()).Scan(
		&r.name,
		&r.description,
		&r.folderPath,
		&r.defaultRoot,
		&r.defaultDerive,
		&r.voice,
		&r.revision,
		&r.createdAt,
		&r.updatedAt,
		&r.openedAt,
	)
	if err != nil {
		t.Fatalf("SELECT error = %v", err)
	}

	return r
}
