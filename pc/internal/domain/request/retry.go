package request

import "time"

// Retry は、失敗した依頼を待ちに戻す（遷移「failed → waiting（もう一度試す）」）。待ちの並びを position（呼び手が読んだ今の最大 + 1）にし、
// 失敗の要約と始めた時刻・終えた時刻を消して、版を1つ上げる。失敗でなければ ErrInvalidTransition を返し、変えない。
func (r *Request) Retry(position int64) error {
	if r.state != StateFailed {
		return ErrInvalidTransition
	}

	if err := r.moveTo(StateWaiting); err != nil {
		return err
	}

	r.queuePosition = position
	r.errorSummary = ""
	r.startedAt = time.Time{}
	r.finishedAt = time.Time{}

	return nil
}

// kindsWithTargetVideo は、対象の動画が残っていないと進められない依頼の種類（動画を作る・書き出す・上げる・直す）。
// もう一度試すは、この種類で対象の動画が無いか削除済みなら断る（設計書の「失敗した依頼をもう一度試す」の検査順）。
// 種類を足す issue は、ここに true か false で足す。
// youtube_update は false にする（反映（公開の設計の「反映する」の手順5）と30日後の掃除が、削除済みか消えた動画を
// 非公開にするためにも作り、video_id が削除済みの動画か NULL でも送り直すため）。
var kindsWithTargetVideo = map[Kind]bool{
	KindRootCreate:    true,
	KindDeriveCreate:  true,
	KindExport:        true,
	KindYouTubeUpload: true,
	KindYouTubeUpdate: false,
	KindApplyFix:      true,
	KindInstructFix:   true,
}

// NeedsTargetVideo は、対象の動画が残っていないと進められない種類（kindsWithTargetVideo）かを返す。
func (r *Request) NeedsTargetVideo() bool {
	return kindsWithTargetVideo[r.kind]
}
