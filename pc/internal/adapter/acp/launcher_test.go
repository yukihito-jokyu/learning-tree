//go:build !windows

package acp

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// launchers は、#! の行の命令（"/bin/sh" など）から、その命令で台本を動かす起動役の実行ファイルの場所を引く表。TestMain で作る。
//
// テストは台本の実行ファイルを書かず、起動役へのハードリンクを置き、台本の中身はリンクの隣の .body に書く（#275）。
//   - macOS は新しく書いた実行ファイルを初めて起こすときに確かめる。混んでいると1つに10秒ほどかかり、時間の上限を越える
//     （既にある実行ファイルへのリンクなら、すぐ起きる）
//   - 書きかけの実行ファイルの記述子を、ほかの goroutine の fork が受け継ぐと、Linux ではその台本を起こせない（text file busy）
var launchers = map[string]string{}

// launcherInterpreters は、テストの台本が #! の行に書く命令。
var launcherInterpreters = []string{"/bin/sh", "/usr/bin/env bash"}

// prepareLaunchers は、dir に起動役を書き、1回ずつ起こして確かめを済ませておく。
// テストが始まる前（fork が無いうち）に書くので、書きかけの記述子を受け継ぐ子もいない。
func prepareLaunchers(dir string) error {
	for i, interpreter := range launcherInterpreters {
		path := filepath.Join(dir, fmt.Sprintf("launcher%d", i))

		// 起動役は、自分を起こしたリンクの名前（$0）に .body を付けたファイルを、引数ごと interpreter に渡す
		content := "#!/bin/sh\nexec " + interpreter + " \"$0.body\" \"$@\"\n"
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil { //nolint:gosec // G306: 実行の権限が要る
			return fmt.Errorf("write launcher: %w", err)
		}

		if err := os.WriteFile(path+".body", []byte("exit 0\n"), filePerm); err != nil {
			return fmt.Errorf("write launcher body: %w", err)
		}

		if out, err := exec.Command(path).CombinedOutput(); err != nil {
			return fmt.Errorf("run launcher %s: %w: %s", interpreter, err, out)
		}

		launchers[interpreter] = path
	}

	return nil
}

// runWithLaunchers は、起動役を一時のフォルダに用意してテストを回し、終わったらフォルダを消す。
func runWithLaunchers(m *testing.M) int {
	dir, err := os.MkdirTemp("", "acp-launcher")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	defer func() { _ = os.RemoveAll(dir) }()

	if err := prepareLaunchers(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	return m.Run()
}

// writeExecutable は、path に content（#! の行から）の台本を置き、実行できるようにする。
// 実行ファイルは書かず、#! の行の命令の起動役へのハードリンクを置き、content を path.body に書く。
func writeExecutable(t *testing.T, path, content string) string {
	t.Helper()

	shebang, _, _ := strings.Cut(content, "\n")

	launcher, ok := launchers[strings.TrimPrefix(shebang, "#!")]
	if !ok {
		t.Fatalf("台本の #! の行 %q の起動役が無い", shebang)
	}

	writeFile(t, path+".body", content)

	// 置き直すときは前のリンクを外す（リンクに書くと起動役そのものを書き換える）
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	if err := os.Link(launcher, path); err != nil {
		t.Fatal(err)
	}

	return path
}
