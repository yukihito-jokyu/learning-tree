package main

import (
	"embed"
	"fmt"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"learningtree/pc/internal/core"
	"learningtree/pc/internal/mcpserver"
	"learningtree/pc/internal/tools"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// 中核の状態が変わったことを画面に知らせる（IF019）。
	application.RegisterEvent[core.Status]("status")
}

func main() {
	if len(os.Args) > 1 {
		os.Exit(subcommand(os.Args[1], os.Args[2:]))
	}
	runApp()
}

// subcommand は画面を開かない使い方。mcp は作成の AI が子のプロセスとして起動する（IF040）。
func subcommand(name string, args []string) int {
	switch name {
	case "mcp":
		err := mcpserver.Serve(os.Stdin, os.Stdout, mcpserver.Config{CoreURL: os.Getenv("LT_CORE"), Key: os.Getenv("LT_KEY"), Tools: tools.Defs})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "agent-smoke":
		return agentSmoke(args)
	case "dev-relay-cred":
		return devRelayCred(args)
	case "deploy":
		return deployCmd(args)
	}
	fmt.Fprintln(os.Stderr, "使い方: pc [mcp | agent-smoke <claude_code|codex> | dev-relay-cred <url> <pc_id> <key> | deploy --public-host <住所> [--rekey] [--dry-run]]")
	return 2
}

func runApp() {
	var app *application.App
	cs := &CoreService{}
	app = application.New(application.Options{
		Name:        "学習ツリー（検証）",
		Description: "学習ツリーの基盤の検証",
		Services:    []application.Service{application.NewService(cs), application.NewService(&VoiceService{cs: cs})},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		// 二重起動は 2 つ目をここで止め、既にある窓を前に出す（D009）。中核はこの後に用意する。
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "dev.learningtree.foundation",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if w := app.Window.Current(); w != nil {
					w.Focus()
				}
			},
		},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "学習ツリー（検証）",
		Width:     1100,
		Height:    700,
		MinWidth:  960, // 晴天の window-min-w
		MinHeight: 600,
		URL:       "/",
		// 声の登録の録音に使う。macOS は初めての録音で OS がマイクの許可を聞く（Info.plist の NSMicrophoneUsageDescription）。
		Permissions: map[application.PermissionType]application.Permission{application.PermissionMicrophone: application.PermissionAllow},
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
