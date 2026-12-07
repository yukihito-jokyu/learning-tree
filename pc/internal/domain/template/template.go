// Package template は、指示文のテンプレート（表 templates の1行）を表す。
package template

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxNameLength        = 100
	maxDescriptionLength = 1000
	// maxLengthLabelLength は {長さ} に入る文字の上限。設計書（data.md の templates.length_label）のとおり100文字にする。
	maxLengthLabelLength = 100
	maxBodyLength        = 4000
	// copySuffix は、複製した下書きの名前の後ろに付ける文字（設計書の「<元の名前>のコピー」）。
	copySuffix = "のコピー"
)

// Kind はテンプレートの種類。値は設計書の templates.kind と同じ文字列。
type Kind string

// テンプレートの種類。
const (
	// KindRoot は元の動画を作るときに使う。
	KindRoot Kind = "root"
	// KindDerive は帯の用語から派生を作るときに使う。
	KindDerive Kind = "derive"
)

// State はテンプレートの状態。値は設計書の「テンプレートの状態」の状態名と同じ文字列。
type State string

// テンプレートの状態。
const (
	// StateDraft は下書き。作るときの選択肢に出ない。
	StateDraft State = "draft"
	// StateSaved は保存済み。作るときの選択肢に出る。
	StateSaved State = "saved"
)

// FillRoot と差し込める名前の表の両方で使う、差し込む項目の名前。
const (
	placeholderTitle         = "動画の題"
	placeholderDescription   = "解説する内容"
	placeholderPreviousTitle = "前の回の題"
	placeholderLength        = "長さ"
	placeholderVoice         = "声"
	placeholderProjectName   = "プロジェクト名"
	placeholderParentTitle   = "元の動画の題"
	placeholderTime          = "時刻"
	placeholderTerm          = "用語"
	placeholderSubtitle      = "字幕"
	placeholderNearby        = "前後の字幕"
)

// placeholderPattern は、指示文の中の差し込む項目（{名前}）。
var placeholderPattern = regexp.MustCompile(`\{([^{}]+)\}`)

// placeholderRule は、種類ごとの差し込める名前と、必ず入れる名前（設計書の「テンプレートを作る・直す・複製する・削除する」）。
type placeholderRule struct {
	allowed  []string
	required []string
}

var placeholderRules = map[Kind]placeholderRule{
	KindRoot: {
		allowed: []string{
			placeholderTitle, placeholderDescription, placeholderPreviousTitle,
			placeholderLength, placeholderVoice, placeholderProjectName,
		},
		required: []string{placeholderTitle, placeholderDescription},
	},
	KindDerive: {
		allowed: []string{
			placeholderParentTitle, placeholderTime, placeholderTerm, placeholderSubtitle, placeholderNearby,
			placeholderLength, placeholderVoice, placeholderProjectName,
		},
		required: []string{placeholderParentTitle, placeholderTime, placeholderTerm},
	},
}

// Template は、AI への指示文のテンプレート。全プロジェクトで共有する。
type Template struct {
	id          ID
	kind        Kind
	name        string
	description string
	lengthLabel string
	body        string
	state       State
	revision    int64
	createdAt   time.Time
	updatedAt   time.Time
}

