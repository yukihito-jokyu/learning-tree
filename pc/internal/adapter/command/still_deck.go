package command

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 静止画を並べる形（設計書の「1枚に6枚（2列×3段、各800×450）並べたJPEG」と「画像は1枚2MiBまで」）。
const (
	tileWidth   = 800
	tileHeight  = 450
	sheetCols   = 2
	sheetRows   = 3
	maxImage    = 2 << 20
	jpegQuality = 80
	// lowQuality は、2MiB を超えたときに作り直す画質。
	lowQuality = 50
	// settleFrames は、シーンの終わりから戻る、動きが落ち着いたフレーム（motion-deck の still --cues と同じ）。
	settleFrames = 12
	// colorShift は、16ビットの色を8ビットにするずらし。
	colorShift = 8
	// sheetGray は、静止画を並べた画像の地の灰色の明るさ（motion-deck の一覧画像と同じ #333333）。
	sheetGray = 0x33
)

var sheetBackground = color.RGBA{R: sheetGray, G: sheetGray, B: sheetGray, A: math.MaxUint8}

// timeline は、motion-deck の timeline.js の、静止画の時刻と字幕（Cues）を決める項目。
type timeline struct {
	FPS    float64         `json:"fps"`
	Scenes []timelineScene `json:"scenes"`
}

// timelineScene は、timeline.js のシーン1つ。時刻はフレームで、文の時刻はシーンの先頭から数える。
type timelineScene struct {
	ID       string        `json:"id"`
	Start    int           `json:"start"`
	Duration int           `json:"duration"`
	Cues     []timelineCue `json:"cues"`
}

