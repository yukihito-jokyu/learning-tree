// Package folderdeletion は、記録を消した後にまだ消していないフォルダ（表 folder_deletions の1行）を表す。
package folderdeletion

import (
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// FolderDeletion は、後で中身ごと消すフォルダ。消せたら行を消し、消せなければ回数を増やして次の起動で消し直す。
type FolderDeletion struct {
	path      string
	createdAt time.Time
	attempts  int64
}

// Record は、保存した1行の値。Reconstruct に渡して FolderDeletion に戻す。
type Record struct {
	Path      string
	CreatedAt time.Time
	Attempts  int64
}

// New は、path のフォルダを後で消す印を作る。path の検査は validatePath を見る。
func New(path string, now time.Time) (*FolderDeletion, error) {
	if err := validatePath(path); err != nil {
		return nil, err
	}

	return &FolderDeletion{path: path, createdAt: now}, nil
}

// Reconstruct は保存したものからの復元専用。中身ごと消す前の最後の守りとして、New と同じ規則でパスを確かめ、
// 合わなければ ErrInvalidPath を返す（記録が壊れたときや手で直したときに、関係のないフォルダを消さないため）。
func Reconstruct(r Record) (*FolderDeletion, error) {
	if err := validatePath(r.Path); err != nil {
		return nil, err
	}

	if r.Attempts < 0 {
		return nil, ErrInvalidAttempts
	}

	return &FolderDeletion{path: r.Path, createdAt: r.CreatedAt, attempts: r.Attempts}, nil
}

// Path は消すフォルダの絶対パスを返す。
func (d *FolderDeletion) Path() string { return d.path }

// CreatedAt は消すと決めた時刻を返す。
func (d *FolderDeletion) CreatedAt() time.Time { return d.createdAt }

// Attempts は消そうとして消せなかった回数を返す。
func (d *FolderDeletion) Attempts() int64 { return d.attempts }

// validatePath は、path がプロジェクトのフォルダ（projects_root/<id>）の形かを確かめる。
// 中身ごと消すので、整えた形の絶対パスで、最後の名前がプロジェクトの ID（小文字の36文字の UUID）のものに限る。
// 作業フォルダは後から変えられ、前のプロジェクトのフォルダは動かないので、今の projects_root の中かどうかでは比べない。
func validatePath(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return ErrInvalidPath
	}

	name := filepath.Base(path)
	if id, err := project.ParseID(name); err != nil || id.String() != name {
		return ErrInvalidPath
	}

	return nil
}
