package project_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// uuidVersion4 は UUID の版4。版は7バイト目の上の4ビットにある。
const uuidVersion4 = 4

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	root := filepath.Join(string(filepath.Separator), "Users", "a", "学習")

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
			name:         "既定の声が無ければ voicevox:3 にする",
			inName:       "線形代数",
			wantName:     "線形代数",
			wantVoice:    "voicevox:3",
			defaultVoice: "",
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

			got, err := project.New(tt.inName, tt.inDescription, root, tt.defaultVoice, now)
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

			checkCreated(t, got, root, now)
		})
	}
}

func TestParseID(t *testing.T) {
	t.Parallel()

	const id = "0f8fad5b-d9cb-469f-a165-70867728950e"

	tests := []struct {
		name    string
		input   string
		want    project.ID
		wantErr error
	}{
		{name: "小文字の UUID はそのまま ID になる", input: id, want: project.ID(id)},
		{name: "大文字の UUID は小文字にそろえる", input: strings.ToUpper(id), want: project.ID(id)},
		{name: "空なら ErrInvalidProjectID", input: "", wantErr: project.ErrInvalidProjectID},
		{name: "UUID の形でなければ ErrInvalidProjectID", input: "not-a-uuid", wantErr: project.ErrInvalidProjectID},
		{name: "1文字足りなければ ErrInvalidProjectID", input: id[:35], wantErr: project.ErrInvalidProjectID},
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

func TestReconstruct(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	opened := created.Add(2 * time.Hour)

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
				ID: tt.id, Name: "線形代数", Description: "行列", FolderPath: "/r/x", Voice: "voicevox:3",
				Revision: 2, CreatedAt: created, UpdatedAt: updated, OpenedAt: opened,
			})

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

func TestProject_Open(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		now  time.Time
	}{
		{name: "開いた時刻だけを変え、版と変えた時刻は変えない", now: created.Add(24 * time.Hour)},
		{name: "同じ時刻にもう一度開いても同じ", now: created},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := project.Reconstruct(project.Record{
				ID: project.NewID(), Name: "線形代数", FolderPath: "/r/x", Voice: "voicevox:3",
				Revision: 3, CreatedAt: created, UpdatedAt: created, OpenedAt: created,
			})

			p.Open(tt.now)

			if !p.OpenedAt().Equal(tt.now) {
				t.Errorf("OpenedAt() = %v, want %v", p.OpenedAt(), tt.now)
			}

			if p.Revision() != 3 || !p.UpdatedAt().Equal(created) {
				t.Errorf("(Revision, UpdatedAt) = (%d, %v), want (3, %v)", p.Revision(), p.UpdatedAt(), created)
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
