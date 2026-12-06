//go:build !windows

package acp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// basePath は、GUI から起動したアプリの PATH。ここには node が無い。
const basePath = "PATH=/usr/bin:/bin:/usr/sbin:/sbin"

// stopMargin は、止めてから戻るまでに許す時間の余り。台本は30秒眠るので、止められなければこれを超える。
// 全部のテストを並べて回すと起動だけで2秒ほどかかるので、余りを大きく取る。
const stopMargin = 10 * time.Second

func TestClient_findNode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// script は、シェルの代わりに起こす台本の中身。$2 に聞く命令が入る。空なら本物の /bin/zsh を使う
		script string
		// zshrc は、/bin/zsh を使うときに HOME の .zshrc に書く中身。{{nodeDir}} は node を置いたフォルダに変える
		zshrc string
		// nodeOnPath は、環境変数の PATH に node のフォルダを入れるか
		nodeOnPath bool
		// stopAfter が 0 でなければ、その時間で ctx を止める（終了の手順8）
		stopAfter time.Duration
		wantNode  bool
		wantErr   error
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
			name:       "初期化が後ろに残したものが出力を閉じなくても、答えを出したら waitDelay で戻る",
			script:     "sleep 30 &\neval \"$2\"\n",
			nodeOnPath: true,
			wantNode:   true,
			within:     waitDelay + stopMargin,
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
			node := writeScript(t, filepath.Join(home, "nvm", "bin", "node"), "exit 0\n")
			shell := prepareShell(t, home, tt.script, strings.ReplaceAll(tt.zshrc, "{{nodeDir}}", filepath.Dir(node)))

			environ := []string{"HOME=" + home, basePath}
			if tt.nodeOnPath {
				environ = withNodePath(environ, node)
			}

			ctx := stoppingContext(t, tt.stopAfter)

			c := NewClient(filepath.Join(home, "agents"), shell, home, environ)

			start := time.Now()
			got, err := c.findNode(ctx)

			assertWithin(t, start, tt.within)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantNode && got != node {
				t.Errorf("node = %q, want %q", got, node)
			}
		})
	}
}

func TestClient_install(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// npm は、node と同じフォルダに置く npm の台本の中身。{{out}} は npm が受けたものを書くファイルに変える
		npm string
		// stopAfter が 0 でなければ、その時間で ctx を止める（終了の手順8）
		stopAfter time.Duration
		wantErr   bool
		// wantOut は、npm が受けた引数と PATH の先頭（成功のときだけ見る）
		wantOut string
		within  time.Duration
	}{
		{
			name:    "node と同じ場所の npm を直に起動し、PATH の先頭に node のフォルダを入れる",
			npm:     "echo \"$* ${PATH%%:*}\" > '{{out}}'\n",
			wantOut: "ci --ignore-scripts --no-audit --no-fund {{nodeDir}}\n",
			within:  stopMargin,
		},
		{
			name:    "npm ci が失敗すると、エラーを返して取り込んだ印を書かない",
			npm:     "echo 'network error' >&2\nexit 1\n",
			wantErr: true,
			within:  stopMargin,
		},
		{
			name:      "npm ci が終わらなくても、ctx を止めると npm とその子を止めて戻る",
			npm:       "sleep 30 &\nsleep 30\n",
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
			writeScript(t, filepath.Join(home, "nvm", "bin", "npm"), strings.ReplaceAll(tt.npm, "{{out}}", out))

			ctx := stoppingContext(t, tt.stopAfter)

			dir := filepath.Join(home, "agents")
			c := NewClient(dir, "/bin/sh", home, []string{"HOME=" + home, basePath})

			start := time.Now()
			err := c.install(ctx, node)

			assertWithin(t, start, tt.within)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			_, markerErr := os.Stat(filepath.Join(dir, installedLockName))
			if got := markerErr == nil; got == tt.wantErr {
				t.Errorf("取り込んだ印がある = %v, want %v", got, !tt.wantErr)
			}

			if !tt.wantErr {
				assertFile(t, out, strings.ReplaceAll(tt.wantOut, "{{nodeDir}}", filepath.Dir(node)))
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

	writeFile(t, path, "#!/bin/sh\n"+body)

	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}

	return path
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
