package video

import "time"

// Reparent は、派生の切り出し元を parent の cutTimeMs ミリ秒に付け替える（設計書の「切り出し元を付け替える」の4）。
// 用語は変えない。切り出し点を確かめてほしい印（needs_cut_check）は外す。版を1つ上げ、最後に変えた時刻を now にする。
// この動画が削除済みなら ErrNotFound、元の動画か完了でなければ ErrInvalidTransition、parent が自分か別のプロジェクトの動画なら
// ErrInvalidParentVideoID を返す。parent は CheckCuttable と同じ規則で確かめる。
// 自分の子孫に付け替えないこと（循環）は、プロジェクトの動画をたどって使う側が確かめる。
func (v *Video) Reparent(parent *Video, cutTimeMs int64, now time.Time) error {
	if v.state == StateDeleted {
		return ErrNotFound
	}

	if v.cut == nil || v.state != StateReady {
		return ErrInvalidTransition
	}

	if parent.id == v.id || parent.projectID != v.projectID {
		return ErrInvalidParentVideoID
	}

	if err := parent.CheckCuttable(cutTimeMs); err != nil {
		return err
	}

	v.cut = &Cut{ParentID: parent.id, TimeMs: cutTimeMs, Term: v.cut.Term}
	v.needsCutCheck = false
	v.revision++
	v.updatedAt = now

	return nil
}
