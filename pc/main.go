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
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/acp"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/command"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/folder"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/keyring"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/relay"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/sqlite"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/voicevox"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wrangler"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/youtube"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/bundle"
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

	// credentialService は、OS の資格情報の保管のサービスの名前（設計書の表 os_credentials）。
	credentialService = "learning-tree"
	// youtubeTimeout は、Google の OAuth と YouTube Data API の1回の答えを待つ上限。ブラウザーで許可を待つ長さとは別。
	youtubeTimeout = 30 * time.Second
	// publicMapTimeout は、取り次ぎ役に公開の情報か画像を置く1回の答えを待つ上限（人が決めた（2026-12-09、PR #253 の質問で答えた））。
	// 過ぎたら結果が分からないとして、同じ revision で送り直す（回復「公開の情報を置く答えが届かなかった」）。
	publicMapTimeout = 30 * time.Second

	// toolServerArg は、アプリをアプリの道具のサーバー（MCP の stdio）として起動する引数。作成の AI の接続の部品が起動する。
	toolServerArg = "mcp"
	// toolCallTimeout は、道具のサーバーが中核の答えを待つ上限。中核は道具に40秒までに答えるので、それより少し長くする。
	toolCallTimeout = 50 * time.Second
	// toolReadHeaderTimeout は、中核の道具の受け口が要求の見出しを待つ上限。
	toolReadHeaderTimeout = 10 * time.Second
	// appToolShutdownTimeout は、終了の手順8で、voice_speak と deck_voice が中核で続けている合成が止まりきるのを待つ上限。
	// 処理役が作成中の依頼を待つのと同じ5秒にする。
	appToolShutdownTimeout = 5 * time.Second

	// cleanupInterval は、起動している間に30日後の掃除を行う間隔（設計書の「題を変える・削除する・元に戻す・30日後に消す」の5）。
	cleanupInterval = 24 * time.Hour

	// specTimeout は、PC の性能を読む命令の答えを待つ上限（設計書の「PCの性能を調べてエンジンを勧める」の1）。
	specTimeout = 5 * time.Second
	// sysctlPath と nvidiaSMIName は、性能を読む命令。nvidia-smi は NVIDIA のドライバーが PATH に入れる。
	sysctlPath    = "/usr/sbin/sysctl"
	nvidiaSMIName = "nvidia-smi"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == deployArg {
		os.Exit(runDeploy(os.Args[2:], os.Stdout, os.Stderr))
	}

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

// runDeploy は、配備の命令の引数を読み、取り次ぎ役と公開ページを配備して、終了値を返す。
// 窓を開かず、データのフォルダの tmp にも触らない（アプリが動いていても配備できるように）。アプリの記録は、新しい pc_id の
// 取り次ぎ役を配備できたときに、つないだスマホを外すためだけに開く。記録のファイルが無ければ開かず、作らない。
func runDeploy(args []string, stdout, stderr io.Writer) int {
	in, ok := parseDeployArgs(args, stderr)
	if !ok {
		return exitUsage
	}

	cfg, err := config.Load()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "DEPLOY_FAILED: データのフォルダの場所が分かりません: %v\n", err)

		return exitDeployFailed
	}

	// node は学習者が入れる（設計書の基盤の道具）。見つからなければ空のまま渡し、ログインを確かめるところで止まる
	node, err := exec.LookPath("node")
	if err != nil {
		node = ""
	}

	hc := &http.Client{Timeout: cloudflareTimeout}
	uc := usecase.NewRelayCredentialUsecase(
		keyring.NewCredentialStore(credentialService),
		wrangler.NewClient(cfg.DeployDir, node, config.Environ(), hc, cloudflareAPI),
	)

	// Ctrl-C と SIGTERM で ctx を止め、wrangler を止めて秘密の値の一時のファイルを消してから終わる
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	out, err := uc.Deploy(ctx, in)
	if err != nil {
		return reportDeployError(err, in.PublicHost, stderr)
	}

	printDeployed(out, stdout)

	if out.PCIDChanged {
		count, unpairErr := unpairDevices(ctx, cfg.DatabasePath)
		printUnpaired(count, unpairErr, stdout, stderr)

		// 外せたときだけ「まだ外していない」印を消す。外せなければ印を残し、次の配備でもう一度外す
		if unpairErr == nil {
			printUnpairMarkKept(uc.FinishUnpair(ctx, out.PCID), stderr)
		}
	}

	return exitDeployed
}

