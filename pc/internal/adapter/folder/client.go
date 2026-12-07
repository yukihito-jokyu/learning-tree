// Package folder は、OS のフォルダを調べ、作り、消す。
package folder

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// checkPattern は、書き込めるかを確かめるために一時に作るファイルの名前の形。
	checkPattern = ".learning-tree-check-*"

	// dirPerm は、作るフォルダの権限。
	dirPerm = 0o750
)

var _ usecase.FolderClient = (*Client)(nil)

// ErrNotDir は、パスがフォルダではないことを表す。
var ErrNotDir = errors.New("folder: not a directory")

// Client は usecase.FolderClient の OS での実装。
type Client struct{}

// NewClient は Client を作る。
func NewClient() *Client {
	return &Client{}
}

// CheckWritable は、path が既存のフォルダで、その中にファイルを作れるかを調べる。
// 調べるために作った一時のファイルは、すぐに消す。
func (*Client) CheckWritable(_ context.Context, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat folder: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%s: %w", path, ErrNotDir)
	}

	f, err := os.CreateTemp(path, checkPattern)
	if err != nil {
		return fmt.Errorf("write to folder: %w", err)
	}

	name := f.Name()

	if err := errors.Join(f.Close(), os.Remove(name)); err != nil {
		return fmt.Errorf("remove check file: %w", err)
	}

	return nil
}

// Create は、path のフォルダを新しく作る。親のフォルダは作らず、path がもうあるときはエラーを返す。
func (*Client) Create(_ context.Context, path string) error {
	if err := os.Mkdir(path, dirPerm); err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	return nil
}

// Remove は、空のフォルダを消す。中身があるときは消さずにエラーを返す（利用者のファイルを消さないため）。
// そのエラーは、OS の ENOTEMPTY（Windows では ERROR_DIR_NOT_EMPTY）を包むので、errors.Is(err, fs.ErrExist) で見分けられる。
func (*Client) Remove(_ context.Context, path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove folder: %w", err)
	}

	return nil
}

// RemoveAll は、path のフォルダを中身ごと消す。path が無いときは何もしない（消し直しで同じ結果にするため）。
func (*Client) RemoveAll(_ context.Context, path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove folder: %w", err)
	}

	return nil
}

// ResolveInside は、folder の中の相対パス rel を、シンボリックリンクを解いた実体の絶対パスにして返す（設計書の検査順の
// 「フォルダが出力先の中か（シンボリックリンクを解いた実体）」）。rel が絶対パスか .. を含むか、実体が folder の外なら
// usecase.ErrOutsideFolder を返す。.. は、OS が .. の前のリンクを解いてから上へ戻るので、文字の上で消さずに断る。
func (*Client) ResolveInside(_ context.Context, folder, rel string) (string, error) {
	if filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" ||
		slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "..") {
		return "", fmt.Errorf("%s: %w", rel, usecase.ErrOutsideFolder)
	}

	root, err := resolve(folder)
	if err != nil {
		return "", fmt.Errorf("resolve folder: %w", err)
	}

	target, err := resolve(filepath.Join(folder, rel))
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", rel, err)
	}

	if inside, relErr := filepath.Rel(root, target); relErr != nil || inside == ".." ||
		strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s: %w", rel, usecase.ErrOutsideFolder)
	}

	return target, nil
}

// resolve は、絶対パスのシンボリックリンクを解いた実体を返す。まだ無いパスは、今ある一番深い親を解いて残りをつなぐ。
// リンクはあるが先が無いときは、書くと外へ出うるので usecase.ErrOutsideFolder を返す。
func resolve(p string) (string, error) {
	cur := filepath.Clean(p)
	rest := ""

	for {
		resolved, err := filepath.EvalSymlinks(cur)
		if err == nil {
			return filepath.Join(resolved, rest), nil
		}

		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("eval symlinks: %w", err)
		}

		if _, lerr := os.Lstat(cur); lerr == nil {
			return "", fmt.Errorf("%s: broken link: %w", cur, usecase.ErrOutsideFolder)
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			return "", fmt.Errorf("%s: %w", p, fs.ErrNotExist)
		}

		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}
