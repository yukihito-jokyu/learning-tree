//go:build !windows

package command

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClient_RenderMP4_RenderPPTX(t *testing.T) {
	t.Parallel()

	// node の台本は、受けた引数を残し、命令の名前を --out の一時のファイルに書く。fail なら書いた後に0以外で終わる
	const (
		ok   = "echo \"$@\" > \"$HOME/args\"\nprintf %s \"$2\" > \"$5\"\necho '書き出しました'\n"
		fail = "echo \"$@\" > \"$HOME/args\"\nprintf %s \"$2\" > \"$5\"\necho 'ブラウザを起動できません' >&2\nexit 1\n"
	)

	tests := []struct {
		name string
		run  func(c *Client, folder, out string) (string, error)
		ext  string
		node string
		// existing は、前に書き出したファイルの中身。空なら置かない
		existing string
		// wantCommand は motion-deck の命令の名前、wantFile は終わった後の out の中身（空なら無い）
		wantCommand string
		wantFile    string
		wantErr     string
	}{
		{
			name: "MP4 は render で一時のファイルに書き出してから out に置く",
			run: func(c *Client, folder, out string) (string, error) {
				return c.RenderMP4(t.Context(), folder, out)
			},
			ext: ".mp4", node: ok, wantCommand: "render", wantFile: "render",
		},
		{
			name: "PowerPoint は pptx で一時のファイルに書き出してから out に置く",
			run: func(c *Client, folder, out string) (string, error) {
				return c.RenderPPTX(t.Context(), folder, out)
			},
			ext: ".pptx", node: ok, wantCommand: "pptx", wantFile: "pptx",
		},
		{
			name: "PowerPoint は前に書き出したファイルを置き換える",
			run: func(c *Client, folder, out string) (string, error) {
				return c.RenderPPTX(t.Context(), folder, out)
			},
			ext: ".pptx", node: ok, existing: "前の版", wantCommand: "pptx", wantFile: "pptx",
		},
		{
			name: "PowerPoint が0以外で終われば、書きかけを消し、前に書き出したファイルを残して命令の失敗にする",
			run: func(c *Client, folder, out string) (string, error) {
				return c.RenderPPTX(t.Context(), folder, out)
			},
			ext: ".pptx", node: fail, existing: "前の版", wantCommand: "pptx", wantFile: "前の版",
			wantErr: "ブラウザを起動できません",
		},
		{
			name: "PowerPoint が0以外で終われば、前に無ければ何も置かない",
			run: func(c *Client, folder, out string) (string, error) {
				return c.RenderPPTX(t.Context(), folder, out)
			},
			ext: ".pptx", node: fail, wantCommand: "pptx", wantErr: "ブラウザを起動できません",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": tt.node})
			folder := f.prepareVideo(t, true, true, deckTimeline)
			out := filepath.Join(folder, "out", "v1"+tt.ext)

			if tt.existing != "" {
				writeFile(t, out, tt.existing)
			}

			got, err := tt.run(f.client(), folder, out)
			checkStepErr(t, err, tt.wantErr)

			if tt.wantErr == "" && got != "書き出しました\n" {
				t.Errorf("出力 = %q, want 命令の出力", got)
			}

			script := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs")
			prefix := script + " " + tt.wantCommand + " " + folder + " --out " + filepath.Join(folder, "out", ".v1-")

			if args := readTrimmed(t, filepath.Join(f.dir, "args")); !strings.HasPrefix(args, prefix) ||
				!strings.HasSuffix(args, tt.ext) {
				t.Errorf("node の引数 = %q, want %q で始まり %q で終わる", args, prefix, tt.ext)
			}

			checkOutputFolder(t, out, tt.wantFile)
		})
	}
}

// checkOutputFolder は、out の中身が want（空なら out が無い）で、out のフォルダに一時のファイルが残っていないことを確かめる。
func checkOutputFolder(t *testing.T, out, want string) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Dir(out))
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}

	wantNames := []string{}
	if want != "" {
		wantNames = []string{filepath.Base(out)}

		if got := readTrimmed(t, out); got != want {
			t.Errorf("out の中身 = %q, want %q", got, want)
		}
	}

	if strings.Join(names, ",") != strings.Join(wantNames, ",") {
		t.Errorf("out のフォルダ = %v, want %v（一時のファイルを残さない）", names, wantNames)
	}
}
