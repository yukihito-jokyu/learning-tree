//go:build !windows

package command

import (
	"bytes"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_TakeImages(t *testing.T) {
	t.Parallel()

	// node の台本は、受けた引数を残し、--frames の各フレームの静止画（$HOME/frame.png の写し）を motion-deck と同じ名前で
	// --out に置く。fail なら何も置かずに0以外で終わる。missing なら静止画を置かずに0で終わる
	const (
		ok = "echo \"$@\" > \"$HOME/args\"\nfor f in $(echo \"$5\" | tr ',' ' '); do\n" +
			"cp \"$HOME/frame.png\" \"$7/$(printf %06d \"$f\")-intro.png\"\ndone\n"
		fail    = "echo \"$@\" > \"$HOME/args\"\necho 'ブラウザを起動できません' >&2\nexit 1\n"
		missing = "echo \"$@\" > \"$HOME/args\"\n"
		// vanish は、静止画を置いた後に動画のフォルダ（$3 のデッキ）を消す。撮っている間にプロジェクトや動画が削除されたとき
		vanish = ok + "rm -rf \"$3\"\n"
	)

	tests := []struct {
		name string
		node string
		// shots は、時刻（ミリ秒）と置く名前（stills/ の下）
		shots []imageShotCase
		// existing は、前からある stills/ の下のファイルの名前
		existing   []string
		wantFrames string
		// wantFiles は、終わった後の stills/ の下のファイルの名前（並べた順）
		wantFiles []string
		wantErr   bool
		// wantGone は、終わった後に動画のフォルダが無いままであること
		wantGone bool
	}{
		{
			name:       "始まりと切り出し点の時刻をフレームにして撮り、JPEG にして置く",
			node:       ok,
			shots:      []imageShotCase{{0, "start-1.jpg"}, {2000, "cut-p-1-2000.jpg"}},
			wantFrames: "0,60", wantFiles: []string{"cut-p-1-2000.jpg", "start-1.jpg"},
		},
		{
			name:       "長さを超える時刻は終わりのフレームで撮る",
			node:       ok,
			shots:      []imageShotCase{{60000, "cut-p-1-60000.jpg"}},
			wantFrames: "299", wantFiles: []string{"cut-p-1-60000.jpg"},
		},
		{
			name:       "同じフレームは1回だけ撮って両方に置く",
			node:       ok,
			shots:      []imageShotCase{{0, "start-2.jpg"}, {10, "cut-p-1-10.jpg"}},
			wantFrames: "0", wantFiles: []string{"cut-p-1-10.jpg", "start-2.jpg"},
		},
		{
			name:       "置いたら同じ種類の古い画像を消し、ほかの種類は残す",
			node:       ok,
			shots:      []imageShotCase{{0, "start-2.jpg"}},
			existing:   []string{"start-1.jpg", "cut-p-1-0.jpg", "000000-intro.png"},
			wantFrames: "0", wantFiles: []string{"000000-intro.png", "cut-p-1-0.jpg", "start-2.jpg"},
		},
		{
			name:       "命令が0以外で終われば、前の画像を残して命令の失敗にする",
			node:       fail,
			shots:      []imageShotCase{{0, "start-2.jpg"}},
			existing:   []string{"start-1.jpg"},
			wantFrames: "0", wantFiles: []string{"start-1.jpg"}, wantErr: true,
		},
		{
			name:       "静止画ができなければ、何も置かずに命令の失敗にする",
			node:       missing,
			shots:      []imageShotCase{{0, "start-1.jpg"}},
			wantFrames: "0", wantErr: true,
		},
		{
			name:       "撮っている間に動画のフォルダが消えたら、作り直さずに置くのをやめて命令の失敗にする",
			node:       vanish,
			shots:      []imageShotCase{{0, "start-1.jpg"}, {2000, "cut-p-1-2000.jpg"}},
			wantFrames: "0,60", wantErr: true, wantGone: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": tt.node})
			folder := f.prepareVideo(t, true, true, deckTimeline)
			writePNG(t, filepath.Join(f.dir, "frame.png"), 1920, 1080)

			shots := prepareShots(t, folder, tt.existing, tt.shots)

			err := f.client().TakeImages(t.Context(), folder, shots)
			if (err != nil) != tt.wantErr {
				t.Fatalf("TakeImages() error = %v, wantErr %v", err, tt.wantErr)
			}

			checkTaken(t, f, folder, tt.wantFrames, tt.wantFiles)

			if _, err := os.Stat(folder); tt.wantGone != os.IsNotExist(err) {
				t.Errorf("動画のフォルダの有無 = %v, want 無い %v", err, tt.wantGone)
			}

			if tt.wantErr {
				return
			}

			for _, s := range shots {
				checkJPEG(t, s.Out)
			}
		})
	}
}

