//go:build !windows

package wrangler

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// launcher は、台本を sh で動かす起動役の実行ファイルの場所。TestMain で作る。
//
// テストは台本の実行ファイルを書かず、起動役へのハードリンクを置き、台本の中身はリンクの隣の .body に書く（#275）。
//   - macOS は新しく書いた実行ファイルを初めて起こすときに確かめる。混んでいると1つに10秒ほどかかり、時間の上限を越える
//     （既にある実行ファイルへのリンクなら、すぐ起きる）
//   - 書きかけの実行ファイルの記述子を、ほかの goroutine の fork が受け継ぐと、Linux ではその台本を起こせない（text file busy）
var launcher string

// launcherScript は起動役の中身。自分を起こしたリンクの名前（$0）に .body を付けたファイルを、引数ごと sh に渡す。
const launcherScript = "#!/bin/sh\nexec /bin/sh \"$0.body\" \"$@\"\n"

func TestMain(m *testing.M) {
	os.Exit(runWithLauncher(m))
}

// runWithLauncher は、起動役を一時のフォルダに用意してテストを回し、終わったらフォルダを消す。
// テストが始まる前（fork が無いうち）に書くので、書きかけの記述子を受け継ぐ子もいない。
// 1回起こして、初めて起こすときの確かめをテストの前に済ませておく。
func runWithLauncher(m *testing.M) int {
	dir, err := os.MkdirTemp("", "wrangler-launcher")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	defer func() { _ = os.RemoveAll(dir) }()

	path := filepath.Join(dir, "launcher")

	if err := os.WriteFile(path, []byte(launcherScript), 0o700); err != nil { //nolint:gosec // G306: 実行の権限が要る
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	if err := os.WriteFile(path+".body", []byte("exit 0\n"), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	if out, err := exec.Command(path).CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "run launcher: %v: %s\n", err, out)

		return 1
	}

	launcher = path

	return m.Run()
}

// writeScript は、body を中身とする sh の台本を path に置き、実行できるようにする。
// 実行ファイルは書かず、起動役へのハードリンクを置き、中身を path.body に書く。
func writeScript(t *testing.T, path, body string) {
	t.Helper()

	if err := os.WriteFile(path+".body", []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	// 置き直すときは前のリンクを外す（リンクに書くと起動役そのものを書き換える）
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	if err := os.Link(launcher, path); err != nil {
		t.Fatal(err)
	}
}
