// Package project は、プロジェクト（表 projects の1行）を表す。
package project

import (
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const (
	maxNameLength        = 100
	maxDescriptionLength = 1000
)

// Project は学習のまとまり。動画のマップを持つ単位である。
type Project struct {
	id          ID
	name        string
	description string
	folderPath  string
	defaults    DefaultTemplates
	voice       string
	revision    int64
	createdAt   time.Time
	updatedAt   time.Time
	openedAt    time.Time
	// deletingAt は削除中にした時刻。ゼロは削除中でない
	deletingAt time.Time
}

// Record は、保存したプロジェクトの1行の値。Reconstruct に渡す。
type Record struct {
	ID          ID
	Name        string
	Description string
	FolderPath  string
	// DefaultRootTemplateID と DefaultDeriveTemplateID は種類ごとの既定のテンプレート。空は選んでいない
	DefaultRootTemplateID   template.ID
	DefaultDeriveTemplateID template.ID
	Voice                   string
	Revision                int64
	CreatedAt               time.Time
	UpdatedAt               time.Time
	OpenedAt                time.Time
	// DeletingAt は削除中にした時刻（projects.deleting_at）。ゼロは削除中でない
	DeletingAt time.Time
}

// Content は、利用者が作る・直すのモーダルで書くプロジェクトの中身。
// DefaultTemplates は NewDefaultTemplates で確かめたもので、ゼロの値はどちらも選んでいないことを表す。
type Content struct {
	Name             string
	Description      string
	DefaultTemplates DefaultTemplates
}

// New は不変条件を検証してプロジェクトを作る。
// 名前は前後の空白を除いて1〜100文字、説明は前後の空白を除いて1000文字以下でなければならない。
// フォルダは projectsRoot（検証済みの作業フォルダの絶対パス）の下の ID の名前にする。
// 声は検証済みの選び方 v の声の参照にする。
// 作ったときは開いたことにする（作るとそのままマップを開くため）。
func New(c Content, projectsRoot string, v voice.Selection, now time.Time) (*Project, error) {
	name, description, err := normalizeNameAndDescription(c.Name, c.Description)
	if err != nil {
		return nil, err
	}

	id := NewID()

	return &Project{
		id:          id,
		name:        name,
		description: description,
		folderPath:  filepath.Join(projectsRoot, id.String()),
		defaults:    c.DefaultTemplates,
		voice:       v.Ref(),
		createdAt:   now,
		updatedAt:   now,
		openedAt:    now,
	}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *Project {
	return &Project{
		id:          r.ID,
		name:        r.Name,
		description: r.Description,
		folderPath:  r.FolderPath,
		defaults:    DefaultTemplates{root: r.DefaultRootTemplateID, derive: r.DefaultDeriveTemplateID},
		voice:       r.Voice,
		revision:    r.Revision,
		createdAt:   r.CreatedAt,
		updatedAt:   r.UpdatedAt,
		openedAt:    r.OpenedAt,
		deletingAt:  r.DeletingAt,
	}
}

// StartDeleting は、公開中のプロジェクトを削除するときに now で削除中にする。削除中のプロジェクトは一覧から隠し、YouTube の
// 動画を非公開にし終えてから行を消す（本体の設計書の「プロジェクトを削除する」。人が決めた（2026-12-09、#259 の質問で答えた））。
// 名前や内容を直したのではないので、版と最後に変えた時刻は変えない。もう削除中なら ErrInvalidTransition を返す。
func (p *Project) StartDeleting(now time.Time) error {
	if p.Deleting() {
		return ErrInvalidTransition
	}

	p.deletingAt = now

	return nil
}

// Deleting は削除中かを返す。
func (p *Project) Deleting() bool { return !p.deletingAt.IsZero() }

// DeletingAt は削除中にした時刻を返す。削除中でなければゼロ。
func (p *Project) DeletingAt() time.Time { return p.deletingAt }

// Update は名前・説明・既定のテンプレートを直す。New と同じ規則で検証し、通ったら最後に変えた時刻を now にして版を1つ進める。
// 検証に落ちたときは何も変えない。
func (p *Project) Update(c Content, now time.Time) error {
	name, description, err := normalizeNameAndDescription(c.Name, c.Description)
	if err != nil {
		return err
	}

	p.name = name
	p.description = description
	p.defaults = c.DefaultTemplates
	p.updatedAt = now
	p.revision++

	return nil
}

// ID は識別子を返す。
func (p *Project) ID() ID { return p.id }

// Name は名前を返す。
func (p *Project) Name() string { return p.name }

// Description は説明を返す。無いときは空。
func (p *Project) Description() string { return p.description }

// FolderPath はプロジェクトのフォルダの絶対パスを返す。
func (p *Project) FolderPath() string { return p.folderPath }

// DefaultTemplates は種類ごとの既定のテンプレートを返す。
func (p *Project) DefaultTemplates() DefaultTemplates { return p.defaults }

// Voice は声の参照を返す。
func (p *Project) Voice() string { return p.voice }

// Revision は同時に直したときの検査に使う版を返す。作ったときは 0。
func (p *Project) Revision() int64 { return p.revision }

// CreatedAt は作った時刻を返す。
func (p *Project) CreatedAt() time.Time { return p.createdAt }

// UpdatedAt は最後に変えた時刻を返す。
func (p *Project) UpdatedAt() time.Time { return p.updatedAt }

// OpenedAt は最後に開いた時刻を返す。
func (p *Project) OpenedAt() time.Time { return p.openedAt }

// ValidateNameAndDescription は、名前と説明が New・Update と同じ規則に合うかを確かめる。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、文字数が revision より先）。
func ValidateNameAndDescription(name, description string) error {
	_, _, err := normalizeNameAndDescription(name, description)

	return err
}

// normalizeNameAndDescription は、名前と説明の前後の空白を除いてから検証する。
// 名前は1〜100文字、説明は1000文字以下。両方が正しくなければ名前の誤りを返す。
func normalizeNameAndDescription(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return "", "", ErrInvalidName
	}

	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > maxDescriptionLength {
		return "", "", ErrInvalidDescription
	}

	return name, description, nil
}
