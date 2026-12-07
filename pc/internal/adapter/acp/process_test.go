//go:build !windows

package acp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// guiPath は、GUI から起動したアプリの PATH。ここには node も asdf の本体も無い。
const guiPath = "/usr/bin:/bin:/usr/sbin:/sbin"

// basePath は、GUI から起動したアプリの環境変数の PATH。
const basePath = "PATH=" + guiPath

// stopMargin は、止めてから戻るまでに許す時間の余り。台本は30秒眠るので、止められなければこれを超える。
// 全部のテストを並べて回すと起動だけで2秒ほどかかるので、余りを大きく取る。
const stopMargin = 10 * time.Second

func TestClient_findNode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// script は、シェルの代わりに起こす台本の中身。$2 に聞く命令が入る。空なら本物の /bin/zsh を使う
		script string
		// script の {{pid}} は、後ろに残したものの pid を書くファイルに変える
		// zshrc は、/bin/zsh を使うときに HOME の .zshrc に書く中身。{{nodeDir}} は node を置いたフォルダに変える
		zshrc string
		// nodeOnPath は、環境変数の PATH に node のフォルダを入れるか
		nodeOnPath bool
		// stopAfter が 0 でなければ、その時間で ctx を止める（終了の手順8）
		stopAfter time.Duration
		// wantNode なら、node の場所と、node のフォルダから始まるシェルの PATH を返す
		wantNode bool
		// wantNoLeftover なら、戻った後に、台本が後ろに残したもの（{{pid}} に書いた pid）が止まっている
		wantNoLeftover bool
		wantErr        error
		// within は、呼んでから戻るまでの上限
		within time.Duration
	}{
		{
			name:       "初期化が文字を出しても、印で囲んだ node の場所を取る",
			script:     "printf 'welcome'\neval \"$2\"\necho 'bye'\n",
			nodeOnPath: true,
			wantNode:   true,
			within:     stopMargin,
		},
		{
			name:    "node が無いと errNodeNotFound",
			script:  "eval \"$2\"\n",
			wantErr: errNodeNotFound,
			within:  stopMargin,
		},
		{
			name:    "答えを出さずに終わると errNodeNotFound",
			script:  "exit 1\n",
			wantErr: errNodeNotFound,
			within:  stopMargin,
		},
		{
			name:           "初期化が後ろに残したものが出力を閉じなくても、答えを出したら waitDelay で戻り、残したものを止める",
			script:         "sleep 60 &\necho $! > '{{pid}}'\neval \"$2\"\n",
			nodeOnPath:     true,
			wantNode:       true,
			wantNoLeftover: true,
			within:         waitDelay + stopMargin,
		},
		{
			name:      "初期化が終わらなくても、ctx を止めるとシェルとその子を止めて戻る",
			script:    "sleep 30 &\nsleep 30\neval \"$2\"\n",
			stopAfter: 200 * time.Millisecond,
			wantErr:   errNodeNotFound,
			within:    stopMargin,
		},
		{
			name:     "nvm のように ~/.zshrc で PATH を足した node も見つける",
			zshrc:    "export PATH=\"{{nodeDir}}:$PATH\"\n",
			wantNode: true,
			within:   findNodeTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			pidFile := filepath.Join(home, "leftover-pid")
			node := writeScript(t, filepath.Join(home, "nvm", "bin", "node"), "exit 0\n")
			script := strings.ReplaceAll(tt.script, "{{pid}}", pidFile)
			shell := prepareShell(t, home, script, strings.ReplaceAll(tt.zshrc, "{{nodeDir}}", filepath.Dir(node)))

			environ := []string{"HOME=" + home, basePath}
			if tt.nodeOnPath {
				environ = []string{"HOME=" + home, "PATH=" + filepath.Dir(node) + ":" + guiPath}
			}

			ctx := stoppingContext(t, tt.stopAfter)

			c := NewClient(Dirs{Agents: filepath.Join(home, "agents"), Data: home}, shell, home, environ, ToolServer{})

			start := time.Now()
			got, path, err := c.findNode(ctx)

			assertWithin(t, start, tt.within)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantNode {
				assertFoundNode(t, got, path, node)
			}

			if tt.wantNoLeftover {
				assertStopped(t, pidFile)
			}
		})
	}
}

