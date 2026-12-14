package main

import (
	"embed"
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/keystore"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/relay"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

const (
	// deviceName は、取り次ぎ役に送るスマホの名前（設計書の「コードでスマホをつなぐ」の device_name。Android では「Android（アプリ）」）。
	deviceName = "Android（アプリ）"
	// relayTimeout は、取り次ぎ役への1通を待つ長さ。答えが無いまま「つなぐ」が回り続けないようにする。人が決めた（2026-12-09、PR #254 の質問で答えた）
	relayTimeout = 15 * time.Second
	// opTimeout は、PC への操作（/api/op）の1通を待つ長さ。取り次ぎ役は PC の答えを15秒まで待ってから 504 の RESULT_UNKNOWN を
	// 返すので、それを受けられるように取り次ぎ役の待ちより長くする（人が決めた（2026-12-09、PR #260 の質問で答えた））
	opTimeout = 20 * time.Second
)

//go:embed all:frontend/dist
var assets embed.FS

// relayBase は取り次ぎ役の住所（https://<公開の住所>）。APK を作るときに -ldflags "-X main.relayBase=…" で埋め込む
// （docs/detailed/ops/features.md「スマホアプリを作って入れる」）。空のままなら、つなぐ前に RELAY_UNAVAILABLE を返す。
var relayBase string

// started は、このプロセスで main を一度走らせたか。Android は Activity を作り直すたびに WailsBridge.nativeInit から main を
// 呼ぶが、Wails の App はプロセスに1つで、戻るで Activity を閉じても止まらない（nativeShutdown の Quit は Android では何もしない）。
// 2回目の app.Run は「application is running」を返して os.Exit(1) に至り、アイコンを1回押しても開かなかった（#337）。
// 2回目の呼び出しは、nativeInit が新しい橋渡しを覚えた後なので、何もせずに戻ればよい。
var started atomic.Bool

func main() {
	if !started.CompareAndSwap(false, true) {
		return
	}

	app := application.New(application.Options{
		Name: "学習ツリー",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	relayClient := relay.New(&http.Client{Timeout: relayTimeout}, relayBase)
	deviceStore := keystore.New(application.Mobile)
	// PC への操作（このスマホを外す unpair_self を含む）は、取り次ぎ役が PC の答えを待つ長さより長く待つので、つなぐときとは
	// 別の http.Client で送る
	pcClient := relay.New(&http.Client{Timeout: opTimeout}, relayBase)
	deviceUsecase := usecase.NewDeviceUsecase(deviceStore, relayClient, pcClient, deviceName)
	app.RegisterService(application.NewService(wails.NewDeviceService(deviceUsecase)))
	// Android の Java が FCM のトークンを渡したら、取り次ぎ役に知らせの受け取りを登録する
	pushTokenListener := wails.NewPushTokenListener(deviceUsecase)

	app.Event.On(wails.EventPushToken, func(e *application.CustomEvent) {
		pushTokenListener.Handle(app.Context(), e.Data)
		// 送れたかで知らせの状態が変わるので、画面に読み直させる
		app.Event.Emit(wails.EventNotifyChanged)
	})
	// Android の Java が、この端末で知らせを受けられるか（許可と FCM のトークン）を渡したら、中核が覚える
	pushStateListener := wails.NewPushStateListener(deviceUsecase)

	app.Event.On(wails.EventPushState, func(e *application.CustomEvent) {
		pushStateListener.Handle(app.Context(), e.Data)
		app.Event.Emit(wails.EventNotifyChanged)
	})

	app.RegisterService(
		application.NewService(wails.NewProjectService(usecase.NewProjectUsecase(deviceStore, pcClient))),
	)
	app.RegisterService(application.NewService(wails.NewVideoService(usecase.NewVideoUsecase(deviceStore, pcClient))))
	app.RegisterService(
		application.NewService(wails.NewTemplateService(usecase.NewTemplateUsecase(deviceStore, pcClient))),
	)
	app.RegisterService(
		application.NewService(wails.NewRequestService(usecase.NewRequestUsecase(deviceStore, pcClient))),
	)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "学習ツリー",
		URL:   "/",
	})

	if err := app.Run(); err != nil {
		slog.Error("app run failed", "error", err)
		os.Exit(1)
	}
}
