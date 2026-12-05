// Package folderdeletion は、記録を消した後にまだ消していないフォルダ（表 folder_deletions の1行）を表す。
package folderdeletion

import (
	"math"
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// maxAttempts は、消そうとして消せなかった回数の上限（表の attempts は INTEGER なので、int64 の上限）。
const maxAttempts = math.MaxInt64

// FolderDeletion は、後で中身ごと消すフォルダ。消せたら行を消し、消せなければ回数を増やして次の起動で消し直す。
type FolderDeletion struct {
	path      string
	createdAt time.Time
	attempts  int64
}

// New は、path のフォルダを後で消す印を作る。path の検査は validatePath を見る。
func New(path string, now time.Time) (*FolderDeletion, error) {
	if err := validatePath(path); err != nil {
		return nil, err
	}

	return &FolderDeletion{path: path, createdAt: now}, nil
}

// NewForProject は、プロジェクト id のフォルダ path を後で消す印を作る。
// 中身ごと消すので、New の検査に加えて、path の最後の名前が id と同じものに限る
// （行の folder_path が壊れていても、別のプロジェクトのフォルダを消さないため）。
func NewForProject(id project.ID, path string, now time.Time) (*FolderDeletion, error) {
	if filepath.Base(path) != id.String() {
		return nil, ErrInvalidPath
	}

	return New(path, now)
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
// 中身ごと消す前には CheckRemovable で確かめる。
func Reconstruct(path string, createdAt time.Time, attempts int64) *FolderDeletion {
	return &FolderDeletion{path: path, createdAt: createdAt, attempts: attempts}
}

// CheckRemovable は、中身ごと消してよいパスかを、消す直前に New と同じ規則で確かめる。
// 記録が壊れたときや手で直したときに、関係のないフォルダを消さないための最後の守り。合わなければ ErrInvalidPath を返す。
func (d *FolderDeletion) CheckRemovable() error {
	return validatePath(d.path)
}

// RecordFailure は、消そうとして消せなかったことを数える。上限に達したら、それ以上は増やさない。
func (d *FolderDeletion) RecordFailure() {
	if d.attempts < maxAttempts {
		d.attempts++
	}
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
