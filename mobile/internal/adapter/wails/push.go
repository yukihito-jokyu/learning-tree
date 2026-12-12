package wails

import (
	"context"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// EventPushToken は、Android の Java（PushSetup・PushService）が FCM のトークンを Go に渡す知らせの名前。中身は {"token": "…"}
// （mobile-implement の rules 7.2）。
const EventPushToken = "push_token"

// pushRegisterer は PushTokenListener が使う、知らせの受け取りの登録。
type pushRegisterer interface {
	RegisterPush(ctx context.Context, in usecase.RegisterPushDeviceInput) error
}

// PushTokenListener は、Java から受けた FCM のトークンを中核に渡す。画面から呼ぶものではないので、サービスにしない。
type PushTokenListener struct {
	uc pushRegisterer
}

// NewPushTokenListener は PushTokenListener を作る。
func NewPushTokenListener(uc pushRegisterer) *PushTokenListener {
	return &PushTokenListener{uc: uc}
}

// Handle は push_token の知らせの中身（Wails が JSON を map[string]any にしたもの）からトークンを読み、登録する。
// ctx はアプリの context（app.Context()）。送れなかったときはログに残すだけにし、次の起動かトークンが変わったときに
// 送り直す（設計書「知らせの受け取りを登録する」の切断後の扱い）。トークンはログに出さない。
// Wails の application を import すると Linux のテストが gtk4 を求めて組めないので、知らせの受け取りは main.go が行う。
func (l *PushTokenListener) Handle(ctx context.Context, data any) {
	fields, _ := data.(map[string]any)
	token, _ := fields["token"].(string)

	if err := l.uc.RegisterPush(ctx, usecase.RegisterPushDeviceInput{PushToken: token}); err != nil {
		slog.WarnContext(ctx, "register push failed", "error", err)
	}
}

// EventPushState は、Android の Java（PushSetup）が、この端末で知らせを受けられるかを渡す知らせの名前。中身は
// {"permitted": 真偽値, "token_failed": 真偽値}。起動のときと、画面に戻るたび（許可の問いを閉じた、Android の設定から戻った）と、
// FCM のトークンを取り終えたときに渡る（mobile-implement の rules 7.2）。
const EventPushState = "push_state"

// pushStateUpdater は PushStateListener が使う、知らせを受けられるかを覚える処理。
type pushStateUpdater interface {
	UpdatePushState(ctx context.Context, in usecase.UpdatePushStateDeviceInput)
}

// PushStateListener は、Java から受けた、この端末で知らせを受けられるかを中核に渡す。画面から呼ぶものではないので、サービスにしない。
type PushStateListener struct {
	uc pushStateUpdater
}

// NewPushStateListener は PushStateListener を作る。
func NewPushStateListener(uc pushStateUpdater) *PushStateListener {
	return &PushStateListener{uc: uc}
}

// Handle は push_state の知らせの中身（Wails が JSON を map[string]any にしたもの）を読み、中核に渡す。
// 2つの値のどちらかが真偽値でなければ、渡さずにログに残す（Java の誤りなので、前に受けた値を残す）。
func (l *PushStateListener) Handle(ctx context.Context, data any) {
	fields, _ := data.(map[string]any)
	permitted, okPermitted := fields["permitted"].(bool)
	tokenFailed, okTokenFailed := fields["token_failed"].(bool)

	if !okPermitted || !okTokenFailed {
		slog.WarnContext(ctx, "push state ignored", "reason", "permitted and token_failed must be booleans")

		return
	}

	l.uc.UpdatePushState(ctx, usecase.UpdatePushStateDeviceInput{Permitted: permitted, TokenFailed: tokenFailed})
}

// EventNotifyChanged は、中核が画面へ送る、知らせの状態が変わったかもしれないことの知らせの名前（中身なし）。
// push_state と push_token を中核が受け終えた後に送る。画面は設定の「お知らせ」の区画を読み直す（#293）。
const EventNotifyChanged = "notify_changed"
