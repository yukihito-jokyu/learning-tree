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
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// savedRootBody は、元の動画用の必ず入れる項目がそろった指示文。
const savedRootBody = "{動画の題}について{解説する内容}を話す"

func TestTemplateRepository_CreateAndFindByID(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		kind    template.Kind
		find    func(created template.ID) template.ID
		wantErr error
	}{
		{name: "足した空の下書きをそのまま読み直せる", kind: template.KindRoot, find: func(id template.ID) template.ID { return id }},
		{name: "派生用も読み直せる", kind: template.KindDerive, find: func(id template.ID) template.ID { return id }},
		{
			name:    "無い ID なら ErrNotFound",
			kind:    template.KindRoot,
			find:    func(template.ID) template.ID { return template.NewID() },
			wantErr: template.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewTemplateRepository(db)
			created := template.New(tt.kind, now)

			if err := repo.Create(t.Context(), created); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			got, err := repo.FindByID(t.Context(), tt.find(created.ID()))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindByID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if want := snapshot(created); snapshot(got) != want {
				t.Errorf("FindByID() = %+v, want %+v", snapshot(got), want)
			}
		})
	}
}

// 複製した写しの下書き（名前を100文字に収めたもの、上限ちょうどの中身）が、表の制約に通って読み直せることを確かめる。
func TestTemplateRepository_CreateDuplicate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		srcName string
	}{
		{name: "保存済みの写しを下書きとして読み直せる", srcName: "解説"},
		{name: "100文字の名前の写しは100文字に収めて入る", srcName: strings.Repeat("あ", 100)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewTemplateRepository(db)
			src := template.Reconstruct(template.Record{
				ID: template.NewID(), Kind: template.KindRoot, Name: tt.srcName,
				Description: strings.Repeat("あ", 1000), LengthLabel: strings.Repeat("あ", 100),
				Body: savedRootBody, State: template.StateSaved, Revision: 3, CreatedAt: now, UpdatedAt: now,
			})
			copied := src.Duplicate(now.Add(time.Hour))

			if err := repo.Create(t.Context(), copied); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			got, err := repo.FindByID(t.Context(), copied.ID())
			if err != nil {
				t.Fatalf("FindByID() error = %v", err)
			}

			if want := snapshot(copied); snapshot(got) != want {
				t.Errorf("FindByID() = %+v, want %+v", snapshot(got), want)
			}
		})
	}
}

func TestTemplateRepository_Update(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	tests := []struct {
		name    string
		stale   bool // 先に別の保存を入れて、保存した版を進めておく
		wantErr error
	}{
		{name: "版が合えば中身と状態と版と時刻を書き換える"},
		{name: "保存した版が進んでいれば ErrRevisionConflict を返し、書き換えない", stale: true, wantErr: usecase.ErrRevisionConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewTemplateRepository(db)
			saved := createTemplate(t, repo, template.KindRoot, created)

			if tt.stale {
				saveOtherDraft(t, repo, saved, now)
			}

			before := readTemplate(t, repo, saved.ID())

			saveContent(t, saved, now)

			err := repo.Update(t.Context(), saved)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 版が合わなかったときは、行が前のまま残る
			want := snapshot(saved)
			if tt.wantErr != nil {
				want = before
			}

			if got := readTemplate(t, repo, saved.ID()); got != want {
				t.Errorf("行 = %+v, want %+v", got, want)
			}
		})
	}
}

func TestTemplateRepository_List(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		updated []time.Duration                       // 作るテンプレートごとの、base からの最後に保存した時刻
		want    func(ids []template.ID) []template.ID // 作った順の ID から、返す順を作る
	}{
		{name: "1つも無ければ空", want: func([]template.ID) []template.ID { return []template.ID{} }},
		{
			name:    "最後に保存した時刻が新しいものから並べる",
			updated: []time.Duration{0, 2 * time.Hour, time.Hour},
			want:    func(ids []template.ID) []template.ID { return []template.ID{ids[1], ids[2], ids[0]} },
		},
		{
			name:    "時刻が同じなら id の順に並べる",
			updated: []time.Duration{0, 0, 0},
			want:    func(ids []template.ID) []template.ID { return slices.Sorted(slices.Values(ids)) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewTemplateRepository(db)
			ids := make([]template.ID, 0, len(tt.updated))

			for _, d := range tt.updated {
				ids = append(ids, createTemplate(t, repo, template.KindDerive, base.Add(d)).ID())
			}

			got, err := repo.List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			gotIDs := make([]template.ID, 0, len(got))
			for _, tp := range got {
				gotIDs = append(gotIDs, tp.ID())
			}

			if want := tt.want(ids); !slices.Equal(gotIDs, want) {
				t.Errorf("List() = %v, want %v", gotIDs, want)
			}
		})
	}
}

