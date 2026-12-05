// Package folder は、OS のフォルダを調べ、作り、消す。
package folder

import (
	"context"
	"errors"
	"fmt"
	"os"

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
