// Package bundle は、実行ファイルに同梱した motion-deck と local-tts を、中身のハッシュごとのフォルダに展開する（D008）。
package bundle

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
)

//go:embed all:motion-deck
var motionDeck embed.FS

// local-tts は tools の .venv・tests・__pycache__ を除いて写す（Taskfile の bundle:sync）。
//
//go:embed all:local-tts
var localTTS embed.FS

// Hash は同梱した中身のハッシュ（先頭 12 桁）。名前と中身の両方から作る。
func Hash(fsys embed.FS, top string) (string, error) {
	var names []string
	if err := fs.WalkDir(fsys, top, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, p)
		}
		return err
	}); err != nil {
		return "", err
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		b, err := fsys.ReadFile(n)
		if err != nil {
			return "", err
		}
		h.Write([]byte(n + "\x00"))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

// ExtractMotionDeck は runtime/motion-deck/<ハッシュ>/ に展開し、その場所を返す。
func ExtractMotionDeck(runtimeDir string) (string, error) {
	return extract(motionDeck, "motion-deck", runtimeDir)
}

// ExtractLocalTTS は runtime/local-tts/<ハッシュ>/ に展開し、その場所を返す。
// uv はこの tools に .venv を作る（初回だけ Python と依存を入れる）。
func ExtractLocalTTS(runtimeDir string) (string, error) {
	return extract(localTTS, "local-tts", runtimeDir)
}

// extract は既に同じハッシュのものがあれば展開しない。途中で止まっても壊れないよう、一時の名前に書いてから名前を変える。
func extract(fsys embed.FS, top, runtimeDir string) (string, error) {
	h, err := Hash(fsys, top)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(runtimeDir, top, h)
	if _, err := os.Stat(filepath.Join(dst, ".complete")); err == nil {
		return dst, nil
	}
	tmp := dst + ".tmp"
	_ = os.RemoveAll(tmp) // 前に途中で止まった残り
	err = fs.WalkDir(fsys, top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(top, filepath.FromSlash(p))
		target := filepath.Join(tmp, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		b, err := fsys.ReadFile(path.Clean(p))
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o600)
	})
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, ".complete"), []byte(h), 0o600); err != nil {
		return "", err
	}
	_ = os.RemoveAll(dst)
	return dst, os.Rename(tmp, dst)
}