func TestClient_HasImage_ReadImage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "start-1.jpg")
	writeFile(t, path, "画像")

	tests := []struct {
		name     string
		path     string
		wantHas  bool
		wantData string
	}{
		{name: "ファイルがあれば true と中身を返す", path: path, wantHas: true, wantData: "画像"},
		{name: "無ければ false を返す", path: filepath.Join(dir, "start-2.jpg")},
		{name: "フォルダは画像として扱わない", path: dir},
	}

	c := NewClient("", nil, "", "", nil)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			has, err := c.HasImage(t.Context(), tt.path)
			if err != nil || has != tt.wantHas {
				t.Fatalf("HasImage() = %v, %v, want %v", has, err, tt.wantHas)
			}

			if tt.path == dir {
				return
			}

			data, ok, err := c.ReadImage(t.Context(), tt.path)
			if err != nil || ok != tt.wantHas || string(data) != tt.wantData {
				t.Fatalf("ReadImage() = %q, %v, %v, want %q, %v", data, ok, err, tt.wantData, tt.wantHas)
			}
		})
	}
}

// checkJPEG は、path が幅480ピクセル・204800 バイト以下の JPEG かを確かめる。
func checkJPEG(t *testing.T, path string) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("%s は JPEG でない: %v", path, err)
	}

	if cfg.Width != 480 || cfg.Height != 270 || len(data) > 204800 {
		t.Errorf("%s = %d×%d・%d バイト, want 480×270・204800 バイト以下", path, cfg.Width, cfg.Height, len(data))
	}
}

// listNames は、dir の中の名前を並べて返す（頭が . の一時のファイルも含める）。無ければ空。
func listNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}

	return names
}

// imageShotCase は、TakeImages の表の1枚。時刻（ミリ秒）と、stills/ の下に置く名前。
type imageShotCase struct {
	atMs int64
	name string
}

// checkTaken は、motion-deck を still --frames wantFrames で動かしたことと、終わった後の stills/ の中の名前を確かめる。
func checkTaken(t *testing.T, f fixture, folder, wantFrames string, wantFiles []string) {
	t.Helper()

	wantArgs := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs") + " still " + folder +
		" --frames " + wantFrames + " --out "

	got := readTrimmed(t, filepath.Join(f.dir, "args"))
	if !strings.HasPrefix(got, wantArgs) {
		t.Errorf("motion-deck の引数 = %q, want %q で始まる", got, wantArgs)
	}

	if got := listNames(t, filepath.Join(folder, "out", "stills")); !slices.Equal(got, wantFiles) {
		t.Errorf("stills の中 = %v, want %v", got, wantFiles)
	}
}

// prepareShots は、動画のフォルダ folder の stills に前からある画像 existing を置き、cases を stills の下に置く撮る画面にする。
func prepareShots(t *testing.T, folder string, existing []string, cases []imageShotCase) []usecase.ImageShot {
	t.Helper()

	stills := filepath.Join(folder, "out", "stills")

	for _, name := range existing {
		writeFile(t, filepath.Join(stills, name), "前の画像")
	}

	shots := make([]usecase.ImageShot, len(cases))
	for i, c := range cases {
		shots[i] = usecase.ImageShot{AtMs: c.atMs, Folder: folder, Out: filepath.Join(stills, c.name)}
	}

	return shots
}
