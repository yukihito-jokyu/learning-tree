// Package bundle は、実行ファイルに組み込んだ motion-deck と local-tts を、アプリのデータのフォルダの
// runtime/<名前>/<版>/ に展開する（設計書の判断「書き出しと声の作り直しは、作成のAIを通さず…」と表 app_data_folder の runtime）。
// 中身は試作 motion-deck-local の foundation/pc/internal/bundle/ から写したもので、手で直さない。
package bundle

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	// versionLen は、版の名前にする、中身のハッシュの16進の桁数。
	versionLen = 12
	// partialPrefix は、展開の途中の一時のフォルダの名前の頭。版のフォルダと同じ場所に作り、終わったら版の名前に変える。
	partialPrefix = ".partial-"

	dirPerm  = 0o750
	filePerm = 0o600
)

var (
	//go:embed all:motion-deck
	motionDeck embed.FS
	// local-tts は、tools の .venv・tests・__pycache__ を除いて写してある。.venv は展開した後に uv が作る。
	//
	//go:embed all:local-tts
	localTTS embed.FS
)

// ExtractMotionDeck は、組み込んだ motion-deck を runtimeDir/motion-deck/<版>/ に展開し、その場所を返す。
func ExtractMotionDeck(runtimeDir string) (string, error) {
	return Extract(motionDeck, "motion-deck", runtimeDir)
}

// ExtractLocalTTS は、組み込んだ local-tts を runtimeDir/local-tts/<版>/ に展開し、その場所を返す。
func ExtractLocalTTS(runtimeDir string) (string, error) {
	return Extract(localTTS, "local-tts", runtimeDir)
}

// Extract は、fsys の top の下のファイルを runtimeDir/top/<版>/ に展開し、その場所を返す。版は、中身の名前とバイトから作る
// SHA-256 の先頭12桁にする。その版のフォルダが既にあり、組み込んだファイルが全て同じ中身であれば展開し直さない
// （uv が作る .venv のような、後から足されたファイルは比べない）。違えば一時のフォルダに展開し直してから名前を変えるので、
// 途中で止まっても書きかけの版のフォルダを残さない。書くのは runtimeDir/top を根にした os.Root の中だけで、その外を指すリンクはたどらない。
func Extract(fsys fs.FS, top, runtimeDir string) (string, error) {
	files, err := readFiles(fsys, top)
	if err != nil {
		return "", fmt.Errorf("read bundled %s: %w", top, err)
	}

	version := versionOf(files)
	parent := filepath.Join(runtimeDir, top)

	if err = os.MkdirAll(parent, dirPerm); err != nil {
		return "", fmt.Errorf("create %s: %w", parent, err)
	}

	root, err := os.OpenRoot(parent)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", parent, err)
	}
	defer root.Close()

	if err = removePartials(root); err != nil {
		return "", err
	}

	if same(root, version, files) {
		return filepath.Join(parent, version), nil
	}

	if err = write(root, version, files); err != nil {
		return "", fmt.Errorf("extract %s %s: %w", top, version, err)
	}

	return filepath.Join(parent, version), nil
}

// RemoveOldVersions は、Extract が返した今の版のフォルダ current と同じ場所（runtime/<名前>/ の直下）にある、
// 今の版でない版のフォルダを消す（人が決めた、2026-12-07、PR #205）。版のフォルダは名前が12桁の16進のフォルダだけで、
// ファイルとリンクは消さない。消すのは runtime/<名前> を根にした os.Root の中だけ。local-tts の古い版の .venv も一緒に消える。
func RemoveOldVersions(current string) error {
	parent, keep := filepath.Dir(current), filepath.Base(current)

	root, err := os.OpenRoot(parent)
	if err != nil {
		return fmt.Errorf("open %s: %w", parent, err)
	}
	defer root.Close()

	names, err := readNames(root)
	if err != nil {
		return err
	}

	var errs []error

	for _, name := range names {
		if name == keep || !isVersion(name) {
			continue
		}

		info, err := root.Lstat(name)
		if err != nil || !info.IsDir() {
			continue
		}

		if err := root.RemoveAll(name); err != nil {
			errs = append(errs, fmt.Errorf("remove old version %s: %w", name, err))
		}
	}

	return errors.Join(errs...)
}

