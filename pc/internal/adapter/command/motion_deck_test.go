//go:build !windows

package command

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// deckTimeline は、2シーンの timeline.js。intro は文が2つ、end は文が無い。
const deckTimeline = `window.MOTION_TIMELINE = {
 "fps": 30, "totalFrames": 300,
 "scenes": [
  {"id": "intro", "start": 0, "duration": 200, "cues": [{"start": 0}, {"start": 100, "name": "wg"}]},
  {"id": "end", "start": 200, "duration": 100, "cues": []}
 ]
};
`

func TestClient_Guide(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		section      agentconnection.GuideSection
		noMotionDeck bool
		want         string
		wantErr      bool
	}{
		{name: "workflow はアプリに組み込んだ作り方", section: agentconnection.GuideWorkflow, want: "# 作り方（アプリの道具で作る）"},
		{name: "style は motion-deck の見た目の決まり", section: agentconnection.GuideStyle, want: "# 見た目の決まり"},
		{name: "authoring は motion-deck の書き方", section: agentconnection.GuideAuthoring, want: "# 書き方"},
		{name: "narration は motion-deck の原稿とナレーション", section: agentconnection.GuideNarration, want: "# ナレーション"},
		{
			name: "motion-deck が無ければ命令の失敗", section: agentconnection.GuideStyle, noMotionDeck: true,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, nil)
			if !tt.noMotionDeck {
				md := filepath.Join(f.dir, "motion-deck")
				writeFile(t, filepath.Join(md, "template", "default", "style.md"), "# 見た目の決まり\n")
				writeFile(t, filepath.Join(md, "references", "authoring.md"), "# 書き方\n")
				writeFile(t, filepath.Join(md, "references", "narration.md"), "# ナレーション\n")
			}

			got, err := f.client().Guide(t.Context(), tt.section)
			if _, ok := errors.AsType[*usecase.StepError](err); ok != tt.wantErr {
				t.Fatalf("Guide() error = %v, want step error %v", err, tt.wantErr)
			}

			if !strings.HasPrefix(got, tt.want) {
				t.Errorf("Guide() = %q, want prefix %q", got, tt.want)
			}
		})
	}
}

func TestClient_InitDeck_CheckDeck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		run      func(c *Client, deck string) (string, error)
		node     string
		existing string
		want     string
		wantArgs string // motion.mjs の後ろの引数。空なら node を呼ばない
		wantErr  string
	}{
		{
			name: "deck_init は題を渡して雛形を作る",
			run: func(c *Client, deck string) (string, error) {
				return c.InitDeck(t.Context(), deck, "sync の使い方")
			},
			node: "echo \"$@\" > \"$HOME/args\"\necho '作成しました'\n", want: "作成しました\n",
			wantArgs: "init <deck> --title sync の使い方",
		},
		{
			name: "deck_init は既にデッキがあれば作らずに知らせる", existing: "script.json",
			run:  func(c *Client, deck string) (string, error) { return c.InitDeck(t.Context(), deck, "題") },
			node: "echo \"$@\" > \"$HOME/args\"\n", want: "既にデッキがあるので、作らなかった（script.json がある）。",
		},
		{
			name: "deck_check は検査の出力を返す",
			run:  func(c *Client, deck string) (string, error) { return c.CheckDeck(t.Context(), deck) },
			node: "echo \"$@\" > \"$HOME/args\"\necho 'エラー 0 件'\n", want: "エラー 0 件\n", wantArgs: "check <deck>",
		},
		{
			name: "0以外で終われば、出力を付けて命令の失敗にする",
			run:  func(c *Client, deck string) (string, error) { return c.CheckDeck(t.Context(), deck) },
			node: "echo \"$@\" > \"$HOME/args\"\necho '✗ scene 2: 文字がはみ出す' >&2\nexit 1\n", wantArgs: "check <deck>",
			wantErr: "✗ scene 2: 文字がはみ出す",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": tt.node})
			script := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs")
			writeFile(t, script, "")

			deck := filepath.Join(f.dir, "project", "videos", "v1")
			if tt.existing != "" {
				writeFile(t, filepath.Join(deck, tt.existing), "{}")
			}

			got, err := tt.run(f.client(), deck)
			checkStepErr(t, err, tt.wantErr)

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}

			want := ""
			if tt.wantArgs != "" {
				want = script + " " + strings.ReplaceAll(tt.wantArgs, "<deck>", deck)
			}

			checkNodeArgs(t, f.dir, want)
		})
	}
}