// unpairDevices は、新しい pc_id の取り次ぎ役を配備できた（取り次ぎ役の記録が空になった）ので、アプリの記録 dbPath の
// つないでいるスマホを全て外し、外した台数を返す（設計書の「取り次ぎ役と画面を配備し、PCの鍵を作り直す」の2。人が決めた
// （2026-12-09、#69 の質問で答えた））。記録のファイルが無い（アプリをまだ起動していない）ときは、外すスマホも無いので開かず、
// 作らずに 0 を返す。
func unpairDevices(ctx context.Context, dbPath string) (int, error) {
	if _, err := os.Stat(dbPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}

		return 0, fmt.Errorf("find database: %w", err)
	}

	db, err := openDatabase(ctx, dbPath)
	if err != nil {
		return 0, err
	}

	// 配備の命令は一覧も画面も取り次ぎ役との接続も無いので、最後の依頼を読む記録（requests）と、知らせを送る相手（notifier）と
	// 取り次ぎ役（relay）を渡さない。UnpairAll はどれも使わない
	devices := usecase.NewDeviceUsecase(sqlite.NewDeviceRepository(db), nil, sqlite.NewTxManager(db), nil, nil)

	out, err := devices.UnpairAll(ctx)
	if err != nil {
		return 0, errors.Join(err, db.Close())
	}

	if err := db.Close(); err != nil {
		return 0, fmt.Errorf("close database: %w", err)
	}

	return out.Count, nil
}

// extractBundles は、同梱の motion-deck と local-tts を runtimeDir に版ごとに展開し、その場所を返す。展開できなければ起動の失敗にする。
// 今の版を展開できた後に古い版を消し、消せなくても起動は止めずにログに残して、次の起動でまた消す（人が決めた、2026-12-07、PR #205）。
func extractBundles(ctx context.Context, runtimeDir string) (string, string, error) {
	motionDeckDir, err := bundle.ExtractMotionDeck(runtimeDir)
	if err != nil {
		return "", "", fmt.Errorf("extract motion-deck: %w", err)
	}

	localTTSDir, err := bundle.ExtractLocalTTS(runtimeDir)
	if err != nil {
		return "", "", fmt.Errorf("extract local-tts: %w", err)
	}

	for _, dir := range []string{motionDeckDir, localTTSDir} {
		if err := bundle.RemoveOldVersions(dir); err != nil {
			slog.WarnContext(ctx, "remove old bundle versions failed", "error", err)
		}
	}

	return motionDeckDir, localTTSDir, nil
}

