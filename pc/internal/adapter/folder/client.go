// Package folder は、OS のフォルダを調べる。
package folder

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// checkPattern は、書き込めるかを確かめるために一時に作るファイルの名前の形。
const checkPattern = ".learning-tree-check-*"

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
