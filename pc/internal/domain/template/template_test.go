package template_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
)

// deriveBody と rootBody は、必ず入れる項目がそろった指示文。
const (
	deriveBody = "{元の動画の題}の{時刻}に出た{用語}を解説する"
	rootBody   = "{動画の題}について{解説する内容}を話す"
)

func TestParseKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    template.Kind
		wantErr error
	}{
		{name: "root は元の動画用", input: "root", want: template.KindRoot},
		{name: "derive は派生用", input: "derive", want: template.KindDerive},
		{name: "空なら ErrInvalidKind", input: "", wantErr: template.ErrInvalidKind},
		{name: "大文字の ROOT は ErrInvalidKind", input: "ROOT", wantErr: template.ErrInvalidKind},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := template.ParseKind(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseKind() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseKind() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		kind template.Kind
	}{
		{name: "元の動画用の空の下書きを作る", kind: template.KindRoot},
		{name: "派生用の空の下書きを作る", kind: template.KindDerive},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := template.New(tt.kind, now)

			if _, err := template.ParseID(got.ID().String()); err != nil {
				t.Errorf("ID = %q は UUID の形でない", got.ID())
			}

			if got.Kind() != tt.kind || got.State() != template.StateDraft || got.Revision() != 0 ||
				got.Name() != "" || got.Description() != "" || got.LengthLabel() != "" || got.Body() != "" {
				t.Errorf("New() = (%q, %q, %d, %q, %q, %q, %q)", got.Kind(), got.State(), got.Revision(),
					got.Name(), got.Description(), got.LengthLabel(), got.Body())
			}

			if !got.CreatedAt().Equal(now) || !got.UpdatedAt().Equal(now) {
				t.Errorf("時刻 = (%v, %v), want %v", got.CreatedAt(), got.UpdatedAt(), now)
			}
		})
	}
}

