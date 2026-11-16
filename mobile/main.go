// 学習ツリーのスマホアプリ（Android・iPhone）。画面は frontend の React で、取り次ぎ役との話は Go の PhoneService が受け持つ。
// PC で `wails3 dev` すると、同じ画面を Mac の窓で試せる（鍵はその実行の間だけ覚える）。
package main

import (
	"embed"
	"encoding/json"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[Result]("push:status")
}

func main() {
	phone := NewPhoneService()
	app := application.New(application.Options{
		Name:        "学習ツリー",
		Description: "学習ツリーのスマホアプリ",
		Services:    []application.Service{application.NewService(phone)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	// Android の Java（LtMessaging）が FCM のトークンを {"token": "…"} で知らせる。
	app.Event.On("push:token", func(e *application.CustomEvent) {
		if t := tokenOf(e.Data); t != "" {
			go phone.setPushToken(t)
		}
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "学習ツリー",
		Width:  400,
		Height: 800,
		URL:    "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// tokenOf は知らせの中身（JSON の文字列か、読み取り済みの値）からトークンを取り出す。
func tokenOf(data any) string {
	if s, ok := data.(string); ok {
		var m map[string]any
		if json.Unmarshal([]byte(s), &m) == nil {
			data = m
		} else {
			return ""
		}
	}
	if m, ok := data.(map[string]any); ok {
		if t, ok := m["token"].(string); ok {
			return t
		}
	}
	return ""
}