// runToolServer は、アプリの道具のサーバーとして、標準入出力の MCP を中核の受け口に取り次ぐ。窓もデータのフォルダも開かない。
// 中核の受け口は同じ PC の中なので、プロキシを通さない。
func runToolServer() error {
	env := config.LoadToolServerEnv()
	hc := &http.Client{Timeout: toolCallTimeout, Transport: &http.Transport{Proxy: nil}}

	err := acp.ServeTools(context.Background(), os.Stdin, os.Stdout, acp.ToolServerConfig{
		URL: env.URL, KeyFile: env.KeyFile, RequestID: env.RequestID,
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
		// videoFiles は、再生の枠で開く動画のファイルを配る部品。記録を開いた後に prepare が入れる。
		// 入る前と起動に失敗したときは、/videos/ の住所もほかの住所と同じに画面のファイルから配る
		videoFiles atomic.Pointer[wails.VideoFileHandler]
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
			// 別のオリジン（sandbox の再生の枠）から Wails の受け口への要求は、ほかのどの部品よりも先に断る
			Middleware: func(next http.Handler) http.Handler {
				return wails.GuardRuntime(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if h := videoFiles.Load(); h != nil {
						h.Middleware(next).ServeHTTP(w, r)

						return
					}

					next.ServeHTTP(w, r)
				}))
			},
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

	if err := prepare(ctx, app, &res, &videoFiles); err != nil {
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
// 動画のファイルを配る部品は、サービスと一緒に videoFiles に入れる。
func prepare(
	ctx context.Context, app *application.App, res *resources, videoFiles *atomic.Pointer[wails.VideoFileHandler],
) error {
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
	pendingNotificationRepo := sqlite.NewPendingNotificationRepository(db)
	youtubeUploadRepo := sqlite.NewYouTubeUploadRepository(db)
	requestLogRepo := sqlite.NewRequestLogRepository(db)
	watchedRangeRepo := sqlite.NewWatchedRangeRepository(db)
	collapsedBranchRepo := sqlite.NewCollapsedBranchRepository(db)
	folders := folder.NewClient()

	// 3. 起動時の回復として、画面の受付より前に、前に消せなかったプロジェクトのフォルダを消し直す。
	// 消せなかったものは次の起動でまた消すので、起動は止めない
	if err := usecase.NewFolderDeletionUsecase(folders, folderDeletionRepo).Retry(ctx); err != nil {
		slog.WarnContext(ctx, "retry folder deletions failed", "error", err)
	}

	// 4. 同梱の motion-deck と local-tts を版ごとに展開する（設計書の「PCアプリを起動し、終了する」の手順4）
	motionDeckDir, localTTSDir, extractErr := extractBundles(ctx, cfg.RuntimeDir)
	if extractErr != nil {
		return extractErr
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
	agents := acp.NewClient(
		acp.Dirs{Agents: cfg.AgentsDir, Data: cfg.DataDir},
		agentEnv.Shell,
		agentEnv.HomeDir,
		agentEnv.Environ,
		acp.ToolServer{
			Command: exe,
			Args:    []string{toolServerArg},
			URL:     "http://" + toolListener.Addr().String(),
			KeyDir:  cfg.TmpDir,
		},
	)
	commands := command.NewClient(
		agentEnv.Shell,
		agentEnv.Environ,
		motionDeckDir,
		localTTSDir,
		command.DefaultBrowsers(agentEnv.HomeDir),
	)
	tts := command.NewLocalTTSClient(
		agentEnv.Shell,
		agentEnv.Environ,
		localTTSDir,
		filepath.Join(cfg.TmpDir, "tts"),
	)
	queueControlRepo := sqlite.NewQueueControlRepository(db)
	// 帯に重ねる画面の画像を後ろで撮る処理役。作成を終えたときとマップを読んで足りないときに頼まれる
	images := usecase.NewImageWorker(videoRepo, projectRepo, commands, notifier)
	// VOICEVOX ENGINE は自分の PC の中なので、プロキシを通さない（設計書の判断「local-ttsは…」）
	voicevoxClient := voicevox.NewClient(&http.Client{Timeout: voicevoxTimeout, Transport: &http.Transport{Proxy: nil}})
	credentials := keyring.NewCredentialStore(credentialService)
	youtubeClient := youtube.NewClient(
		&http.Client{Timeout: youtubeTimeout},
		youtube.GoogleEndpoints(),
		app.Browser.OpenURL,
	)
	publicationRepo := sqlite.NewPublicationRepository(db)
	// 取り次ぎ役に公開の情報と画像を置く。答えを待つ長さを publicMapTimeout で区切る。公開の処理役・30日後の掃除・
	// プロジェクトの削除は、同じ順番（Turn）で1本ずつ置く・消す
	publicMaps := usecase.PublicMapClients{
		Maps:        relay.NewPublicMapClient(&http.Client{Timeout: publicMapTimeout}),
		Credentials: credentials,
		Images:      commands,
		Turn:        &usecase.PublicMapTurn{},
	}
	// 公開の処理役。run の依頼が全て完了したら、画像と公開の情報を取り次ぎ役に置き、公開中にする。反映では、外れた動画と
	// 前のアップロードを非公開にする依頼を入れて作成の処理役を起こす（作成の処理役は公開の処理役を使うので、後で結ぶ）
	queueLater := &queueWakerLater{}
	// スマホから頼んだ依頼が終わったときの知らせを、取り次ぎ役へ古い順に送る処理役。作成の処理役が知らせを置いたときと、
	// 取り次ぎ役につながったときに起こされる。取り次ぎ役との接続はスマホの操作に答える usecase を作った後に作るので、後で結ぶ
	notificationRelay := &notificationRelayLater{}
	notifications := usecase.NewNotificationWorker(pendingNotificationRepo, notificationRelay, notifier)
	publisher := usecase.NewPublicationWorker(
		usecase.PublicationWorkerRecords{
			Publications: publicationRepo,
			Requests:     requestRepo,
			Projects:     projectRepo,
			Videos:       videoRepo,
			Uploads:      youtubeUploadRepo,
			Hides:        requestRepo,
			// 削除中のプロジェクトの動画を非公開にし終えたら、行を消してフォルダを消す
			FolderDeletions: folderDeletionRepo,
			Folders:         folders,
			RequestStates:   requestRepo,
		},
		publicMaps,
		sqlite.NewTxManager(db),
		notifier,
		queueLater,
	)
	worker := usecase.NewQueueWorker(
		usecase.QueueWorkerRecords{
			Requests:     requestRepo,
			Videos:       videoRepo,
			Projects:     projectRepo,
			Settings:     settingRepo,
			QueueControl: queueControlRepo,
			Logs:         requestLogRepo,
			Fixes:        videoRepo,
			// YouTube に上げる依頼の送信先の場所と、上げ終えた動画を記録する
			Params:         requestRepo,
			YouTubeUploads: youtubeUploadRepo,
			// 取り消しより先に上げ終えた動画を非公開にする依頼を入れる
			YouTubeUpdateRequests: requestRepo,
			// YouTube で消えた動画を上げ直す依頼を、同じ公開の処理の run に入れる
			Reuploads: requestRepo,
			// 説明文に入れる公開ページの住所を読む
			Publications: publicationRepo,
			// スマホから頼んだ依頼が完了か失敗になったら、取り次ぎ役へ送る知らせを置く
			Notifications: pendingNotificationRepo,
		},
		usecase.QueueWorkerClients{
			Agents:   agents,
			Commands: commands,
			Folders:  folders,
			Images:   images,
			// 画面での手直しでナレーションを直したときの声の作り直しに使う
			Decks: commands,
			TTS:   tts,
			Files: folders,
			// YouTube に上げる依頼で使う。VOICEVOX は説明文の話者の表記を作るのに使う
			YouTube:     youtubeClient,
			Credentials: credentials,
			Voicevox:    voicevoxClient,
			// YouTube の設定を変える依頼で使う
			YouTubeUpdate: youtubeClient,
			Relay:         credentials,
			Publisher:     publisher,
			Notifier:      notifications,
		},
		sqlite.NewTxManager(db),
		notifier,
	)
	queueLater.worker.Store(worker)

	connections := usecase.NewAgentConnectionUsecase(agents, notifier, worker)
	// 既定のモデルと依頼のモデルは、つながりが持つ今のモデルの一覧と照らす
	settings := usecase.NewAppSettingUsecase(settingRepo, folders, connections)
	projects := usecase.NewProjectUsecase(
		usecase.ProjectRecords{
			Projects:        projectRepo,
			Templates:       templateRepo,
			Settings:        settingRepo,
			FolderDeletions: folderDeletionRepo,
			Videos:          videoRepo,
			Requests:        requestRepo,
			Publications:    publicationRepo,
			PublishRequests: requestRepo,
			Uploads:         youtubeUploadRepo,
		},
		usecase.ProjectClients{
			Folders:  folders,
			TTS:      tts,
			Voicevox: voicevoxClient,
			// 公開中のプロジェクトを削除中にするときに、公開の処理役・30日後の掃除と順番を合わせ、作成の処理役と公開の処理役を起こす
			Relay:     usecase.ProjectRelay{Turn: publicMaps.Turn},
			Queue:     queueLater,
			Publisher: publisher,
			Notifier:  notifier,
		},
		sqlite.NewTxManager(db),
	)
	requests := usecase.NewRequestUsecase(
		usecase.RequestRecords{
			Requests:  requestRepo,
			Sources:   requestRepo,
			Open:      requestRepo,
			Videos:    videoRepo,
			Projects:  projectRepo,
			Templates: templateRepo,
			Settings:  settingRepo,
		},
		sqlite.NewTxManager(db),
		notifier,
		usecase.RequestClients{
			Waker:    worker,
			Progress: worker,
			Canceler: worker,
			Folders:  folders,
			Models:   connections,
			Agents:   connections,
			Cues:     commands,
			Files:    folders,
		},
	)
	templates := usecase.NewTemplateUsecase(templateRepo, projectRepo, sqlite.NewTxManager(db))
	// 性能を読む命令は、声の画面・起動の Inspect・声の道具のどれが読み始めても、アプリの終了で止める（終了の手順8で取り消し、
	// 止まるまで stopInspect が待つ）
	voiceLife, stopVoice := context.WithCancel(ctx)
	res.stopVoice = stopVoice
	// 性能は起動のときに1回だけ読み、声の画面と声の道具で同じ結果を使う（設計書の判断「PCアプリは起動のときにPCの性能を調べ…」）
	machine := command.NewOnceMachineClient(
		voiceLife,
		command.NewMachineClient(runtime.GOOS, runtime.GOARCH, sysctlPath, nvidiaSMIName, specTimeout),
	)
	voices := usecase.NewVoiceUsecase(
		voiceLife,
		settingRepo,
		sqlite.NewVoiceRegistrationRepository(db),
		sqlite.NewTxManager(db),
		usecase.VoiceClients{
			TTS:        tts,
			Voicevox:   voicevoxClient,
			Machine:    machine,
			Recordings: command.NewFFmpegClient(agentEnv.Shell, agentEnv.Environ, cfg.TmpDir),
		},
	)

	// 起動時の回復として、画面の受付より前に、前に止まったときの声の登録（registering）を声のフォルダを見て決める。
	// 声の一覧を読めなければ行を registering のまま残し、次の登録の前に一覧を読めたときに決めるので、起動は止めない
	if err := voices.Recover(ctx); err != nil {
		slog.WarnContext(ctx, "recover voice registrations failed", "error", err)
	}

	videos := usecase.NewVideoUsecase(
		usecase.VideoRecords{
			Videos:    videoRepo,
			Deletions: videoRepo,
			Reparents: videoRepo,
			Projects:  projectRepo,
			Ranges:    watchedRangeRepo,
			Requests:  requestRepo,
			Exports:   requestRepo,
			Branches:  collapsedBranchRepo,
			Fixes:     videoRepo,
			// スマホからの手直しの保存で、判定に使う既定の作成の AI を読む
			Settings: settingRepo,

			YouTubeUploads: youtubeUploadRepo,
			// 一覧で、公開中か反映中のプロジェクトの、次の反映で載る動画に印を付ける
			Publications: publicationRepo,
		},
		sqlite.NewTxManager(db),
		notifier,
		// 書き出しと声の作り直しを頼んだ後に処理役を起こす
		// 一覧で画面の画像があるかを確かめ、足りなければ画像の処理役に頼む
		// スマホからの手直しの保存は、既定の作成の AI とのつながりで断る
		usecase.VideoClients{
			Folders: folders, Waker: worker, Images: commands, ImageWaker: images, Files: folders, Agents: connections,
		},
	)

	// 取り次ぎ役との常時の接続。WebSocket にした後の接続は時間で切らないので、http.Client に Timeout を付けない
	// （つなぐときの待ちは adapter/relay が ctx で区切る）
	// hello_ok の一覧と paired で届いたスマホを、devices に加えて画面へ知らせる。スマホの操作（op）には、画面と同じ
	// usecase で答えるので、プロジェクト・動画・テンプレート・依頼の usecase を作った後に作る
	// 外したスマホを取り次ぎ役でも外させるのに、作った後の relayClient を使う
	deviceRelay := &deviceRelayLater{}
	devices := usecase.NewDeviceUsecase(
		sqlite.NewDeviceRepository(db), requestRepo, sqlite.NewTxManager(db), notifier, deviceRelay,
	)
	relayClient := relay.NewClient(
		&http.Client{},
		devices,
		relay.Ops{
			Devices:   devices,
			Projects:  projects,
			Videos:    videos,
			Templates: templates,
			Requests:  requests,
			Queue:     requests,
			Fixes:     videos,
			// スマホが自分を外す（#261）
			SelfUnpair: devices,
		},
	)
	deviceRelay.client.Store(relayClient)
	notificationRelay.client.Store(relayClient)

	// つながるたびに（hello_ok の後）、残っている知らせを古い順に送るよう頼む
	relayConnection := usecase.NewRelayConnectionUsecase(
		keyring.NewCredentialStore(credentialService),
		relayClient,
		notifier,
		notifications,
	)

	// 起動時の回復として、画面の受付より前に、画面での手直しの保存の途中で止まった動画の置き換えを終える（設計書の回復の
	// 「画面での手直しの保存で…」）。片付けられなかった動画は記録のファイルが残り、次の起動でやり直すので、起動は止めない
	if err := videos.Recover(ctx); err != nil {
		slog.WarnContext(ctx, "recover video fixes failed", "error", err)
	}

	app.RegisterService(application.NewService(wails.NewAgentConnectionService(connections)))
	app.RegisterService(application.NewService(wails.NewAppSettingService(settings)))
	app.RegisterService(application.NewService(wails.NewProjectService(projects)))
	app.RegisterService(application.NewService(wails.NewPublicationService(usecase.NewPublicationUsecase(
		usecase.PublicationRecords{
			Publications: publicationRepo,
			Requests:     requestRepo,
			Projects:     projectRepo,
			Videos:       videoRepo,
			Uploads:      youtubeUploadRepo,
		},
		usecase.PublicationClients{
			YouTube:   credentials,
			Relay:     credentials,
			Queue:     worker,
			Publisher: publisher,
			Notifier:  notifier,
		},
		sqlite.NewTxManager(db),
	))))
	app.RegisterService(application.NewService(wails.NewRelayConnectionService(relayConnection)))
	// つなぎ込みのコードは、取り次ぎ役との常時の接続（relayClient）の今の接続で作らせる
	app.RegisterService(application.NewService(wails.NewPairingCodeService(usecase.NewPairingCodeUsecase(relayClient))))
	// 設定のつないだスマホの一覧と、外す・名前を変える
	app.RegisterService(application.NewService(wails.NewDeviceService(devices)))
	app.RegisterService(application.NewService(wails.NewRequestService(requests)))
	app.RegisterService(application.NewService(wails.NewQueueControlService(
		usecase.NewQueueControlUsecase(queueControlRepo, sqlite.NewTxManager(db), notifier, worker),
	)))
	app.RegisterService(
		application.NewService(wails.NewRequestLogService(usecase.NewRequestLogUsecase(requestLogRepo))),
	)
	app.RegisterService(application.NewService(wails.NewTemplateService(templates)))
	app.RegisterService(application.NewService(wails.NewVideoService(
		// YouTube の埋め込みだけのページは、アプリの道具と同じ 127.0.0.1 の受け口で配る
		videos, videos, "http://"+toolListener.Addr().String(),
	)))
	app.RegisterService(application.NewService(wails.NewVoiceService(voices)))
	app.RegisterService(application.NewService(wails.NewWatchedRangeService(
		usecase.NewWatchedRangeUsecase(watchedRangeRepo, videoRepo, sqlite.NewTxManager(db)),
	)))
	app.RegisterService(application.NewService(wails.NewCollapsedBranchService(
		usecase.NewCollapsedBranchUsecase(collapsedBranchRepo, videoRepo, projectRepo, sqlite.NewTxManager(db)),
	)))
	app.RegisterService(application.NewService(wails.NewYouTubeAccountService(usecase.NewYouTubeAccountUsecase(
		credentials,
		youtubeClient,
	))))
	videoFiles.Store(wails.NewVideoFileHandler(videos))

	// 30日後の掃除を、起動時と起動している間の24時間ごとに行う。画面の受付を待たせないよう別の流れで行い、終了の手順8で止める
	// 削除から30日たった動画を消し、限定公開のままの YouTube の動画を非公開にする依頼を入れて処理役を起こす。
	// 公開中のプロジェクトの動画を消すときは、先にその動画を外した公開の情報を置き直す
	cleanup := usecase.NewCleanup(
		usecase.CleanupRecords{
			Videos: videoRepo, Projects: projectRepo, YouTubeUploads: youtubeUploadRepo, Requests: requestRepo,
			Publishing: usecase.CleanupPublishing{
				Publications: publicationRepo,
				Videos:       videoRepo,
				Maps:         publicMaps,
				Notifier:     notifier,
				Tx:           sqlite.NewTxManager(db),
			},
		},
		sqlite.NewTxManager(db),
		folders,
		notifier,
		worker,
	)
	res.stopCleanup = runUntilStopped(ctx, func(ctx context.Context) error {
		runCleanup(ctx, cleanup)

		return nil
	})

	// 作成の AI に渡したアプリの道具の呼出しを受ける。受け口は終了の手順8で、処理役と部品を止めた後に閉じる
	appTools := usecase.NewAppToolUsecase(
		worker,
		usecase.AppToolRecords{
			Requests: requestRepo, Projects: projectRepo, Settings: settingRepo, Logs: requestLogRepo,
		},
		usecase.AppToolClients{
			Folders: folders, Decks: commands, TTS: tts, Voicevox: voicevoxClient, Machine: machine,
		},
	)
	res.stopAppTools = func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), appToolShutdownTimeout)
		defer cancel()

		if err := appTools.Shutdown(stopCtx); err != nil {
			slog.WarnContext(stopCtx, "stop voice jobs", "error", err)
		}
	}
	// 127.0.0.1 の受け口は、YouTube の埋め込みだけのページ（/embed/）と、アプリの道具（ほか）を配る
	toolMux := http.NewServeMux()
	toolMux.Handle(wails.EmbedPathPrefix, wails.NewEmbedHandler())
	toolMux.Handle("/", acp.NewToolHandler(appTools))

	toolServer := &http.Server{Handler: toolMux, ReadHeaderTimeout: toolReadHeaderTimeout}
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
	// 取り次ぎ役につなぎ、つながりを保つ。接続は終了の手順8で閉じる
	stopRelay := runUntilStopped(ctx, relayConnection.Run)
	// スマホへの知らせを送る処理役を始める。起こされたときと5分ごとに、残っている知らせを古い順に送る。接続を閉じる前に止める
	stopNotifications := runUntilStopped(ctx, notifications.Run)
	res.stopRelay = func() {
		stopNotifications()
		stopRelay()
	}
	// PC の性能を調べてエンジンを勧め、まだ無ければ既定の声を保存する。画面の受付を待たせないよう別の流れで行う
	res.stopInspect = runUntilStopped(ctx, voices.Inspect)
	// 作成の処理役を始める。初めに起動の回復として、前に止まったときの作成中の依頼を失敗にし、取り消し中の依頼を取り消し済みにする。止めると、作成中の依頼を止めて失敗にし、音声のサーバーを止めてから戻る（終了の手順8）
	res.stopWorker = runUntilStopped(ctx, worker.Run)
	// 画面の画像の処理役を始める。止めると、撮っている命令を止めて戻る
	res.stopImages = runUntilStopped(ctx, images.Run)
	// 公開の処理役を始める。起動の回復として、run の依頼が全て完了した準備中か反映中の公開を、画像から置き直して進める
	res.stopPublisher = runUntilStopped(ctx, publisher.Run)

	return nil
}

