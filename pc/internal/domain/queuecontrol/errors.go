package queuecontrol

import "errors"

// 作成キューの運転の状態と実行枠の集約のエラー。
var (
	ErrSlotTaken = errors.New("queuecontrol: slot taken")
	ErrSlotEmpty = errors.New("queuecontrol: slot empty")
	// ErrRunStateChanged は、止める・再開するを書く間に、運転の状態か実行枠が変わっていたこと。
	ErrRunStateChanged = errors.New("queuecontrol: run state changed")
)
