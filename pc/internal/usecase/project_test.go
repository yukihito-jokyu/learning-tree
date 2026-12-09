package usecase

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
)

// errAnyFolder は、FolderError が返ることを期待する印。
var errAnyFolder = errors.New("any folder error")

func TestProjectUsecase_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	tpl := newTemplateFixtures(now)

	tests := []struct {
		name           string
		saved          map[string]string
		templatesErr   error
		settingsErr    error
		createErr      error // フォルダを作るときの失敗
		repoErr        error
		removeErr      error
		scheduleErr    error             // 後で消すフォルダに入れるときの失敗
		commitErr      error             // トランザクションの確定の失敗
		ttsVoices      []TTSVoice        // local-tts に登録した声
		ttsErr         error             // local-tts が使えない
		speakers       []VoicevoxSpeaker // VOICEVOX ENGINE の話者
		voicevoxErr    error             // VOICEVOX ENGINE が答えない
		input          CreateProjectInput
		wantVoice      string
		wantDefaults   [2]string // 保存した既定のテンプレートの ID（元の動画用・派生用）。空は選んでいない
		wantReason     string    // FolderError の理由
		wantFolderGone bool      // 失敗の後に作ったフォルダが残っていないこと
		wantScheduled  bool      // 消せなかったフォルダを後で消すフォルダに入れたこと
		wantErr        error
	}{
		{
			name:      "作業フォルダの下に ID のフォルダを作り、行を足して、ID と版 0 を返す",
			saved:     map[string]string{"projects_root": folderA},
			input:     CreateProjectInput{Name: "線形代数", Description: "行列"},
			wantVoice: "voicevox:3",
		},
		{
			name:  "種類ごとに保存済みのテンプレートを既定に選んで作れる",
			saved: map[string]string{"projects_root": folderA},
			input: CreateProjectInput{
				Name:                    "線形代数",
				DefaultRootTemplateID:   new(tpl.root.ID().String()),
				DefaultDeriveTemplateID: new(strings.ToUpper(tpl.derive.ID().String())),
			},
			wantVoice:    "voicevox:3",
			wantDefaults: [2]string{tpl.root.ID().String(), tpl.derive.ID().String()},
		},
		{
			name:         "元の動画用だけを既定に選んで作れる",
			saved:        map[string]string{"projects_root": folderA},
			input:        CreateProjectInput{Name: "線形代数", DefaultRootTemplateID: new(tpl.root.ID().String())},
			wantVoice:    "voicevox:3",
			wantDefaults: [2]string{tpl.root.ID().String(), ""},
		},
		{
			name:           "元の動画用に派生用のテンプレートを選ぶと ErrInvalidDefaultRootTemplateID を返し、フォルダも行も作らない",
			saved:          map[string]string{"projects_root": folderA},
			input:          CreateProjectInput{Name: "線形代数", DefaultRootTemplateID: new(tpl.derive.ID().String())},
			wantErr:        project.ErrInvalidDefaultRootTemplateID,
			wantFolderGone: true,
		},
		{
			name:  "派生用に下書きを選ぶと ErrInvalidDefaultDeriveTemplateID を返す",
			saved: map[string]string{"projects_root": folderA},
			input: CreateProjectInput{
				Name:                    "線形代数",
				DefaultDeriveTemplateID: new(tpl.draftDerive.ID().String()),
			},
			wantErr:        project.ErrInvalidDefaultDeriveTemplateID,
			wantFolderGone: true,
		},
		{
			name:           "無いテンプレートを選ぶと ErrInvalidDefaultRootTemplateID を返す",
			saved:          map[string]string{"projects_root": folderA},
			input:          CreateProjectInput{Name: "線形代数", DefaultRootTemplateID: new(template.NewID().String())},
			wantErr:        project.ErrInvalidDefaultRootTemplateID,
			wantFolderGone: true,
		},
		{
			name:           "テンプレートの ID が UUID の形でなければ ErrInvalidDefaultDeriveTemplateID を返す",
			saved:          map[string]string{"projects_root": folderA},
			input:          CreateProjectInput{Name: "線形代数", DefaultDeriveTemplateID: new("x")},
			wantErr:        project.ErrInvalidDefaultDeriveTemplateID,
			wantFolderGone: true,
		},
		{
			name:    "名前とテンプレートの両方が正しくなければ、設計書の検査順のとおり ErrInvalidName を先に返す",
			saved:   map[string]string{"projects_root": folderA},
			input:   CreateProjectInput{Name: " ", DefaultRootTemplateID: new("x")},
			wantErr: project.ErrInvalidName,
		},
		{
			name:           "テンプレートを読めなければ、エラーを包んで返す",
			saved:          map[string]string{"projects_root": folderA},
			templatesErr:   errFake,
			input:          CreateProjectInput{Name: "線形代数", DefaultRootTemplateID: new(tpl.root.ID().String())},
			wantErr:        errFake,
			wantFolderGone: true,
		},
		{
			name:      "既定の声を保存してあれば、その声で作る",
			saved:     map[string]string{"projects_root": folderA, "default_voice": "omnivoice:my-voice"},
			input:     CreateProjectInput{Name: "線形代数"},
			wantVoice: "omnivoice:my-voice",
		},
		{
			name:      "保存した既定の声の形が違えば voicevox:3 で作る",
			saved:     map[string]string{"projects_root": folderA, "default_voice": "voicevox:a"},
			input:     CreateProjectInput{Name: "線形代数"},
			wantVoice: "voicevox:3",
		},
		{
			name:      "登録した声を選ぶと、その声で作る",
			saved:     map[string]string{"projects_root": folderA, "default_voice": "voicevox:3"},
			ttsVoices: []TTSVoice{{Name: "my-voice"}},
			input:     CreateProjectInput{Name: "線形代数", Voice: new("voxcpm2:my-voice")},
			wantVoice: "voxcpm2:my-voice",
		},
		{
			name:      "モデルの声は登録を確かめずに作る",
			saved:     map[string]string{"projects_root": folderA},
			ttsErr:    errFake,
			input:     CreateProjectInput{Name: "線形代数", Voice: new("omnivoice:")},
			wantVoice: "omnivoice:",
		},
		{
			name:      "VOICEVOX ENGINE にある話者を選ぶと、その声で作る",
			saved:     map[string]string{"projects_root": folderA},
			speakers:  []VoicevoxSpeaker{{ID: 8}},
			input:     CreateProjectInput{Name: "線形代数", Voice: new("voicevox:8")},
			wantVoice: "voicevox:8",
		},
		{
			name:      "local-tts が使えなければ、録音から作った声を形だけ確かめて作る",
			saved:     map[string]string{"projects_root": folderA},
			ttsErr:    errFake,
			input:     CreateProjectInput{Name: "線形代数", Voice: new("omnivoice:other")},
			wantVoice: "omnivoice:other",
		},
		{
			name:        "VOICEVOX ENGINE が答えなければ、話者を形だけ確かめて作る",
			saved:       map[string]string{"projects_root": folderA},
			voicevoxErr: errFake,
			input:       CreateProjectInput{Name: "線形代数", Voice: new("voicevox:99")},
			wantVoice:   "voicevox:99",
		},
		{
			name:           "登録していない声を選ぶと ErrInvalidVoice を返し、フォルダも行も作らない",
			saved:          map[string]string{"projects_root": folderA},
			ttsVoices:      []TTSVoice{{Name: "my-voice"}},
			input:          CreateProjectInput{Name: "線形代数", Voice: new("voxcpm2:other")},
			wantErr:        project.ErrInvalidVoice,
			wantFolderGone: true,
		},
		{
			name:           "VOICEVOX ENGINE に無い話者を選ぶと ErrInvalidVoice を返す",
			saved:          map[string]string{"projects_root": folderA},
			speakers:       []VoicevoxSpeaker{{ID: 8}},
			input:          CreateProjectInput{Name: "線形代数", Voice: new("voicevox:9")},
			wantErr:        project.ErrInvalidVoice,
			wantFolderGone: true,
		},
		{
			name:           "声の参照の形が違えば ErrInvalidVoice を返す",
			saved:          map[string]string{"projects_root": folderA},
			input:          CreateProjectInput{Name: "線形代数", Voice: new("s2:my-voice")},
			wantErr:        project.ErrInvalidVoice,
			wantFolderGone: true,
		},
		{
			name:  "テンプレートと声の両方が正しくなければ、設計書の検査順のとおりテンプレートの誤りを先に返す",
			saved: map[string]string{"projects_root": folderA},
			input: CreateProjectInput{
				Name:                  "線形代数",
				DefaultRootTemplateID: new("x"),
				Voice:                 new("s2:"),
			},
			wantErr:        project.ErrInvalidDefaultRootTemplateID,
			wantFolderGone: true,
		},
		{
			name:    "声と作業フォルダの両方が正しくなければ、声の誤りを先に返す",
			saved:   map[string]string{},
			input:   CreateProjectInput{Name: "線形代数", Voice: new("voicevox:")},
			wantErr: project.ErrInvalidVoice,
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
			name:          "行を足せず、フォルダも消せなければ、両方のエラーを返し、フォルダを後で消すフォルダに入れる",
			saved:         map[string]string{"projects_root": folderA},
			repoErr:       errFake,
			removeErr:     errRemove,
			input:         CreateProjectInput{Name: "線形代数"},
			wantScheduled: true,
			wantErr:       errRemove,
		},
		{
			name:      "行を足せず、フォルダに中身があって消せなければ、両方のエラーを返し、後で消すフォルダには入れない",
			saved:     map[string]string{"projects_root": folderA},
			repoErr:   errFake,
			removeErr: fmt.Errorf("remove folder: %w", &fs.PathError{Op: "remove", Path: "/x/y", Err: errNotEmpty}),
			input:     CreateProjectInput{Name: "線形代数"},
			wantErr:   errNotEmpty,
		},
		{
			name:        "後で消すフォルダにも入れられなければ、その失敗も返す",
			saved:       map[string]string{"projects_root": folderA},
			repoErr:     errFake,
			removeErr:   errRemove,
			scheduleErr: errSchedule,
			input:       CreateProjectInput{Name: "線形代数"},
			wantErr:     errSchedule,
		},
		{
			name:        "設定を読めなければ、エラーを包んで返す",
			saved:       map[string]string{},
			settingsErr: errFake,
			input:       CreateProjectInput{Name: "線形代数"},
			wantErr:     errFake,
		},
		{
			name:           "トランザクションを確定できなければ、作ったフォルダを消し、エラーを返す",
			saved:          map[string]string{"projects_root": folderA},
			commitErr:      errFake,
			input:          CreateProjectInput{Name: "線形代数", DefaultRootTemplateID: new(tpl.root.ID().String())},
			wantFolderGone: true,
			wantErr:        errFake,
		},
		{
			name:          "確定できず、フォルダも消せなければ、トランザクションの外で後で消すフォルダに入れる",
			saved:         map[string]string{"projects_root": folderA},
			commitErr:     errFake,
			removeErr:     errRemove,
			input:         CreateProjectInput{Name: "線形代数"},
			wantScheduled: true,
			wantErr:       errRemove,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings := &fakeAppSettingRepository{settings: tt.saved, err: tt.settingsErr}
			folders := &fakeFolderClient{createErr: tt.createErr, removeErr: tt.removeErr}
			projects := &fakeProjectRepository{err: tt.repoErr}
			deletions := &fakeFolderDeletionRepository{createErr: tt.scheduleErr}
			templates := &fakeTemplateRepository{templates: tpl.all(), err: tt.templatesErr}
			uc := NewProjectUsecase(
				ProjectRecords{
					Projects:        projects,
					Templates:       templates,
					Settings:        settings,
					FolderDeletions: deletions,
				},
				ProjectClients{
					Folders:  folders,
					TTS:      &fakeLocalTTSClient{status: &LocalTTSStatus{Voices: tt.ttsVoices}, err: tt.ttsErr},
					Voicevox: &fakeVoicevoxClient{speakers: tt.speakers, err: tt.voicevoxErr},
				},
				recordingTxManager{commitErr: tt.commitErr},
			)
			uc.now = func() time.Time { return now }

			got, err := uc.Create(t.Context(), tt.input)
			if !matchCreateErr(err, tt.wantErr, tt.wantReason) {
				t.Fatalf("Create() error = %v, wantErr %v (reason %q)", err, tt.wantErr, tt.wantReason)
			}

			checkCreateTx(t, templates, projects, deletions)

			if tt.wantFolderGone && len(folders.created) != 0 {
				t.Errorf("作ったフォルダが残った: %v", folders.created)
			}

			checkScheduled(t, deletions, folders.created, tt.wantScheduled, now)

			// 確定の失敗は記録が取り消すので、フェイクに残った行は見ない
			if tt.wantErr != nil {
				checkNoProject(t, projects, tt.commitErr != nil)

				return
			}

			checkCreatedProject(t, got, projects, folders, createdWant{voice: tt.wantVoice, defaults: tt.wantDefaults})
		})
	}
}

