// Package prereq は、このPCに要る道具があるかと版を確かめる（D005・F006）。アプリは道具を入れない。
package prereq

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
)

// Item は 1 つの道具の確認の結果。
type Item struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Hint   string `json:"hint"` // 足りないときの入れ方
}

var nodeMajor = regexp.MustCompile(`^v(\d+)\.`)

// Check は、このPCに要る道具（本体 D005）と、既定の声が録音から作った声ならその声（voice、無ければ空）を確かめる。
func Check(ctx context.Context, voice string) []Item {
	var out []Item
	node := Item{Name: "Node.js 22 以上", Hint: "https://nodejs.org/ から入れる"}
	if v, err := exec.CommandContext(ctx, "node", "--version").Output(); err == nil {
		node.Detail = string(v[:len(v)-1])
		if m := nodeMajor.FindSubmatch(v); m != nil {
			n, _ := strconv.Atoi(string(m[1]))
			node.OK = n >= 22
		}
	}
	out = append(out, node)
	out = append(out, onPath(ctx, "FFmpeg", "ffmpeg", "-version", "brew install ffmpeg（Windows は winget install ffmpeg）"))
	out = append(out, onPath(ctx, "uv", "uv", "--version", "https://docs.astral.sh/uv/ から入れる"))
	chrome := Item{Name: "Chrome 系のブラウザー", Hint: "Google Chrome を入れる"}
	if p := findChrome(); p != "" {
		chrome.OK, chrome.Detail = true, p
	}
	out = append(out, chrome)
	// 既定の声が録音から作った声のときだけ、その声があるかを見る。モデルの声と VOICEVOX の話者は
	// 登録が要らない（VOICEVOX ENGINE が動いているかは、声を作るときに確かめる。声 F005）。
	if voice != "" {
		v := Item{Name: "local-tts の声 " + voice, Hint: "「設定 › 声」で声を登録する"}
		// 声は <home>/voices/<名前>.wav（録音）と .json（文字起こし）の 2 つでできている。
		if d := filepath.Join(ttsHome(), "voices", voice); fileExists(d+".wav") && fileExists(d+".json") {
			v.OK, v.Detail = true, d+".wav"
		}
		out = append(out, v)
	}
	return out
}

func onPath(ctx context.Context, name, bin, arg, hint string) Item {
	it := Item{Name: name, Hint: hint}
	if p, err := exec.LookPath(bin); err == nil {
		if exec.CommandContext(ctx, bin, arg).Run() == nil {
			it.OK, it.Detail = true, p
		}
	}
	return it
}

func findChrome() string {
	var cands []string
	switch runtime.GOOS {
	case "darwin":
		cands = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Chromium.app/Contents/MacOS/Chromium", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"}
	case "windows":
		for _, b := range []string{os.Getenv("PROGRAMFILES"), os.Getenv("PROGRAMFILES(X86)"), os.Getenv("LOCALAPPDATA")} {
			cands = append(cands, filepath.Join(b, `Google\Chrome\Application\chrome.exe`), filepath.Join(b, `Microsoft\Edge\Application\msedge.exe`))
		}
	default:
		for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge"} {
			if p, err := exec.LookPath(n); err == nil {
				return p
			}
		}
	}
	for _, c := range cands {
		if fileExists(c) {
			return c
		}
	}
	return ""
}

// ttsHome は local-tts のデータの場所（LOCAL_TTS_HOME、無ければ Mac は ~/.local/share/local-tts、Windows は %LOCALAPPDATA%\local-tts）。
func ttsHome() string {
	if v := os.Getenv("LOCAL_TTS_HOME"); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "local-tts")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "share", "local-tts")
}

func fileExists(p string) bool {
	fi, err := os.Stat(p) //nolint:gosec // 有無を見るだけで中身は読まない
	return err == nil && !fi.IsDir()
}
