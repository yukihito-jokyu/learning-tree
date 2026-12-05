package usecase

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// errAnyFolder は、FolderError が返ることを期待する印。
var errAnyFolder = errors.New("any folder error")

func TestProjectUsecase_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		saved          map[string]string
		settingsErr    error
		createErr      error // フォルダを作るときの失敗
		repoErr        error
		removeErr      error
		input          CreateProjectInput
		wantVoice      string
		wantReason     string // FolderError の理由
		wantFolderGone bool   // 失敗の後に作ったフォルダが残っていないこと
		wantErr        error
	}{
		{
			name:      "作業フォルダの下に ID のフォルダを作り、行を足して、ID と版 0 を返す",
			saved:     map[string]string{"projects_root": folderA},
			input:     CreateProjectInput{Name: "線形代数", Description: "行列"},
			wantVoice: "voicevox:3",
		},
		{
			name:      "既定の声を保存してあれば、その声で作る",
			saved:     map[string]string{"projects_root": folderA, "default_voice": "omnivoice:my-voice"},
			input:     CreateProjectInput{Name: "線形代数"},
			wantVoice: "omnivoice:my-voice",
		},
		{
			name:    "名前が空なら ErrInvalidName を返し、フォルダも行も作らない",
			saved:   map[string]string{"projects_root": folderA},
			input:   CreateProjectInput{Name: " "},
			wantErr: project.ErrInvalidName,
		},
		{
			name:    "説明が1001文字なら ErrInvalidDescription を返す",
			saved:   map[string]string{"projects_root": folderA},
			input:   CreateProjectInput{Name: "a", Description: strings.Repeat("あ", 1001)},
			wantErr: project.ErrInvalidDescription,
		},
		{
			name:       "フォルダを作れなければ、OS の理由を付けた FolderError を返し、行を作らない",
			saved:      map[string]string{"projects_root": folderA},
			createErr:  errFake,
			input:      CreateProjectInput{Name: "線形代数"},
			wantReason: errFake.Error(),
			wantErr:    errAnyFolder,
		},
		{
			name:  "フォルダの操作が PathError で失敗したら、パスと包みの文を除いた OS の理由だけを返す",
			saved: map[string]string{"projects_root": folderA},
			createErr: fmt.Errorf(
				"create folder: %w",
				&fs.PathError{Op: "mkdir", Path: "/x/y", Err: fs.ErrPermission},
			),
			input:      CreateProjectInput{Name: "線形代数"},
			wantReason: fs.ErrPermission.Error(),
			wantErr:    errAnyFolder,
		},
		{
			name:       "作業フォルダが決まっていなければ FolderError を返す",
			saved:      map[string]string{},
			input:      CreateProjectInput{Name: "線形代数"},
			wantReason: reasonNoProjectsRoot,
			wantErr:    errAnyFolder,
		},
		{
			name:           "行を足せなければ、作ったフォルダを消し、エラーを包んで返す",
			saved:          map[string]string{"projects_root": folderA},
			repoErr:        errFake,
			input:          CreateProjectInput{Name: "線形代数"},
			wantFolderGone: true,
			wantErr:        errFake,
		},
		{
			name:      "行を足せず、フォルダも消せなければ、両方のエラーを返す",
			saved:     map[string]string{"projects_root": folderA},
			repoErr:   errFake,
			removeErr: errRemove,
			input:     CreateProjectInput{Name: "線形代数"},
			wantErr:   errRemove,
		},
		{
			name:        "設定を読めなければ、エラーを包んで返す",
			saved:       map[string]string{},
			settingsErr: errFake,
			input:       CreateProjectInput{Name: "線形代数"},
			wantErr:     errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings := &fakeAppSettingRepository{settings: tt.saved, err: tt.settingsErr}
			folders := &fakeFolderClient{createErr: tt.createErr, removeErr: tt.removeErr}
			projects := &fakeProjectRepository{err: tt.repoErr}
			uc := NewProjectUsecase(projects, settings, folders, fakeTxManager{})
			uc.now = func() time.Time { return now }

			got, err := uc.Create(t.Context(), tt.input)
			if !matchCreateErr(err, tt.wantErr, tt.wantReason) {
				t.Fatalf("Create() error = %v, wantErr %v (reason %q)", err, tt.wantErr, tt.wantReason)
			}

			if tt.wantFolderGone && len(folders.created) != 0 {
				t.Errorf("作ったフォルダが残った: %v", folders.created)
			}

			if tt.wantErr != nil {
				if len(projects.projects) != 0 {
					t.Errorf("失敗したのに行を足した: %d", len(projects.projects))
				}

				return
			}

			checkCreatedProject(t, got, projects, folders, tt.wantVoice)
		})
	}
}

