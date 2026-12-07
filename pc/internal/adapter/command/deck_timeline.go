package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.DeckCueReader = (*Client)(nil)

var errNoFPS = errors.New("command: timeline.js has no fps")

// msPerSecond は、フレームをミリ秒にするときの1秒のミリ秒。
const msPerSecond = 1000

// Cues は、deck の timeline.js の scenes[].cues を、動画の始まりからのミリ秒にして並びの順に返す
// （設計書の「用語と時刻から派生の作成を頼む」の2。字幕は timeline.js の scenes[].cues にある）。
// 場面と文の start・end はフレームで、文は場面の始まりから数える。
func (*Client) Cues(_ context.Context, deck string) ([]request.Cue, error) {
	tl, err := readTimeline(filepath.Join(deck, "timeline.js"))
	if err != nil {
		return nil, fmt.Errorf("read timeline: %w", err)
	}

	if tl.FPS <= 0 {
		return nil, errNoFPS
	}

	toMs := func(frame int) int64 { return int64(math.Round(float64(frame) * msPerSecond / tl.FPS)) }

	var cues []request.Cue

	for _, scene := range tl.Scenes {
		for _, cue := range scene.Cues {
			cues = append(cues, request.Cue{
				Text:    cue.Text,
				StartMs: toMs(scene.Start + cue.Start),
				EndMs:   toMs(scene.Start + cue.End),
			})
		}
	}

	return cues, nil
}

// readDeckTitle は、deck の script.json の title を返す。無いか読めなければ空を返す（派生は仮の題のまま残す）。
func readDeckTitle(deck string) string {
	data, err := os.ReadFile(filepath.Join(deck, "script.json"))
	if err != nil {
		return ""
	}

	var script struct {
		Title string `json:"title"`
	}

	if json.Unmarshal(data, &script) != nil {
		return ""
	}

	return script.Title
}
