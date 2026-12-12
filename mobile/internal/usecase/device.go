package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// PairDeviceInput は、コードでスマホをつなぐときの入力。
type PairDeviceInput struct {
	Code string
}

// DeviceOutput は、このスマホのつなぎ込みの状態。鍵は画面に渡さない。
// 設計書に画面との境界の項目が無いので、つないであるかだけを返す。人が決めた（2026-12-09、PR #254 の質問で答えた）
type DeviceOutput struct {
	Paired bool
}

// UnpairDeviceOutput は、このスマホを外した結果。端末の鍵は消してある。PCUnpaired は、PC の記録でも外したか
// （外せなかったら、画面は「PCの一覧からも外してください」と示す。設計書「スマホとPCをつなぐ・外す」の4）。
type UnpairDeviceOutput struct {
	PCUnpaired bool
}

// RegisterPushDeviceInput は、Android の FCM から受けたトークン（起動のたびと、トークンが変わったとき）。
type RegisterPushDeviceInput struct {
	PushToken string
}

// DeviceUsecase は、このスマホのつなぎ込みの操作。
type DeviceUsecase struct {
	store      DeviceStore
	relay      RelayClient
	pc         PCClient
	deviceName string

	// pushMu は pushToken と pushState を守る。pushToken は、このアプリの起動のあいだに FCM から受けた最新のトークン（無ければ空）。
	// つないでいないときに受けたトークンを、つないだときに送るために持つ。端末には置かない（保管の push_token は、
	// 取り次ぎ役に置けたトークンだけを持つため。設計書の phone_storage）
	pushMu    sync.Mutex
	pushToken string
	// pushState は、最後に Java から受けた、この端末で知らせを受けられるか（UpdatePushState）。pushMu で守る
	pushState pushState

	// storeMu は、つなぎ込みを読んでから書くまでの間（Pair・Unpair・RegisterPush）を1つずつにする。登録を送っている間に
	// 外すと、外した後に登録の結果で鍵を書き戻してしまうため
	storeMu sync.Mutex
}

// NewDeviceUsecase は DeviceUsecase を作る。pc は、このスマホを外すときに PC へ unpair_self を送る。
// deviceName は取り次ぎ役に送るスマホの名前（Android では「Android（アプリ）」）。
func NewDeviceUsecase(store DeviceStore, relay RelayClient, pc PCClient, deviceName string) *DeviceUsecase {
	return &DeviceUsecase{store: store, relay: relay, pc: pc, deviceName: deviceName}
}

// Get は、このスマホが今つないであるかを返す（設定の「PC」の区画の出し分け。名前は naming.md 1.3 の「取る」。人が決めた（2026-12-09、PR #254 の質問で答えた））。
func (uc *DeviceUsecase) Get(ctx context.Context) (*DeviceOutput, error) {
	if _, err := uc.store.Load(ctx); err != nil {
		if errors.Is(err, device.ErrNotPaired) {
			return &DeviceOutput{Paired: false}, nil
		}

		return nil, fmt.Errorf("load device: %w", err)
	}

	return &DeviceOutput{Paired: true}, nil
}

// Pair は、PC に出たコードで取り次ぎ役につなぎ、受けたスマホの鍵を保管に置く。
// コードが6けたの数字でなければ、取り次ぎ役へ送らない（設計書の C026）。
func (uc *DeviceUsecase) Pair(ctx context.Context, in PairDeviceInput) (*DeviceOutput, error) {
	uc.storeMu.Lock()
	defer uc.storeMu.Unlock()

	code, err := device.ParseCode(in.Code)
	if err != nil {
		return nil, err
	}

	d, err := uc.relay.Pair(ctx, code, uc.deviceName)
	if err != nil {
		return nil, fmt.Errorf("pair device: %w", err)
	}

	err = uc.store.Save(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("save device: %w", err)
	}

	// つないだときに、受けていたトークンを、スイッチ「できたら知らせる」の値で送る（設計書「知らせの受け取りを登録する」の
	// 入力と制約）。送れなくてもつなぎ込みは残し、次の起動かトークンの変化のときに送り直す（同じ節の切断後の扱い）。
	// 鍵を断られたときだけ、鍵を消して誤りを返す
	notify, err := uc.store.LoadNotify(ctx)
	if err != nil {
		return nil, fmt.Errorf("load notify: %w", err)
	}

	err = uc.sendPushToken(ctx, d, uc.latestPushToken(), notify)
	if errors.Is(err, device.ErrUnauthorized) {
		return nil, err
	}

	return &DeviceOutput{Paired: true}, nil
}