func TestProjectUsecase_List(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	a := reconstructProject(project.NewID(), "線形代数", base, base.Add(time.Hour))
	b := reconstructProject(project.NewID(), "微分", base, base)

	tests := []struct {
		name    string
		saved   []*project.Project
		repoErr error
		want    []ProjectOutput
		wantErr error
	}{
		{
			name:  "記録の順のまま、画面に出す値を返す",
			saved: []*project.Project{a, b},
			want: []ProjectOutput{
				{ID: a.ID().String(), Name: "線形代数", Revision: 2, CreatedAt: base, OpenedAt: base.Add(time.Hour)},
				{ID: b.ID().String(), Name: "微分", Revision: 2, CreatedAt: base, OpenedAt: base},
			},
		},
		{name: "1つも無ければ空の一覧を返す", want: []ProjectOutput{}},
		{name: "読めなければエラーを包んで返す", repoErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projects := &fakeProjectRepository{projects: tt.saved, err: tt.repoErr}
			uc := NewProjectUsecase(projects, &fakeAppSettingRepository{}, &fakeFolderClient{}, fakeTxManager{})

			got, err := uc.List(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !slices.Equal(got.Items, tt.want) {
				t.Errorf("List() = %+v, want %+v", got.Items, tt.want)
			}
		})
	}
}

func TestProjectUsecase_Update(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)
	id := project.NewID()

	tests := []struct {
		name      string
		repoErr   error
		updateErr error
		input     UpdateProjectInput
		want      ProjectOutput
		wantErr   error
	}{
		{
			name:  "版が合えば名前と説明を直して保存し、進んだ版を返す",
			input: UpdateProjectInput{ProjectID: id.String(), Name: " 微分積分 ", Description: "極限", ExpectedRevision: 2},
			want: ProjectOutput{
				ID: id.String(), Name: "微分積分", Description: "極限", Revision: 3, CreatedAt: base, OpenedAt: base,
			},
		},
		{
			name:  "ID の大文字は小文字にそろえて探す",
			input: UpdateProjectInput{ProjectID: strings.ToUpper(id.String()), Name: "微分積分", ExpectedRevision: 2},
			want:  ProjectOutput{ID: id.String(), Name: "微分積分", Revision: 3, CreatedAt: base, OpenedAt: base},
		},
		{
			name:  "名前がちょうど100文字なら直せる",
			input: UpdateProjectInput{ProjectID: id.String(), Name: strings.Repeat("あ", 100), ExpectedRevision: 2},
			want: ProjectOutput{
				ID: id.String(), Name: strings.Repeat("あ", 100), Revision: 3, CreatedAt: base, OpenedAt: base,
			},
		},
		{
			name:    "版が古くても名前が空白だけなら、設計書の検査順のとおり ErrInvalidName を先に返す",
			input:   UpdateProjectInput{ProjectID: id.String(), Name: "  ", ExpectedRevision: 1},
			wantErr: project.ErrInvalidName,
		},
		{
			name:    "無いプロジェクトでも説明が長すぎれば、記録を読む前に ErrInvalidDescription を返す",
			repoErr: project.ErrNotFound,
			input: UpdateProjectInput{
				ProjectID:        id.String(),
				Name:             "a",
				Description:      strings.Repeat("あ", 1001),
				ExpectedRevision: 2,
			},
			wantErr: project.ErrInvalidDescription,
		},
		{
			name:    "画面が持っている版が古ければ ErrRevisionConflict を返し、保存しない",
			input:   UpdateProjectInput{ProjectID: id.String(), Name: "微分積分", ExpectedRevision: 1},
			wantErr: ErrRevisionConflict,
		},
		{
			name:      "保存のときに別の変更が先に入っていたら ErrRevisionConflict を返す",
			updateErr: ErrRevisionConflict,
			input:     UpdateProjectInput{ProjectID: id.String(), Name: "微分積分", ExpectedRevision: 2},
			wantErr:   ErrRevisionConflict,
		},
		{
			name:    "無いプロジェクトなら ErrNotFound を返す",
			input:   UpdateProjectInput{ProjectID: project.NewID().String(), Name: "微分積分", ExpectedRevision: 2},
			wantErr: project.ErrNotFound,
		},
		{
			name:    "ID が UUID の形でなければ ErrInvalidProjectID を返す",
			input:   UpdateProjectInput{ProjectID: "x", Name: "微分積分", ExpectedRevision: 2},
			wantErr: project.ErrInvalidProjectID,
		},
		{
			name:    "名前が空なら ErrInvalidName を返し、保存しない",
			input:   UpdateProjectInput{ProjectID: id.String(), Name: " ", ExpectedRevision: 2},
			wantErr: project.ErrInvalidName,
		},
		{
			name:    "名前が101文字なら ErrInvalidName を返す",
			input:   UpdateProjectInput{ProjectID: id.String(), Name: strings.Repeat("あ", 101), ExpectedRevision: 2},
			wantErr: project.ErrInvalidName,
		},
		{
			name: "説明が1001文字なら ErrInvalidDescription を返す",
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "微分積分", Description: strings.Repeat("あ", 1001), ExpectedRevision: 2,
			},
			wantErr: project.ErrInvalidDescription,
		},
		{
			name:    "記録を読めなければエラーを包んで返す",
			repoErr: errFake,
			input:   UpdateProjectInput{ProjectID: id.String(), Name: "微分積分", ExpectedRevision: 2},
			wantErr: errFake,
		},
		{
			name:      "保存できなければエラーを包んで返す",
			updateErr: errFake,
			input:     UpdateProjectInput{ProjectID: id.String(), Name: "微分積分", ExpectedRevision: 2},
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projects := &fakeProjectRepository{
				projects:  []*project.Project{reconstructProject(id, "線形代数", base, base)},
				err:       tt.repoErr,
				updateErr: tt.updateErr,
			}
			uc := NewProjectUsecase(projects, &fakeAppSettingRepository{}, &fakeFolderClient{}, fakeTxManager{})
			uc.now = func() time.Time { return now }

			got, err := uc.Update(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkNotUpdated(t, projects)

				return
			}

			if *got != tt.want {
				t.Errorf("Update() = %+v, want %+v", *got, tt.want)
			}

			checkUpdated(t, projects, tt.want, now)
		})
	}
}

