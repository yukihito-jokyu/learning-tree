package usecase

import "context"

// ReportPushStateDeviceInput は、Android の Java が渡す、この端末で知らせを受けられるか（push_state の中身）。
// Permitted は、Android の知らせの許可があり、チャンネル creation が切られていないか。TokenFailed は、FCM のトークンを
// 取れなかったか（Google Play の開発者サービスが無いなど。設計書 features.md「スマホアプリを作って入れ、公開ページを配る」の異常）。
type ReportPushStateDeviceInput struct {
	Permitted   bool
	TokenFailed bool
}

// DevicePushStateOutput は、最後に Java から受けた、この端末で知らせを受けられるか。Reported が false なら、まだ受けていない
// （起動の直後か、Android でない）。設定の「お知らせ」の区画（#293）が状態を決めるのに使う。
type DevicePushStateOutput struct {
	Reported    bool
	Permitted   bool
	TokenFailed bool
}

// ReportPushState は、Java から受けた、この端末で知らせを受けられるかを覚える。端末には置かない（起動のたびと、画面に
// 戻るたびに Java が渡し直すため）。
func (uc *DeviceUsecase) ReportPushState(_ context.Context, in ReportPushStateDeviceInput) {
	uc.pushMu.Lock()
	defer uc.pushMu.Unlock()

	uc.pushState = DevicePushStateOutput{Reported: true, Permitted: in.Permitted, TokenFailed: in.TokenFailed}
}

// GetPushState は、最後に Java から受けた、この端末で知らせを受けられるかを返す。
func (uc *DeviceUsecase) GetPushState(_ context.Context) *DevicePushStateOutput {
	uc.pushMu.Lock()
	defer uc.pushMu.Unlock()

	out := uc.pushState

	return &out
}
