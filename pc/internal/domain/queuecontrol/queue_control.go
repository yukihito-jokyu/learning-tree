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

// transitions は、設計書の「作成キューの運転の状態」の遷移の表。
var transitions = map[RunState][]RunState{
	// キューを止める（実行枠に依頼があれば stopping、空なら stopped）
	RunStateActive: {RunStateStopping, RunStateStopped},
	// 作成中の1本が終わる・再開する
	RunStateStopping: {RunStateStopped, RunStateActive},
	// 再開する
	RunStateStopped: {RunStateActive},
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

	if q.runState == RunStateStopping {
		q.runState = RunStateStopped
	}

	q.updatedAt = now

	return nil
}

// Pause はキューを止める（設計書の「作成キューを止める・再開する」の action=stop）。実行枠に依頼があれば、作成中の1本が終わったら
// 止まる予約（stopping）に、空ならすぐ止める（stopped）。既に止める予約か止まっていれば、状態を変えずに false を返す
// （同じ操作の再送は状態を保って同じ答えを返す）。
func (q *QueueControl) Pause(now time.Time) bool {
	next := RunStateStopped
	if q.runningRequestID != "" {
		next = RunStateStopping
	}

	return q.move(next, now)
}

// Resume はキューを再開する（action=resume）。止める予約か止まっていれば動いている（active）にする。
// 既に動いていれば、状態を変えずに false を返す。
func (q *QueueControl) Resume(now time.Time) bool {
	return q.move(RunStateActive, now)
}

// RunState は運転の状態を返す。
func (q *QueueControl) RunState() RunState { return q.runState }

// RunningRequestID は実行枠を持つ依頼の ID を返す。空なら実行枠は空。
func (q *QueueControl) RunningRequestID() request.ID { return q.runningRequestID }

// UpdatedAt は最後に変えた時刻を返す。
func (q *QueueControl) UpdatedAt() time.Time { return q.updatedAt }

// move は、遷移の表にある変化なら状態を next にして true を返す。表に無ければ何も変えずに false を返す。
func (q *QueueControl) move(next RunState, now time.Time) bool {
	if !slices.Contains(transitions[q.runState], next) {
		return false
	}

	q.runState = next
	q.updatedAt = now

	return true
}
