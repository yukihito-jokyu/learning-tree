package usecase

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// noticeLastSeenFailed は、最後に操作を受けた時刻を書けなかったときに学習者に見せる文（人が決めた（2026-12-09、PR #260 の質問で答えた））。
// 操作は止めないので、知らせるだけにする。
const noticeLastSeenFailed = "スマホから操作を受けた時刻を、このPCに記録できませんでした。操作はそのまま続けます。"

// AuthorizeDeviceInput は、スマホの操作を送ってきたスマホ（取り次ぎ役が op に付けた device_id）。
type AuthorizeDeviceInput struct {
	DeviceID string
}

// Authorize は、取り次ぎ役が付けた device_id が PC の devices で paired かを確かめる（設計書「スマホの操作を取り次ぐ」の検査順の
// 「スマホの鍵（PC）」と、features.md の「スマホから頼む・キューを見る・操作する」の3）。外した（revoked の）スマホは
// device.ErrRevoked、行が無いか id が UUID でなければ device.ErrNotFound を返す（スマホに鍵を消させるのは外したときだけ。
// 人が決めた（2026-12-09、PR #260 の質問で答えた））。
//
// 通したスマホは、最後に操作を受けた時刻（last_seen_at）を書く（人が決めた（2026-12-09、PR #260 の1回目の質問で答えた））。
// 書けなくても操作は止めず、学習者へ文で知らせる（人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。ctx が止まっていれば、知らせない（接続の後片付けの間のため）。
func (uc *DeviceUsecase) Authorize(ctx context.Context, in AuthorizeDeviceInput) error {
	id, err := device.ParseID(in.DeviceID)
	if err != nil {
		return device.ErrNotFound
	}

	d, err := uc.devices.Find(ctx, id)
	if err != nil {
		return fmt.Errorf("find device: %w", err)
	}

	if d.State() == device.StateRevoked {
		return device.ErrRevoked
	}

	if err := uc.recordSeen(ctx, d); err != nil && ctx.Err() == nil && uc.notifier != nil {
		uc.notifier.Notice(ctx, noticeLastSeenFailed, err)
	}

	return nil
}

// recordSeen は、d の最後に操作を受けた時刻を今にして書く。
func (uc *DeviceUsecase) recordSeen(ctx context.Context, d *device.Device) error {
	if err := d.ReceiveOperation(uc.now()); err != nil {
		return fmt.Errorf("receive operation: %w", err)
	}

	if err := uc.devices.UpdateLastSeen(ctx, d); err != nil {
		return fmt.Errorf("update last seen: %w", err)
	}

	return nil
}
