package usecase

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// UnpairSelfDeviceInput は、スマホが自分を外す入力（設計書「スマホの操作を取り次ぐ」の op=unpair_self。取り次ぎ役が op に付けた device_id）。
type UnpairSelfDeviceInput struct {
	DeviceID string
}

// UnpairSelf は、スマホから頼まれて、そのスマホを PC の記録で外す（遷移「paired → revoked（スマホを外す）」）。取り次ぎ役は
// この答えを見て自分で外すので、revoke_device は送らない（設計書「スマホとPCをつなぐ・外す」の4）。答えが取り次ぎ役へ届かなかった
// ときのために relay_synced は0で残し、次につないだときに Resend が送り直す（作業役の案（人の確認待ち、#261））。
// 外したら画面へ知らせ、PC の設定の一覧を取り直させる。既に外してあれば何も変えない。
func (uc *DeviceUsecase) UnpairSelf(ctx context.Context, in UnpairSelfDeviceInput) error {
	id, parseErr := device.ParseID(in.DeviceID)
	if parseErr != nil {
		return parseErr
	}

	now := uc.now()
	unpaired := false

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		d, err := uc.devices.Find(ctx, id)
		if err != nil {
			return fmt.Errorf("find device: %w", err)
		}

		if d.State() == device.StateRevoked {
			return nil
		}

		if err := d.Unpair(now); err != nil {
			return err
		}

		if err := uc.devices.Update(ctx, d); err != nil {
			return fmt.Errorf("update device: %w", err)
		}

		unpaired = true

		return nil
	})
	if err != nil {
		return fmt.Errorf("unpair self device: %w", err)
	}

	if unpaired {
		uc.notifier.DeviceUnpaired(ctx, id.String())
	}

	return nil
}
