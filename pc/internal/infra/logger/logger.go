// Package logger は、ログを logs/app.log に書く slog を作る。
package logger

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

const (
	fileName = "app.log"

	// maxBytes を超える書き込みの前に入れ替え、古いものを keep 個まで残す（設計書の app_data_folder の logs）。
	maxBytes = 10 << 20
	keep     = 5

	filePerm = 0o600
)

// rotatingFile は、大きくなったら入れ替える app.log。
type rotatingFile struct {
	mu   sync.Mutex
	path string
	f    *os.File
	size int64
}

// Open は、dir/app.log に JSON の形で書く slog と、閉じるための io.Closer を返す。
// app.log は 10MiB を超える前に app.log.1 に入れ替え、古いものを app.log.5 まで残す。
func Open(dir string) (*slog.Logger, io.Closer, error) {
	r := &rotatingFile{path: filepath.Join(dir, fileName)}
	if err := r.open(); err != nil {
		return nil, nil, err
	}

	return slog.New(slog.NewJSONHandler(r, nil)), r, nil
}

// Write は、p を書く。書くと maxBytes を超えるときは、先に入れ替える。
// 入れ替えに失敗しても p は今の app.log に書き、入れ替えのエラーを返す。
func (r *rotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var rotateErr error
	if r.size > 0 && r.size+int64(len(p)) > maxBytes {
		rotateErr = r.rotate()
	}

	n, err := r.f.Write(p)
	r.size += int64(n)

	if err != nil {
		return n, errors.Join(rotateErr, fmt.Errorf("write log: %w", err))
	}

	return n, rotateErr
}

// Close は、app.log を閉じる。
func (r *rotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.f.Close(); err != nil {
		return fmt.Errorf("close log: %w", err)
	}

	return nil
}

// open は、app.log を足し書きで開き、今の大きさを読む。
func (r *rotatingFile) open() error {
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, filePerm)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}

	info, err := f.Stat()
	if err != nil {
		return errors.Join(fmt.Errorf("stat log: %w", err), f.Close())
	}

	r.f = f
	r.size = info.Size()

	return nil
}

// rotate は、app.log.(keep-1)→app.log.keep … app.log→app.log.1 とずらし、新しい app.log を開く。
// 名前の変更に失敗したときも app.log を開き直し、入れ替えずに同じ app.log へ書き続けられるようにする。
func (r *rotatingFile) rotate() error {
	if err := r.f.Close(); err != nil {
		return fmt.Errorf("close log: %w", err)
	}

	if err := r.shift(); err != nil {
		return errors.Join(err, r.open())
	}

	return r.open()
}

// shift は、古いログの名前を1つずつずらし、app.log を app.log.1 にする。
func (r *rotatingFile) shift() error {
	for i := keep - 1; i >= 1; i-- {
		if err := renameIfExists(r.backup(i), r.backup(i+1)); err != nil {
			return err
		}
	}

	return renameIfExists(r.path, r.backup(1))
}

// backup は、i 番目に古いログのパスを返す。
func (r *rotatingFile) backup(i int) string {
	return r.path + "." + strconv.Itoa(i)
}

// renameIfExists は、from があれば to に移す（to にあったものは消える）。
func renameIfExists(from, to string) error {
	if err := os.Rename(from, to); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("rotate log %s: %w", filepath.Base(from), err)
	}

	return nil
}
