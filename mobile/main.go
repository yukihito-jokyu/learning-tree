package main

import (
	"embed"
	"log/slog"
	"net/http"
	"os"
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
)

//go:embed all:frontend/dist
var assets embed.FS

// relayBase は取り次ぎ役の住所（https://<公開の住所>）。APK を作るときに -ldflags "-X main.relayBase=…" で埋め込む
// （docs/detailed/ops/features.md「スマホアプリを作って入れる」）。空のままなら、つなぐ前に RELAY_UNAVAILABLE を返す。
var relayBase string

func main() {
	app := application.New(application.Options{
		Name: "学習ツリー",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	relayClient := relay.New(&http.Client{Timeout: relayTimeout}, relayBase)
	deviceStore := keystore.New(application.Mobile)
	deviceService := wails.NewDeviceService(usecase.NewDeviceUsecase(deviceStore, relayClient, deviceName))
	app.RegisterService(application.NewService(deviceService))

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "学習ツリー",
		URL:   "/",
	})

	if err := app.Run(); err != nil {
		slog.Error("app run failed", "error", err)
		os.Exit(1)
	}
}
