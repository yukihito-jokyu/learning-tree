// Package queuecontrol は、作成キューの運転の状態と実行枠（表 queue_control の1行）を表す。
package queuecontrol

import (
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// RunState は作成キューの運転の状態。値は設計書の「作成キューの運転の状態」の状態名と同じ文字列。
type RunState string

// 作成キューの運転の状態。
const (
	// RunStateActive は動いている。実行枠が空けば次の依頼を取り出す。
	RunStateActive RunState = "active"
	// RunStateStopping は止める予約。作成中の1本が終わったら止まる。
	RunStateStopping RunState = "stopping"
	// RunStateStopped は止まっている。依頼を取り出さない。
	RunStateStopped RunState = "stopped"
)

// transitions は、処理役が使う設計書の遷移の表。止める・再開する操作の遷移は、それを作る issue（#39）で足す。
var transitions = map[RunState][]RunState{
	// キューを止める（キューを自動で進めるが 0 のときに、取り出しと一緒に行う）
	RunStateActive: {RunStateStopping},
	// 作成中の1本が終わる
	RunStateStopping: {RunStateStopped},
	// 再開する操作は #39 で足す
	RunStateStopped: {},
}

// QueueControl は、作成キューの運転の状態と実行枠。実行枠を持つ依頼が無いときは、依頼の ID を空にする。
type QueueControl struct {
	runState         RunState
	runningRequestID request.ID
	updatedAt        time.Time
}

// Record は、保存した1行の値。Reconstruct に渡す。
type Record struct {
	RunState         RunState
	RunningRequestID request.ID
	UpdatedAt        time.Time
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *QueueControl {
	return &QueueControl{runState: r.RunState, runningRequestID: r.RunningRequestID, updatedAt: r.UpdatedAt}
}

// CanClaim は、依頼を取り出せるか（キューが動いていて実行枠が空か）を返す。
func (q *QueueControl) CanClaim() bool {
	return q.runState == RunStateActive && q.runningRequestID == ""
}

// Claim は、実行枠を id の依頼で埋める（設計書の「作成の処理役が依頼を1本ずつ処理する」の4）。
// autoAdvance が false（設定のキューを自動で進めるが 0）なら、同時にキューを止める予約にする。
// 取り出せないときは ErrSlotTaken を返す。
func (q *QueueControl) Claim(id request.ID, autoAdvance bool, now time.Time) error {
	if !q.CanClaim() {
		return ErrSlotTaken
	}

	q.runningRequestID = id

	if !autoAdvance {
		q.runState = RunStateStopping
	}

	q.updatedAt = now

	return nil
}

// Release は実行枠を空ける。止める予約なら、作成中の1本が終わったので止める。
// 実行枠を持つ依頼が無ければ ErrSlotEmpty を返す。
func (q *QueueControl) Release(now time.Time) error {
	if q.runningRequestID == "" {
		return ErrSlotEmpty
	}

	q.runningRequestID = ""

	if slices.Contains(transitions[q.runState], RunStateStopped) {
		q.runState = RunStateStopped
	}

	q.updatedAt = now

	return nil
}

// RunState は運転の状態を返す。
func (q *QueueControl) RunState() RunState { return q.runState }

// RunningRequestID は実行枠を持つ依頼の ID を返す。空なら実行枠は空。
func (q *QueueControl) RunningRequestID() request.ID { return q.runningRequestID }

// UpdatedAt は最後に変えた時刻を返す。
func (q *QueueControl) UpdatedAt() time.Time { return q.updatedAt }
