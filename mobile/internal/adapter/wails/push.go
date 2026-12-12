package wails

import (
	"context"
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"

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

// Handler は push_token の知らせを受け、トークンを登録する関数を返す。ctx はアプリの context（app.Context()）。
// 送れなかったときはログに残すだけにし、次の起動かトークンが変わったときに送り直す（設計書「知らせの受け取りを登録する」の
// 切断後の扱い）。トークンはログに出さない。
func (l *PushTokenListener) Handler(ctx context.Context) func(e *application.CustomEvent) {
	return func(e *application.CustomEvent) {
		data, _ := e.Data.(map[string]any)
		token, _ := data["token"].(string)

		if err := l.uc.RegisterPush(ctx, usecase.RegisterPushDeviceInput{PushToken: token}); err != nil {
			slog.WarnContext(ctx, "register push failed", "error", err)
		}
	}
}
