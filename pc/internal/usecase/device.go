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
	// noticeDeviceResendFailed は、外したスマホを取り次ぎ役へ送り直すために記録を読めなかったときの文（人が決めた（2026-12-09、PR #258 の質問で答えた））。
	noticeDeviceResendFailed = "外したスマホの記録を読めなかったので、取り次ぎ役へ送り直せませんでした。アプリを起動し直すと、もう一度送ります。"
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

// UnpairDeviceInput は、PC から1台のスマホを外す入力（設計書の「スマホを外す・名前を変える（PCから）」の op=unpair）。
type UnpairDeviceInput struct {
	DeviceID string
}

// UnpairDeviceOutput は、1台を外した結果。Already は既に外してあったこと（設計書の already）。RelaySynced は、
// 取り次ぎ役でも外したこと（設計書の revoked の relay_synced）。
type UnpairDeviceOutput struct {
	Already     bool
	RelaySynced bool
}

// RenameDeviceInput は、PC での名前を変える入力（設計書の op=rename）。
type RenameDeviceInput struct {
	DeviceID string
	Name     string
}

// DeviceOutput は、つないでいるスマホの1台。LastRequestedAt は、そのスマホが作った最後の依頼の時刻（端末の一覧の「最後の依頼」。
// 人が決めた（2026-12-14、#341 の質問で答えた））。依頼が無いときと、Rename の答えではゼロの値。
type DeviceOutput struct {
	ID              string
	Name            string
	PairedAt        time.Time
	LastRequestedAt time.Time
}

// DeviceListOutput は、つないでいるスマホの一覧。
type DeviceListOutput struct {
	Items []DeviceOutput
}

// DeviceUsecase は、PC につないだスマホの記録の操作（設計書の「スマホとPCをつなぐ・外す」）。
type DeviceUsecase struct {
	devices  DeviceRepository
	requests DeviceRequestReader
	tx       TxManager
	notifier DeviceNotifier
	relay    DeviceRelayClient
	now      func() time.Time
}

// NewDeviceUsecase は DeviceUsecase を作る。requests は、一覧の「最後の依頼」の時刻を読む。relay は、外したスマホを
// 取り次ぎ役でも外させる。配備の命令は UnpairAll だけを使い、一覧も画面も取り次ぎ役との接続も無いので requests・notifier・relay に
// nil を渡す。
func NewDeviceUsecase(
	devices DeviceRepository,
	requests DeviceRequestReader,
	tx TxManager,
	notifier DeviceNotifier,
	relay DeviceRelayClient,
) *DeviceUsecase {
	return &DeviceUsecase{devices: devices, requests: requests, tx: tx, notifier: notifier, relay: relay, now: time.Now}
}

// List は、つないでいるスマホを、つないだ順に、そのスマホが作った最後の依頼の時刻と一緒に返す（設計書の「記録を読み取る」の
// op=devices。外した行は出さない）。
func (uc *DeviceUsecase) List(ctx context.Context) (*DeviceListOutput, error) {
	paired, err := uc.devices.ListPaired(ctx)
	if err != nil {
		return nil, fmt.Errorf("list paired devices: %w", err)
	}

	lastRequested, err := uc.requests.LastCreatedAtByDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("read last requested at: %w", err)
	}

	out := &DeviceListOutput{Items: make([]DeviceOutput, 0, len(paired))}
	for _, d := range paired {
		item := newDeviceOutput(d)
		item.LastRequestedAt = lastRequested[d.ID()]
		out.Items = append(out.Items, item)
	}

	return out, nil
}

// Rename は、PC での名前だけを変える（取り次ぎ役へは送らない）。ID が UUID の版4でなければ device.ErrInvalidDeviceID、
// 無いか外したスマホなら device.ErrNotFound、名前が1〜40文字でなければ device.ErrInvalidName を返す。
func (uc *DeviceUsecase) Rename(ctx context.Context, in RenameDeviceInput) (*DeviceOutput, error) {
	id, parseErr := device.ParseID(in.DeviceID)
	if parseErr != nil {
		return nil, parseErr
	}

	var renamed *device.Device

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		d, err := uc.devices.Find(ctx, id)
		if err != nil {
			return fmt.Errorf("find device: %w", err)
		}

		if err := d.Rename(in.Name); err != nil {
			return err
		}

		if err := uc.devices.Update(ctx, d); err != nil {
			return fmt.Errorf("update device: %w", err)
		}

		renamed = d

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("rename device: %w", err)
	}

	out := newDeviceOutput(renamed)

	return &out, nil
}

