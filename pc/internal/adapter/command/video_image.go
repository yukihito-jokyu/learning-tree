package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 帯に重ねる画面の画像の形（設計書の「記録を読み取る」の op=image の「幅480ピクセルのJPEG（204800バイト以下）」）。
const (
	imageWidth    = 480
	maxImageBytes = 204800
	// frameDigits は、motion-deck の still が静止画の名前の頭に付けるフレームの番号の桁数（000123-<シーン>.png）。
	frameDigits = 6
)

// imageQualities は、JPEG の画質を高い順に試す値。204800 バイトに収まった最初の画質にする。
var imageQualities = [...]int{85, 70, 50}

var _ usecase.ImageClient = (*Client)(nil)

// TakeImages は、deck の各 shot の時刻の画面を、motion-deck の still --frames で一時のフォルダに PNG で撮り、幅480ピクセルの
// JPEG にして Out に置く。時刻は timeline.js の fps でフレームにし、終わりのフレームを超えるときは終わりのフレームにする。
// 置くときは Out と同じフォルダの一時のファイルに書いてから名前を変え、置いた後に同じ種類（名前の最初の - の前）の古い画像を消す。
func (c *Client) TakeImages(ctx context.Context, deck string, shots []usecase.ImageShot) error {
	tl, err := readTimeline(filepath.Join(deck, "timeline.js"))
	if err != nil {
		return err
	}

	if tl.FPS <= 0 {
		return &usecase.StepError{Output: errNoFPS.Error()}
	}

	frames := make([]int, len(shots))
	list := make([]string, 0, len(shots))
	seen := make(map[int]bool, len(shots))

	for i, s := range shots {
		frames[i] = tl.frameAt(s.AtMs)
		if !seen[frames[i]] {
			seen[frames[i]] = true
			list = append(list, strconv.Itoa(frames[i]))
		}
	}

	tmp, err := os.MkdirTemp("", "learning-tree-image-*")
	if err != nil {
		return fmt.Errorf("make image dir: %w", err)
	}

	defer os.RemoveAll(tmp)

	args := []string{"--frames", strings.Join(list, ","), "--out", tmp, "--no-contact"}
	if _, err = c.motion(ctx, "still", deck, args...); err != nil {
		return err
	}

	pngs, err := stillsByFrame(tmp)
	if err != nil {
		return err
	}

	for i, s := range shots {
		file, ok := pngs[frames[i]]
		if !ok {
			return &usecase.StepError{Output: fmt.Sprintf("フレーム %d の静止画ができなかった", frames[i])}
		}

		if err := placeImage(file, s.Out); err != nil {
			return err
		}
	}

	return nil
}

// HasImage は、path に画像のファイルがあるかを返す。
func (*Client) HasImage(_ context.Context, path string) (bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("stat image: %w", err)
	}

	return info.Mode().IsRegular(), nil
}

// ReadImage は、path の画像を返す。無ければ false を返す。
func (*Client) ReadImage(_ context.Context, path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf("read image: %w", err)
	}

	return data, true, nil
}

// frameAt は、時刻（ミリ秒）のフレームを、0 から終わりのフレームの間に収めて返す。
func (tl *timeline) frameAt(ms int64) int {
	last := 0
	for _, sc := range tl.Scenes {
		last = max(last, sc.Start+sc.Duration-1)
	}

	frame := int(math.Round(float64(ms) * tl.FPS / msPerSecond))

	return min(max(frame, 0), last)
}

// stillsByFrame は、motion-deck が dir に書いた静止画を、名前の頭のフレームの番号から引けるようにする。
func stillsByFrame(dir string) (map[int]string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil {
		return nil, fmt.Errorf("list stills: %w", err)
	}

	byFrame := make(map[int]string, len(matches))

	for _, m := range matches {
		base := filepath.Base(m)
		if len(base) < frameDigits {
			continue
		}

		if frame, err := strconv.Atoi(base[:frameDigits]); err == nil {
			byFrame[frame] = m
		}
	}

	return byFrame, nil
}

// placeImage は、PNG の静止画を幅480ピクセルの JPEG にして out に置き、同じフォルダの同じ種類の古い画像を消す。
func placeImage(png, out string) error {
	src, err := readPNG(png)
	if err != nil {
		return err
	}

	data, err := encodeImage(src)
	if err != nil {
		return err
	}

	dir := filepath.Dir(out)
	if err = os.MkdirAll(dir, outputDirPerm); err != nil {
		return &usecase.StepError{Output: "画像のフォルダを作れない: " + err.Error()}
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(out)+"-*")
	if err != nil {
		return &usecase.StepError{Output: "画像の一時のファイルを作れない: " + err.Error()}
	}

	partial := tmp.Name()

	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return errors.Join(&usecase.StepError{Output: "画像を書けない: " + err.Error()}, os.Remove(partial))
	}

	if err = os.Rename(partial, out); err != nil {
		return errors.Join(&usecase.StepError{Output: "画像を置けない: " + err.Error()}, os.Remove(partial))
	}

	return removeOldImages(out)
}

// encodeImage は、src を縦横の比を保って幅480ピクセルに縮め、204800 バイトに収まる画質の JPEG にする。
func encodeImage(src image.Image) ([]byte, error) {
	b := src.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return nil, &usecase.StepError{Output: "静止画の大きさが 0 だった"}
	}

	height := max(1, b.Dy()*imageWidth/b.Dx())
	dst := image.NewRGBA(image.Rect(0, 0, imageWidth, height))
	scaleInto(dst, dst.Bounds(), src)

	for _, q := range imageQualities {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: q}); err != nil {
			return nil, fmt.Errorf("encode image: %w", err)
		}

		if buf.Len() <= maxImageBytes {
			return buf.Bytes(), nil
		}
	}

	return nil, &usecase.StepError{Output: "画像が 204800 バイトを超えた"}
}

// removeOldImages は、out と同じフォルダの、名前の最初の - の前が同じ（同じ種類の）ほかの画像を消す。
func removeOldImages(out string) error {
	kind, _, ok := strings.Cut(filepath.Base(out), "-")
	if !ok {
		return nil
	}

	old, err := filepath.Glob(filepath.Join(filepath.Dir(out), kind+"-*.jpg"))
	if err != nil {
		return fmt.Errorf("list old images: %w", err)
	}

	var errs []error

	for _, f := range old {
		if f != out {
			errs = append(errs, os.Remove(f))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("remove old images: %w", err)
	}

	return nil
}