func TestProjectUsecase_Open(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(48 * time.Hour)
	p := reconstructProject(project.NewID(), "線形代数", base, base)

	tests := []struct {
		name      string
		projectID string
		repoErr   error
		want      map[project.ID]time.Time
		wantErr   error
	}{
		{
			name:      "最後に開いた時刻を中核の時計で書く",
			projectID: p.ID().String(),
			want:      map[project.ID]time.Time{p.ID(): now},
		},
		{name: "ID の形が違えば書かずに ErrInvalidProjectID", projectID: "x", wantErr: project.ErrInvalidProjectID},
		{name: "プロジェクトが無ければ ErrNotFound", projectID: project.NewID().String(), wantErr: project.ErrNotFound},
		{name: "書けなければエラーを包んで返す", projectID: p.ID().String(), repoErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projects := &fakeProjectRepository{projects: []*project.Project{p}, err: tt.repoErr}
			uc := NewProjectUsecase(
				ProjectRecords{Projects: projects}, ProjectClients{Folders: &fakeFolderClient{}}, fakeTxManager{},
			)
			uc.now = func() time.Time { return now }

			err := uc.Open(t.Context(), OpenProjectInput{ProjectID: tt.projectID})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Open() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !maps.Equal(projects.opened, tt.want) {
				t.Errorf("書いた時刻 = %v, want %v", projects.opened, tt.want)
			}

			if projects.updated != 0 {
				t.Errorf("Update の回数 = %d, want 0（開くだけでは版を上げない）", projects.updated)
			}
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
			uc := NewProjectUsecase(
				ProjectRecords{
					Projects:        projects,
					Templates:       &fakeTemplateRepository{},
					Settings:        &fakeAppSettingRepository{},
					FolderDeletions: &fakeFolderDeletionRepository{},
				},
				ProjectClients{Folders: &fakeFolderClient{}},
				fakeTxManager{},
			)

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
	tpl := newTemplateFixtures(base)

	tests := []struct {
		name         string
		repoErr      error
		updateErr    error
		templatesErr error
		input        UpdateProjectInput
		want         ProjectOutput
		wantErr      error
	}{
		{
			name:  "版が合えば名前と説明を直して保存し、進んだ版を返す",
			input: UpdateProjectInput{ProjectID: id.String(), Name: " 微分積分 ", Description: "極限", ExpectedRevision: 2},
			want: ProjectOutput{
				ID: id.String(), Name: "微分積分", Description: "極限", Revision: 3, CreatedAt: base, OpenedAt: base,
			},
		},
		{
			name: "既定のテンプレートを選び直すと、元の動画用を外して派生用を選べる",
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "線形代数", DefaultDeriveTemplateID: new(tpl.derive.ID().String()),
				ExpectedRevision: 2,
			},
			want: ProjectOutput{
				ID: id.String(), Name: "線形代数", DefaultDeriveTemplateID: tpl.derive.ID().String(),
				Revision: 3, CreatedAt: base, OpenedAt: base,
			},
		},
		{
			name: "既定のテンプレートをそのまま送れば、そのまま残る",
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "線形代数", DefaultRootTemplateID: new(tpl.root.ID().String()),
				ExpectedRevision: 2,
			},
			want: ProjectOutput{
				ID: id.String(), Name: "線形代数", DefaultRootTemplateID: tpl.root.ID().String(),
				Revision: 3, CreatedAt: base, OpenedAt: base,
			},
		},
		{
			name: "派生用に元の動画用のテンプレートを選ぶと ErrInvalidDefaultDeriveTemplateID を返し、保存しない",
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "線形代数", DefaultDeriveTemplateID: new(tpl.root.ID().String()),
				ExpectedRevision: 2,
			},
			wantErr: project.ErrInvalidDefaultDeriveTemplateID,
		},
		{
			name: "元の動画用に下書きを選ぶと ErrInvalidDefaultRootTemplateID を返す",
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "線形代数", DefaultRootTemplateID: new(tpl.draftRoot.ID().String()),
				ExpectedRevision: 2,
			},
			wantErr: project.ErrInvalidDefaultRootTemplateID,
		},
		{
			name: "版が古くても既定のテンプレートが選べないものなら、設計書の検査順のとおりその誤りを先に返す",
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "線形代数", DefaultRootTemplateID: new(template.NewID().String()),
				ExpectedRevision: 1,
			},
			wantErr: project.ErrInvalidDefaultRootTemplateID,
		},
		{
			name:         "テンプレートを読めなければエラーを包んで返す",
			templatesErr: errFake,
			input: UpdateProjectInput{
				ProjectID: id.String(), Name: "線形代数", DefaultRootTemplateID: new(tpl.root.ID().String()),
				ExpectedRevision: 2,
			},
			wantErr: errFake,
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
				projects: []*project.Project{
					withDefaultRoot(reconstructProject(id, "線形代数", base, base), tpl.root.ID()),
				},
				err:       tt.repoErr,
				updateErr: tt.updateErr,
			}
			uc := NewProjectUsecase(
				ProjectRecords{
					Projects:        projects,
					Templates:       &fakeTemplateRepository{templates: tpl.all(), err: tt.templatesErr},
					Settings:        &fakeAppSettingRepository{},
					FolderDeletions: &fakeFolderDeletionRepository{},
				},
				ProjectClients{Folders: &fakeFolderClient{}},
				fakeTxManager{},
			)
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