// Unpair は、PC でスマホを外してから、取り次ぎ役へ revoke_device を送る（PC での記録を先に確定する。設計書の許可状態と
// 権利と副作用）。取り次ぎ役へ届かなくても PC では外したままにし、relay_synced を0で残して、次につないだときに Resend が
// 送り直す。既に外してあれば送らずに Already を返す。ID が UUID の版4でなければ device.ErrInvalidDeviceID、
// 無ければ device.ErrNotFound を返す。
func (uc *DeviceUsecase) Unpair(ctx context.Context, in UnpairDeviceInput) (*UnpairDeviceOutput, error) {
	id, parseErr := device.ParseID(in.DeviceID)
	if parseErr != nil {
		return nil, parseErr
	}

	now := uc.now()

	var already *UnpairDeviceOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		d, err := uc.devices.Find(ctx, id)
		if err != nil {
			return fmt.Errorf("find device: %w", err)
		}

		if d.State() == device.StateRevoked {
			already = &UnpairDeviceOutput{Already: true, RelaySynced: d.RelaySynced()}

			return nil
		}

		if err := d.Unpair(now); err != nil {
			return err
		}

		if err := uc.devices.Update(ctx, d); err != nil {
			return fmt.Errorf("update device: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("unpair device: %w", err)
	}

	if already != nil {
		return already, nil
	}

	return &UnpairDeviceOutput{RelaySynced: uc.revokeOnRelay(ctx, id)}, nil
}

// Resend は、取り次ぎ役が知っているスマホの一覧（hello_ok）を受けた後に、外したことを取り次ぎ役へ送り直す
// （設計書の「取り次ぎ役との常時の接続（PC）」の出力）。送るのは、届いていない（relay_synced が0の）外した記録と、
// PC で外したのに一覧で paired のスマホ。届かなければ、次につないだときにまた送る。接続の中から呼ぶので、
// 記録を読めないときは学習者へ文で知らせて終える。
func (uc *DeviceUsecase) Resend(ctx context.Context, in SyncDevicesInput) {
	revoked, err := uc.devices.ListRevoked(ctx)
	if err != nil {
		// 接続が終わって止められたときは、読めなかったのではないので知らせない。次につないだときにまた送る
		if ctx.Err() == nil {
			uc.notifier.Notice(ctx, noticeDeviceResendFailed, fmt.Errorf("list revoked devices: %w", err))
		}

		return
	}

	pairedOnRelay := map[string]bool{}

	for _, d := range in.Devices {
		if d.State == string(device.StatePaired) {
			pairedOnRelay[d.DeviceID] = true
		}
	}

	for _, d := range revoked {
		if !d.RelaySynced() || pairedOnRelay[d.ID().String()] {
			uc.revokeOnRelay(ctx, d.ID())
		}
	}
}

// Pair は、取り次ぎ役がつないだスマホを PC の記録に加え、新しく加えたら画面へ知らせる。同じスマホは2回加えない。
// 取り次ぎ役との接続の中から呼ぶので、記録できなかったときは誤りを返さず、学習者へ文で知らせる。
func (uc *DeviceUsecase) Pair(ctx context.Context, in PairDeviceInput) {
	uc.add(ctx, in.DeviceID, in.Name)
}

// Sync は、取り次ぎ役が知っているスマホの一覧と PC の記録を突き合わせ、PC に無い paired のスマホを加えて画面へ知らせる。
// PC で外した（revoked の）スマホは、一覧で paired とあっても戻さない（取り次ぎ役へ外したことを送り直すのは Resend）。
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

		return uc.forgetUnsent(ctx)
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

// forgetUnsent は、取り次ぎ役へ届いていない外した記録を、届いたことにする。新しい pc_id の取り次ぎ役はそのスマホを
// 知らないので、送る相手が無い（人が決めた（2026-12-09、PR #258 の質問で答えた））。トランザクションの中で呼ぶ。
func (uc *DeviceUsecase) forgetUnsent(ctx context.Context) error {
	revoked, err := uc.devices.ListRevoked(ctx)
	if err != nil {
		return fmt.Errorf("list revoked devices: %w", err)
	}

	for _, d := range revoked {
		if d.RelaySynced() {
			continue
		}

		if err := d.ConfirmRelayRevoked(); err != nil {
			return err
		}

		if err := uc.devices.Update(ctx, d); err != nil {
			return fmt.Errorf("update device: %w", err)
		}
	}

	return nil
}

// revokeOnRelay は、取り次ぎ役へ revoke_device を送り、届いたら relay_synced を1にして true を返す。届かないか、
// 届いた後に記録できなければ false を返す（relay_synced は0のまま残り、次につないだときに送り直す。取り次ぎ役は
// 同じスマホを何度外しても同じ答えを返す）。記録は送った後に読み直して書き、送る間に変わった名前を戻さない。
func (uc *DeviceUsecase) revokeOnRelay(ctx context.Context, id device.ID) bool {
	if err := uc.relay.RevokeDevice(ctx, id.String()); err != nil {
		return false
	}

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		d, err := uc.devices.Find(ctx, id)
		if err != nil {
			return fmt.Errorf("find device: %w", err)
		}

		if err := d.ConfirmRelayRevoked(); err != nil {
			return err
		}

		if err := uc.devices.Update(ctx, d); err != nil {
			return fmt.Errorf("update device: %w", err)
		}

		return nil
	})

	return err == nil
}

func newDeviceOutput(d *device.Device) DeviceOutput {
	return DeviceOutput{ID: d.ID().String(), Name: d.Name(), PairedAt: d.PairedAt()}
}