// RegisterPush は、FCM から受けたトークンを覚え、つないであれば取り次ぎ役に置く（設計書「知らせの受け取りを登録する」）。
// 保管の push_token と同じトークンなら送らない。つないでいなければ送らずに、つないだときに送る。
// トークンの形が違えば device.ErrInvalidPushToken を返し、覚えない。
func (uc *DeviceUsecase) RegisterPush(ctx context.Context, in RegisterPushDeviceInput) error {
	token, err := device.ParsePushToken(in.PushToken)
	if err != nil {
		return err
	}

	uc.pushMu.Lock()
	uc.pushToken = token
	uc.pushMu.Unlock()

	uc.storeMu.Lock()
	defer uc.storeMu.Unlock()

	d, err := uc.store.Load(ctx)
	if errors.Is(err, device.ErrNotPaired) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("load device: %w", err)
	}

	notify, err := uc.store.LoadNotify(ctx)
	if err != nil {
		return fmt.Errorf("load notify: %w", err)
	}

	return uc.sendPushToken(ctx, d, token, notify)
}

// Unpair は、PC へ unpair_self を送ってこのスマホを外し、端末の鍵を消す（設計書「スマホとPCをつなぐ・外す」の4）。
// PC で外せなくても（PC とつながっていない・答えが分からない・断られた）鍵は消し、PCUnpaired を false で返す。
// 鍵を断られた（UNAUTHORIZED）ときは、PC で既に外してあるので true にする（作業役の案（人の確認待ち、#261））。
// つないでいなければ device.ErrNotPaired を返し、送らない。鍵を消せなければ誤りを返す。
func (uc *DeviceUsecase) Unpair(ctx context.Context) (*UnpairDeviceOutput, error) {
	uc.storeMu.Lock()
	defer uc.storeMu.Unlock()

	d, err := uc.store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}

	sendErr := uc.pc.UnpairSelf(ctx, d)

	if err := uc.store.Delete(ctx); err != nil {
		return nil, fmt.Errorf("delete device: %w", err)
	}

	return &UnpairDeviceOutput{PCUnpaired: sendErr == nil || errors.Is(sendErr, device.ErrUnauthorized)}, nil
}

func (uc *DeviceUsecase) latestPushToken() string {
	uc.pushMu.Lock()
	defer uc.pushMu.Unlock()

	return uc.pushToken
}

// sendPushToken は、トークンが空でなく、保管の push_token と違えば取り次ぎ役に置き、置けたら保管の push_token を置き直す。
// 保管の push_token は、今のスイッチの値で置けたトークンだけを持つ（スイッチを切り替えると UpdateNotify が空にする）。
// 知らせる種類は、スイッチ「できたら知らせる」の値で、作成が終わったときと失敗したときを同じにする（オフでも宛先は残し、
// 両方 false で送る。人が決めた（2026-12-12、#293 の質問で答えた））。
// 鍵を断られたら（UNAUTHORIZED）端末の鍵を消す（phone_storage の削除の単位）。
func (uc *DeviceUsecase) sendPushToken(ctx context.Context, d *device.Device, token string, notify bool) error {
	if token == "" || d.PushToken() == token {
		return nil
	}

	p := RegisterPushParams{PushToken: token, NotifyDone: notify, NotifyFailed: notify}
	if err := uc.relay.RegisterPush(ctx, d, p); err != nil {
		if errors.Is(err, device.ErrUnauthorized) {
			if delErr := uc.store.Delete(ctx); delErr != nil {
				return fmt.Errorf("register push: %w: delete device: %w", err, delErr)
			}
		}

		return fmt.Errorf("register push: %w", err)
	}

	if err := d.RegisterPush(token); err != nil {
		return fmt.Errorf("register push: %w", err)
	}

	if err := uc.store.Save(ctx, d); err != nil {
		return fmt.Errorf("save device: %w", err)
	}

	return nil
}
