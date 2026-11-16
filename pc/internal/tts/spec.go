package tts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Spec は声の作成に関わる PC の性能。
type Spec struct {
	OS        string  `json:"os"`
	Arch      string  `json:"arch"`
	CPU       string  `json:"cpu"`
	MemoryGiB float64 `json:"memoryGiB"`
	GPU       string  `json:"gpu"`     // Windows の NVIDIA の GPU の名前（無ければ空）
	VRAMGiB   float64 `json:"vramGiB"` // その GPU のメモリ
}

// DetectSpec は性能を調べる。macOS は sysctl、Windows は nvidia-smi と wmic を使う。
func DetectSpec(ctx context.Context) Spec {
	s := Spec{OS: runtime.GOOS, Arch: runtime.GOARCH}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "darwin":
		if b, err := exec.CommandContext(ctx, "sysctl", "-n", "hw.memsize").Output(); err == nil {
			if n, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64); err == nil {
				s.MemoryGiB = n / (1 << 30)
			}
		}
		if b, err := exec.CommandContext(ctx, "sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			s.CPU = strings.TrimSpace(string(b))
		}
	case "windows":
		// 1 枚目の NVIDIA の GPU。nvidia-smi が無ければ NVIDIA の GPU は無いとみなす。
		if b, err := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=name,memory.total", "--format=csv,noheader,nounits").Output(); err == nil {
			first := strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)[0]
			if p := strings.Split(first, ","); len(p) == 2 {
				s.GPU = strings.TrimSpace(p[0])
				if mib, err := strconv.ParseFloat(strings.TrimSpace(p[1]), 64); err == nil {
					s.VRAMGiB = mib / 1024
				}
			}
		}
	}
	return s
}

// Recommendation はこの PC に勧めるエンジン。
type Recommendation struct {
	Engine string `json:"engine"` // voxcpm2・omnivoice・voicevox
	Clone  bool   `json:"clone"`  // 録音から声を作れるか
	Reason string `json:"reason"`
}

// Recommend は性能から勧めるエンジンを決める（追加の提案の閾値）。
// VoxCPM2 は動かす間に約 14GB（CUDA は約 8GB）、OmniVoice は約 4GB を使う（local-tts の資料）。
// 他のアプリと書き出し（Chrome と FFmpeg）の分を残すため、Mac は 24GiB 以上で VoxCPM2、16GiB 以上で OmniVoice、
// Windows は NVIDIA の GPU のメモリが 10GiB 以上で VoxCPM2、6GiB 以上で OmniVoice とし、足りなければ VOICEVOX にする。
func Recommend(s Spec) Recommendation {
	switch {
	case s.OS == "darwin" && s.Arch == "arm64" && s.MemoryGiB >= 24:
		return Recommendation{"voxcpm2", true, fmt.Sprintf("Apple Silicon でメモリが %.0fGiB ある", s.MemoryGiB)}
	case s.OS == "darwin" && s.Arch == "arm64" && s.MemoryGiB >= 16:
		return Recommendation{"omnivoice", true, fmt.Sprintf("Apple Silicon でメモリが %.0fGiB（VoxCPM2 には足りない）", s.MemoryGiB)}
	case s.OS == "windows" && s.VRAMGiB >= 10:
		return Recommendation{"voxcpm2", true, fmt.Sprintf("NVIDIA の GPU（%s）のメモリが %.0fGiB ある", s.GPU, s.VRAMGiB)}
	case s.OS == "windows" && s.VRAMGiB >= 6:
		return Recommendation{"omnivoice", true, fmt.Sprintf("NVIDIA の GPU（%s）のメモリが %.0fGiB（VoxCPM2 には足りない）", s.GPU, s.VRAMGiB)}
	}
	why := "録音から声を作るエンジンを動かす性能が無い"
	switch {
	case s.OS == "darwin" && s.Arch != "arm64":
		why = "Intel の Mac では声を作るエンジンが GPU を使えない"
	case s.OS == "darwin":
		why = fmt.Sprintf("メモリが %.0fGiB で、声を作るエンジンには足りない", s.MemoryGiB)
	case s.OS == "windows" && s.GPU == "":
		why = "NVIDIA の GPU が無い"
	case s.OS == "windows":
		why = fmt.Sprintf("NVIDIA の GPU のメモリが %.0fGiB で足りない", s.VRAMGiB)
	}
	return Recommendation{"voicevox", false, why}
}

// Speaker は VOICEVOX の 1 つの話者のスタイル。クレジットは動画の説明に「VOICEVOX:<キャラクター名>」で書く。
type Speaker struct {
	ID        int    `json:"id"`
	Character string `json:"character"`
	Style     string `json:"style"`
	Credit    string `json:"credit"`
}

// VoicevoxSpeakers は VOICEVOX ENGINE の /speakers を読む。起動していなければ ErrNotReady を返す。
func VoicevoxSpeakers(ctx context.Context, baseURL string) (version string, speakers []Speaker, err error) {
	if baseURL == "" {
		baseURL = DefaultVoicevoxURL
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cl := &http.Client{Transport: &http.Transport{Proxy: nil}} // 自分の PC の中だけ。プロキシを通さない
	get := func(path string, v any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+path, nil)
		if err != nil {
			return err
		}
		res, err := cl.Do(req)
		if err != nil {
			return fmt.Errorf("%w: VOICEVOX ENGINE が %s で動いていない", ErrNotReady, baseURL)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("VOICEVOX ENGINE の %s が %d を返した", path, res.StatusCode)
		}
		return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(v)
	}
	if err = get("/version", &version); err != nil {
		return "", nil, err
	}
	var raw []struct {
		Name   string `json:"name"`
		Styles []struct {
			Name string `json:"name"`
			ID   int    `json:"id"`
			Type string `json:"type"`
		} `json:"styles"`
	}
	if err = get("/speakers", &raw); err != nil {
		return version, nil, err
	}
	for _, c := range raw {
		for _, st := range c.Styles {
			if st.Type != "" && st.Type != "talk" { // 歌唱のスタイルは読み上げに使わない
				continue
			}
			speakers = append(speakers, Speaker{ID: st.ID, Character: c.Name, Style: st.Name, Credit: "VOICEVOX:" + c.Name})
		}
	}
	return version, speakers, nil
}
