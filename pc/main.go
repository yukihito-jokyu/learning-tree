package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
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

	// toolServerArg は、アプリをアプリの道具のサーバー（MCP の stdio）として起動する引数。作成の AI の接続の部品が起動する。
	toolServerArg = "mcp"
	// toolCallTimeout は、道具のサーバーが中核の答えを待つ上限。中核は道具に40秒までに答えるので、それより少し長くする。
	toolCallTimeout = 50 * time.Second
	// toolReadHeaderTimeout は、中核の道具の受け口が要求の見出しを待つ上限。
	toolReadHeaderTimeout = 10 * time.Second
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == toolServerArg {
		if err := runToolServer(); err != nil {
			slog.Error("tool server failed", "error", err)
			os.Exit(1)
		}

		return
	}

	if err := run(); err != nil {
		slog.Error("app run failed", "error", err)
		os.Exit(1)
	}
}

// runToolServer は、アプリの道具のサーバーとして、標準入出力の MCP を中核の受け口に取り次ぐ。窓もデータのフォルダも開かない。
// 中核の受け口は同じ PC の中なので、プロキシを通さない。
func runToolServer() error {
	env := config.LoadToolServerEnv()
	hc := &http.Client{Timeout: toolCallTimeout, Transport: &http.Transport{Proxy: nil}}

	err := acp.ServeTools(context.Background(), os.Stdin, os.Stdout, acp.ToolServerConfig{
		URL: env.URL, Key: env.Key, RequestID: env.RequestID,
	}, hc)
	if err != nil {
		return fmt.Errorf("serve tools: %w", err)
	}

	return nil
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
	requestLogRepo := sqlite.NewRequestLogRepository(db)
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

	// アプリの道具の受け口は、このPCの中だけ（127.0.0.1 の空いているポート）で開く
	toolListener, listenErr := net.Listen("tcp", "127.0.0.1:0")
	if listenErr != nil {
		return fmt.Errorf("listen app tools: %w", listenErr)
	}

	res.toolListener = toolListener

	exe, exeErr := os.Executable()
	if exeErr != nil {
		return fmt.Errorf("find executable: %w", exeErr)
	}

	notifier := wails.NewNotifier(app.Event)
	agents := acp.NewClient(cfg.AgentsDir, agentEnv.Shell, agentEnv.HomeDir, agentEnv.Environ, acp.ToolServer{
		Command: exe, Args: []string{toolServerArg}, URL: "http://" + toolListener.Addr().String(),
	})
	commands := command.NewClient(
		agentEnv.Shell,
		agentEnv.Environ,
		cfg.MotionDeckDir,
		cfg.LocalTTSDir,
		command.DefaultBrowsers(agentEnv.HomeDir),
	)
	worker := usecase.NewQueueWorker(
		usecase.QueueWorkerRecords{
			Requests:     requestRepo,
			Videos:       videoRepo,
			Projects:     projectRepo,
			Settings:     settingRepo,
			QueueControl: sqlite.NewQueueControlRepository(db),
			Logs:         requestLogRepo,
		},
		usecase.QueueWorkerClients{
			Agents:   agents,
			Commands: commands,
			Folders:  folders,
		},
		sqlite.NewTxManager(db),
		notifier,
	)

	connections := usecase.NewAgentConnectionUsecase(agents, notifier, worker)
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
		worker,
		worker,
	)
	templates := usecase.NewTemplateUsecase(templateRepo, projectRepo, sqlite.NewTxManager(db))
	voices := usecase.NewVoiceUsecase(
		settingRepo,
		sqlite.NewTxManager(db),
		tts,
		voicevoxClient,
	)

	app.RegisterService(application.NewService(wails.NewAgentConnectionService(connections)))
	app.RegisterService(application.NewService(wails.NewAppSettingService(settings)))
	app.RegisterService(application.NewService(wails.NewProjectService(projects)))
	app.RegisterService(application.NewService(wails.NewRequestService(requests)))
	app.RegisterService(
		application.NewService(wails.NewRequestLogService(usecase.NewRequestLogUsecase(requestLogRepo))),
	)
	app.RegisterService(application.NewService(wails.NewTemplateService(templates)))
	app.RegisterService(application.NewService(wails.NewVoiceService(voices)))

	// 作成の AI に渡したアプリの道具の呼出しを受ける。受け口は終了の手順8で、処理役と部品を止めた後に閉じる
	appTools := usecase.NewAppToolUsecase(worker, requestRepo, requestLogRepo, folders, commands)
	toolServer := &http.Server{Handler: acp.NewToolHandler(appTools), ReadHeaderTimeout: toolReadHeaderTimeout}
	res.stopTools = runUntilStopped(ctx, func(ctx context.Context) error {
		go func() {
			<-ctx.Done()

			_ = toolServer.Close()
		}()

		if err := toolServer.Serve(toolListener); !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve app tools: %w", err)
		}

		return nil
	})

	// 作成の AI（Claude Code・Codex）につなぎ、つながりを保つ。部品は終了の手順8で止める
	res.stopAgents = runUntilStopped(ctx, connections.Run)
	// 作成の処理役を始める。初めに起動の回復として、前に止まったときの作成中の依頼を失敗にする。止めると、作成中の依頼を止めて失敗にし、音声のサーバーを止めてから戻る（終了の手順8）
	res.stopWorker = runUntilStopped(ctx, worker.Run)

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
	db           io.Closer
	log          io.Closer
	toolListener io.Closer
	stopAgents   func()
	stopWorker   func()
	stopTools    func()
}

// close は、終了の手順8を決まった順で行う。先に処理役を止める（新しい依頼を取り出さず、作成中の依頼に session/cancel を送り、
// 5秒待ってから部品を止めて失敗にし、音声のサーバーを止める）。続けて作成の AI の部品を止め、記録を閉じ、
// ログに終了の行を書いてからログを閉じる。取り次ぎ役との接続を閉じること（#73）は、記録を閉じる前のここに足す。
func (r *resources) close(ctx context.Context) error {
	var errs []error

	if r.stopWorker != nil {
		r.stopWorker()
	}

	if r.stopAgents != nil {
		r.stopAgents()
	}

	if r.stopTools != nil {
		r.stopTools()
	} else if r.toolListener != nil {
		_ = r.toolListener.Close()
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
