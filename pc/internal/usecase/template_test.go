package usecase

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
)

// rootBody は、元の動画用の必ず入れる項目がそろった指示文。
const rootBody = "{動画の題}について{解説する内容}を話す"

func TestTemplateUsecase_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		repoErr error
		input   CreateTemplateInput
		want    TemplateOutput
		wantErr error
	}{
		{
			name:  "元の動画用の空の下書きを作って保存する",
			input: CreateTemplateInput{Kind: "root"},
			want:  TemplateOutput{Kind: "root", State: "draft", UpdatedAt: now},
		},
		{
			name:  "派生用の空の下書きを作って保存する",
			input: CreateTemplateInput{Kind: "derive"},
			want:  TemplateOutput{Kind: "derive", State: "draft", UpdatedAt: now},
		},
		{
			name:    "種類が root・derive でなければ ErrInvalidKind",
			input:   CreateTemplateInput{Kind: "x"},
			wantErr: template.ErrInvalidKind,
		},
		{
			name:    "保存できなければエラーを包んで返す",
			repoErr: errFake,
			input:   CreateTemplateInput{Kind: "root"},
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			templates := &fakeTemplateRepository{err: tt.repoErr}
			uc := NewTemplateUsecase(templates, &fakeProjectRepository{}, fakeTxManager{})
			uc.now = func() time.Time { return now }

			got, err := uc.Create(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkTemplateCount(t, templates, 0)

				return
			}

			want := tt.want
			want.ID = got.ID

			if *got != want {
				t.Errorf("Create() = %+v, want %+v", *got, want)
			}

			checkTemplateCount(t, templates, 1)
		})
	}
}

