package command

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// outputDirPerm は、書き出したファイルを置くフォルダ（動画のフォルダの out/）の権限。motion-deck の render が作るときと同じく学習者が使う。
const outputDirPerm = 0o750

// RenderMP4 は、folder の動画を motion-deck の render で MP4 に書き出し、out に置いて、命令の出力の末尾を返す
// （設計書の「motion-deck・local-ttsの命令を実行する」の render と --out）。書き出し方は writeOutput。
func (c *Client) RenderMP4(ctx context.Context, folder, out string) (string, error) {
	return c.writeOutput(ctx, "render", folder, out)
}

// RenderPPTX は、folder の動画を motion-deck の pptx で PowerPoint に書き出し、out に置いて、命令の出力の末尾を返す
// （設計書の「motion-deck・local-ttsの命令を実行する」の pptx と --out）。書き出し方は writeOutput。
func (c *Client) RenderPPTX(ctx context.Context, folder, out string) (string, error) {
	return c.writeOutput(ctx, "pptx", folder, out)
}

// writeOutput は、motion-deck の書き出しの命令 name を folder に対して実行し、できたファイルを out に置いて、命令の出力の末尾を返す。
// 書き出しは out と同じフォルダの一時のファイルへ行い、終わってから out へ名前を変える。失敗と取り消し（ctx の停止）では
// 一時のファイルだけを消すので、書きかけのファイルを残さず、前に書き出した out も壊さない
// （遷移「canceling → canceled（実行が止まった）」の「書き出しは作りかけの出力のファイルだけを消す」）。
// 0以外で終わったか起動できなかったか止められたときは、理由と出力の末尾を持つ *usecase.StepError を返す。
func (c *Client) writeOutput(ctx context.Context, name, folder, out string) (string, error) {
	dir := filepath.Dir(out)
	if err := os.MkdirAll(dir, outputDirPerm); err != nil {
		return "", &usecase.StepError{Output: "書き出しのフォルダを作れない: " + err.Error()}
	}

	// 拡張子で FFmpeg が形式を決めるので、一時のファイルも同じ拡張子で終える。頭の . で一覧に出にくくする
	ext := filepath.Ext(out)

	tmp, err := os.CreateTemp(dir, "."+strings.TrimSuffix(filepath.Base(out), ext)+"-*"+ext)
	if err != nil {
		return "", &usecase.StepError{Output: "書き出しの一時のファイルを作れない: " + err.Error()}
	}

	partial := tmp.Name()
	if err = tmp.Close(); err != nil {
		return "", errors.Join(&usecase.StepError{Output: "書き出しの一時のファイルを閉じられない: " + err.Error()}, os.Remove(partial))
	}

	text, err := c.motion(ctx, name, folder, "--out", partial)
	if err != nil {
		return "", errors.Join(err, os.Remove(partial))
	}

	if err = os.Rename(partial, out); err != nil {
		return "", errors.Join(&usecase.StepError{Output: "書き出したファイルを置けない: " + err.Error()}, os.Remove(partial))
	}

	return text, nil
}
