package pendingnotification

import "errors"

// 取り次ぎ役へまだ送れていない知らせの集約のエラー。ErrInvalidDeviceID は、頼んだスマホの ID が無いこと。ErrInvalidKind は、
// 依頼が完了（done）か失敗（failed）でなく、知らせの種類を決められないこと。ErrInvalidOutcome は、取り次ぎ役の答え
// （notify_result の outcome）が sent・skipped・failed のどれでもないこと。ErrNotFound は、行が無いこと。
var (
	ErrInvalidDeviceID = errors.New("pending notification: invalid device id")
	ErrInvalidKind     = errors.New("pending notification: invalid kind")
	ErrInvalidOutcome  = errors.New("pending notification: invalid outcome")
	ErrNotFound        = errors.New("pending notification: not found")
)