func TestTemplateUsecase_Update(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)
	id := template.NewID()

	tests := []struct {
		name      string
		state     template.State
		repoErr   error
		updateErr error
		input     UpdateTemplateInput
		want      TemplateOutput
		wantErr   error
		wantNames []string
	}{
		{
			name:  "下書きの版が合い、差し込む項目がそろえば保存済みにし、進んだ版を返す",
			state: template.StateDraft,
			input: UpdateTemplateInput{TemplateID: id.String(), Name: " 入門 ", Body: rootBody, ExpectedRevision: 1},
			want: TemplateOutput{
				ID:        id.String(),
				Kind:      "root",
				Name:      "入門",
				Body:      rootBody,
				State:     "saved",
				Revision:  2,
				UpdatedAt: now,
			},
		},
		{
			name:  "保存済みを直しても保存済みのまま",
			state: template.StateSaved,
			input: UpdateTemplateInput{TemplateID: id.String(), Name: "入門", Body: rootBody, ExpectedRevision: 1},
			want: TemplateOutput{
				ID:        id.String(),
				Kind:      "root",
				Name:      "入門",
				Body:      rootBody,
				State:     "saved",
				Revision:  2,
				UpdatedAt: now,
			},
		},
		{
			name:  "ID の大文字は小文字にそろえて探す",
			state: template.StateDraft,
			input: UpdateTemplateInput{
				TemplateID: strings.ToUpper(id.String()), Name: "入門", Body: rootBody, ExpectedRevision: 1,
			},
			want: TemplateOutput{
				ID:        id.String(),
				Kind:      "root",
				Name:      "入門",
				Body:      rootBody,
				State:     "saved",
				Revision:  2,
				UpdatedAt: now,
			},
		},
		{
			name:      "必ず入れる項目が足りなければ ErrMissingPlaceholder と名前を返し、保存しない",
			state:     template.StateDraft,
			input:     UpdateTemplateInput{TemplateID: id.String(), Name: "入門", Body: "{動画の題}", ExpectedRevision: 1},
			wantErr:   template.ErrMissingPlaceholder,
			wantNames: []string{"解説する内容"},
		},
		{
			name:  "差し込めない名前があれば ErrUnknownPlaceholder と名前を返し、保存しない",
			state: template.StateSaved,
			input: UpdateTemplateInput{
				TemplateID: id.String(), Name: "入門", Body: rootBody + "{用語}", ExpectedRevision: 1,
			},
			wantErr:   template.ErrUnknownPlaceholder,
			wantNames: []string{"用語"},
		},
		{
			name:    "版が古くて差し込む項目も足りなければ、設計書の検査順のとおり ErrRevisionConflict を先に返す",
			state:   template.StateDraft,
			input:   UpdateTemplateInput{TemplateID: id.String(), Name: "入門", Body: "", ExpectedRevision: 0},
			wantErr: ErrRevisionConflict,
		},
		{
			name:    "無いテンプレートでも名前が空なら、記録を読む前に ErrInvalidName を返す",
			repoErr: template.ErrNotFound,
			input:   UpdateTemplateInput{TemplateID: id.String(), Name: " ", Body: rootBody, ExpectedRevision: 1},
			wantErr: template.ErrInvalidName,
		},
		{
			name:  "指示文が4001文字なら ErrInvalidBody を返す",
			state: template.StateDraft,
			input: UpdateTemplateInput{
				TemplateID:       id.String(),
				Name:             "入門",
				Body:             strings.Repeat("あ", 4001),
				ExpectedRevision: 1,
			},
			wantErr: template.ErrInvalidBody,
		},
		{
			name: "無いテンプレートなら ErrNotFound を返す",
			input: UpdateTemplateInput{
				TemplateID:       template.NewID().String(),
				Name:             "入門",
				Body:             rootBody,
				ExpectedRevision: 1,
			},
			wantErr: template.ErrNotFound,
		},
		{
			name:    "ID が UUID の形でなければ ErrInvalidTemplateID を返す",
			input:   UpdateTemplateInput{TemplateID: "x", Name: "入門", Body: rootBody, ExpectedRevision: 1},
			wantErr: template.ErrInvalidTemplateID,
		},
		{
			name:      "保存のときに別の変更が先に入っていたら ErrRevisionConflict を返す",
			state:     template.StateDraft,
			updateErr: ErrRevisionConflict,
			input:     UpdateTemplateInput{TemplateID: id.String(), Name: "入門", Body: rootBody, ExpectedRevision: 1},
			wantErr:   ErrRevisionConflict,
		},
		{
			name:    "記録を読めなければエラーを包んで返す",
			repoErr: errFake,
			input:   UpdateTemplateInput{TemplateID: id.String(), Name: "入門", Body: rootBody, ExpectedRevision: 1},
			wantErr: errFake,
		},
		{
			name:      "保存できなければエラーを包んで返す",
			state:     template.StateDraft,
			updateErr: errFake,
			input:     UpdateTemplateInput{TemplateID: id.String(), Name: "入門", Body: rootBody, ExpectedRevision: 1},
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			templates := &fakeTemplateRepository{
				templates: []*template.Template{reconstructTemplate(id, tt.state, base)},
				err:       tt.repoErr,
				updateErr: tt.updateErr,
			}
			uc := NewTemplateUsecase(templates, &fakeProjectRepository{}, fakeTxManager{})
			uc.now = func() time.Time { return now }

			got, err := uc.Update(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkTemplatePlaceholderNames(t, err, tt.wantNames)
				checkTemplateNotUpdated(t, templates)

				return
			}

			if *got != tt.want {
				t.Errorf("Update() = %+v, want %+v", *got, tt.want)
			}

			checkTemplateUpdated(t, templates, tt.input.Body, now)
		})
	}
}

