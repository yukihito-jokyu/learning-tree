package project_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// uuidVersion4 は UUID の版4。版は7バイト目の上の4ビットにある。
const uuidVersion4 = 4

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	root := filepath.Join(string(filepath.Separator), "Users", "a", "学習")
	defaults := mustDefaultTemplates(t, savedTemplate(template.KindRoot, now), nil)

	tests := []struct {
		name            string
		inName          string
		inDescription   string
		defaultVoice    string
		wantName        string
		wantDescription string
		wantVoice       string
		wantErr         error
	}{
		{
			name:            "名前と説明を渡すと作れる",
			inName:          "線形代数",
			inDescription:   "行列と固有値",
			defaultVoice:    "omnivoice:my-voice",
			wantName:        "線形代数",
			wantDescription: "行列と固有値",
			wantVoice:       "omnivoice:my-voice",
		},
		{
			name:            "名前と説明の前後の空白を除く",
			inName:          "  線形代数\t",
			inDescription:   "\n行列 ",
			defaultVoice:    "voxcpm2:",
			wantName:        "線形代数",
			wantDescription: "行列",
			wantVoice:       "voxcpm2:",
		},
		{
			name:         "VOICEVOX の話者を選べば、その声の参照を持つ",
			inName:       "線形代数",
			wantName:     "線形代数",
			wantVoice:    "voicevox:8",
			defaultVoice: "voicevox:8",
		},
		{
			name:      "名前がちょうど100文字なら作れる",
			inName:    strings.Repeat("あ", 100),
			wantName:  strings.Repeat("あ", 100),
			wantVoice: "voicevox:3",
		},
		{name: "名前が101文字なら ErrInvalidName", inName: strings.Repeat("あ", 101), wantErr: project.ErrInvalidName},
		{name: "名前が空なら ErrInvalidName", inName: "", wantErr: project.ErrInvalidName},
		{name: "名前が空白だけなら ErrInvalidName", inName: " \t　", wantErr: project.ErrInvalidName},
		{
			name:            "説明がちょうど1000文字なら作れる",
			inName:          "線形代数",
			inDescription:   strings.Repeat("あ", 1000),
			wantName:        "線形代数",
			wantDescription: strings.Repeat("あ", 1000),
			wantVoice:       "voicevox:3",
		},
		{
			name:          "説明が1001文字なら ErrInvalidDescription",
			inName:        "線形代数",
			inDescription: strings.Repeat("あ", 1001),
			wantErr:       project.ErrInvalidDescription,
		},
		{
			name:          "名前と説明の両方が正しくなければ、名前の誤りを先に返す",
			inName:        "",
			inDescription: strings.Repeat("あ", 1001),
			wantErr:       project.ErrInvalidName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := project.Content{Name: tt.inName, Description: tt.inDescription, DefaultTemplates: defaults}

			v := voice.FromSettings(tt.defaultVoice, voice.DefaultVoicevoxURL)

			got, err := project.New(c, root, v, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Name() != tt.wantName || got.Description() != tt.wantDescription || got.Voice() != tt.wantVoice {
				t.Errorf("New() = (%q, %q, %q), want (%q, %q, %q)",
					got.Name(), got.Description(), got.Voice(), tt.wantName, tt.wantDescription, tt.wantVoice)
			}

			if got.DefaultTemplates() != defaults {
				t.Errorf("DefaultTemplates() = %+v, want %+v", got.DefaultTemplates(), defaults)
			}

			checkCreated(t, got, root, now)
		})
	}
}

