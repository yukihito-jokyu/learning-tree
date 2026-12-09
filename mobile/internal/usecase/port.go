package usecase

import (
	"context"
	"errors"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// 取り次ぎ役との通信の結果のエラー（mobile-implement の rules 5.3）。
var (
	// ErrInvalidInput は、取り次ぎ役が1通の形を誤りとしたこと（400 INVALID_INPUT）を表す。
	ErrInvalidInput = errors.New("usecase: invalid input")
	// ErrRelayUnavailable は、取り次ぎ役の住所が無い・つながらない・答えが読めないことを表す。
	ErrRelayUnavailable = errors.New("usecase: relay unavailable")
)

// DeviceStore は、このスマホのつなぎ込みを端末の暗号化した保管に置く。
type DeviceStore interface {
	Load(ctx context.Context) (*device.Device, error)
	Save(ctx context.Context, d *device.Device) error
}

// RelayClient は、取り次ぎ役のスマホの窓口と話す。
type RelayClient interface {
	Pair(ctx context.Context, code device.Code, deviceName string) (*device.Device, error)
}
