package device

import "errors"

// スマホの集約のエラー。
var (
	ErrInvalidCode        = errors.New("device: invalid code")
	ErrInvalidDeviceID    = errors.New("device: invalid device id")
	ErrInvalidDeviceToken = errors.New("device: invalid device token")
	ErrInvalidPushToken   = errors.New("device: invalid push token")
	ErrNotPaired          = errors.New("device: not paired")
	ErrUnauthorized       = errors.New("device: unauthorized")
	ErrCodeInvalid        = errors.New("device: code invalid")
	ErrDeviceLimit        = errors.New("device: device limit")
)
