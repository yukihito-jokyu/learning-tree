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
