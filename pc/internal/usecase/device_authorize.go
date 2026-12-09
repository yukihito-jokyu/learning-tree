package usecase

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// AuthorizeDeviceInput は、スマホの操作を送ってきたスマホ（取り次ぎ役が op に付けた device_id）。
type AuthorizeDeviceInput struct {
	DeviceID string
}

// Authorize は、取り次ぎ役が付けた device_id が PC の devices で paired かを確かめる（設計書「スマホの操作を取り次ぐ」の検査順の
// 「スマホの鍵（PC）」と、features.md の「スマホから頼む・キューを見る・操作する」の3）。revoked か無ければ device.ErrNotFound を返す。
// paired のスマホは5台までなので、paired の一覧から探す。
func (uc *DeviceUsecase) Authorize(ctx context.Context, in AuthorizeDeviceInput) error {
	paired, err := uc.devices.ListPaired(ctx)
	if err != nil {
		return fmt.Errorf("list paired devices: %w", err)
	}

	for _, d := range paired {
		if d.ID().String() == in.DeviceID {
			return nil
		}
	}

	return device.ErrNotFound
}
