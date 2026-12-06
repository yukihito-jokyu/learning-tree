package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/acp"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/command"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/folder"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/sqlite"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/voicevox"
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

	// voicevoxTimeout は、VOICEVOX ENGINE の答えを待つ上限。同じ PC の中なので、答えないときは声の画面をすぐ出す。
	voicevoxTimeout = 3 * time.Second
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
// 終わるときは、終了の手順8を1回だけ行う。
func run() error {
	ctx := context.Background()

	var (
		window *application.WebviewWindow
		res    resources
	)

	// 8. 終了の後片付けは、どの終わり方でも1回だけ行う。メニューの終了・Cmd+Q・最後の窓を閉じる・
	// SIGINT と SIGTERM（Wails の既定の受け手が app.Quit を呼ぶ）は、どれも Wails の後片付けを通り、
	// macOS ではサービスと窓を止めた後に PostShutdown が呼ばれ、app.Run は戻らないので PostShutdown から呼ぶ。
	// Windows で最後の窓を閉じたときは PostShutdown を通らずに app.Run が戻るので、戻った後にも呼ぶ。
	shutdown := sync.OnceValue(func() error { return res.close(ctx) })

	// 1. 二重起動は application.New の中で確かめ、2つ目はすでにある窓を前に出して終わる
	app := application.New(application.Options{
		Name: "学習ツリー",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		PostShutdown: func() {
			// macOS ではこの後にプロセスが終わり、返す先が無い。ログはもう閉じたので、標準エラーに出す
			if err := shutdown(); err != nil {
				slog.ErrorContext(ctx, "shutdown failed", "error", err)
			}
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

	if err := prepare(ctx, app, &res); err != nil {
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
		// 声の画面の「録音する」でマイクを使う。WebKit の許可の問いは出さず、OS（macOS の TCC）の許可の問いだけにする
		// （設計書の「録音から声を登録する」の試作の結果）
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone:    application.PermissionAllow,
			application.PermissionCamera:        application.PermissionDefault,
			application.PermissionGeolocation:   application.PermissionDefault,
			application.PermissionNotifications: application.PermissionDefault,
			application.PermissionClipboardRead: application.PermissionDefault,
		},
	})

	runErr := app.Run()

	return errors.Join(runErr, shutdown())
}

// prepare は、データのフォルダとログを用意し、記録を開いて移行し、画面から呼ぶサービスを登録する。
// 開いた記録とログは res に入れる。失敗しても、それまでに開いたものは res に残る。
func prepare(ctx context.Context, app *application.App, res *resources) error {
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

	res.log = logCloser

	slog.SetDefault(log)

	db, err := openDatabase(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}

	res.db = db

	settingRepo := sqlite.NewAppSettingRepository(db)
	folderDeletionRepo := sqlite.NewFolderDeletionRepository(db)
	templateRepo := sqlite.NewTemplateRepository(db)
	projectRepo := sqlite.NewProjectRepository(db)
	videoRepo := sqlite.NewVideoRepository(db)
	requestRepo := sqlite.NewRequestRepository(db)
	folders := folder.NewClient()

	// 3. 起動時の回復として、画面の受付より前に、前に消せなかったプロジェクトのフォルダを消し直す。
	// 消せなかったものは次の起動でまた消すので、起動は止めない
	if err := usecase.NewFolderDeletionUsecase(folders, folderDeletionRepo).Retry(ctx); err != nil {
		slog.WarnContext(ctx, "retry folder deletions failed", "error", err)
	}

	agentEnv, envErr := config.LoadAgentEnv()
	if envErr != nil {
		return fmt.Errorf("load agent env: %w", envErr)
	}

	notifier := wails.NewNotifier(app.Event)
	connections := usecase.NewAgentConnectionUsecase(
		acp.NewClient(cfg.AgentsDir, agentEnv.Shell, agentEnv.HomeDir, agentEnv.Environ),
		notifier,
	)
	settings := usecase.NewAppSettingUsecase(settingRepo, folders)
	tts := command.NewLocalTTSClient(agentEnv.Shell, agentEnv.Environ, cfg.LocalTTSDir)
	// VOICEVOX ENGINE は自分の PC の中なので、プロキシを通さない（設計書の判断「local-ttsは…」）
	voicevoxClient := voicevox.NewClient(&http.Client{Timeout: voicevoxTimeout, Transport: &http.Transport{Proxy: nil}})
	projects := usecase.NewProjectUsecase(
		usecase.ProjectRecords{
			Projects:        projectRepo,
			Templates:       templateRepo,
			Settings:        settingRepo,
			FolderDeletions: folderDeletionRepo,
			Videos:          videoRepo,
			Requests:        requestRepo,
		},
		folders,
		tts,
		voicevoxClient,
		sqlite.NewTxManager(db),
	)
	requests := usecase.NewRequestUsecase(
		usecase.RequestRecords{
			Requests:  requestRepo,
			Videos:    videoRepo,
			Projects:  projectRepo,
			Templates: templateRepo,
			Settings:  settingRepo,
		},
		sqlite.NewTxManager(db),
		notifier,
	)
	templates := usecase.NewTemplateUsecase(templateRepo, projectRepo, sqlite.NewTxManager(db))
	voices := usecase.NewVoiceUsecase(
		settingRepo,
		sqlite.NewTxManager(db),
		tts,
		voicevoxClient,
		command.NewFFmpegClient(agentEnv.Shell, agentEnv.Environ, cfg.TmpDir),
	)

	app.RegisterService(application.NewService(wails.NewAgentConnectionService(connections)))
	app.RegisterService(application.NewService(wails.NewAppSettingService(settings)))
	app.RegisterService(application.NewService(wails.NewProjectService(projects)))
	app.RegisterService(application.NewService(wails.NewRequestService(requests)))
	app.RegisterService(application.NewService(wails.NewTemplateService(templates)))
	app.RegisterService(application.NewService(wails.NewVoiceService(voices)))

	// 作成の AI（Claude Code・Codex）につなぎ、つながりを保つ。部品は終了の手順8で止める
	res.stopAgents = runUntilStopped(ctx, connections.Run)

	return nil
}

// runUntilStopped は、run を別の流れで動かし、止めて戻るのを待つ関数を返す。
func runUntilStopped(ctx context.Context, run func(ctx context.Context) error) func() {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	go func() {
		defer close(done)

		if err := run(ctx); err != nil {
			slog.ErrorContext(ctx, "background run failed", "error", err)
		}
	}()

	return func() {
		cancel()
		<-done
	}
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

// resources は、起動の手順で開き、終了の手順8で閉じるもの。開いていないものは nil。
type resources struct {
	db         io.Closer
	log        io.Closer
	stopAgents func()
}

// close は、終了の手順8を決まった順で行う。記録を閉じ、ログに終了の行を書いてからログを閉じる。
// 依頼の取り出しの停止・session/cancel・子のプロセスと音声のサーバーの停止（#31）、
// 取り次ぎ役との接続を閉じること（#73）は、記録を閉じる前のここに足す。
func (r *resources) close(ctx context.Context) error {
	var errs []error

	if r.stopAgents != nil {
		r.stopAgents()
	}

	if r.db != nil {
		if err := r.db.Close(); err != nil {
			err = fmt.Errorf("close database: %w", err)
			slog.ErrorContext(ctx, "shutdown failed", "error", err)

			errs = append(errs, err)
		}
	}

	slog.InfoContext(ctx, "app shutdown")

	if r.log != nil {
		errs = append(errs, r.log.Close())
		// 閉じたログに書かないよう、この後のログは標準エラーに出す
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	}

	return errors.Join(errs...)
}