// runCleanup は、すぐに30日後の掃除を1回行い、その後は ctx が止まるまで cleanupInterval ごとに行う。
// 消せなかったまとまりは次の掃除で続きから消すので、失敗はログに残して続ける。
func runCleanup(ctx context.Context, cleanup *usecase.Cleanup) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		if err := cleanup.Run(ctx); err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "cleanup deleted videos failed", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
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
	// stopRelay は、スマホへの知らせを送る処理役を止めて待ってから、取り次ぎ役との接続を閉じて待つ。処理役を止めた後、
	// 記録を閉じる前に呼ぶ
	stopRelay  func()
	stopWorker func()
	// stopImages は、画面の画像の処理役を止めて待つ。記録を閉じる前に呼ぶ
	stopImages func()
	// stopPublisher は、公開の処理役を止めて待つ。記録を閉じる前に呼ぶ
	stopPublisher func()
	// stopAppTools は、voice_speak と deck_voice が中核で続けている合成を止め、子のプロセスと一時のフォルダの片付けまで待つ。stopWorker の後に呼ぶ
	stopAppTools func()
	stopTools    func()
	// stopVoice は、声の usecase に渡したアプリの終了の ctx を取り消し、性能を読む命令を止める。stopInspect の前に呼ぶ
	stopVoice context.CancelFunc
	// stopInspect は、起動のときの性能の調べを止めて待つ。記録を閉じる前に呼ぶ
	stopInspect func()
	// stopCleanup は、30日後の掃除を止めて待つ。記録を閉じる前に呼ぶ
	stopCleanup func()
}