func TestReconstruct(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	opened := created.Add(2 * time.Hour)
	rootID := template.ID("7c9e6679-7425-40de-944b-e07fc1f90ae7")

	tests := []struct {
		name string
		id   project.ID
	}{
		{name: "保存した値をそのまま持つ", id: project.ID("0f8fad5b-d9cb-469f-a165-70867728950e")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := project.Reconstruct(project.Record{
				ID: tt.id, Name: "線形代数", Description: "行列", FolderPath: "/r/x",
				DefaultRootTemplateID: rootID, Voice: "voicevox:3",
				Revision: 2, CreatedAt: created, UpdatedAt: updated, OpenedAt: opened,
			})

			if d := p.DefaultTemplates(); d.Root() != rootID || d.Derive() != "" {
				t.Errorf("DefaultTemplates() = (%q, %q), want (%q, 空)", d.Root(), d.Derive(), rootID)
			}

			if p.ID() != tt.id || p.Name() != "線形代数" || p.Description() != "行列" ||
				p.FolderPath() != "/r/x" || p.Voice() != "voicevox:3" || p.Revision() != 2 {
				t.Errorf("Reconstruct() = (%q, %q, %q, %q, %q, %d)",
					p.ID(), p.Name(), p.Description(), p.FolderPath(), p.Voice(), p.Revision())
			}

			if !p.CreatedAt().Equal(created) || !p.UpdatedAt().Equal(updated) || !p.OpenedAt().Equal(opened) {
				t.Errorf("時刻 = (%v, %v, %v)", p.CreatedAt(), p.UpdatedAt(), p.OpenedAt())
			}
		})
	}
}

// updatedState は、Update で変わりうる値。
type updatedState struct {
	name, description string
	defaults          project.DefaultTemplates
	revision          int64
	updatedAt         time.Time
}

func (s updatedState) equal(o updatedState) bool {
	return s.name == o.name && s.description == o.description && s.defaults == o.defaults &&
		s.revision == o.revision && s.updatedAt.Equal(o.updatedAt)
}

func TestProject_Update(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)
	oldRoot := savedTemplate(template.KindRoot, created)
	oldDefaults := mustDefaultTemplates(t, oldRoot, nil)
	newDefaults := mustDefaultTemplates(t, nil, savedTemplate(template.KindDerive, created))

	tests := []struct {
		name            string
		inName          string
		inDescription   string
		inDefaults      project.DefaultTemplates
		wantName        string
		wantDescription string
		wantErr         error
	}{
		{
			name:            "名前と説明を直すと、版が1つ進み、最後に変えた時刻が今になる",
			inName:          "微分積分",
			inDescription:   "極限と導関数",
			inDefaults:      oldDefaults,
			wantName:        "微分積分",
			wantDescription: "極限と導関数",
		},
		{
			name:            "既定のテンプレートを選び直すと、元の動画用を外して派生用を選べる",
			inName:          "線形代数",
			inDescription:   "行列",
			inDefaults:      newDefaults,
			wantName:        "線形代数",
			wantDescription: "行列",
		},
		{
			name:            "既定のテンプレートを両方とも選ばないことにできる",
			inName:          "線形代数",
			inDescription:   "行列",
			wantName:        "線形代数",
			wantDescription: "行列",
		},
		{
			name:            "名前と説明の前後の空白を除き、説明を空にもできる",
			inName:          " 微分積分　",
			inDescription:   " ",
			wantName:        "微分積分",
			wantDescription: "",
		},
		{
			name:            "名前がちょうど100文字、説明がちょうど1000文字なら直せる",
			inName:          strings.Repeat("あ", 100),
			inDescription:   strings.Repeat("あ", 1000),
			wantName:        strings.Repeat("あ", 100),
			wantDescription: strings.Repeat("あ", 1000),
		},
		{name: "名前が空白だけなら ErrInvalidName", inName: " \t", wantErr: project.ErrInvalidName},
		{name: "名前が101文字なら ErrInvalidName", inName: strings.Repeat("あ", 101), wantErr: project.ErrInvalidName},
		{
			name:          "説明が1001文字なら ErrInvalidDescription",
			inName:        "微分積分",
			inDescription: strings.Repeat("あ", 1001),
			wantErr:       project.ErrInvalidDescription,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := project.Reconstruct(project.Record{
				ID: project.NewID(), Name: "線形代数", Description: "行列", FolderPath: "/r/x",
				DefaultRootTemplateID: oldRoot.ID(), Voice: "voicevox:3",
				Revision: 3, CreatedAt: created, UpdatedAt: created, OpenedAt: created,
			})

			c := project.Content{Name: tt.inName, Description: tt.inDescription, DefaultTemplates: tt.inDefaults}

			err := p.Update(c, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 検証に落ちたときは何も変えない
			want := updatedState{
				name: "線形代数", description: "行列", defaults: oldDefaults, revision: 3, updatedAt: created,
			}
			if tt.wantErr == nil {
				want = updatedState{
					name:        tt.wantName,
					description: tt.wantDescription,
					defaults:    tt.inDefaults,
					revision:    4,
					updatedAt:   now,
				}
			}

			got := updatedState{
				name:        p.Name(),
				description: p.Description(),
				defaults:    p.DefaultTemplates(),
				revision:    p.Revision(),
				updatedAt:   p.UpdatedAt(),
			}
			if !got.equal(want) {
				t.Errorf("Update() 後 = %+v, want %+v", got, want)
			}

			if !p.CreatedAt().Equal(created) || !p.OpenedAt().Equal(created) {
				t.Errorf("作った時刻か開いた時刻が変わった: (%v, %v)", p.CreatedAt(), p.OpenedAt())
			}
		})
	}
}

