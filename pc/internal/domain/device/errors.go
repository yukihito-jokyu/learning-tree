package device

import "errors"

// つないだスマホの集約のエラー。ErrInvalidDeviceID は、取り次ぎ役が付けた id が UUID の版4でないこと。
// ErrInvalidName は、名前が1〜40文字でないこと。ErrInvalidPairedAt と ErrInvalidRevokedAt は、つないだ・外した時刻が
// 下限から上限までにないこと。ErrInvalidLastSeenAt は、最後に操作を受けた時刻が下限から上限までにないこと。
// ErrInvalidTransition は、状態の遷移の表にない変化（外したスマホを外す、つないでいるスマホを取り次ぎ役で外したことにする、
// 外したスマホの操作を受ける）。ErrNotFound は、行が無いか、外したスマホの名前を変えようとしたこと（外した行は一覧に出さない）。
// ErrRevoked は、外したスマホの操作を断ること（スマホに鍵を消させる。人が決めた（2026-12-09、PR #260 の質問で答えた））。
var (
	ErrInvalidDeviceID   = errors.New("device: invalid device id")
	ErrInvalidName       = errors.New("device: invalid name")
	ErrInvalidPairedAt   = errors.New("device: invalid paired at")
	ErrInvalidRevokedAt  = errors.New("device: invalid revoked at")
	ErrInvalidLastSeenAt = errors.New("device: invalid last seen at")
	ErrRevoked           = errors.New("device: revoked")
	ErrInvalidTransition = errors.New("device: invalid transition")
	ErrNotFound          = errors.New("device: not found")
)
