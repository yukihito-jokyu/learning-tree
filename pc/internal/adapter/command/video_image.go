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
	"path"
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
// 作る・書く・名前を変える・消すは、どれも動画のフォルダ（Folder）を根にした os.Root の中で行う。撮っている間にプロジェクトや動画が
// 削除されて Folder が無くなっていたら、作り直さずにやめる（記録にも削除の予定にも無いフォルダを作業フォルダに残さない）。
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

		if err := placeImage(file, s); err != nil {
			return err
		}
	}

	return nil
}

// HasImage は、file に画像のファイルがあるかを返す。
func (*Client) HasImage(_ context.Context, file string) (bool, error) {
	info, err := os.Stat(file)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("stat image: %w", err)
	}

	return info.Mode().IsRegular(), nil
}

// ReadImage は、file の画像を返す。無ければ false を返す。
func (*Client) ReadImage(_ context.Context, file string) ([]byte, bool, error) {
	data, err := os.ReadFile(file)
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

// placeImage は、PNG の静止画を幅480ピクセルの JPEG にして shot.Out に置き、同じフォルダの同じ種類の古い画像を消す。
// 動画のフォルダ shot.Folder が無ければ、何も作らずに命令の失敗にする。
func placeImage(png string, shot usecase.ImageShot) error {
	rel, err := filepath.Rel(shot.Folder, shot.Out)
	if err != nil || !filepath.IsLocal(rel) {
		return &usecase.StepError{Output: "画像の置き場所が動画のフォルダの外にある: " + shot.Out}
	}

	src, err := readPNG(png)
	if err != nil {
		return err
	}

	data, err := encodeImage(src)
	if err != nil {
		return err
	}

	root, err := os.OpenRoot(shot.Folder)
	if err != nil {
		return &usecase.StepError{Output: "動画のフォルダが無い（削除された）: " + err.Error()}
	}

	defer root.Close()

	return placeImageInRoot(root, filepath.ToSlash(rel), data)
}

// placeImageInRoot は、root の中の name（/ 区切り）のフォルダを作り、data を一時のファイルから名前を変えて置き、
// 同じ種類の古い画像を消す。
func placeImageInRoot(root *os.Root, name string, data []byte) error {
	if err := root.MkdirAll(path.Dir(name), outputDirPerm); err != nil {
		return &usecase.StepError{Output: "画像のフォルダを作れない: " + err.Error()}
	}

	if err := placeInRoot(root, name, bytes.NewReader(data)); err != nil {
		return &usecase.StepError{Output: "画像を置けない: " + err.Error()}
	}

	return removeOldImages(root, name)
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

// removeOldImages は、root の中の name（/ 区切り）と同じフォルダの、名前の最初の - の前が同じ（同じ種類の）ほかの画像を消す。
func removeOldImages(root *os.Root, name string) error {
	kind, _, ok := strings.Cut(path.Base(name), "-")
	if !ok {
		return nil
	}

	old, err := fs.Glob(root.FS(), path.Join(path.Dir(name), kind+"-*.jpg"))
	if err != nil {
		return fmt.Errorf("list old images: %w", err)
	}

	var errs []error

	for _, f := range old {
		if f != name {
			errs = append(errs, root.Remove(f))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("remove old images: %w", err)
	}

	return nil
}