func TestClient_install(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// npm は、node と同じフォルダに置く npm の中身（#! の行から）。{{out}} は受けたものを書くファイルに変える
		npm string
		// stopAfter が 0 でなければ、その時間で ctx を止める（終了の手順8）
		stopAfter time.Duration
		wantErr   bool
		// wantOut は、npm（か asdf の本体）が受けた引数と PATH（成功のときだけ見る）。{{path}} は渡した PATH に変える
		wantOut string
		within  time.Duration
	}{
		{
			name:    "node と同じ場所の npm を直に起動し、node を見つけたシェルの PATH を渡す",
			npm:     "#!/bin/sh\necho \"$* $PATH\" > '{{out}}'\n",
			wantOut: "ci --ignore-scripts --no-audit --no-fund {{path}}\n",
			within:  stopMargin,
		},
		{
			// asdf 0.16 以降の shim の形。asdf の本体は、シェルの PATH にあり GUI の PATH には無い場所に置く
			name:    "asdf の shim（exec asdf exec）の npm でも、シェルの PATH で asdf を見つけて npm ci が通る",
			npm:     "#!/usr/bin/env bash\n# asdf-plugin: nodejs 22.12.0\nexec asdf exec \"npm\" \"$@\"\n",
			wantOut: "exec npm ci --ignore-scripts --no-audit --no-fund\n",
			within:  stopMargin,
		},
		{
			name:    "npm ci が失敗すると、エラーを返して取り込んだ印を書かない",
			npm:     "#!/bin/sh\necho 'network error' >&2\nexit 1\n",
			wantErr: true,
			within:  stopMargin,
		},
		{
			name:      "npm ci が終わらなくても、ctx を止めると npm とその子を止めて戻る",
			npm:       "#!/bin/sh\nsleep 30 &\nsleep 30\n",
			stopAfter: 200 * time.Millisecond,
			wantErr:   true,
			within:    stopMargin,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			out := filepath.Join(home, "npm-out")
			node := writeScript(t, filepath.Join(home, "nvm", "bin", "node"), "exit 0\n")
			writeExecutable(t, filepath.Join(home, "nvm", "bin", "npm"), strings.ReplaceAll(tt.npm, "{{out}}", out))
			// asdf の本体の代わり。受けた引数を書いて成功する
			brew := filepath.Join(home, "brew", "bin")
			writeScript(t, filepath.Join(brew, "asdf"), "echo \"$*\" > '"+out+"'\n")

			// node を見つけたシェルの PATH。GUI の PATH には無い asdf の場所を含む
			path := filepath.Dir(node) + ":" + brew + ":" + guiPath

			ctx := stoppingContext(t, tt.stopAfter)

			dir := filepath.Join(home, "agents")
			c := NewClient(
				Dirs{Agents: dir, Data: home},
				"/bin/sh",
				home,
				[]string{"HOME=" + home, basePath},
				ToolServer{},
			)

			start := time.Now()
			err := c.install(ctx, node, path)

			assertWithin(t, start, tt.within)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			_, markerErr := os.Stat(filepath.Join(dir, installedLockName))
			if got := markerErr == nil; got == tt.wantErr {
				t.Errorf("取り込んだ印がある = %v, want %v", got, !tt.wantErr)
			}

			if !tt.wantErr {
				assertFile(t, out, strings.ReplaceAll(tt.wantOut, "{{path}}", path))
			}
		})
	}
}

// stoppingContext は、stopAfter が 0 でなければ、その時間で止まる ctx を返す。
func stoppingContext(t *testing.T, stopAfter time.Duration) context.Context {
	t.Helper()

	if stopAfter == 0 {
		return t.Context()
	}

	ctx, cancel := context.WithTimeout(t.Context(), stopAfter)
	t.Cleanup(cancel)

	return ctx
}

// prepareShell は、script が空でなければそれを台本にしたシェルを、空なら本物の /bin/zsh を返す。
// zshrc が空でなければ、HOME の .zshrc に書く。
func prepareShell(t *testing.T, home, script, zshrc string) string {
	t.Helper()

	if zshrc != "" {
		writeFile(t, filepath.Join(home, ".zshrc"), zshrc)
	}

	if script != "" {
		return writeScript(t, filepath.Join(home, "shell"), script)
	}

	const zsh = "/bin/zsh"
	if _, err := os.Stat(zsh); err != nil {
		t.Skip("/bin/zsh が無い")
	}

	return zsh
}

// assertWithin は、start から今までが within 以内かを確かめる。
func assertWithin(t *testing.T, start time.Time, within time.Duration) {
	t.Helper()

	if elapsed := time.Since(start); elapsed > within {
		t.Errorf("戻るまで %v, want %v 以内", elapsed, within)
	}
}

// assertFile は、path の中身が want かを確かめる。
func assertFile(t *testing.T, path, want string) {
	t.Helper()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	if string(got) != want {
		t.Errorf("%s = %q, want %q", filepath.Base(path), got, want)
	}
}

// writeScript は、path に sh の台本を書いて、実行できるようにする。
func writeScript(t *testing.T, path, body string) string {
	t.Helper()

	return writeExecutable(t, path, "#!/bin/sh\n"+body)
}

// writeExecutable は、path に content（#! の行から）を書いて、実行できるようにする。
func writeExecutable(t *testing.T, path, content string) string {
	t.Helper()

	writeFile(t, path, content)

	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}

	return path
}

// assertFoundNode は、findNode が node の場所と、node のフォルダから始まるシェルの PATH を返したかを確かめる。
func assertFoundNode(t *testing.T, got, path, node string) {
	t.Helper()

	if got != node {
		t.Errorf("node = %q, want %q", got, node)
	}

	if want := filepath.Dir(node) + ":"; !strings.HasPrefix(path, want) {
		t.Errorf("PATH = %q, want %q から始まる", path, want)
	}
}

// assertStopped は、pidFile に書かれた pid のプロセスが止まっている（遅くとも stopMargin のうちに消える）かを確かめる。
// 止めたものは親のシェルが終わっているので、init に引き取られて消えるまで少し待つ。
func assertStopped(t *testing.T, pidFile string) {
	t.Helper()

	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read %s: %v", pidFile, err)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatalf("pid %q: %v", b, err)
	}

	for deadline := time.Now().Add(stopMargin); ; time.Sleep(50 * time.Millisecond) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}

		if time.Now().After(deadline) {
			killErr := syscall.Kill(pid, syscall.SIGKILL)

			t.Fatalf("後ろに残したもの（pid %d）が止まっていない（後片付けの SIGKILL: %v）", pid, killErr)
		}
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(body), filePerm); err != nil {
		t.Fatal(err)
	}
}
