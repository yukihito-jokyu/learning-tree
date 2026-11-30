package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/folder"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/sqlite"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/config"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/database"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/logger"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 窓の大きさ。最小の大きさは晴天の「PC アプリの窓の最小サイズは 960×600」に合わせる。
const (
	windowWidth     = 1280
	windowHeight    = 800
	windowMinWidth  = 960
	windowMinHeight = 600
)

const (
	// uniqueID は、二重起動を見分ける名前。macOS のアプリの識別子（build/config.yml）と同じにする。
	uniqueID = "tokyo.yukihi.learningtree"

	// startupErrorURL は、起動に失敗したときに開く画面の住所。理由は reason に入れる。
	startupErrorURL = "/#/startup-error?reason="
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		slog.Error("app run failed", "error", err)
		os.Exit(1)
	}
}

// run は、起動の手順1〜3（二重起動の止め・データのフォルダとログ・記録の移行）を行い、窓を開いて動かす。
// 手順2・3に失敗したら、サービスを登録せず、失敗の画面で窓を開く。
func run() error {
	ctx := context.Background()

	var window *application.WebviewWindow

	// 1. 二重起動は application.New の中で確かめ、2つ目はすでにある窓を前に出して終わる
	app := application.New(application.Options{
		Name: "学習ツリー",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: uniqueID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if window != nil {
					window.Restore()
					window.Focus()
				}
			},
		},
	})

	start := "/"

	var closers closeAll

	if err := prepare(ctx, app, &closers); err != nil {
		slog.ErrorContext(ctx, "startup failed", "error", err)

		start = startupErrorURL + url.QueryEscape(err.Error())
	}

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "学習ツリー",
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  windowMinWidth,
		MinHeight: windowMinHeight,
		URL:       start,
	})

	runErr := app.Run()

	return errors.Join(runErr, closers.Close())
}

// prepare は、データのフォルダとログを用意し、記録を開いて移行し、画面から呼ぶサービスを登録する。
// 開いた記録とログは、閉じる順に closers に足す。失敗しても、それまでに開いたものは closers に残る。
func prepare(ctx context.Context, app *application.App, closers *closeAll) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if err = cfg.Prepare(); err != nil {
		return fmt.Errorf("prepare data dir: %w", err)
	}

	log, logCloser, err := logger.Open(cfg.LogDir)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}

	*closers = append(*closers, logCloser)

	slog.SetDefault(log)

	db, err := openDatabase(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}

	// 記録はログより先に閉じる
	*closers = append(closeAll{db}, *closers...)

	settings := usecase.NewAppSettingUsecase(sqlite.NewAppSettingRepository(db), folder.NewClient())
	app.RegisterService(application.NewService(wails.NewAppSettingService(settings)))

	return nil
}

// openDatabase は、記録を開いて、アプリの移行のファイルで移行する。
func openDatabase(ctx context.Context, path string) (*sql.DB, error) {
	db, err := database.Open(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	files, err := sqlite.Migrations()
	if err == nil {
		err = sqlite.Migrate(ctx, db, files)
	}

	if err != nil {
		return nil, errors.Join(fmt.Errorf("migrate database: %w", err), db.Close())
	}

	return db, nil
}

// closeAll は、並んだ順に閉じる io.Closer の組。
type closeAll []io.Closer

// Close は、すべてを閉じ、失敗をまとめて返す。
func (c closeAll) Close() error {
	var errs []error
	for _, closer := range c {
		errs = append(errs, closer.Close())
	}

	return errors.Join(errs...)
}