// close は、終了の手順8を決まった順で行う。先に処理役を止める（新しい依頼を取り出さず、作成中の依頼に session/cancel を送り、
// 5秒待ってから部品を止めて失敗にし、音声のサーバーを止める。依頼の取り消しは10秒待つが、終了のときは取り消しを始めた時から
// 5秒で打ち切る（AgentPrompt.Shutdown）。続けて voice_speak と deck_voice が続けている合成を止めて待ち（5秒まで）、
// 作成の AI の部品と、取り次ぎ役との接続と、起動のときの性能の調べと、30日後の掃除を止め、記録を閉じ、ログに終了の行を書いてからログを閉じる。
func (r *resources) close(ctx context.Context) error {
	var errs []error

	if r.stopWorker != nil {
		r.stopWorker()
	}

	if r.stopImages != nil {
		r.stopImages()
	}

	if r.stopPublisher != nil {
		r.stopPublisher()
	}

	if r.stopAppTools != nil {
		r.stopAppTools()
	}

	if r.stopAgents != nil {
		r.stopAgents()
	}

	if r.stopRelay != nil {
		r.stopRelay()
	}

	if r.stopTools != nil {
		r.stopTools()
	} else if r.toolListener != nil {
		_ = r.toolListener.Close()
	}

	// 先にアプリの終了の取り消しをしておくと、Inspect は性能を読む命令が止まるのを待ってから返る
	if r.stopVoice != nil {
		r.stopVoice()
	}

	if r.stopInspect != nil {
		r.stopInspect()
	}

	if r.stopCleanup != nil {
		r.stopCleanup()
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

// queueWakerLater は、公開の処理役が作成の処理役を起こすのに使う。作成の処理役は公開の処理役を受け取って作るので、作った後で
// worker に入れる。入れる前に起こされたら何もしない（処理役はどちらも、入れた後で動かし始める）。
type queueWakerLater struct {
	worker atomic.Pointer[usecase.QueueWorker]
}

// Wake は、入れた作成の処理役を起こす。
func (q *queueWakerLater) Wake() {
	if w := q.worker.Load(); w != nil {
		w.Wake()
	}
}

// notificationRelayLater は、知らせを送る処理役が取り次ぎ役へ notify を送るのに使う。知らせを送る処理役は作成の処理役より先に
// 作り、取り次ぎ役との接続はその後に作るので、作った後で client に入れる。入れる前は、つながっていないものとして
// usecase.ErrRelayOffline を返す。
type notificationRelayLater struct {
	client atomic.Pointer[relay.Client]
}

// Notify は、入れた取り次ぎ役との接続で notify を送る。
func (n *notificationRelayLater) Notify(
	ctx context.Context,
	p *pendingnotification.PendingNotification,
) (pendingnotification.Outcome, error) {
	if c := n.client.Load(); c != nil {
		return c.Notify(ctx, p)
	}

	return "", usecase.ErrRelayOffline
}

// deviceRelayLater は、スマホの記録が外したことを取り次ぎ役へ送るのに使う。取り次ぎ役との接続はスマホの記録を受け取って
// 作るので、作った後で client に入れる。入れる前は、つながっていないものとして usecase.ErrRelayOffline を返す。
type deviceRelayLater struct {
	client atomic.Pointer[relay.Client]
}

// RevokeDevice は、入れた取り次ぎ役との接続で revoke_device を送る。
func (d *deviceRelayLater) RevokeDevice(ctx context.Context, deviceID string) error {
	if c := d.client.Load(); c != nil {
		return c.RevokeDevice(ctx, deviceID)
	}

	return usecase.ErrRelayOffline
}
