package video

import "fmt"

// ImageKind は、帯に重ねる画面の画像の種類（設計書の「記録を読み取る」の op=image の image_kind）。
type ImageKind string

// 画面の画像の種類。
const (
	// ImageStart は、動画の始まり（0フレーム）の画面。
	ImageStart ImageKind = "start"
	// ImageCut は、派生の切り出し元の、切り出し点の画面。
	ImageCut ImageKind = "cut"
)

// ParseImageKind は、文字を画面の画像の種類にする。start と cut のほかは ErrInvalidImageKind を返す。
func ParseImageKind(s string) (ImageKind, error) {
	switch k := ImageKind(s); k {
	case ImageStart, ImageCut:
		return k, nil
	}

	return "", ErrInvalidImageKind
}

// ImageName は、この動画の kind の画面の画像のファイルの名前を返す（人が決めた（2026-12-08、PR #221 の質問で答えた））。
// 名前は、画像に写る中身を決めるもの（始まりは自分の内容の版、切り出し点は切り出し元の ID と内容の版と切り出し点の時刻）から作る。
// 手直しで内容の版が変わったときと、切り出し元を付け替えたときは名前が変わるので、古い画像を新しい中身の画像として見せない。
// 画像は完了の動画のフォルダに置くので、完了でない動画では false を返す。切り出し点は、派生で、parent がその切り出し元で
// 完了のときだけ名前を返す（元の動画と、parent が違うか nil のときは false）。
func (v *Video) ImageName(kind ImageKind, parent *Video) (string, bool) {
	if v.state != StateReady {
		return "", false
	}

	switch kind {
	case ImageStart:
		return fmt.Sprintf("start-%d.jpg", v.contentRevision), true
	case ImageCut:
		if v.cut == nil || parent == nil || parent.id != v.cut.ParentID || parent.state != StateReady {
			return "", false
		}

		return fmt.Sprintf("cut-%s-%d-%d.jpg", parent.id, parent.contentRevision, v.cut.TimeMs), true
	}

	return "", false
}
