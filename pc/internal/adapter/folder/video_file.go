package folder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// journalName は、画面での手直しの保存の記録のファイル（設計書の回復「画面での手直しの保存で…」の .fix-journal）。
	journalName = ".fix-journal"
	// tempSuffix は、手直しの保存で書く一時ファイルの名前の後ろ。
	tempSuffix = ".fix-tmp"
	// backupTempSuffix は、写しを作っている間の一時の名前の後ろ（写し終えてから、後ろを外した名前に変える）。
	backupTempSuffix = ".tmp"
	// filePerm は、書くファイルの権限。
	filePerm = 0o644
)

var _ usecase.VideoFileClient = (*Client)(nil)

// journal は、記録のファイルの中身。置き換えるファイルの名前と、置き換えた後の内容の版と、ナレーションを直したか。
type journal struct {
	ContentRevision int64    `json:"contentRevision"`
	RemakesVoice    bool     `json:"remakesVoice"`
	Files           []string `json:"files"`
}

// ReadFile は、folder の中のファイル name を読む。
func (*Client) ReadFile(_ context.Context, folder, name string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(folder, name))
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	return b, nil
}

// StatFile は、ファイル path の大きさと最後に書いた時刻を返す。無ければ usecase.ErrFileMissing を包んで返す。
func (*Client) StatFile(_ context.Context, path string) (usecase.FileStat, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return usecase.FileStat{}, fmt.Errorf("stat file: %w: %w", usecase.ErrFileMissing, err)
	}

	if err != nil {
		return usecase.FileStat{}, fmt.Errorf("stat file: %w", err)
	}

	return usecase.FileStat{Size: info.Size(), ModifiedAt: info.ModTime().UTC()}, nil
}

// WriteFix は、files の全てを一時ファイルに書いてディスクへ送り終えてから、記録のファイルを書き（一時の名前から名前を
// 変えるので、半分だけの記録は残らない）、一時ファイルで元のファイルを置き換える。記録のファイルは残す。
func (*Client) WriteFix(
	_ context.Context,
	folder string,
	files map[string][]byte,
	fix usecase.FixJournal,
) error {
	names := slices.Sorted(func(yield func(string) bool) {
		for name := range files {
			if !yield(name) {
				return
			}
		}
	})

	for _, name := range names {
		if err := writeSynced(filepath.Join(folder, name+tempSuffix), files[name]); err != nil {
			return err
		}
	}

	b, err := json.Marshal(journal{ContentRevision: fix.ContentRevision, RemakesVoice: fix.RemakesVoice, Files: names})
	if err != nil {
		return fmt.Errorf("marshal fix journal: %w", err)
	}

	path := filepath.Join(folder, journalName)
	if err = writeSynced(path+tempSuffix, b); err != nil {
		return err
	}

	if err = os.Rename(path+tempSuffix, path); err != nil {
		return fmt.Errorf("write fix journal: %w", err)
	}

	return replaceTemps(folder, names)
}

// FinishFix は、folder の記録のファイルを消す。無ければ何もしない。
func (*Client) FinishFix(_ context.Context, folder string) error {
	if err := os.Remove(filepath.Join(folder, journalName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove fix journal: %w", err)
	}

	return nil
}

// RecoverFix は、記録のファイルがあれば残っている一時ファイルの置き換えを終えて記録の中身と true を返す。
// 無ければ残っている一時ファイル（記録の一時ファイルを含む）を消して false を返す。
func (*Client) RecoverFix(_ context.Context, folder string) (usecase.FixJournal, bool, error) {
	b, err := os.ReadFile(filepath.Join(folder, journalName))
	if errors.Is(err, fs.ErrNotExist) {
		return usecase.FixJournal{}, false, removeTemps(folder)
	}

	if err != nil {
		return usecase.FixJournal{}, false, fmt.Errorf("read fix journal: %w", err)
	}

	var j journal
	if err = json.Unmarshal(b, &j); err != nil {
		return usecase.FixJournal{}, false, fmt.Errorf("parse fix journal: %w", err)
	}

	if err = replaceTemps(folder, j.Files); err != nil {
		return usecase.FixJournal{}, false, err
	}

	return usecase.FixJournal{ContentRevision: j.ContentRevision, RemakesVoice: j.RemakesVoice}, true, nil
}

// Backup は、folder を中身ごと一時の名前（backup に .tmp を付けた名前）に写し終えてから、名前を backup に変える
// （シンボリックリンクはリンクのまま写す）。途中で失敗したら一時の写しを消すので、backup は完全な写しのときだけある。
// backup がもうあれば、それが始める前の中身（同じ依頼をもう一度試すとき）なので、作り直さずに何もしない。
func (*Client) Backup(_ context.Context, folder, backup string) error {
	if _, err := os.Lstat(backup); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("stat backup: %w", err)
	}

	temp := backup + backupTempSuffix
	if err := os.RemoveAll(temp); err != nil {
		return fmt.Errorf("remove old partial backup: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(backup), dirPerm); err != nil {
		return fmt.Errorf("create backup root: %w", err)
	}

	if err := copyTree(folder, temp); err != nil {
		return errors.Join(fmt.Errorf("copy backup: %w", err), os.RemoveAll(temp))
	}

	if err := os.Rename(temp, backup); err != nil {
		return errors.Join(fmt.Errorf("finish backup: %w", err), os.RemoveAll(temp))
	}

	return nil
}

// RestoreBackup は、backup があれば folder を消して backup の名前を folder に変え、true を返す。無ければ false を返す。
// folder を消した後に止まっても、backup が残るので、もう一度呼べば戻せる（写しが正）。
func (*Client) RestoreBackup(_ context.Context, backup, folder string) (bool, error) {
	if _, err := os.Lstat(backup); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("stat backup: %w", err)
	}

	if err := os.RemoveAll(folder); err != nil {
		return false, fmt.Errorf("remove video folder: %w", err)
	}

	if err := os.Rename(backup, folder); err != nil {
		return false, fmt.Errorf("restore backup: %w", err)
	}

	return true, nil
}

