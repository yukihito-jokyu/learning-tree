// Package config は、アプリのデータのフォルダの場所を決め、起動のときに用意する。
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	// appDirName は、データのフォルダの名前（#13 の q2 の答え）。
	appDirName = "learning-tree"

	databaseName = "learning-tree.db"
	logDirName   = "logs"
	tmpDirName   = "tmp"

	dirPerm = 0o750
)

// Config は、アプリのデータのフォルダと、その中の場所。
type Config struct {
	DataDir      string
	DatabasePath string
	LogDir       string
	TmpDir       string
}

// Load は、この OS のデータのフォルダ（macOS は ~/Library/Application Support/learning-tree、
// Windows は %APPDATA% の下の learning-tree）の Config を返す。
func Load() (Config, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Config{}, fmt.Errorf("find user config dir: %w", err)
	}

	return New(filepath.Join(base, appDirName)), nil
}

// New は、dataDir をデータのフォルダとする Config を返す。
func New(dataDir string) Config {
	return Config{
		DataDir:      dataDir,
		DatabasePath: filepath.Join(dataDir, databaseName),
		LogDir:       filepath.Join(dataDir, logDirName),
		TmpDir:       filepath.Join(dataDir, tmpDirName),
	}
}

// Prepare は、データのフォルダと logs/・tmp/ がなければ作り、tmp/ の中身を消す。
func (c Config) Prepare() error {
	for _, dir := range []string{c.DataDir, c.LogDir, c.TmpDir} {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	entries, err := os.ReadDir(c.TmpDir)
	if err != nil {
		return fmt.Errorf("read tmp dir: %w", err)
	}

	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(c.TmpDir, e.Name())); err != nil {
			return fmt.Errorf("clear tmp dir: %w", err)
		}
	}

	return nil
}