// timelineCue は、シーンの中の文1つ。
type timelineCue struct {
	Text  string `json:"text"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Name  string `json:"name"`
}

// checkpoint は、静止画を撮るフレームと、その名前。
type checkpoint struct {
	frame int
	label string
}

// StillDeck は、各文の終わりの静止画のうち page 回目の24枚を、motion-deck の still --frames で撮り、6枚ずつ並べた JPEG にする。
// 撮るフレームは、motion-deck の still --cues と同じ決め方で timeline.js から決め、その回の分だけを撮る。
func (c *Client) StillDeck(ctx context.Context, deck string, scenes []string, page int) (*usecase.DeckStills, error) {
	all, err := checkpoints(filepath.Join(deck, "timeline.js"), scenes)
	if err != nil {
		return nil, err
	}

	first := (page - 1) * agentconnection.StillsPerPage
	if first >= len(all) {
		return &usecase.DeckStills{Total: len(all)}, nil
	}

	pts := all[first:min(first+agentconnection.StillsPerPage, len(all))]

	tmp, err := os.MkdirTemp("", "learning-tree-still-*")
	if err != nil {
		return nil, fmt.Errorf("make still dir: %w", err)
	}

	defer os.RemoveAll(tmp)

	frames := make([]string, len(pts))
	for i, p := range pts {
		frames[i] = strconv.Itoa(p.frame)
	}

	args := []string{"--frames", strings.Join(frames, ","), "--out", tmp, "--no-contact"}

	_, err = c.motion(ctx, "still", deck, args...)
	if err != nil {
		return nil, err
	}

	images, err := composeSheets(tmp, len(pts))
	if err != nil {
		return nil, err
	}

	labels := make([]string, len(pts))
	for i, p := range pts {
		labels[i] = p.label
	}

	return &usecase.DeckStills{Total: len(all), Labels: labels, Images: images}, nil
}

// checkpoints は、timeline.js から、scenes（空ならすべて）の各文の終わりのフレームを返す。
// 同じフレームに重なった文は、名前をつないで1枚にする。
func checkpoints(path string, scenes []string) ([]checkpoint, error) {
	tl, err := readTimeline(path)
	if err != nil {
		return nil, err
	}

	var pts []checkpoint

	for _, sc := range tl.Scenes {
		if len(scenes) > 0 && !slices.Contains(scenes, sc.ID) {
			continue
		}

		for _, p := range sc.checkpoints() {
			if n := len(pts); n > 0 && pts[n-1].frame == p.frame {
				pts[n-1].label += " / " + p.label

				continue
			}

			pts = append(pts, p)
		}
	}

	return pts, nil
}

// readTimeline は、timeline.js の window.MOTION_TIMELINE = {...}; の JSON を読む。
func readTimeline(path string) (*timeline, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &usecase.StepError{Output: "timeline.js を読めない。deck_init で雛形を作ってから呼ぶ: " + err.Error()}
	}

	src := strings.TrimSpace(string(data))
	start, end := strings.Index(src, "{"), strings.LastIndex(src, "}")

	var tl timeline
	if start < 0 || end < start || json.Unmarshal([]byte(src[start:end+1]), &tl) != nil {
		return nil, &usecase.StepError{Output: "timeline.js の形が違う"}
	}

	return &tl, nil
}

// checkpoints は、シーンの各文の終わりのフレームを返す（motion-deck の still --cues と同じ決め方）。
// 文の無いシーンは、動きが落ち着いた終わりの1枚にする。
func (sc timelineScene) checkpoints() []checkpoint {
	settle := max(0, sc.Duration-settleFrames)
	if len(sc.Cues) == 0 {
		return []checkpoint{{frame: sc.Start + settle, label: sc.ID + " 終わり"}}
	}

	pts := make([]checkpoint, 0, len(sc.Cues))

	for i, cue := range sc.Cues {
		next := settle
		if i+1 < len(sc.Cues) {
			next = sc.Cues[i+1].Start - 1
		}

		label := fmt.Sprintf("%s 文%d", sc.ID, i)
		if cue.Name != "" {
			label += "（" + cue.Name + "）"
		}

		pts = append(pts, checkpoint{frame: sc.Start + max(cue.Start, min(next, sc.Duration-1)), label: label})
	}

	return pts
}

// composeSheets は、dir に motion-deck が書いた静止画（フレームの番号の順の名前）を読み、6枚ずつ並べた JPEG にする。
func composeSheets(dir string, want int) ([][]byte, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil {
		return nil, fmt.Errorf("list stills: %w", err)
	}

	slices.Sort(matches)

	if len(matches) != want {
		return nil, &usecase.StepError{Output: fmt.Sprintf("静止画が %d 枚の予定が %d 枚だった", want, len(matches))}
	}

	perSheet := sheetCols * sheetRows

	var sheets [][]byte

	for i := 0; i < len(matches); i += perSheet {
		sheet, err := composeSheet(matches[i:min(i+perSheet, len(matches))])
		if err != nil {
			return nil, err
		}

		sheets = append(sheets, sheet)
	}

	return sheets, nil
}

// composeSheet は、静止画を左上から右へ2列×3段に並べ、2MiB に収まる画質の JPEG にする。
func composeSheet(files []string) ([]byte, error) {
	sheet := image.NewRGBA(image.Rect(0, 0, tileWidth*sheetCols, tileHeight*sheetRows))
	draw.Draw(
		sheet,
		sheet.Bounds(),
		image.NewUniform(sheetBackground),
		image.Point{},
		draw.Src,
	)

	for i, file := range files {
		src, err := readPNG(file)
		if err != nil {
			return nil, err
		}

		at := image.Pt((i%sheetCols)*tileWidth, (i/sheetCols)*tileHeight)
		scaleInto(sheet, image.Rectangle{Min: at, Max: at.Add(image.Pt(tileWidth, tileHeight))}, src)
	}

	for _, q := range []int{jpegQuality, lowQuality} {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, sheet, &jpeg.Options{Quality: q}); err != nil {
			return nil, fmt.Errorf("encode sheet: %w", err)
		}

		if buf.Len() <= maxImage {
			return buf.Bytes(), nil
		}
	}

	return nil, &usecase.StepError{Output: "静止画を並べた画像が 2MiB を超えた"}
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open still: %w", err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, &usecase.StepError{Output: "静止画を読めない: " + err.Error()}
	}

	return img, nil
}

// scaleInto は、src を縦横の比を保って dst の rect の中央に縮めて描く。縮めるときは、元の画素の平均をとる。
func scaleInto(dst *image.RGBA, rect image.Rectangle, src image.Image) {
	sb := src.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 {
		return
	}

	w, h := rect.Dx(), sb.Dy()*rect.Dx()/sb.Dx()
	if h > rect.Dy() {
		w, h = sb.Dx()*rect.Dy()/sb.Dy(), rect.Dy()
	}

	// 余りを左右（上下）に半分ずつ空けて、中央に描く
	off := rect.Min.Add(image.Pt((rect.Dx()-w)>>1, (rect.Dy()-h)>>1))

	for y := range h {
		y0, y1 := sb.Min.Y+y*sb.Dy()/h, sb.Min.Y+max((y+1)*sb.Dy()/h, y*sb.Dy()/h+1)
		for x := range w {
			x0, x1 := sb.Min.X+x*sb.Dx()/w, sb.Min.X+max((x+1)*sb.Dx()/w, x*sb.Dx()/w+1)
			dst.SetRGBA(off.X+x, off.Y+y, average(src, x0, y0, x1, y1))
		}
	}
}

func average(src image.Image, x0, y0, x1, y1 int) color.RGBA {
	var r, g, b, n uint32

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cr, cg, cb, _ := src.At(x, y).RGBA()
			r, g, b, n = r+cr, g+cg, b+cb, n+1
		}
	}

	//nolint:gosec // G115: 16ビットの色の平均を8ビットにするので、uint8 に収まる
	return color.RGBA{
		R: uint8(r / n >> colorShift),
		G: uint8(g / n >> colorShift),
		B: uint8(b / n >> colorShift),
		A: math.MaxUint8,
	}
}