func TestTemplateUsecase_UpdateDraft(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)
	id := template.NewID()

	tests := []struct {
		name    string
		state   template.State
		repoErr error
		input   UpdateDraftTemplateInput
		want    TemplateOutput
		wantErr error
	}{
		{
			name:  "下書きは差し込む項目がそろわなくても保存でき、下書きのまま進んだ版を返す",
			state: template.StateDraft,
			input: UpdateDraftTemplateInput{TemplateID: id.String(), Name: "途中", Body: "{用語x}", ExpectedRevision: 1},
			want: TemplateOutput{
				ID:        id.String(),
				Kind:      "root",
				Name:      "途中",
				Body:      "{用語x}",
				State:     "draft",
				Revision:  2,
				UpdatedAt: now,
			},
		},
		{
			name:    "保存済みには、今の状態 saved を付けた StateConflictError を返し、保存しない",
			state:   template.StateSaved,
			input:   UpdateDraftTemplateInput{TemplateID: id.String(), Name: "途中", Body: rootBody, ExpectedRevision: 1},
			wantErr: &StateConflictError{CurrentState: "saved"},
		},
		{
			name:    "版が古ければ ErrRevisionConflict を返す",
			state:   template.StateDraft,
			input:   UpdateDraftTemplateInput{TemplateID: id.String(), Name: "途中", ExpectedRevision: 2},
			wantErr: ErrRevisionConflict,
		},
		{
			name:  "説明が1001文字なら ErrInvalidDescription を返す",
			state: template.StateDraft,
			input: UpdateDraftTemplateInput{
				TemplateID:       id.String(),
				Name:             "途中",
				Description:      strings.Repeat("あ", 1001),
				ExpectedRevision: 1,
			},
			wantErr: template.ErrInvalidDescription,
		},
		{
			name:  "長さが101文字なら ErrInvalidLengthLabel を返す",
			state: template.StateDraft,
			input: UpdateDraftTemplateInput{
				TemplateID:       id.String(),
				Name:             "途中",
				LengthLabel:      strings.Repeat("あ", 101),
				ExpectedRevision: 1,
			},
			wantErr: template.ErrInvalidLengthLabel,
		},
		{
			name:    "記録を読めなければエラーを包んで返す",
			repoErr: errFake,
			input:   UpdateDraftTemplateInput{TemplateID: id.String(), Name: "途中", ExpectedRevision: 1},
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			templates := &fakeTemplateRepository{
				templates: []*template.Template{reconstructTemplate(id, tt.state, base)},
				err:       tt.repoErr,
			}
			uc := NewTemplateUsecase(templates, &fakeProjectRepository{}, fakeTxManager{})
			uc.now = func() time.Time { return now }

			got, err := uc.UpdateDraft(t.Context(), tt.input)
			if !sameError(err, tt.wantErr) {
				t.Fatalf("UpdateDraft() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkTemplateNotUpdated(t, templates)

				return
			}

			if *got != tt.want {
				t.Errorf("UpdateDraft() = %+v, want %+v", *got, tt.want)
			}

			checkTemplateUpdated(t, templates, tt.input.Body, now)
		})
	}
}

func TestTemplateUsecase_Duplicate(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)
	id := template.NewID()

	tests := []struct {
		name      string
		state     template.State
		repoErr   error
		createErr error
		id        string
		want      TemplateOutput
		wantErr   error
	}{
		{
			name:  "保存済みから、種類と中身を写した下書きを版0で作る",
			state: template.StateSaved,
			id:    id.String(),
			want: TemplateOutput{
				Kind: "root", Name: "前の名前のコピー", Description: "前の説明", LengthLabel: "3分", Body: "前の本文",
				State: "draft", Revision: 0, UpdatedAt: now,
			},
		},
		{
			name:  "下書きからも写した下書きを作る",
			state: template.StateDraft,
			id:    id.String(),
			want: TemplateOutput{
				Kind: "root", Name: "前の名前のコピー", Description: "前の説明", LengthLabel: "3分", Body: "前の本文",
				State: "draft", Revision: 0, UpdatedAt: now,
			},
		},
		{
			name:  "大文字の ID もそろえて探す",
			state: template.StateSaved,
			id:    strings.ToUpper(id.String()),
			want: TemplateOutput{
				Kind:        "root",
				Name:        "前の名前のコピー",
				Description: "前の説明",
				LengthLabel: "3分",
				Body:        "前の本文",
				State:       "draft",
				UpdatedAt:   now,
			},
		},
		{
			name:    "ID が UUID の形でなければ ErrInvalidTemplateID",
			state:   template.StateSaved,
			id:      "x",
			wantErr: template.ErrInvalidTemplateID,
		},
		{
			name:    "無い ID なら ErrNotFound",
			state:   template.StateSaved,
			id:      template.NewID().String(),
			wantErr: template.ErrNotFound,
		},
		{name: "記録を読めなければエラーを包んで返す", state: template.StateSaved, repoErr: errFake, id: id.String(), wantErr: errFake},
		{name: "保存できなければエラーを包んで返す", state: template.StateSaved, createErr: errFake, id: id.String(), wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := reconstructTemplate(id, tt.state, base)
			before := newTemplateOutput(src)
			templates := &fakeTemplateRepository{
				templates: []*template.Template{src},
				err:       tt.repoErr,
				createErr: tt.createErr,
			}
			uc := NewTemplateUsecase(templates, &fakeProjectRepository{}, fakeTxManager{})
			uc.now = func() time.Time { return now }

			got, err := uc.Duplicate(t.Context(), DuplicateTemplateInput{TemplateID: tt.id})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Duplicate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkTemplateCount(t, templates, 1)

				return
			}

			want := tt.want
			want.ID = got.ID

			if *got != want || got.ID == id.String() {
				t.Errorf("Duplicate() = %+v, want %+v（元と違う ID）", *got, want)
			}

			checkTemplateCount(t, templates, 2)

			if newTemplateOutput(templates.templates[0]) != before {
				t.Errorf("元が変わった: %+v", newTemplateOutput(templates.templates[0]))
			}
		})
	}
}