func TestValidateNameAndDescription(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		inName      string
		description string
		wantErr     error
	}{
		{name: "名前が100文字・説明が1000文字なら通る", inName: strings.Repeat("あ", 100), description: strings.Repeat("あ", 1000)},
		{name: "名前が空白だけなら ErrInvalidName", inName: "  ", wantErr: project.ErrInvalidName},
		{name: "名前が101文字なら ErrInvalidName", inName: strings.Repeat("あ", 101), wantErr: project.ErrInvalidName},
		{
			name:        "説明が1001文字なら ErrInvalidDescription",
			inName:      "a",
			description: strings.Repeat("あ", 1001),
			wantErr:     project.ErrInvalidDescription,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := project.ValidateNameAndDescription(tt.inName, tt.description); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateNameAndDescription() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    project.ID
		wantErr error
	}{
		{
			name:  "小文字の UUID はそのまま ID になる",
			input: "0f8fad5b-d9cb-469f-a165-70867728950e",
			want:  project.ID("0f8fad5b-d9cb-469f-a165-70867728950e"),
		},
		{
			name:  "大文字の UUID は小文字にそろえる",
			input: "0F8FAD5B-D9CB-469F-A165-70867728950E",
			want:  project.ID("0f8fad5b-d9cb-469f-a165-70867728950e"),
		},
		{name: "空なら ErrInvalidProjectID", input: "", wantErr: project.ErrInvalidProjectID},
		{name: "UUID の形でなければ ErrInvalidProjectID", input: "not-a-uuid", wantErr: project.ErrInvalidProjectID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := project.ParseID(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("ParseID() = %q, want %q", got, tt.want)
			}
		})
	}
}

// checkCreated は、作ったばかりのプロジェクトの ID・フォルダ・版・時刻を確かめる。
func checkCreated(t *testing.T, p *project.Project, root string, now time.Time) {
	t.Helper()

	u, err := uuid.Parse(p.ID().String())
	if err != nil || u[6]>>4 != uuidVersion4 || u.String() != p.ID().String() {
		t.Errorf("ID() = %q, want 小文字の UUID 版4", p.ID())
	}

	if want := filepath.Join(root, p.ID().String()); p.FolderPath() != want {
		t.Errorf("FolderPath() = %q, want %q", p.FolderPath(), want)
	}

	if p.Revision() != 0 {
		t.Errorf("Revision() = %d, want 0", p.Revision())
	}

	if !p.CreatedAt().Equal(now) || !p.UpdatedAt().Equal(now) || !p.OpenedAt().Equal(now) {
		t.Errorf("時刻 = (%v, %v, %v), want すべて %v", p.CreatedAt(), p.UpdatedAt(), p.OpenedAt(), now)
	}
}
