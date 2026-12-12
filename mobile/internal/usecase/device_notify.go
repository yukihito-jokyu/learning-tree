package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// UpdatePushStateDeviceInput は、Android の Java が渡す、この端末で知らせを受けられるか（push_state の中身）。
// Permitted は、Android の知らせの許可があり、チャンネル creation_high が切られていないか。TokenFailed は、FCM のトークンを
// 取れなかったか（Google Play の開発者サービスが無いなど。設計書 features.md「スマホアプリを作って入れ、公開ページを配る」の異常）。
type UpdatePushStateDeviceInput struct {
	Permitted   bool
	TokenFailed bool
}

// UpdateNotifyDeviceInput は、設定の「お知らせ」の区画のスイッチ「できたら知らせる」の、切り替えた後の値。
type UpdateNotifyDeviceInput struct {
	Enabled bool
}

// DeviceNotifyOutput は、設定の「お知らせ」の区画に示すもの。State は on（受け取る）・preparing（準備中）・off（受けない）、
// Reason は受けない・準備中の理由（disabled・not_permitted・no_destination・not_paired・waiting_destination・not_sent。受け取るときは空）。
type DeviceNotifyOutput struct {
	Enabled bool
	State   string
	Reason  string
}

// pushState は、最後に Java から受けた、この端末で知らせを受けられるか。known が false なら、まだ受けていない。
type pushState struct {
	known       bool
	permitted   bool
	tokenFailed bool
}

// UpdatePushState は、Java から受けた、この端末で知らせを受けられるかを覚える。端末には置かない（起動のたびと、画面に
// 戻るたびに Java が渡し直すため）。
func (uc *DeviceUsecase) UpdatePushState(_ context.Context, in UpdatePushStateDeviceInput) {
	uc.pushMu.Lock()
	defer uc.pushMu.Unlock()

	uc.pushState = pushState{known: true, permitted: in.Permitted, tokenFailed: in.TokenFailed}
}

// GetNotify は、スイッチの値と知らせの状態を返す（ui.md の「スマホアプリ キューと設定」の「知らせの状態」）。
func (uc *DeviceUsecase) GetNotify(ctx context.Context) (*DeviceNotifyOutput, error) {
	uc.storeMu.Lock()
	defer uc.storeMu.Unlock()

	return uc.notifyOutput(ctx)
}

// UpdateNotify は、スイッチ「できたら知らせる」の値を置き、つないであれば「知らせの受け取りを登録する」で取り次ぎ役に送る。
// 送るまでは置けていないものとして保管の push_token を空にする。送れなくても値は残し、状態は準備中のまま次の起動で
// 送り直す。鍵を断られたら鍵を消し、つないでいない状態を返す（人が決めた（2026-12-12、#293 の質問で答えた））。
// 誤りを返すのは、保管を読み書きできないときだけ。
func (uc *DeviceUsecase) UpdateNotify(ctx context.Context, in UpdateNotifyDeviceInput) (*DeviceNotifyOutput, error) {
	uc.storeMu.Lock()
	defer uc.storeMu.Unlock()

	if err := uc.store.SaveNotify(ctx, in.Enabled); err != nil {
		return nil, fmt.Errorf("save notify: %w", err)
	}

	d, err := uc.store.Load(ctx)
	if err != nil && !errors.Is(err, device.ErrNotPaired) {
		return nil, fmt.Errorf("load device: %w", err)
	}

	if d != nil && d.PushToken() != "" {
		d.UnregisterPush()

		if err := uc.store.Save(ctx, d); err != nil {
			return nil, fmt.Errorf("save device: %w", err)
		}
	}

	if d == nil {
		return uc.notifyOutput(ctx)
	}

	if err := uc.sendPushToken(ctx, d, uc.latestPushToken(), in.Enabled); err != nil {
		// 送れなかったことは、誤りにせずに状態（準備中・つないでいない）で示す
		return uc.notifyOutput(ctx)
	}

	return uc.notifyOutput(ctx)
}

// notifyOutput は、保管と、この起動で受けた値から知らせの状態を決める。storeMu を持って呼ぶ。
func (uc *DeviceUsecase) notifyOutput(ctx context.Context) (*DeviceNotifyOutput, error) {
	enabled, err := uc.store.LoadNotify(ctx)
	if err != nil {
		return nil, fmt.Errorf("load notify: %w", err)
	}

	d, err := uc.store.Load(ctx)
	if err != nil && !errors.Is(err, device.ErrNotPaired) {
		return nil, fmt.Errorf("load device: %w", err)
	}

	uc.pushMu.Lock()
	ps, latest := uc.pushState, uc.pushToken
	uc.pushMu.Unlock()

	facts := device.NotifyFacts{
		Enabled:         enabled,
		PermissionKnown: ps.known,
		Permitted:       ps.permitted,
		TokenFailed:     ps.tokenFailed,
		Paired:          d != nil,
		LatestToken:     latest,
	}
	if d != nil {
		facts.RegisteredToken = d.PushToken()
	}

	state, reason := device.JudgeNotify(facts)

	return &DeviceNotifyOutput{Enabled: enabled, State: string(state), Reason: string(reason)}, nil
}
