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
