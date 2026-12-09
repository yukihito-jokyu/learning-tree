package device

import "errors"

// つないだスマホの集約のエラー。ErrInvalidDeviceID は、取り次ぎ役が付けた id が UUID の版4でないこと。
// ErrInvalidName は、名前が1〜40文字でないこと。ErrInvalidPairedAt と ErrInvalidRevokedAt は、つないだ・外した時刻が
// 下限から上限までにないこと。ErrInvalidTransition は、状態の遷移の表にない変化（外したスマホを外す、つないでいるスマホを
// 取り次ぎ役で外したことにする）。ErrNotFound は、行が無いか、外したスマホの名前を変えようとしたこと（外した行は一覧に出さない）。
var (
	ErrInvalidDeviceID   = errors.New("device: invalid device id")
	ErrInvalidName       = errors.New("device: invalid name")
	ErrInvalidPairedAt   = errors.New("device: invalid paired at")
	ErrInvalidRevokedAt  = errors.New("device: invalid revoked at")
	ErrInvalidTransition = errors.New("device: invalid transition")
	ErrNotFound          = errors.New("device: not found")
)
