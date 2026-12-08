package request

import (
	"path/filepath"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// Format は書き出しの形式。値は設計書の「書き出しを頼む」の formats と同じ文字列。
type Format string

// 書き出しの形式。
const (
	// FormatMP4 は MP4。motion-deck の render で書き出す。
	FormatMP4 Format = "mp4"
	// FormatPPTX は PowerPoint。motion-deck の pptx で書き出す。
	FormatPPTX Format = "pptx"
)

// outputFolder は、書き出したファイルを置く、動画のフォルダの中のフォルダ（motion-deck の render の既定の out/）。
const outputFolder = "out"

// formatExtensions は、書き出しの形式ごとの、出力のファイルの拡張子
// （設計書の「renderは既定でout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx」）。
var formatExtensions = map[Format]string{
	FormatMP4:  ".mp4",
	FormatPPTX: ".pptx",
}

// Export は、書き出しの依頼を作るのに使う値。
type Export struct {
	// Video は書き出す動画。完了でなければならない。
	Video *video.Video
	// Formats は書き出しの形式。ParseFormats と同じ規則（1つ以上・知っている形式・重なり無し）に合わなければならない。
	Formats []Format
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
}

// ParseFormats は、境界の formats を書き出しの形式に変える（設計書の「書き出しを頼む」の formats）。
// 1つも無い、知らない形式がある、同じ形式が重なる、のどれかなら ErrInvalidFormats を返す。並びは送られた順のまま。
func ParseFormats(values []string) ([]Format, error) {
	formats := make([]Format, 0, len(values))
	for _, v := range values {
		formats = append(formats, Format(v))
	}

	if err := checkFormats(formats); err != nil {
		return nil, err
	}

	return formats, nil
}

// NewExport は、書き出しの依頼を、待ちの状態で作る（設計書の「MP4とPowerPointに書き出す」の2）。
// 作成の AI・テンプレート・指示文は持たない。形式は写して持つ。
// 形式が ParseFormats と同じ規則に合わなければ ErrInvalidFormats、動画が完了でなければ ErrInvalidTransition を返す
// （設計書の「書き出しを頼む」は ready の動画だけを受ける）。
func NewExport(in Export, now time.Time) (*Request, error) {
	if err := checkFormats(in.Formats); err != nil {
		return nil, err
	}

	if in.Video.State() != video.StateReady {
		return nil, ErrInvalidTransition
	}

	return &Request{
		id:            NewID(),
		projectID:     in.Video.ProjectID(),
		videoID:       in.Video.ID(),
		kind:          KindExport,
		origin:        OriginPC,
		formats:       slices.Clone(in.Formats),
		state:         StateWaiting,
		queuePosition: in.QueuePosition,
		createdAt:     now,
	}, nil
}

// checkFormats は、書き出しの形式が1つ以上で、どれも知っている形式で、重ならないかを確かめる。外れれば ErrInvalidFormats を返す。
func checkFormats(formats []Format) error {
	if len(formats) == 0 || len(formats) > len(formatExtensions) {
		return ErrInvalidFormats
	}

	for i, f := range formats {
		if _, ok := formatExtensions[f]; !ok || slices.Contains(formats[:i], f) {
			return ErrInvalidFormats
		}
	}

	return nil
}

// OutputPath は、動画のフォルダ folder に対する、この形式の出力のファイルの絶対パス（out/<フォルダ名>.<拡張子>）を返す。
func (f Format) OutputPath(folder string) string {
	return filepath.Join(folder, outputFolder, filepath.Base(folder)+formatExtensions[f])
}

// Formats は書き出しの形式を返す。書き出しでない依頼は空。
func (r *Request) Formats() []Format { return slices.Clone(r.formats) }

// Outputs は、書き出しを終えたファイルの絶対パスを返す。完了していない依頼と、書き出しでない依頼は空。
func (r *Request) Outputs() []string { return slices.Clone(r.outputs) }

// MakesVideo は、動画を作る依頼（元の動画・派生の作成）かを返す。取り消しで作成中の動画の行とフォルダを消すのは、この依頼だけ
// （遷移「canceling → canceled（実行が止まった）」の種類ごとの後始末。ready の動画の行とフォルダは消さない）。
func (r *Request) MakesVideo() bool {
	return r.kind == KindRootCreate || r.kind == KindDeriveCreate
}

// CompleteExport は、全形式を書き出し終えた書き出しの依頼を完了にし、出力のファイルの場所を持つ
// （設計書の「MP4とPowerPointに書き出す」の3〜4。遷移「running → done（実行が終わる）」）。
// 書き出しでなければ ErrInvalidKind、作成中でなければ ErrInvalidTransition を返し、変えない。
func (r *Request) CompleteExport(outputs []string, now time.Time) error {
	if r.kind != KindExport {
		return ErrInvalidKind
	}

	if err := r.Complete(now); err != nil {
		return err
	}

	r.outputs = slices.Clone(outputs)

	return nil
}
