// Package folderdeletion は、記録を消した後にまだ消していないフォルダ（表 folder_deletions の1行）を表す。
package folderdeletion

import (
	"math"
	"path/filepath"
	"time"
)

// FolderDeletion は、後で中身ごと消すフォルダ。消せたら行を消し、消せなければ回数を増やして次の起動で消し直す。
type FolderDeletion struct {
	path      string
	createdAt time.Time
	attempts  int64
}

// New は、path のフォルダを後で消す印を作る。
// path は、中身ごと消すので、整えた形の絶対パスで、ファイルシステムの根（/ や C:\）ではないものに限る。
// 作業フォルダ（projects_root）の中にあることは、呼ぶ側が渡すパス（プロジェクトのフォルダ）で決まっている。
func New(path string, now time.Time) (*FolderDeletion, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Dir(path) == path {
		return nil, ErrInvalidPath
	}

	return &FolderDeletion{path: path, createdAt: now}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(path string, createdAt time.Time, attempts int64) *FolderDeletion {
	return &FolderDeletion{path: path, createdAt: createdAt, attempts: attempts}
}

// RecordFailure は、消そうとして消せなかったことを数える。上限に達したら、それ以上は増やさない。
func (d *FolderDeletion) RecordFailure() {
	if d.attempts < math.MaxInt64 {
		d.attempts++
	}
}

// Path は消すフォルダの絶対パスを返す。
func (d *FolderDeletion) Path() string { return d.path }

// CreatedAt は消すと決めた時刻を返す。
func (d *FolderDeletion) CreatedAt() time.Time { return d.createdAt }

// Attempts は消そうとして消せなかった回数を返す。
func (d *FolderDeletion) Attempts() int64 { return d.attempts }
