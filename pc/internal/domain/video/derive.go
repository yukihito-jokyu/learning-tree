package video

import (
	"strings"
	"time"
	"unicode/utf8"
)

// maxTermLength は用語の文字数の上限（設計書の文字数の上限の題 100。移行の videos.term の CHECK と同じ）。
const maxTermLength = 100

// NewDerive は、作成を頼んだばかりの派生を作る（設計書の「用語と時刻から派生の作成を頼む」の3）。
// 用語は前後の空白を除いて1〜100文字。切り出し元は CheckCuttable と同じ規則で確かめる。
// 派生は切り出し元と同じプロジェクトに入れ、題は作成の AI が付けるまで用語を仮の題にする。状態は作成中、版は 0 にする。
func NewDerive(parent *Video, cutTimeMs int64, term string, now time.Time) (*Video, error) {
	term = strings.TrimSpace(term)
	if err := checkTerm(term); err != nil {
		return nil, err
	}

	if err := parent.CheckCuttable(cutTimeMs); err != nil {
		return nil, err
	}

	id := NewID()

	return &Video{
		id:         id,
		projectID:  parent.projectID,
		cut:        &Cut{ParentID: parent.id, TimeMs: cutTimeMs, Term: term},
		title:      term,
		folderName: folderPrefix + id.String(),
		state:      StateMaking,
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

// CheckCuttable は、この動画の timeMs から派生を切り出せるかを確かめる（設計書の検査順は、切り出し元が ready か、切り出し点が
// 0 以上で切り出し元の長さ未満か、の順）。削除済みなら ErrNotFound、完了でなければ ErrInvalidTransition、
// 切り出し点が範囲の外なら ErrInvalidCutTimeMs を返す。
func (v *Video) CheckCuttable(timeMs int64) error {
	if v.state == StateDeleted {
		return ErrNotFound
	}

	if v.state != StateReady {
		return ErrInvalidTransition
	}

	if timeMs < 0 || timeMs >= v.durationMs {
		return ErrInvalidCutTimeMs
	}

	return nil
}

// AdoptDeckTitle は、作り終えた派生の題を、作成の AI がデッキに書いた題 deckTitle にする
// （設計書の「用語と時刻から派生の作成を頼む」の4）。前後の空白を除いて1〜100文字でなければ、仮の題（用語）のまま残す。
// 元の動画と、学習者が題を変えた動画は変えない。版は上げない（同じ完了の書き込みの MarkReady で上げる）。
func (v *Video) AdoptDeckTitle(deckTitle string) {
	if v.cut == nil || v.titleEdited {
		return
	}

	deckTitle = strings.TrimSpace(deckTitle)
	if checkTitle(deckTitle) != nil {
		return
	}

	v.title = deckTitle
}

// ValidateTerm は、用語が NewDerive と同じ規則に合うかを確かめる。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、用語が切り出し元より先）。
func ValidateTerm(term string) error {
	return checkTerm(strings.TrimSpace(term))
}

// ValidateCutTimeMs は、切り出し点が 0 以上で、動画の長さの上限（24 時間）より前かを確かめる。
// 切り出し元の長さ未満かは、記録を読んでから CheckCuttable で確かめる。
func ValidateCutTimeMs(timeMs int64) error {
	if timeMs < 0 || timeMs >= maxDurationMs {
		return ErrInvalidCutTimeMs
	}

	return nil
}

func checkTerm(term string) error {
	if term == "" || utf8.RuneCountInString(term) > maxTermLength {
		return ErrInvalidTerm
	}

	return nil
}