func TestProjectUsecase_PreviewDelete(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	id := project.NewID()

	tests := []struct {
		name      string
		repoErr   error
		videosErr error
		input     PreviewDeleteProjectInput
		want      PreviewDeleteProjectOutput
		wantErr   error
	}{
		{
			name:  "あるプロジェクトなら、削除していない元の動画と派生の本数を返す",
			input: PreviewDeleteProjectInput{ProjectID: id.String()},
			want:  PreviewDeleteProjectOutput{RootCount: 2, DerivedCount: 5},
		},
		{
			name:  "ID の大文字は小文字にそろえて探す",
			input: PreviewDeleteProjectInput{ProjectID: strings.ToUpper(id.String())},
			want:  PreviewDeleteProjectOutput{RootCount: 2, DerivedCount: 5},
		},
		{
			name:      "動画の本数を数えられなければエラーを包んで返す",
			videosErr: errFake,
			input:     PreviewDeleteProjectInput{ProjectID: id.String()},
			wantErr:   errFake,
		},
		{
			name:    "ID が UUID の形でなければ ErrInvalidProjectID を返す",
			input:   PreviewDeleteProjectInput{ProjectID: "x"},
			wantErr: project.ErrInvalidProjectID,
		},
		{
			name:    "無いプロジェクトなら ErrNotFound を返す",
			input:   PreviewDeleteProjectInput{ProjectID: project.NewID().String()},
			wantErr: project.ErrNotFound,
		},
		{
			name:    "記録を読めなければエラーを包んで返す",
			repoErr: errFake,
			input:   PreviewDeleteProjectInput{ProjectID: id.String()},
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projects := &fakeProjectRepository{
				projects: []*project.Project{reconstructProject(id, "線形代数", base, base)},
				err:      tt.repoErr,
			}
			folders := &fakeFolderClient{}
			deletions := &fakeFolderDeletionRepository{}
			uc := NewProjectUsecase(
				ProjectRecords{
					Projects:        projects,
					Templates:       &fakeTemplateRepository{},
					Settings:        &fakeAppSettingRepository{},
					FolderDeletions: deletions,
					Videos:          &fakeVideoRepository{roots: 2, derived: 5, err: tt.videosErr},
					Requests:        &fakeRequestRepository{},
				},
				ProjectClients{Folders: folders},
				fakeTxManager{},
			)

			got, err := uc.PreviewDelete(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("PreviewDelete() error = %v, wantErr %v", err, tt.wantErr)
			}

			if len(projects.projects) != 1 || len(folders.removedAll) != 0 || len(deletions.deletions) != 0 {
				t.Errorf("数えるだけなのに記録かフォルダを変えた: 行 %d, 消したフォルダ %v, 後で消す %d",
					len(projects.projects), folders.removedAll, len(deletions.deletions))
			}

			if tt.wantErr == nil && *got != tt.want {
				t.Errorf("PreviewDelete() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestProjectUsecase_Delete(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)
	id := project.NewID()
	folder := "/r/" + id.String()

	tests := []struct {
		name          string
		repoErr       error
		deleteErr     error
		scheduleErr   error
		removeAllErr  error
		requestStates []request.State // プロジェクトの依頼の状態
		requestsErr   error
		folderPath    string // 行の folder_path。空なら folder
		input         DeleteProjectInput
		wantRowGone   bool
		wantRemoved   []string // 中身ごと消したフォルダ
		wantScheduled int64    // 後で消すフォルダに残った行の、消せなかった回数。-1 は行が無いこと
		wantErr       error
	}{
		{
			name:          "行を消し、フォルダを中身ごと消して、後で消すフォルダの行も消す",
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantRowGone:   true,
			wantRemoved:   []string{folder},
			wantScheduled: -1,
		},
		{
			name:          "ID の大文字は小文字にそろえて探す",
			input:         DeleteProjectInput{ProjectID: strings.ToUpper(id.String())},
			wantRowGone:   true,
			wantRemoved:   []string{folder},
			wantScheduled: -1,
		},
		{
			name:          "フォルダを消せなくても成功を返し、後で消すフォルダの行を回数 1 で残す",
			removeAllErr:  errRemove,
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantRowGone:   true,
			wantScheduled: 1,
		},
		{
			name:          "完了・失敗・取り消し済みの依頼だけなら消せる",
			requestStates: []request.State{request.StateCanceled, request.StateDone, request.StateFailed},
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantRowGone:   true,
			wantRemoved:   []string{folder},
			wantScheduled: -1,
		},
		{
			name:          "待ちの依頼があれば 今の状態を持たない（空の）StateConflictError を返し、何も消さない",
			requestStates: []request.State{request.StateDone, request.StateWaiting},
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       &StateConflictError{},
		},
		{
			name:          "作成中の依頼があれば 今の状態を持たない（空の）StateConflictError を返し、何も消さない",
			requestStates: []request.State{request.StateRunning},
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       &StateConflictError{},
		},
		{
			name:          "取り消し中の依頼があれば 今の状態を持たない（空の）StateConflictError を返し、何も消さない",
			requestStates: []request.State{request.StateCanceling},
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       &StateConflictError{},
		},
		{
			name:          "依頼の状態を読めなければエラーを包んで返し、何も消さない",
			requestsErr:   errFake,
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       errFake,
		},
		{
			name:          "ID が UUID の形でなければ ErrInvalidProjectID を返し、何も消さない",
			input:         DeleteProjectInput{ProjectID: "x"},
			wantScheduled: -1,
			wantErr:       project.ErrInvalidProjectID,
		},
		{
			name:          "無いプロジェクトなら ErrNotFound を返し、何も消さない",
			input:         DeleteProjectInput{ProjectID: project.NewID().String()},
			wantScheduled: -1,
			wantErr:       project.ErrNotFound,
		},
		{
			name:          "記録を読めなければエラーを包んで返す",
			repoErr:       errFake,
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       errFake,
		},
		{
			name:          "行を消せなければエラーを包んで返し、フォルダを消さない",
			deleteErr:     errFake,
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       errFake,
		},
		{
			name:          "行の folder_path が作業フォルダそのものなら ErrInvalidPath を返し、行もフォルダも消さない",
			folderPath:    "/r",
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       folderdeletion.ErrInvalidPath,
		},
		{
			name:          "行の folder_path の名前が別のプロジェクトの ID なら ErrInvalidPath を返し、何も消さない",
			folderPath:    "/r/" + project.NewID().String(),
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       folderdeletion.ErrInvalidPath,
		},
		{
			name:          "行の folder_path が相対パスなら ErrInvalidPath を返し、何も消さない",
			folderPath:    "r/" + id.String(),
			input:         DeleteProjectInput{ProjectID: id.String()},
			wantScheduled: -1,
			wantErr:       folderdeletion.ErrInvalidPath,
		},
		{
			name:        "後で消すフォルダに入れられなければエラーを包んで返し、フォルダを消さない",
			scheduleErr: errSchedule,
			input:       DeleteProjectInput{ProjectID: id.String()},
			// fake のトランザクションは戻さないので、消した行は戻らない（本物は sqlite のテストで確かめる）
			wantRowGone:   true,
			wantScheduled: -1,
			wantErr:       errSchedule,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			saved := reconstructProject(id, "線形代数", base, base)
			if tt.folderPath != "" {
				saved = withFolderPath(saved, tt.folderPath)
			}

			projects := &fakeProjectRepository{
				projects:  []*project.Project{saved},
				err:       tt.repoErr,
				deleteErr: tt.deleteErr,
			}
			folders := &fakeFolderClient{removeAllErr: tt.removeAllErr}
			deletions := &fakeFolderDeletionRepository{createErr: tt.scheduleErr}
			uc := NewProjectUsecase(
				ProjectRecords{
					Projects:        projects,
					Templates:       &fakeTemplateRepository{},
					Settings:        &fakeAppSettingRepository{},
					FolderDeletions: deletions,
					Videos:          &fakeVideoRepository{},
					Requests:        &fakeRequestRepository{states: tt.requestStates, err: tt.requestsErr},
					Publications:    &fakePublicationRepository{},
				},
				ProjectClients{Folders: folders},
				fakeTxManager{},
			)
			uc.now = func() time.Time { return now }

			_, err := uc.Delete(t.Context(), tt.input)
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}

			if gone := len(projects.projects) == 0; gone != tt.wantRowGone {
				t.Errorf("行が消えた = %v, want %v", gone, tt.wantRowGone)
			}

			if !slices.Equal(folders.removedAll, tt.wantRemoved) {
				t.Errorf("中身ごと消したフォルダ = %v, want %v", folders.removedAll, tt.wantRemoved)
			}

			checkLeftDeletion(t, deletions, folder, tt.wantScheduled, now)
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

// checkUpdated は、記録の行が want の名前・既定のテンプレート・版と、最後に変えた時刻 now で1回だけ保存されたことを確かめる。
func checkUpdated(t *testing.T, projects *fakeProjectRepository, want ProjectOutput, now time.Time) {
	t.Helper()

	saved := projects.projects[0]
	if projects.updated != 1 || saved.Name() != want.Name || saved.Revision() != want.Revision ||
		!saved.UpdatedAt().Equal(now) {
		t.Errorf("保存した値 = (%q, %d, %v, %d 回), want (%q, %d, %v, 1 回)",
			saved.Name(), saved.Revision(), saved.UpdatedAt(), projects.updated, want.Name, want.Revision, now)
	}

	d := saved.DefaultTemplates()
	if d.Root().String() != want.DefaultRootTemplateID || d.Derive().String() != want.DefaultDeriveTemplateID {
		t.Errorf("保存した既定のテンプレート = (%q, %q), want (%q, %q)",
			d.Root(), d.Derive(), want.DefaultRootTemplateID, want.DefaultDeriveTemplateID)
	}
}

// templateFixtures は、既定のテンプレートを選ぶテストで使う、種類と状態の違うテンプレート。
type templateFixtures struct {
	root, derive, draftRoot, draftDerive *template.Template
}

func newTemplateFixtures(at time.Time) templateFixtures {
	saved := func(kind template.Kind) *template.Template {
		return template.Reconstruct(template.Record{
			ID: template.NewID(), Kind: kind, Name: "保存済み", Body: "本文",
			State: template.StateSaved, Revision: 1, CreatedAt: at, UpdatedAt: at,
		})
	}

	return templateFixtures{
		root:        saved(template.KindRoot),
		derive:      saved(template.KindDerive),
		draftRoot:   template.New(template.KindRoot, at),
		draftDerive: template.New(template.KindDerive, at),
	}
}

func (f templateFixtures) all() []*template.Template {
	return []*template.Template{f.root, f.derive, f.draftRoot, f.draftDerive}
}

// withDefaultRoot は、p の元の動画用の既定のテンプレートだけを rootID に変えた写しを作る。
func withDefaultRoot(p *project.Project, rootID template.ID) *project.Project {
	return project.Reconstruct(project.Record{
		ID:                    p.ID(),
		Name:                  p.Name(),
		Description:           p.Description(),
		FolderPath:            p.FolderPath(),
		DefaultRootTemplateID: rootID,
		Voice:                 p.Voice(),
		Revision:              p.Revision(),
		CreatedAt:             p.CreatedAt(),
		UpdatedAt:             p.UpdatedAt(),
		OpenedAt:              p.OpenedAt(),
	})
}

// errRemove は、フォルダを消せなかった失敗。errSchedule は、後で消すフォルダに入れられなかった失敗。
// errNotEmpty は、中身があってフォルダを消せなかった失敗（OS の ENOTEMPTY と同じく fs.ErrExist に当たる）。
var (
	errRemove   = errors.New("fake remove failure")
	errSchedule = errors.New("fake schedule failure")
	errNotEmpty = fmt.Errorf("directory not empty: %w", fs.ErrExist)
)

// checkScheduled は、want なら作ったフォルダ（created の1つ）を時刻 now で後で消すフォルダに入れたこと、
// そうでなければ何も入れていないことを確かめる。
func checkScheduled(
	t *testing.T, deletions *fakeFolderDeletionRepository, created []string, want bool, now time.Time,
) {
	t.Helper()

	if !want {
		if len(deletions.deletions) != 0 {
			t.Errorf("後で消すフォルダに入れた: %d", len(deletions.deletions))
		}

		return
	}

	if len(deletions.deletions) != 1 || len(created) != 1 {
		t.Fatalf("後で消すフォルダ = %d, 作ったフォルダ = %v, want 1 と 1", len(deletions.deletions), created)
	}

	d := deletions.deletions[0]
	if d.Path() != created[0] || !d.CreatedAt().Equal(now) || d.Attempts() != 0 {
		t.Errorf("後で消すフォルダ = (%q, %v, %d), want (%q, %v, 0)", d.Path(), d.CreatedAt(), d.Attempts(), created[0], now)
	}
}

// checkCreateTx は、既定のテンプレートの確かめと行の追加を1つのトランザクションの中で行い、
// 後で消すフォルダの行はその外で足したことを確かめる。
func checkCreateTx(
	t *testing.T,
	templates *fakeTemplateRepository,
	projects *fakeProjectRepository,
	deletions *fakeFolderDeletionRepository,
) {
	t.Helper()

	if templates.foundOutsideTx != 0 || projects.createdOutsideTx != 0 || deletions.createdInTx != 0 {
		t.Errorf(
			"トランザクションの外で読んだテンプレート = %d, 外で足した行 = %d, 中で足した後で消すフォルダ = %d, want 0",
			templates.foundOutsideTx, projects.createdOutsideTx, deletions.createdInTx,
		)
	}
}

// checkNoProject は、失敗したときに行を足していないことを確かめる。rolledBack なら、記録が取り消すので見ない。
func checkNoProject(t *testing.T, projects *fakeProjectRepository, rolledBack bool) {
	t.Helper()

	if !rolledBack && len(projects.projects) != 0 {
		t.Errorf("失敗したのに行を足した: %d", len(projects.projects))
	}
}

// matchCreateErr は、err が want に合うかを返す。want が errAnyFolder なら、reason の FolderError であれば合う。
func matchCreateErr(err, want error, reason string) bool {
	if errors.Is(want, errAnyFolder) {
		folder, ok := errors.AsType[*FolderError](err)
		return ok && folder.Reason == reason
	}

	return errors.Is(err, want)
}

// checkCreatedProject は、返した Output と、足した行と、作ったフォルダが合っているかを確かめる。
// createdWant は、作ったプロジェクトに期待する声と既定のテンプレートの ID（元の動画用・派生用。空は選んでいない）。
type createdWant struct {
	voice    string
	defaults [2]string
}

func checkCreatedProject(
	t *testing.T, got *ProjectOutput, projects *fakeProjectRepository, folders *fakeFolderClient, want createdWant,
) {
	t.Helper()

	if len(projects.projects) != 1 {
		t.Fatalf("足した行の数 = %d, want 1", len(projects.projects))
	}

	p := projects.projects[0]

	wantOut := ProjectOutput{
		ID:                      p.ID().String(),
		Name:                    p.Name(),
		Description:             p.Description(),
		DefaultRootTemplateID:   want.defaults[0],
		DefaultDeriveTemplateID: want.defaults[1],
		CreatedAt:               p.CreatedAt(),
		OpenedAt:                p.OpenedAt(),
	}
	if *got != wantOut {
		t.Errorf("Create() = %+v, want %+v", *got, wantOut)
	}

	if d := p.DefaultTemplates(); d.Root().String() != want.defaults[0] || d.Derive().String() != want.defaults[1] {
		t.Errorf("保存した既定のテンプレート = (%q, %q), want %q", d.Root(), d.Derive(), want.defaults)
	}

	wantFolder := filepath.Join(folderA, p.ID().String())
	if p.FolderPath() != wantFolder || !slices.Equal(folders.created, []string{wantFolder}) {
		t.Errorf("フォルダ = %q（作った %v）, want %q", p.FolderPath(), folders.created, wantFolder)
	}

	if p.Voice() != want.voice {
		t.Errorf("Voice() = %q, want %q", p.Voice(), want.voice)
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

// withFolderPath は、p の folder_path だけを path に変えた写しを作る（壊れた行を表すため）。
func withFolderPath(p *project.Project, path string) *project.Project {
	return project.Reconstruct(project.Record{
		ID:         p.ID(),
		Name:       p.Name(),
		FolderPath: path,
		Voice:      p.Voice(),
		Revision:   p.Revision(),
		CreatedAt:  p.CreatedAt(),
		UpdatedAt:  p.UpdatedAt(),
		OpenedAt:   p.OpenedAt(),
	})
}

// checkLeftDeletion は、want が -1 なら後で消すフォルダに行が無いこと、
// そうでなければ path の行が時刻 now と消せなかった回数 want で1つだけ残ったことを確かめる。
func checkLeftDeletion(t *testing.T, deletions *fakeFolderDeletionRepository, path string, want int64, now time.Time) {
	t.Helper()

	if want < 0 {
		if len(deletions.deletions) != 0 {
			t.Errorf("後で消すフォルダの行が残った: %d", len(deletions.deletions))
		}

		return
	}

	if len(deletions.deletions) != 1 {
		t.Fatalf("後で消すフォルダの行 = %d, want 1", len(deletions.deletions))
	}

	d := deletions.deletions[0]
	if d.Path() != path || !d.CreatedAt().Equal(now) || d.Attempts() != want {
		t.Errorf("後で消すフォルダ = (%q, %v, %d), want (%q, %v, %d)", d.Path(), d.CreatedAt(), d.Attempts(), path, now, want)
	}
}
