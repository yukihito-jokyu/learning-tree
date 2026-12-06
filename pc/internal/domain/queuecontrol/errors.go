package queuecontrol

import "errors"

// 作成キューの運転の状態と実行枠の集約のエラー。
var (
	ErrSlotTaken = errors.New("queuecontrol: slot taken")
	ErrSlotEmpty = errors.New("queuecontrol: slot empty")
)
