// Package project は、プロジェクト（表 projects の1行）を表す。
package project

import (
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxNameLength        = 100
	maxDescriptionLength = 1000
)

// fallbackVoice は、既定の声（app_settings の default_voice）をまだ保存していないときの声。
// 声の設計（docs/detailed/voice/common.md）で、性能をまだ読めていないときは voicevox として扱い「voicevox:3」にする。
const fallbackVoice = "voicevox:3"

// Project は学習のまとまり。動画のマップを持つ単位である。
type Project struct {
	id          ID
	name        string
	description string
	folderPath  string
	voice       string
	revision    int64
	createdAt   time.Time
	updatedAt   time.Time
	openedAt    time.Time
}

// Record は、保存したプロジェクトの1行の値。Reconstruct に渡す。
type Record struct {
	ID          ID
	Name        string
	Description string
	FolderPath  string
	Voice       string
	Revision    int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	OpenedAt    time.Time
}

// New は不変条件を検証してプロジェクトを作る。
// 名前は前後の空白を除いて1〜100文字、説明は前後の空白を除いて1000文字以下でなければならない。
// フォルダは projectsRoot（検証済みの作業フォルダの絶対パス）の下の ID の名前にする。
// 声は defaultVoice（保存済みの既定の声）にし、空なら fallbackVoice にする。
// 作ったときは開いたことにする（作るとそのままマップを開くため）。
func New(name, description, projectsRoot, defaultVoice string, now time.Time) (*Project, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return nil, ErrInvalidName
	}

	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > maxDescriptionLength {
		return nil, ErrInvalidDescription
	}

	voice := defaultVoice
	if voice == "" {
		voice = fallbackVoice
	}

	id := NewID()

	return &Project{
		id:          id,
		name:        name,
		description: description,
		folderPath:  filepath.Join(projectsRoot, id.String()),
		voice:       voice,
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
		voice:       r.Voice,
		revision:    r.Revision,
		createdAt:   r.CreatedAt,
		updatedAt:   r.UpdatedAt,
		openedAt:    r.OpenedAt,
	}
}

// Open は、プロジェクト（のマップ）を開いた時刻を残す。一覧の最近開いた順に使う。
// 開くのは中身の変更ではないので、版と変えた時刻は変えない（直す画面の版の検査に響かせないため）。
func (p *Project) Open(now time.Time) {
	p.openedAt = now
}

// ID は識別子を返す。
func (p *Project) ID() ID { return p.id }

// Name は名前を返す。
func (p *Project) Name() string { return p.name }

// Description は説明を返す。無いときは空。
func (p *Project) Description() string { return p.description }

// FolderPath はプロジェクトのフォルダの絶対パスを返す。
func (p *Project) FolderPath() string { return p.folderPath }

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
