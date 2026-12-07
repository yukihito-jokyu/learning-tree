//go:build !windows

package command

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_Cues(t *testing.T) {
	t.Parallel()

	// 2つ目の場面は 300 フレーム目から始まり、文の start・end は場面の始まりからのフレーム
	const timeline = `window.MOTION_TIMELINE = {
 "version": 1,
 "fps": 30,
 "totalFrames": 600,
 "scenes": [
  {"id": "s1", "start": 0, "duration": 300, "cues": [{"text": "一つ目", "start": 15, "end": 90}]},
  {"id": "s2", "start": 300, "duration": 300, "cues": [
   {"text": "二つ目", "start": 0, "end": 45, "name": "a"},
   {"text": "三つ目", "start": 46, "end": 61}
  ]},
  {"id": "s3", "start": 600, "duration": 10, "cues": []}
 ]
};
`

	tests := []struct {
		name     string
		timeline string // 空なら timeline.js を置かない
		want     []request.Cue
		wantErr  error
	}{
		{
			name:     "場面の始まりと文の start・end を足して、動画の始まりからのミリ秒にする",
			timeline: timeline,
			want: []request.Cue{
				{Text: "一つ目", StartMs: 500, EndMs: 3000},
				{Text: "二つ目", StartMs: 10000, EndMs: 11500},
				{Text: "三つ目", StartMs: 11533, EndMs: 12033},
			},
		},
		{name: "場面が無ければ空", timeline: "window.MOTION_TIMELINE = {\"fps\": 30, \"scenes\": []};\n"},
		{name: "JSON でなければ失敗にする", timeline: "window.MOTION_TIMELINE = {;\n", wantErr: errStep},
		{name: "fps が無ければ失敗にする", timeline: "window.MOTION_TIMELINE = {\"scenes\": []};\n", wantErr: errNoFPS},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deck := t.TempDir()
			writeFile(t, filepath.Join(deck, "timeline.js"), tt.timeline)

			got, err := NewClient("", nil, "", "", nil).Cues(t.Context(), deck)
			if !sameCueErr(err, tt.wantErr) {
				t.Fatalf("Cues() error = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("Cues() = %+v, want %+v", got, tt.want)
			}
		})
	}

	t.Run("timeline.js が無ければ失敗にする", func(t *testing.T) {
		t.Parallel()

		if _, err := NewClient("", nil, "", "", nil).Cues(t.Context(), t.TempDir()); err == nil {
			t.Error("Cues() error = nil, want 読めない誤り")
		}
	})
}

func TestReadDeckTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		script string // 空なら script.json を置かない
		want   string
	}{
		{name: "script.json の title を返す", script: `{"title": "io.Copy のしくみ", "scenes": []}`, want: "io.Copy のしくみ"},
		{name: "title が無ければ空", script: `{"scenes": []}`},
		{name: "title が文字列でなければ空", script: `{"title": 3}`},
		{name: "script.json が無ければ空"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deck := t.TempDir()
			if tt.script != "" {
				writeFile(t, filepath.Join(deck, "script.json"), tt.script)
			}

			if got := readDeckTitle(deck); got != tt.want {
				t.Errorf("readDeckTitle() = %q, want %q", got, tt.want)
			}
		})
	}
}

// errStep は、readTimeline が返す *usecase.StepError を待つ印。
var errStep = errors.New("step error")

// sameCueErr は、err が want と同じ誤りか（errStep なら *usecase.StepError か）を返す。
func sameCueErr(err, want error) bool {
	if errors.Is(want, errStep) {
		_, ok := errors.AsType[*usecase.StepError](err)

		return ok
	}

	return errors.Is(err, want)
}