// ListBackups は、root の中の写しのフォルダの名前を返す。写しを作る途中で止まった一時の写し（名前が .tmp で終わる）は、
// 戻すと動画のファイルが欠けるので、返さずに消す。root が無ければ空を返す。
func (*Client) ListBackups(_ context.Context, root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("list backups: %w", err)
	}

	var names []string

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		if strings.HasSuffix(e.Name(), backupTempSuffix) {
			if err = os.RemoveAll(filepath.Join(root, e.Name())); err != nil {
				return nil, fmt.Errorf("remove partial backup: %w", err)
			}

			continue
		}

		names = append(names, e.Name())
	}

	return names, nil
}

// replaceTemps は、names の一時ファイルが残っていれば、それで元のファイルを置き換える。
func replaceTemps(folder string, names []string) error {
	for _, name := range names {
		path := filepath.Join(folder, name)

		err := os.Rename(path+tempSuffix, path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("replace %s: %w", name, err)
		}
	}

	return nil
}

// removeTemps は、folder の直下の一時ファイルを消す。folder が無ければ何もしない。
func removeTemps(folder string) error {
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("list video folder: %w", err)
	}

	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), tempSuffix) {
			continue
		}

		if err = os.Remove(filepath.Join(folder, e.Name())); err != nil {
			return fmt.Errorf("remove temp file: %w", err)
		}
	}

	return nil
}

// writeSynced は、path に b を書き、ディスクへ送ってから閉じる。
func writeSynced(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, filePerm)
	if err != nil {
		return fmt.Errorf("create %s: %w", filepath.Base(path), err)
	}

	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}

	if err = errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}

	return nil
}

// copyTree は、folder を中身ごと dst に写す。
func copyTree(folder, dst string) error {
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(folder, path)
		if err != nil {
			return fmt.Errorf("relative path: %w", err)
		}

		return copyEntry(path, filepath.Join(dst, rel), d)
	})
	if err != nil {
		return fmt.Errorf("walk: %w", err)
	}

	return nil
}

// copyEntry は、src の1つ（フォルダ・リンク・ファイル）を dst に写す。
func copyEntry(src, dst string, d fs.DirEntry) error {
	switch {
	case d.IsDir():
		if err := os.MkdirAll(dst, dirPerm); err != nil {
			return fmt.Errorf("create folder: %w", err)
		}

		return nil

	case d.Type()&fs.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return fmt.Errorf("read link: %w", err)
		}

		if err = os.Symlink(target, dst); err != nil {
			return fmt.Errorf("copy link: %w", err)
		}

		return nil

	default:
		return copyFile(src, dst)
	}
}

// copyFile は、ファイル src を、同じ権限で dst に写す。
func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}

	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return errors.Join(fmt.Errorf("create file: %w", err), in.Close())
	}

	_, err = io.Copy(out, in)
	if err = errors.Join(err, out.Close(), in.Close()); err != nil {
		return fmt.Errorf("copy file: %w", err)
	}

	return nil
}
