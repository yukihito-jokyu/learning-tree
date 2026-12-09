package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// 記録できなかったときに学習者に見せる文（人が決めた（2026-12-09、PR #254 の質問で答えた））。取り次ぎ役が持つ一覧は hello_ok で毎回届くので、
// アプリを起動し直して取り次ぎ役につなぐと、もう一度記録する。
const (
	noticeDeviceInvalid    = "取り次ぎ役から届いたスマホの名前か ID が正しくないので、このPCに記録しませんでした。"
	noticeDeviceSaveFailed = "つないだスマホ「%s」をこのPCに記録できませんでした。アプリを起動し直すと、もう一度記録します。"
)

// PairDeviceInput は、取り次ぎ役がスマホをつないだ知らせ（常時の接続の paired）の中身。
type PairDeviceInput struct {
	DeviceID string
	Name     string
}

// SyncDevicesInput は、取り次ぎ役が知っているスマホの一覧（常時の接続の hello_ok の devices）。
type SyncDevicesInput struct {
	Devices []RelayDeviceInput
}

// RelayDeviceInput は、取り次ぎ役が知っているスマホの1台。State は paired か revoked。
type RelayDeviceInput struct {
	DeviceID string
	Name     string
	State    string
}

// DeviceUnpairOutput は、まとめて外した結果。Count は外した台数。
type DeviceUnpairOutput struct {
	Count int
}

// DeviceUsecase は、PC につないだスマホの記録の操作（設計書の「スマホとPCをつなぐ・外す」）。
type DeviceUsecase struct {
	devices  DeviceRepository
	tx       TxManager
	notifier DeviceNotifier
	now      func() time.Time
}

// NewDeviceUsecase は DeviceUsecase を作る。配備の命令は UnpairAll だけを使い、画面が無いので notifier に nil を渡す。
func NewDeviceUsecase(devices DeviceRepository, tx TxManager, notifier DeviceNotifier) *DeviceUsecase {
	return &DeviceUsecase{devices: devices, tx: tx, notifier: notifier, now: time.Now}
}

// Pair は、取り次ぎ役がつないだスマホを PC の記録に加え、新しく加えたら画面へ知らせる。同じスマホは2回加えない。
// 取り次ぎ役との接続の中から呼ぶので、記録できなかったときは誤りを返さず、学習者へ文で知らせる。
func (uc *DeviceUsecase) Pair(ctx context.Context, in PairDeviceInput) {
	uc.add(ctx, in.DeviceID, in.Name)
}

// Sync は、取り次ぎ役が知っているスマホの一覧と PC の記録を突き合わせ、PC に無い paired のスマホを加えて画面へ知らせる。
// PC で外した（revoked の）スマホは、一覧で paired とあっても戻さない（取り次ぎ役へ外したことを送り直すのは #76）。
// 記録できなかったスマホは学習者へ文で知らせ、残りを続ける。
func (uc *DeviceUsecase) Sync(ctx context.Context, in SyncDevicesInput) {
	for _, d := range in.Devices {
		if d.State == string(device.StatePaired) {
			uc.add(ctx, d.DeviceID, d.Name)
		}
	}
}

// UnpairAll は、つないでいるスマホを全て外し、外した台数を返す（設計書の「取り次ぎ役と画面を配備し、PCの鍵を作り直す」の2。
// 初めての配備で取り次ぎ役の記録が空になるため）。1台でも外せなければ、どれも外さない。
func (uc *DeviceUsecase) UnpairAll(ctx context.Context) (*DeviceUnpairOutput, error) {
	now := uc.now()
	count := 0

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		paired, err := uc.devices.ListPaired(ctx)
		if err != nil {
			return fmt.Errorf("list paired devices: %w", err)
		}

		for _, d := range paired {
			if err := d.UnpairForNewRelay(now); err != nil {
				return err
			}

			if err := uc.devices.Update(ctx, d); err != nil {
				return fmt.Errorf("update device: %w", err)
			}
		}

		count = len(paired)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("unpair all devices: %w", err)
	}

	return &DeviceUnpairOutput{Count: count}, nil
}

// add は、id と name のスマホを今の時刻で加える。加えたら device_paired を知らせ、加えられなければ文で知らせる。
func (uc *DeviceUsecase) add(ctx context.Context, id, name string) {
	d, err := device.New(id, name, uc.now())
	if err != nil {
		uc.notifier.Notice(ctx, noticeDeviceInvalid, err)

		return
	}

	added, err := uc.devices.Add(ctx, d)
	if err != nil {
		uc.notifier.Notice(ctx, fmt.Sprintf(noticeDeviceSaveFailed, d.Name()), fmt.Errorf("add device: %w", err))

		return
	}

	if added {
		uc.notifier.DevicePaired(ctx, d.ID().String(), d.Name())
	}
}