func TestTemplate_Update(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	tests := []struct {
		name        string
		kind        template.Kind
		state       template.State
		input       template.Content
		wantContent template.Content
		wantErr     error
		wantNames   []string
	}{
		{
			name:  "派生用は元の動画の題・時刻・用語がそろえば保存済みになる",
			kind:  template.KindDerive,
			state: template.StateDraft,
			input: template.Content{
				Name: " 用語の解説 ", Description: " 短く ", LengthLabel: " 3分 ", Body: deriveBody + "。{長さ}で\n",
			},
			wantContent: template.Content{
				Name: "用語の解説", Description: "短く", LengthLabel: "3分", Body: deriveBody + "。{長さ}で\n",
			},
		},
		{
			name:        "元の動画用は動画の題・解説する内容がそろえば保存済みになる",
			kind:        template.KindRoot,
			state:       template.StateDraft,
			input:       template.Content{Name: "入門", Body: rootBody + "{前の回の題}{声}{プロジェクト名}"},
			wantContent: template.Content{Name: "入門", Body: rootBody + "{前の回の題}{声}{プロジェクト名}"},
		},
		{
			name:        "保存済みを直しても保存済みのまま",
			kind:        template.KindRoot,
			state:       template.StateSaved,
			input:       template.Content{Name: "入門", Body: rootBody},
			wantContent: template.Content{Name: "入門", Body: rootBody},
		},
		{
			name:      "派生用で用語が無ければ ErrMissingPlaceholder と用語を返す",
			kind:      template.KindDerive,
			state:     template.StateDraft,
			input:     template.Content{Name: "a", Body: "{元の動画の題}{時刻}"},
			wantErr:   template.ErrMissingPlaceholder,
			wantNames: []string{"用語"},
		},
		{
			name:      "元の動画用で何も差し込んでいなければ、足りない名前を一覧の順に全て返す",
			kind:      template.KindRoot,
			state:     template.StateSaved,
			input:     template.Content{Name: "a", Body: "本文"},
			wantErr:   template.ErrMissingPlaceholder,
			wantNames: []string{"動画の題", "解説する内容"},
		},
		{
			name:      "差し込めない名前があれば、書いた順に重ねずに全て返す",
			kind:      template.KindDerive,
			state:     template.StateDraft,
			input:     template.Content{Name: "a", Body: deriveBody + "{用語x}{動画の題}{用語x}"},
			wantErr:   template.ErrUnknownPlaceholder,
			wantNames: []string{"用語x", "動画の題"},
		},
		{
			name:      "差し込めない名前と足りない名前の両方があれば、差し込めない名前を先に返す",
			kind:      template.KindDerive,
			state:     template.StateDraft,
			input:     template.Content{Name: "a", Body: "{用語x}"},
			wantErr:   template.ErrUnknownPlaceholder,
			wantNames: []string{"用語x"},
		},
		{
			name:        "名前がちょうど100文字・説明が1000文字・長さが100文字・指示文が4000文字なら保存できる",
			kind:        template.KindRoot,
			state:       template.StateDraft,
			input:       maxContent(),
			wantContent: maxContent(),
		},
		{
			name:    "名前が空白だけなら ErrInvalidName",
			kind:    template.KindRoot,
			state:   template.StateDraft,
			input:   template.Content{Name: " ", Body: rootBody},
			wantErr: template.ErrInvalidName,
		},
		{
			name:    "名前が101文字なら ErrInvalidName",
			kind:    template.KindRoot,
			state:   template.StateDraft,
			input:   template.Content{Name: strings.Repeat("あ", 101), Body: rootBody},
			wantErr: template.ErrInvalidName,
		},
		{
			name:    "説明が1001文字なら ErrInvalidDescription",
			kind:    template.KindRoot,
			state:   template.StateDraft,
			input:   template.Content{Name: "a", Description: strings.Repeat("あ", 1001), Body: rootBody},
			wantErr: template.ErrInvalidDescription,
		},
		{
			name:    "長さが101文字なら ErrInvalidLengthLabel",
			kind:    template.KindRoot,
			state:   template.StateDraft,
			input:   template.Content{Name: "a", LengthLabel: strings.Repeat("あ", 101), Body: rootBody},
			wantErr: template.ErrInvalidLengthLabel,
		},
		{
			name:    "指示文が4001文字なら、差し込む項目より先に ErrInvalidBody",
			kind:    template.KindRoot,
			state:   template.StateDraft,
			input:   template.Content{Name: "a", Body: rootBody + strings.Repeat("あ", 4001-len([]rune(rootBody)))},
			wantErr: template.ErrInvalidBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tp := reconstruct(tt.kind, tt.state, created)
			before := recordOf(tp)

			err := tp.Update(tt.input, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkPlaceholderNames(t, err, tt.wantNames)

				if got := recordOf(tp); got != before {
					t.Errorf("誤りなのに変わった: %+v, want %+v", got, before)
				}

				return
			}

			want := updatedRecord(before, tt.wantContent, template.StateSaved, now)
			if got := recordOf(tp); got != want {
				t.Errorf("Update() 後 = %+v, want %+v", got, want)
			}
		})
	}
}

func TestTemplate_UpdateDraft(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	tests := []struct {
		name        string
		state       template.State
		input       template.Content
		wantContent template.Content
		wantErr     error
	}{
		{
			name:        "下書きは差し込む項目がそろわなくても保存でき、下書きのまま",
			state:       template.StateDraft,
			input:       template.Content{Name: " 途中 ", Body: "{用語x}だけ"},
			wantContent: template.Content{Name: "途中", Body: "{用語x}だけ"},
		},
		{
			name:        "上限ちょうどなら保存できる",
			state:       template.StateDraft,
			input:       maxContent(),
			wantContent: maxContent(),
		},
		{
			name:    "保存済みには ErrInvalidTransition",
			state:   template.StateSaved,
			input:   template.Content{Name: "途中", Body: rootBody},
			wantErr: template.ErrInvalidTransition,
		},
		{
			name:    "名前が空なら ErrInvalidName",
			state:   template.StateDraft,
			input:   template.Content{Name: ""},
			wantErr: template.ErrInvalidName,
		},
		{
			name:    "指示文が4001文字なら ErrInvalidBody",
			state:   template.StateDraft,
			input:   template.Content{Name: "a", Body: strings.Repeat("あ", 4001)},
			wantErr: template.ErrInvalidBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tp := reconstruct(template.KindRoot, tt.state, created)
			before := recordOf(tp)

			err := tp.UpdateDraft(tt.input, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateDraft() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if got := recordOf(tp); got != before {
					t.Errorf("誤りなのに変わった: %+v, want %+v", got, before)
				}

				return
			}

			want := updatedRecord(before, tt.wantContent, template.StateDraft, now)
			if got := recordOf(tp); got != want {
				t.Errorf("UpdateDraft() 後 = %+v, want %+v", got, want)
			}
		})
	}
}

