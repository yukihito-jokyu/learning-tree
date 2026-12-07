package request

import "time"

// Cancel は、学習者が依頼を取り消す（設計書の「依頼を取り消す」）。待ちと失敗はすぐ取り消し済みにして終えた時刻を now にし
// （遷移「waiting → canceled（待ちを取り消す）」「failed → canceled（失敗をやめる）」）、作成中は取り消し中にする
// （遷移「running → canceling（作成中を取り消す）」。実行枠は持ったまま）。どれも版を1つ上げる。
// 取り消し中・完了・取り消し済みは ErrInvalidTransition を返し、変えない。取り消し中への送り直しは、呼び手が先に見分けて
// 記録を変えずに答える（設計書の「取り消し中への再送はcancel_startedを返し、二重に止めない」）。
func (r *Request) Cancel(now time.Time) error {
	if r.state == StateRunning {
		return r.moveTo(StateCanceling)
	}

	if r.state != StateWaiting && r.state != StateFailed {
		return ErrInvalidTransition
	}

	if err := r.moveTo(StateCanceled); err != nil {
		return err
	}

	r.finishedAt = now

	return nil
}

// FinishCancel は、取り消し中の依頼の実行が止まったか止めたので、取り消し済みにする（遷移「canceling → canceled（実行が止まった）」）。
// 再起動で取り消し中が残っていたときにも使う。終えた時刻を now にし、版を1つ上げる。取り消し中でなければ ErrInvalidTransition を返す。
func (r *Request) FinishCancel(now time.Time) error {
	if r.state != StateCanceling {
		return ErrInvalidTransition
	}

	if err := r.moveTo(StateCanceled); err != nil {
		return err
	}

	r.finishedAt = now

	return nil
}
