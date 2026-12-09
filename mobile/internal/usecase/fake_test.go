package usecase

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

type fakeDeviceStore struct {
	device *device.Device // 置いてあるつなぎ込み。nil なら無い
	err    error          // 設定すると全メソッドがこのエラーを返す
	saved  []*device.Device
}

func (s *fakeDeviceStore) Load(_ context.Context) (*device.Device, error) {
	if s.err != nil {
		return nil, s.err
	}

	if s.device == nil {
		return nil, device.ErrNotPaired
	}

	return s.device, nil
}

func (s *fakeDeviceStore) Save(_ context.Context, d *device.Device) error {
	if s.err != nil {
		return s.err
	}

	s.device = d
	s.saved = append(s.saved, d)

	return nil
}

type fakeRelayClient struct {
	device *device.Device // Pair が返すつなぎ込み
	err    error          // 設定すると全メソッドがこのエラーを返す
	sent   []string       // 取り次ぎ役へ送ったコードとスマホの名前を「<コード> <名前>」で順に残す
}

func (c *fakeRelayClient) Pair(_ context.Context, code device.Code, deviceName string) (*device.Device, error) {
	c.sent = append(c.sent, code.String()+" "+deviceName)
	if c.err != nil {
		return nil, c.err
	}

	return c.device, nil
}