// bundledFile は、組み込んだファイル1つ。name は top からの / 区切りの相対パス。
type bundledFile struct {
	name string
	data []byte
}

// readFiles は、fsys の top の下の通常のファイルを、名前の順に読む。
func readFiles(fsys fs.FS, top string) ([]bundledFile, error) {
	var files []bundledFile

	err := fs.WalkDir(fsys, top, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}

		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}

		files = append(files, bundledFile{name: p[len(top)+1:], data: data})

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", top, err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("%s: %w", top, fs.ErrNotExist)
	}

	return files, nil
}

// versionOf は、ファイルの名前と中身のハッシュを名前の順につないだものの SHA-256 の先頭12桁を返す。
func versionOf(files []bundledFile) string {
	h := sha256.New()

	for _, f := range files {
		sum := sha256.Sum256(f.data)
		fmt.Fprintf(h, "%s\x00%s\n", f.name, hex.EncodeToString(sum[:]))
	}

	return hex.EncodeToString(h.Sum(nil))[:versionLen]
}

// removePartials は、前の展開が途中で止まって残った一時のフォルダを消す。
func removePartials(root *os.Root) error {
	names, err := readNames(root)
	if err != nil {
		return err
	}

	for _, name := range names {
		if !strings.HasPrefix(name, partialPrefix) {
			continue
		}

		if err := root.RemoveAll(name); err != nil {
			return fmt.Errorf("remove %s: %w", name, err)
		}
	}

	return nil
}

// same は、version のフォルダに、組み込んだファイルが全て同じ中身であるかを返す。
func same(root *os.Root, version string, files []bundledFile) bool {
	for _, f := range files {
		data, err := root.ReadFile(path.Join(version, f.name))
		if err != nil || !bytes.Equal(data, f.data) {
			return false
		}
	}

	return true
}

// write は、一時のフォルダに files を書いてから、version の名前に変える。前の version のフォルダがあれば、名前を変える直前に消す。
// 失敗したら一時のフォルダを消す。
func write(root *os.Root, version string, files []bundledFile) error {
	partial := partialPrefix + version

	err := writeFiles(root, partial, files)
	if err == nil {
		err = replace(root, partial, version)
	}

	if err != nil {
		return errors.Join(err, root.RemoveAll(partial))
	}

	return nil
}

// writeFiles は、partial のフォルダを作り、その中に files を書く。
func writeFiles(root *os.Root, partial string, files []bundledFile) error {
	if err := root.Mkdir(partial, dirPerm); err != nil {
		return fmt.Errorf("create %s: %w", partial, err)
	}

	for _, f := range files {
		name := path.Join(partial, f.name)

		if err := root.MkdirAll(path.Dir(name), dirPerm); err != nil {
			return fmt.Errorf("create dir of %s: %w", f.name, err)
		}

		if err := root.WriteFile(name, f.data, filePerm); err != nil {
			return fmt.Errorf("write %s: %w", f.name, err)
		}
	}

	return nil
}

// replace は、version のフォルダを消してから、partial を version の名前に変える。
func replace(root *os.Root, partial, version string) error {
	if err := root.RemoveAll(version); err != nil {
		return fmt.Errorf("remove old %s: %w", version, err)
	}

	if err := root.Rename(partial, version); err != nil {
		return fmt.Errorf("rename %s to %s: %w", partial, version, err)
	}

	return nil
}

// readNames は、root の直下の名前を返す。
func readNames(root *os.Root) ([]string, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, fmt.Errorf("open runtime dir: %w", err)
	}

	names, err := dir.Readdirnames(-1)
	_ = dir.Close()

	if err != nil {
		return nil, fmt.Errorf("read runtime dir: %w", err)
	}

	return names, nil
}

// isVersion は、name が版の名前（versionOf が返す、12桁の小文字の16進）かを返す。
func isVersion(name string) bool {
	if len(name) != versionLen {
		return false
	}

	for _, r := range name {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}

	return true
}