func TestTemplate_Duplicate(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	tests := []struct {
		name     string
		kind     template.Kind
		state    template.State
		srcName  string
		wantName string
	}{
		{
			name: "保存済みを写した下書きを「のコピー」の名前で作る", kind: template.KindRoot, state: template.StateSaved,
			srcName: "解説", wantName: "解説のコピー",
		},
		{
			name: "下書きも写せ、種類はそのまま", kind: template.KindDerive, state: template.StateDraft,
			srcName: "途中", wantName: "途中のコピー",
		},
		{
			name: "名前の無い下書きは「のコピー」だけの名前にする", kind: template.KindRoot, state: template.StateDraft,
			srcName: "", wantName: "のコピー",
		},
		{
			name: "合わせて100文字ちょうどなら元の名前を削らない", kind: template.KindRoot, state: template.StateSaved,
			srcName: strings.Repeat("あ", 96), wantName: strings.Repeat("あ", 96) + "のコピー",
		},
		{
			name: "100文字を超えるなら元の名前の後ろを削って100文字にする", kind: template.KindRoot, state: template.StateSaved,
			srcName: strings.Repeat("あ", 97), wantName: strings.Repeat("あ", 96) + "のコピー",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := template.Reconstruct(template.Record{
				ID: template.NewID(), Kind: tt.kind, Name: tt.srcName, Description: "説明", LengthLabel: "3分",
				Body: rootBody, State: tt.state, Revision: 5, CreatedAt: created, UpdatedAt: created,
			})
			before := recordOf(src)

			got := src.Duplicate(now)

			if got.ID() == src.ID() {
				t.Errorf("ID が元と同じ: %q", got.ID())
			}

			want := template.Record{
				ID: got.ID(), Kind: tt.kind, Name: tt.wantName, Description: "説明", LengthLabel: "3分",
				Body: rootBody, State: template.StateDraft, Revision: 0, CreatedAt: now, UpdatedAt: now,
			}
			if recordOf(got) != want {
				t.Errorf("Duplicate() = %+v, want %+v", recordOf(got), want)
			}

			if recordOf(src) != before {
				t.Errorf("元が変わった: %+v, want %+v", recordOf(src), before)
			}
		})
	}
}

func TestValidateContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   template.Content
		wantErr error
	}{
		{name: "差し込む項目は確かめない", input: template.Content{Name: "a", Body: "{用語x}"}},
		{name: "名前が空なら ErrInvalidName", input: template.Content{}, wantErr: template.ErrInvalidName},
		{
			name:    "指示文が4001文字なら ErrInvalidBody",
			input:   template.Content{Name: "a", Body: strings.Repeat("あ", 4001)},
			wantErr: template.ErrInvalidBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := template.ValidateContent(tt.input); !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateContent() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTemplate_FillRoot(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	values := template.RootValues{
		Title:         "行列の固有値",
		Description:   "2行2列の例",
		PreviousTitle: "行列の積",
		ProjectName:   "線形代数",
		Voice:         "voicevox:3",
	}

	tests := []struct {
		name        string
		body        string
		lengthLabel string
		values      template.RootValues
		want        string
	}{
		{
			name:        "差し込める6つの項目を値と長さに置き換える",
			body:        "{プロジェクト名}の{動画の題}。{前の回の題}の次。{解説する内容}を{長さ}で{声}が話す",
			lengthLabel: "3分",
			values:      values,
			want:        "線形代数の行列の固有値。行列の積の次。2行2列の例を3分でvoicevox:3が話す",
		},
		{
			name:   "前の回の題が無ければ空にする",
			body:   "{動画の題}（前：{前の回の題}）{解説する内容}",
			values: template.RootValues{Title: "初回", Description: "内容"},
			want:   "初回（前：）内容",
		},
		{
			name:   "差し込めない名前はそのまま残す",
			body:   "{動画の題}{解説する内容}{用語}",
			values: values,
			want:   "行列の固有値2行2列の例{用語}",
		},
		{
			name:   "入れた値の中の {名前} は置き換えない",
			body:   rootBody,
			values: template.RootValues{Title: "{解説する内容}", Description: "{動画の題}"},
			want:   "{解説する内容}について{動画の題}を話す",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tpl := template.Reconstruct(template.Record{
				ID: template.NewID(), Kind: template.KindRoot, Name: "回", LengthLabel: tt.lengthLabel, Body: tt.body,
				State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
			})

			if got := tpl.FillRoot(tt.values); got != tt.want {
				t.Errorf("FillRoot() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTemplate_FillDerive(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	values := template.DeriveValues{
		ParentTitle:     "第3回 io",
		Time:            "05:10",
		Term:            "io.Copy",
		Subtitle:        "io.Copy で流し込みます。",
		NearbySubtitles: "前の文。\nio.Copy で流し込みます。",
		ProjectName:     "Go",
		Voice:           "voicevox:3",
	}

	tests := []struct {
		name        string
		body        string
		lengthLabel string
		values      template.DeriveValues
		want        string
	}{
		{
			name:        "差し込める8つの項目を値と長さに置き換える",
			body:        "{プロジェクト名}の「{元の動画の題}」の{時刻}の「{用語}」を{長さ}で{声}。字幕：{字幕}／前後：{前後の字幕}",
			lengthLabel: "3分",
			values:      values,
			want: "Goの「第3回 io」の05:10の「io.Copy」を3分でvoicevox:3。字幕：io.Copy で流し込みます。／前後：" +
				"前の文。\nio.Copy で流し込みます。",
		},
		{
			name:   "字幕が無ければ空にする",
			body:   "{元の動画の題}{時刻}{用語}[{字幕}]",
			values: template.DeriveValues{ParentTitle: "元", Time: "00:00", Term: "語"},
			want:   "元00:00語[]",
		},
		{
			name:   "元の動画用の名前はそのまま残す",
			body:   "{用語}{動画の題}",
			values: values,
			want:   "io.Copy{動画の題}",
		},
		{
			name:   "入れた値の中の {名前} は置き換えない",
			body:   "{用語}と{元の動画の題}",
			values: template.DeriveValues{Term: "{元の動画の題}", ParentTitle: "{用語}"},
			want:   "{元の動画の題}と{用語}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tpl := template.Reconstruct(template.Record{
				ID: template.NewID(), Kind: template.KindDerive, Name: "派生", LengthLabel: tt.lengthLabel, Body: tt.body,
				State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
			})

			if got := tpl.FillDerive(tt.values); got != tt.want {
				t.Errorf("FillDerive() = %q, want %q", got, tt.want)
			}
		})
	}
}

// recordOf は、テンプレートのすべての値。
func recordOf(tp *template.Template) template.Record {
	return template.Record{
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
	}
}

// updatedRecord は、before の中身を c にし、状態を state、版を1つ進め、最後に保存した時刻を now にした値。
func updatedRecord(before template.Record, c template.Content, state template.State, now time.Time) template.Record {
	before.Name, before.Description, before.LengthLabel, before.Body = c.Name, c.Description, c.LengthLabel, c.Body
	before.State = state
	before.Revision++
	before.UpdatedAt = now

	return before
}

func reconstruct(kind template.Kind, state template.State, created time.Time) *template.Template {
	return template.Reconstruct(template.Record{
		ID: template.NewID(), Kind: kind, Name: "前の名前", Body: "前の本文", State: state,
		Revision: 2, CreatedAt: created, UpdatedAt: created,
	})
}

// maxContent は、どの項目も上限ちょうどの、元の動画用の中身。
func maxContent() template.Content {
	return template.Content{
		Name:        strings.Repeat("あ", 100),
		Description: strings.Repeat("あ", 1000),
		LengthLabel: strings.Repeat("あ", 100),
		Body:        rootBody + strings.Repeat("あ", 4000-len([]rune(rootBody))),
	}
}

func checkPlaceholderNames(t *testing.T, err error, want []string) {
	t.Helper()

	pe, ok := errors.AsType[*template.PlaceholderError](err)
	if !ok {
		if want != nil {
			t.Errorf("PlaceholderError でない: %v", err)
		}

		return
	}

	if !slices.Equal(pe.Names, want) {
		t.Errorf("Names = %v, want %v", pe.Names, want)
	}
}