func TestClient_StillDeck(t *testing.T) {
	t.Parallel()

	// node の台本は、--frames のフレームごとに、用意した静止画を --out にフレームの番号の名前で置く
	const node = "echo \"$@\" > \"$HOME/args\"\nIFS=,\n" +
		"for fr in $5; do cp \"$HOME/src.png\" \"$7/$(printf %06d \"$fr\")-s.png\"; done\n"

	tests := []struct {
		name       string
		timeline   string
		scenes     []string
		page       int
		want       usecase.DeckStills
		wantFrames string
		wantSheets int
		wantErr    bool
	}{
		{
			name: "各文の終わりと、文の無いシーンの終わりを撮って1枚に並べる", timeline: deckTimeline, page: 1,
			want: usecase.DeckStills{Total: 3, Labels: []string{"intro 文0", "intro 文1（wg）", "end 終わり"}},
			// intro 文0 は次の文の前（99）、文1 はシーンの落ち着いた終わり（188）、end は 200+88
			wantFrames: "99,188,288", wantSheets: 1,
		},
		{
			name: "シーンで絞る", timeline: deckTimeline, scenes: []string{"end"}, page: 1,
			want: usecase.DeckStills{Total: 1, Labels: []string{"end 終わり"}}, wantFrames: "288", wantSheets: 1,
		},
		{
			name: "静止画の無い page は撮らずに数だけ返す", timeline: deckTimeline, page: 2,
			want: usecase.DeckStills{Total: 3},
		},
		{name: "timeline.js が無ければ命令の失敗", page: 1, wantErr: true},
		{name: "timeline.js の形が違えば命令の失敗", timeline: "window.X = 1;", page: 1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": node})
			script := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs")
			writeFile(t, script, "")
			writePNG(t, filepath.Join(f.dir, "src.png"), 1920, 1080)

			deck := filepath.Join(f.dir, "deck")
			if tt.timeline != "" {
				writeFile(t, filepath.Join(deck, "timeline.js"), tt.timeline)
			}

			got, err := f.client().StillDeck(t.Context(), deck, tt.scenes, tt.page)
			if _, ok := errors.AsType[*usecase.StepError](err); ok != tt.wantErr {
				t.Fatalf("StillDeck() error = %v, want step error %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			checkStills(t, got, tt.want, tt.wantSheets)

			if tt.wantSheets > 0 {
				checkStillArgs(t, f.dir, script+" still "+deck+" --frames "+tt.wantFrames+" --out ")
			}
		})
	}
}

// checkStepErr は、wantErr が空なら誤りが無いこと、空でなければ wantErr を出力に含む命令の失敗であることを確かめる。
func checkStepErr(t *testing.T, err error, wantErr string) {
	t.Helper()

	if wantErr == "" {
		if err != nil {
			t.Fatalf("error = %v", err)
		}

		return
	}

	if step, ok := errors.AsType[*usecase.StepError](err); !ok || !strings.Contains(step.Output, wantErr) {
		t.Fatalf("error = %v, want step error with %q", err, wantErr)
	}
}

// checkNodeArgs は、node の台本が受けた引数が want であることを確かめる。want が空なら node を呼んでいないこと。
func checkNodeArgs(t *testing.T, dir, want string) {
	t.Helper()

	path := filepath.Join(dir, "args")
	if want == "" {
		if _, err := os.Stat(path); err == nil {
			t.Error("node を呼んだ")
		}

		return
	}

	if args := readTrimmed(t, path); args != want {
		t.Errorf("node の引数 = %q, want %q", args, want)
	}
}

// checkStillArgs は、node の台本が受けた still の引数が prefix で始まり、一覧画像を作らない選択肢で終わることを確かめる。
func checkStillArgs(t *testing.T, dir, prefix string) {
	t.Helper()

	args := readTrimmed(t, filepath.Join(dir, "args"))
	if !strings.HasPrefix(args, prefix) || !strings.HasSuffix(args, " --no-contact") {
		t.Errorf("node の引数 = %q, want %q で始まる", args, prefix)
	}
}

// checkStills は、静止画の数・名前・並べた画像の枚数と、1枚目の大きさ（2列×3段の 1600×1350）を確かめる。
func checkStills(t *testing.T, got *usecase.DeckStills, want usecase.DeckStills, sheets int) {
	t.Helper()

	if got.Total != want.Total || !slices.Equal(got.Labels, want.Labels) || len(got.Images) != sheets {
		t.Fatalf("StillDeck() = %d %q %d 枚, want %d %q %d 枚",
			got.Total, got.Labels, len(got.Images), want.Total, want.Labels, sheets)
	}

	if sheets == 0 {
		return
	}

	sheet, err := jpeg.Decode(bytes.NewReader(got.Images[0]))
	if err != nil {
		t.Fatal(err)
	}

	if b := sheet.Bounds(); b.Dx() != 1600 || b.Dy() != 1350 {
		t.Errorf("並べた画像の大きさ = %v, want 1600x1350", b)
	}
}

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}

	writeFile(t, path, buf.String())
}