// checkNotUpdated は、失敗したときに記録の行が元のまま（版 2 の「線形代数」）であることを確かめる。
func checkNotUpdated(t *testing.T, projects *fakeProjectRepository) {
	t.Helper()

	saved := projects.projects[0]
	if projects.updated != 0 || saved.Name() != "線形代数" || saved.Revision() != 2 {
		t.Errorf("失敗したのに保存した: (%q, %d, 保存 %d 回)", saved.Name(), saved.Revision(), projects.updated)
	}
}

// checkUpdated は、記録の行が want の名前と版と、最後に変えた時刻 now で1回だけ保存されたことを確かめる。
func checkUpdated(t *testing.T, projects *fakeProjectRepository, want ProjectOutput, now time.Time) {
	t.Helper()

	saved := projects.projects[0]
	if projects.updated != 1 || saved.Name() != want.Name || saved.Revision() != want.Revision ||
		!saved.UpdatedAt().Equal(now) {
		t.Errorf("保存した値 = (%q, %d, %v, %d 回), want (%q, %d, %v, 1 回)",
			saved.Name(), saved.Revision(), saved.UpdatedAt(), projects.updated, want.Name, want.Revision, now)
	}
}

// errRemove は、フォルダを消せなかった失敗。
var errRemove = errors.New("fake remove failure")

// matchCreateErr は、err が want に合うかを返す。want が errAnyFolder なら、reason の FolderError であれば合う。
func matchCreateErr(err, want error, reason string) bool {
	if errors.Is(want, errAnyFolder) {
		folder, ok := errors.AsType[*FolderError](err)
		return ok && folder.Reason == reason
	}

	return errors.Is(err, want)
}

// checkCreatedProject は、返した Output と、足した行と、作ったフォルダが合っているかを確かめる。
func checkCreatedProject(
	t *testing.T, got *ProjectOutput, projects *fakeProjectRepository, folders *fakeFolderClient, wantVoice string,
) {
	t.Helper()

	if len(projects.projects) != 1 {
		t.Fatalf("足した行の数 = %d, want 1", len(projects.projects))
	}

	p := projects.projects[0]

	want := ProjectOutput{
		ID:          p.ID().String(),
		Name:        p.Name(),
		Description: p.Description(),
		CreatedAt:   p.CreatedAt(),
		OpenedAt:    p.OpenedAt(),
	}
	if *got != want {
		t.Errorf("Create() = %+v, want %+v", *got, want)
	}

	wantFolder := filepath.Join(folderA, p.ID().String())
	if p.FolderPath() != wantFolder || !slices.Equal(folders.created, []string{wantFolder}) {
		t.Errorf("フォルダ = %q（作った %v）, want %q", p.FolderPath(), folders.created, wantFolder)
	}

	if p.Voice() != wantVoice {
		t.Errorf("Voice() = %q, want %q", p.Voice(), wantVoice)
	}
}

// reconstructProject は、版 2 で説明の無いプロジェクトを fake に入れるために作る。
func reconstructProject(id project.ID, name string, createdAt, openedAt time.Time) *project.Project {
	return project.Reconstruct(project.Record{
		ID:         id,
		Name:       name,
		FolderPath: "/r/" + id.String(),
		Voice:      "voicevox:3",
		Revision:   2,
		CreatedAt:  createdAt,
		UpdatedAt:  createdAt,
		OpenedAt:   openedAt,
	})
}