// Record は、保存したテンプレートの1行の値。Reconstruct に渡す。
type Record struct {
	ID          ID
	Kind        Kind
	Name        string
	Description string
	LengthLabel string
	Body        string
	State       State
	Revision    int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Content は、利用者が書くテンプレートの中身。
type Content struct {
	Name        string
	Description string
	LengthLabel string
	Body        string
}

// RootValues は、元の動画用の指示文に差し込む値。長さはテンプレートの長さの文字を使う。
type RootValues struct {
	// Title は「動画を作る」で入れた題。
	Title string
	// Description は「動画を作る」で入れた解説する内容。
	Description string
	// PreviousTitle はプロジェクトで1つ前の元の動画の題。無いときは空。
	PreviousTitle string
	// ProjectName は動画を入れるプロジェクトの名前。
	ProjectName string
	// Voice はプロジェクトで選んだ声の参照。
	Voice string
}

// DeriveValues は、派生用の指示文に差し込む値。長さはテンプレートの長さの文字を使う。
type DeriveValues struct {
	// ParentTitle は切り出し元の動画の題。
	ParentTitle string
	// Time は切り出し点の時刻（分:秒の2けたずつ）。
	Time string
	// Term は「ここから切り出す」で入れた用語。
	Term string
	// Subtitle は切り出し点の時刻を含む字幕の文。
	Subtitle string
	// NearbySubtitles は切り出し点の前後30秒に始まる字幕の文。
	NearbySubtitles string
	// ProjectName は動画を入れるプロジェクトの名前。
	ProjectName string
	// Voice はプロジェクトで選んだ声の参照。
	Voice string
}

// ParseKind は文字列を検証して種類に変える。root か derive でなければ ErrInvalidKind を返す。
func ParseKind(s string) (Kind, error) {
	k := Kind(s)
	if _, ok := placeholderRules[k]; !ok {
		return "", ErrInvalidKind
	}

	return k, nil
}

// New は、種類だけを決めた空の下書きを作る（設計書の op=create）。
func New(kind Kind, now time.Time) *Template {
	return &Template{id: NewID(), kind: kind, state: StateDraft, createdAt: now, updatedAt: now}
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *Template {
	return &Template{
		id:          r.ID,
		kind:        r.Kind,
		name:        r.Name,
		description: r.Description,
		lengthLabel: r.LengthLabel,
		body:        r.Body,
		state:       r.State,
		revision:    r.Revision,
		createdAt:   r.CreatedAt,
		updatedAt:   r.UpdatedAt,
	}
}

// Update は、中身を検査して保存済みにする（設計書の op=save。遷移「draft → saved（保存する）」と、保存済みを直す保存）。
// 文字数の後に差し込む項目を確かめ、差し込めない名前があれば ErrUnknownPlaceholder を、
// 必ず入れる名前が足りなければ ErrMissingPlaceholder を、名前の一覧とともに *PlaceholderError で返す。
// 検査に落ちたときは何も変えない。
func (t *Template) Update(c Content, now time.Time) error {
	c, err := normalizeContent(c)
	if err != nil {
		return err
	}

	if err := checkPlaceholders(t.kind, c.Body); err != nil {
		return err
	}

	t.apply(c, now)

	t.state = StateSaved

	return nil
}

// UpdateDraft は、下書きの中身を差し込む項目の検査なしで保存する（設計書の op=save_draft）。
// 保存済みには許さず ErrInvalidTransition を返す。検査に落ちたときは何も変えない。
func (t *Template) UpdateDraft(c Content, now time.Time) error {
	if t.state != StateDraft {
		return ErrInvalidTransition
	}

	c, err := normalizeContent(c)
	if err != nil {
		return err
	}

	t.apply(c, now)

	return nil
}

// Duplicate は、種類と中身を写した下書きを新しい ID で作る（設計書の op=duplicate）。元は変えない。
// 名前は「<元の名前>のコピー」にし、100文字を超えるときは元の名前の後ろを削って100文字に収める。
// 状態は元が保存済みでも下書きにし、版は作ったときと同じ 0 にする。
func (t *Template) Duplicate(now time.Time) *Template {
	name := []rune(t.name)
	if keep := maxNameLength - utf8.RuneCountInString(copySuffix); len(name) > keep {
		name = name[:keep]
	}

	c := New(t.kind, now)
	c.name = string(name) + copySuffix
	c.description = t.description
	c.lengthLabel = t.lengthLabel
	c.body = t.body

	return c
}

// FillRoot は、元の動画用の指示文の差し込む項目を v の値と長さに置き換えた文を返す（設計書の「元の動画の作成を頼む」の2）。
// 置き換えは1回だけ行い、入れた値の中の {名前} はそのまま残す。差し込めない名前も、そのまま残す。
func (t *Template) FillRoot(v RootValues) string {
	return t.fill(map[string]string{
		placeholderTitle:         v.Title,
		placeholderDescription:   v.Description,
		placeholderPreviousTitle: v.PreviousTitle,
		placeholderLength:        t.lengthLabel,
		placeholderVoice:         v.Voice,
		placeholderProjectName:   v.ProjectName,
	})
}

// FillDerive は、派生用の指示文の差し込む項目を v の値と長さに置き換えた文を返す（設計書の「用語と時刻から派生の作成を頼む」の2）。
// 置き換え方は FillRoot と同じ。
func (t *Template) FillDerive(v DeriveValues) string {
	return t.fill(map[string]string{
		placeholderParentTitle: v.ParentTitle,
		placeholderTime:        v.Time,
		placeholderTerm:        v.Term,
		placeholderSubtitle:    v.Subtitle,
		placeholderNearby:      v.NearbySubtitles,
		placeholderLength:      t.lengthLabel,
		placeholderVoice:       v.Voice,
		placeholderProjectName: v.ProjectName,
	})
}

// ID は識別子を返す。
func (t *Template) ID() ID { return t.id }

// Kind は種類を返す。
func (t *Template) Kind() Kind { return t.kind }

// Name は名前を返す。作ったばかりの下書きでは空。
func (t *Template) Name() string { return t.name }

// Description は説明を返す。無いときは空。
func (t *Template) Description() string { return t.description }

// LengthLabel は {長さ} に入る文字を返す。無いときは空。
func (t *Template) LengthLabel() string { return t.lengthLabel }

// Body は指示文を返す。
func (t *Template) Body() string { return t.body }

// State は状態を返す。
func (t *Template) State() State { return t.state }

// Revision は同時に直したときの検査に使う版を返す。作ったときは 0。
func (t *Template) Revision() int64 { return t.revision }

// CreatedAt は作った時刻を返す。
func (t *Template) CreatedAt() time.Time { return t.createdAt }

// UpdatedAt は最後に保存した時刻を返す。
func (t *Template) UpdatedAt() time.Time { return t.updatedAt }

// fill は、指示文の {名前} のうち values にあるものを1回だけ値に置き換える。入れた値の中の {名前} と、values に無い名前はそのまま残す。
func (t *Template) fill(values map[string]string) string {
	return placeholderPattern.ReplaceAllStringFunc(t.body, func(m string) string {
		if value, ok := values[m[1:len(m)-1]]; ok {
			return value
		}

		return m
	})
}

// ValidateContent は、中身の文字数が Update・UpdateDraft と同じ規則に合うかを確かめる。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、文字数が revision より先）。
func ValidateContent(c Content) error {
	_, err := normalizeContent(c)

	return err
}

func (t *Template) apply(c Content, now time.Time) {
	t.name = c.Name
	t.description = c.Description
	t.lengthLabel = c.LengthLabel
	t.body = c.Body
	t.updatedAt = now
	t.revision++
}

// normalizeContent は、名前・説明・長さの前後の空白を除いてから文字数を確かめる。指示文は書いたまま持つ。
// 名前は1〜100文字、説明は1000文字以下、長さは100文字以下、指示文は4000文字以下。誤りは項目の順に最初のものを返す。
func normalizeContent(c Content) (Content, error) {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > maxNameLength {
		return Content{}, ErrInvalidName
	}

	c.Description = strings.TrimSpace(c.Description)
	if utf8.RuneCountInString(c.Description) > maxDescriptionLength {
		return Content{}, ErrInvalidDescription
	}

	c.LengthLabel = strings.TrimSpace(c.LengthLabel)
	if utf8.RuneCountInString(c.LengthLabel) > maxLengthLabelLength {
		return Content{}, ErrInvalidLengthLabel
	}

	if utf8.RuneCountInString(c.Body) > maxBodyLength {
		return Content{}, ErrInvalidBody
	}

	return c, nil
}

// checkPlaceholders は、指示文の {名前} を取り出し、差し込めない名前を書いた順に、無ければ足りない必ず入れる名前を返す。
func checkPlaceholders(kind Kind, body string) error {
	rule := placeholderRules[kind]

	var used, unknown []string

	for _, m := range placeholderPattern.FindAllStringSubmatch(body, -1) {
		name := m[1]
		used = append(used, name)

		if !slices.Contains(rule.allowed, name) && !slices.Contains(unknown, name) {
			unknown = append(unknown, name)
		}
	}

	if len(unknown) > 0 {
		return &PlaceholderError{Err: ErrUnknownPlaceholder, Names: unknown}
	}

	var missing []string

	for _, name := range rule.required {
		if !slices.Contains(used, name) {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		return &PlaceholderError{Err: ErrMissingPlaceholder, Names: missing}
	}

	return nil
}
