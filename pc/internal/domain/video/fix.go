package video

import "time"

// MarkContentFixed は、画面での手直しをファイルに書き込んだので、内容の版を contentRevision にする（設計書の
// 「動画の中身を手直しする」の3と、回復「画面での手直しの保存で、ファイルを書いている途中に止まった」）。
// 保存では今の版 + 1 を、起動の回復では記録のファイルの版を渡す。今の版より大きくなければ何もせず false を返す
// （回復で、もう版を上げてあったとき）。完了でなければ ErrInvalidTransition を返し、変えない。
// 版を1つ上げ、最後に変えた時刻を now にする（data.md の revision は更新ごとに上げる）。
func (v *Video) MarkContentFixed(contentRevision int64, now time.Time) (bool, error) {
	if v.state != StateReady {
		return false, ErrInvalidTransition
	}

	if contentRevision <= v.contentRevision {
		return false, nil
	}

	v.contentRevision = contentRevision
	v.revision++
	v.updatedAt = now

	return true, nil
}

// MarkVoiceRemade は、画面での手直しの反映で声と時間の情報を作り直したので、内容の版を1増やし、長さを durationMs にする
// （設計書の「動画の中身を手直しする」の4）。長さが変わったかを返す。変わったら、その動画の子の派生に
// 切り出し点を確かめてほしい印を付ける（同じ節の6）。長さは MarkReady と同じ規則で、外れれば ErrInvalidDurationMs、
// 完了でなければ ErrInvalidTransition を返し、変えない。版を1つ上げ、最後に変えた時刻を now にする。
func (v *Video) MarkVoiceRemade(durationMs int64, now time.Time) (bool, error) {
	if durationMs < 1 || durationMs > maxDurationMs {
		return false, ErrInvalidDurationMs
	}

	if v.state != StateReady {
		return false, ErrInvalidTransition
	}

	changed := v.durationMs != durationMs
	v.durationMs = durationMs
	v.contentRevision++
	v.revision++
	v.updatedAt = now

	return changed, nil
}

// MarkInstructFixed は、指示での手直しで作成の AI が動画のフォルダを直したので、内容の版を1増やし、長さを durationMs にする
// （設計書の「動画の中身を手直しする」の5と6）。長さが変わったかを返す。規則とエラーは MarkVoiceRemade と同じ。
func (v *Video) MarkInstructFixed(durationMs int64, now time.Time) (bool, error) {
	return v.MarkVoiceRemade(durationMs, now)
}

// ValidateExpectedContentRevision は、画面が持っている内容の版が1以上かを確かめる（設計書の「手直しを保存する
// （画面で直す）」の expected_content_revision）。外れれば ErrInvalidExpectedContentRevision を返す。
func ValidateExpectedContentRevision(revision int64) error {
	if revision < 1 {
		return ErrInvalidExpectedContentRevision
	}

	return nil
}