func TestTemplateRepository_ListUsages(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		asDefault     bool     // 依頼を出したテンプレートを、別のプロジェクトの既定（元の動画用）にするか
		requestStates []string // 依頼を出したテンプレートを使った依頼ごとの状態
		want          usecase.TemplateUsage
	}{
		{
			name:          "取り消し中と取り消し済みの依頼は数えず、ほかの状態の依頼を数える",
			requestStates: []string{"waiting", "running", "done", "failed", "canceling", "canceled"},
			want:          usecase.TemplateUsage{UseCount: 4},
		},
		{
			name:          "どれかのプロジェクトの既定なら IsDefault にする",
			asDefault:     true,
			requestStates: []string{"done"},
			want:          usecase.TemplateUsage{IsDefault: true, UseCount: 1},
		},
		{
			name:          "取り消し中と取り消し済みの依頼だけなら0回",
			requestStates: []string{"canceling", "canceled"},
			want:          usecase.TemplateUsage{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewTemplateRepository(db)
			unused := createTemplate(t, repo, template.KindDerive, now)

			used := tt.want
			used.TemplateID = createUsedTemplate(t, db, tt.requestStates, tt.asDefault, now)

			got, err := repo.ListUsages(t.Context())
			if err != nil {
				t.Fatalf("ListUsages() error = %v", err)
			}

			want := []usecase.TemplateUsage{used, {TemplateID: unused.ID()}}
			slices.SortFunc(want, func(a, b usecase.TemplateUsage) int {
				return strings.Compare(a.TemplateID.String(), b.TemplateID.String())
			})

			if !slices.Equal(got, want) {
				t.Errorf("ListUsages() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestTemplateRepository_Delete(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		target  func(created template.ID) template.ID
		wantIDs func(created, other template.ID) []template.ID // 消した後に残る ID（id の順）
		wantErr error
	}{
		{
			name:    "その行だけを消す",
			target:  func(id template.ID) template.ID { return id },
			wantIDs: func(_, other template.ID) []template.ID { return []template.ID{other} },
		},
		{
			name:   "無い ID なら ErrNotFound で、何も消さない",
			target: func(template.ID) template.ID { return template.NewID() },
			wantIDs: func(id, other template.ID) []template.ID {
				return slices.Sorted(slices.Values([]template.ID{id, other}))
			},
			wantErr: template.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewTemplateRepository(db)
			created := createTemplate(t, repo, template.KindRoot, now)
			other := createTemplate(t, repo, template.KindRoot, now)

			err := repo.Delete(t.Context(), tt.target(created.ID()))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := repo.List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			gotIDs := make([]template.ID, 0, len(got))
			for _, tp := range got {
				gotIDs = append(gotIDs, tp.ID())
			}

			if want := tt.wantIDs(created.ID(), other.ID()); !slices.Equal(gotIDs, want) {
				t.Errorf("残った行 = %v, want %v", gotIDs, want)
			}
		})
	}
}

// アプリと同じく外部キーを有効にした記録で、中核の削除の流れを通して確かめる（設計書の検証の C013）。
func TestTemplateUsecase_DeleteWithRecords(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name             string
		target           func(d project.DefaultTemplates, other template.ID) template.ID
		wantCode         string // 空なら消せる
		wantProjectNames []string
	}{
		{
			name:             "既定にしているテンプレートは消さずに、TEMPLATE_IS_DEFAULT と名前を返す",
			target:           func(d project.DefaultTemplates, _ template.ID) template.ID { return d.Derive() },
			wantCode:         "TEMPLATE_IS_DEFAULT",
			wantProjectNames: []string{"線形代数"},
		},
		{
			name:   "どれの既定でもないテンプレートは消せる",
			target: func(_ project.DefaultTemplates, other template.ID) template.ID { return other },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDBWithForeignKeys(t)
			migrateApp(t, db)

			templates := NewTemplateRepository(db)
			defaults := saveDefaultTemplates(t, db, now)
			other := createTemplate(t, templates, template.KindRoot, now).ID()
			createProjectWith(t, NewProjectRepository(db), defaults, now)

			uc := usecase.NewTemplateUsecase(templates, NewProjectRepository(db), NewTxManager(db))
			id := tt.target(defaults, other)

			err := uc.Delete(t.Context(), usecase.DeleteTemplateInput{TemplateID: id.String()})

			info, _ := usecase.DescribeError(err, "SAVE_FAILED")
			if err == nil {
				info.Code = ""
			}

			if info.Code != tt.wantCode || !slices.Equal(info.ProjectNames, tt.wantProjectNames) {
				t.Errorf(
					"Delete() のコード = %q %v, want %q %v",
					info.Code, info.ProjectNames, tt.wantCode, tt.wantProjectNames,
				)
			}

			_, findErr := templates.FindByID(t.Context(), id)
			if remains := findErr == nil; remains != (tt.wantCode != "") {
				t.Errorf("削除の後の FindByID() error = %v, 行が残るか want %v", findErr, tt.wantCode != "")
			}
		})
	}
}