func TestTemplateUsecase_List(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	draft := reconstructTemplate(template.NewID(), template.StateDraft, base)
	saved := reconstructTemplate(template.NewID(), template.StateSaved, base)
	savedOut := TemplateOutput{
		ID: saved.ID().String(), Kind: "root", Name: "前の名前", Description: "前の説明", LengthLabel: "3分",
		Body: "前の本文", State: "saved", Revision: 1, UpdatedAt: base,
	}
	draftOut := TemplateOutput{
		ID: draft.ID().String(), Kind: "root", Name: "前の名前", Description: "前の説明", LengthLabel: "3分",
		Body: "前の本文", State: "draft", Revision: 1, UpdatedAt: base,
	}

	tests := []struct {
		name      string
		saved     []*template.Template
		usages    []TemplateUsage
		repoErr   error
		usagesErr error
		want      []TemplateListItemOutput
		wantErr   error
	}{
		{name: "1つも無ければ空", want: []TemplateListItemOutput{}},
		{
			name:  "記録の順のまま、下書きと保存済みの両方を、直す欄の中身と版とともに返す",
			saved: []*template.Template{saved, draft},
			want:  []TemplateListItemOutput{{TemplateOutput: savedOut}, {TemplateOutput: draftOut}},
		},
		{
			name:  "既定か・使った回数を、ID の合うテンプレートに付ける",
			saved: []*template.Template{saved, draft},
			usages: []TemplateUsage{
				{TemplateID: draft.ID()},
				{TemplateID: saved.ID(), IsDefault: true, UseCount: 9},
			},
			want: []TemplateListItemOutput{
				{TemplateOutput: savedOut, IsDefault: true, UseCount: 9},
				{TemplateOutput: draftOut},
			},
		},
		{
			name:   "使い方の記録に無いテンプレートは、既定でなく0回とする",
			saved:  []*template.Template{saved, draft},
			usages: []TemplateUsage{{TemplateID: saved.ID(), UseCount: 2}},
			want: []TemplateListItemOutput{
				{TemplateOutput: savedOut, UseCount: 2},
				{TemplateOutput: draftOut},
			},
		},
		{name: "記録を読めなければエラーを包んで返す", repoErr: errFake, wantErr: errFake},
		{
			name:      "既定か・使った回数を読めなければエラーを包んで返す",
			saved:     []*template.Template{saved},
			usagesErr: errFake,
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewTemplateUsecase(
				&fakeTemplateRepository{
					templates: tt.saved, err: tt.repoErr, usages: tt.usages, usagesErr: tt.usagesErr,
				},
				&fakeProjectRepository{},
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

func TestTemplateUsecase_Delete(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	id := template.NewID()
	other := template.NewID()

	tests := []struct {
		name             string
		state            template.State
		defaultNames     map[template.ID][]string
		projectsErr      error
		repoErr          error
		deleteErr        error
		id               string
		wantProjectNames []string
		wantErr          error
	}{
		{name: "保存済みを消す", state: template.StateSaved, id: id.String()},
		{name: "下書きも消す", state: template.StateDraft, id: id.String()},
		{name: "大文字の ID もそろえて探す", state: template.StateSaved, id: strings.ToUpper(id.String())},
		{
			name:         "別のテンプレートが既定でも消す",
			state:        template.StateSaved,
			defaultNames: map[template.ID][]string{other: {"量子力学"}},
			id:           id.String(),
		},
		{
			name:             "どれかのプロジェクトの既定なら消さずに、その名前を付けて返す",
			state:            template.StateSaved,
			defaultNames:     map[template.ID][]string{id: {"線形代数", "量子力学"}},
			id:               id.String(),
			wantProjectNames: []string{"線形代数", "量子力学"},
		},
		{
			name:    "ID が UUID の形でなければ ErrInvalidTemplateID",
			state:   template.StateSaved,
			id:      "x",
			wantErr: template.ErrInvalidTemplateID,
		},
		{
			name:         "無い ID なら、既定かを確かめる前に ErrNotFound",
			state:        template.StateSaved,
			defaultNames: map[template.ID][]string{other: {"量子力学"}},
			id:           other.String(),
			wantErr:      template.ErrNotFound,
		},
		{name: "記録を読めなければエラーを包んで返す", state: template.StateSaved, repoErr: errFake, id: id.String(), wantErr: errFake},
		{
			name:        "既定かを確かめられなければエラーを包んで返す",
			state:       template.StateSaved,
			projectsErr: errFake,
			id:          id.String(),
			wantErr:     errFake,
		},
		{name: "消せなければエラーを包んで返す", state: template.StateSaved, deleteErr: errFake, id: id.String(), wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			templates := &fakeTemplateRepository{
				templates: []*template.Template{reconstructTemplate(id, tt.state, base)},
				err:       tt.repoErr,
				deleteErr: tt.deleteErr,
			}
			projects := &fakeProjectRepository{defaultNames: tt.defaultNames, err: tt.projectsErr}
			uc := NewTemplateUsecase(templates, projects, fakeTxManager{})

			err := uc.Delete(t.Context(), DeleteTemplateInput{TemplateID: tt.id})
			if tt.wantProjectNames != nil {
				isDefault, ok := errors.AsType[*template.DefaultError](err)
				if !ok || !errors.Is(err, template.ErrTemplateIsDefault) ||
					!slices.Equal(isDefault.ProjectNames, tt.wantProjectNames) {
					t.Fatalf("Delete() error = %v, want template.DefaultError%v", err, tt.wantProjectNames)
				}

				checkTemplateCount(t, templates, 1)

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkTemplateCount(t, templates, 1)

				return
			}

			checkTemplateCount(t, templates, 0)
		})
	}
}

// reconstructTemplate は、版1の元の動画用のテンプレートを作る。
func reconstructTemplate(id template.ID, state template.State, at time.Time) *template.Template {
	return template.Reconstruct(template.Record{
		ID:          id,
		Kind:        template.KindRoot,
		Name:        "前の名前",
		Description: "前の説明",
		LengthLabel: "3分",
		Body:        "前の本文",
		State:       state,
		Revision:    1,
		CreatedAt:   at,
		UpdatedAt:   at,
	})
}

// sameError は、err が want と同じ種類のエラーかを確かめる。StateConflictError は今の状態まで比べる。
func sameError(err, want error) bool {
	if conflict, ok := errors.AsType[*StateConflictError](want); ok {
		got, gotOK := errors.AsType[*StateConflictError](err)

		return gotOK && got.CurrentState == conflict.CurrentState
	}

	return errors.Is(err, want)
}

func checkTemplateCount(t *testing.T, templates *fakeTemplateRepository, want int) {
	t.Helper()

	if len(templates.templates) != want {
		t.Errorf("保存した数 = %d, want %d", len(templates.templates), want)
	}
}

func checkTemplateNotUpdated(t *testing.T, templates *fakeTemplateRepository) {
	t.Helper()

	if templates.updated != 0 {
		t.Errorf("保存した回数 = %d, want 0", templates.updated)
	}
}

func checkTemplateUpdated(t *testing.T, templates *fakeTemplateRepository, body string, now time.Time) {
	t.Helper()

	if templates.updated != 1 {
		t.Fatalf("保存した回数 = %d, want 1", templates.updated)
	}

	saved := templates.templates[0]
	if saved.Body() != body || !saved.UpdatedAt().Equal(now) {
		t.Errorf("保存したもの = (%q, %v), want (%q, %v)", saved.Body(), saved.UpdatedAt(), body, now)
	}
}

func checkTemplatePlaceholderNames(t *testing.T, err error, want []string) {
	t.Helper()

	info, _ := DescribeError(err, "SAVE_FAILED")
	if !slices.Equal(info.Names, want) {
		t.Errorf("Names = %v, want %v", info.Names, want)
	}
}