func TestMigrations_TemplatesCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		kind        string
		templName   string
		lengthLabel string
		body        string
		state       string
		wantFail    bool
	}{
		{name: "名前が空の下書きは入る", kind: "root", state: "draft"},
		{name: "名前のある保存済みは入る", kind: "derive", templName: "a", state: "saved"},
		{name: "名前が空の保存済みは入らない", kind: "root", state: "saved", wantFail: true},
		{name: "種類が root・derive でなければ入らない", kind: "x", state: "draft", wantFail: true},
		{name: "状態が draft・saved でなければ入らない", kind: "root", state: "x", wantFail: true},
		{name: "名前が101文字なら入らない", kind: "root", templName: strings.Repeat("あ", 101), state: "draft", wantFail: true},
		{name: "長さがちょうど100文字なら入る", kind: "root", lengthLabel: strings.Repeat("あ", 100), state: "draft"},
		{name: "長さが101文字なら入らない", kind: "root", lengthLabel: strings.Repeat("あ", 101), state: "draft", wantFail: true},
		{name: "指示文がちょうど4000文字なら入る", kind: "root", body: strings.Repeat("あ", 4000), state: "draft"},
		{name: "指示文が4001文字なら入らない", kind: "root", body: strings.Repeat("あ", 4001), state: "draft", wantFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			const q = `
				INSERT INTO templates (
					id,
					kind,
					name,
					length_label,
					body,
					state,
					created_at,
					updated_at
				)
				VALUES (?, ?, ?, ?, ?, ?, 0, 0)
			`

			_, err := db.ExecContext(t.Context(), q,
				template.NewID().String(), tt.kind, tt.templName, tt.lengthLabel, tt.body, tt.state)
			if (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

// templateSnapshot は、テンプレートのすべての値。
type templateSnapshot struct {
	record template.Record
}

func snapshot(tp *template.Template) templateSnapshot {
	return templateSnapshot{record: template.Record{
		ID:          tp.ID(),
		Kind:        tp.Kind(),
		Name:        tp.Name(),
		Description: tp.Description(),
		LengthLabel: tp.LengthLabel(),
		Body:        tp.Body(),
		State:       tp.State(),
		Revision:    tp.Revision(),
		CreatedAt:   tp.CreatedAt(),
		UpdatedAt:   tp.UpdatedAt(),
	}}
}

func reconstructTemplateRow(tp *template.Template) *template.Template {
	return template.Reconstruct(snapshot(tp).record)
}

// createUsedTemplate は、保存済みの元の動画用のテンプレートを足し、それを使った依頼を states の状態ごとに1つずつ足す
// （states は1つ以上）。asDefault なら、それを元の動画用の既定にした別のプロジェクトも足す。足したテンプレートの ID を返す。
func createUsedTemplate(t *testing.T, db *sql.DB, states []string, asDefault bool, now time.Time) template.ID {
	t.Helper()

	first := createRootRequest(t, db, "第1回", 1, now)
	setRequestState(t, db, first.request.ID(), states[0])

	for i, state := range states[1:] {
		f := createRootRequestIn(t, db, first, "続き", int64(i+2))
		setRequestState(t, db, f.request.ID(), state)
	}

	if asDefault {
		d, err := project.NewDefaultTemplates(first.template, nil)
		if err != nil {
			t.Fatal(err)
		}

		p := newProjectWith(t, "既定のプロジェクト", d, now)
		if err := NewProjectRepository(db).Create(t.Context(), p); err != nil {
			t.Fatalf("プロジェクトの Create() error = %v", err)
		}
	}

	return first.template.ID()
}

// createTemplate は、空の下書きを作って足す。
func createTemplate(t *testing.T, repo *TemplateRepository, kind template.Kind, now time.Time) *template.Template {
	t.Helper()

	tp := template.New(kind, now)
	if err := repo.Create(t.Context(), tp); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	return tp
}

// saveOtherDraft は、別の画面から saved と同じ下書きを保存して、保存した版を進める。
func saveOtherDraft(t *testing.T, repo *TemplateRepository, saved *template.Template, now time.Time) {
	t.Helper()

	other := reconstructTemplateRow(saved)
	if err := other.UpdateDraft(template.Content{Name: "別の画面"}, now); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(t.Context(), other); err != nil {
		t.Fatalf("先の Update() error = %v", err)
	}
}

// saveContent は、必ず入れる項目のそろった中身で saved を保存済みにする（記録にはまだ書かない）。
func saveContent(t *testing.T, saved *template.Template, now time.Time) {
	t.Helper()

	content := template.Content{Name: "入門", Description: "説明", LengthLabel: "3分", Body: savedRootBody}
	if err := saved.Update(content, now); err != nil {
		t.Fatal(err)
	}
}

func readTemplate(t *testing.T, repo *TemplateRepository, id template.ID) templateSnapshot {
	t.Helper()

	got, err := repo.FindByID(t.Context(), id)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	return snapshot(got)
}

// openDBWithForeignKeys は、アプリと同じく外部キーの検査を有効にした記録を開く。
// 外部キーの検査は接続ごとの設定なので、接続を1つにしてから有効にする（アプリは infra/database で有効にする）。
func openDBWithForeignKeys(t *testing.T) *sql.DB {
	t.Helper()

	db := openDB(t, 0)
	db.SetMaxOpenConns(1)

	if _, err := db.ExecContext(t.Context(), "PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}

	return db
}
