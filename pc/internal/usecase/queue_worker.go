package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const (
	// usageLimitRetry は、上限が戻る時刻が答えに無いか今より後でないときに、もう一度試すまでの時間
	// （設計書の「作成の処理役が依頼を1本ずつ処理する」の6）。
	usageLimitRetry = time.Hour
	// progressInterval は、作成中の進み具合（最後の1行）を画面へ知らせる間隔の下限。文が続けて届いても知らせを詰めない。
	progressInterval = time.Second
)

var (
	// errClaimLost は、取り出そうとした間に、別の取り出しが勝ったか依頼が変わっていて、取り出さなかったこと。
	errClaimLost = errors.New("usecase: claim lost")
	// errToolCheck は、道具がそろっているかを確かめられなかったこと（学習者のシェルの初期化の失敗など）。
	errToolCheck = errors.New("usecase: check tools")
	// errRunEnded は、依頼の実行を終えて、その実行の ctx を止めたこと（続いている道具の作業を止めるため）。
	errRunEnded = errors.New("usecase: request run ended")
)

// 失敗の要約と中断の理由（一覧に出す1行と、ログの最後の行）。
const (
	summaryInterrupted  = "PCアプリが止まったため中断した"
	summaryShutdown     = "PCアプリを終了したため中断した"
	summaryDisconnected = "作成のAIとの接続が切れた"
	summaryLoginNeeded  = "作成のAIにログインが要る"
	// summaryModelUnavailable は、依頼のモデルに変えられなかったとき（設計書の「作成のAIのセッションで指示文を送る」の
	// model_unavailable。error_summary は「選んだモデルが使えません」）。
	summaryModelUnavailable = "選んだモデルが使えません"
	summaryNoKind           = "この種類の依頼はまだ作れない"
	summaryCanceled         = "取り消したため止めた"
	// summaryTTSNotReady は、声の道具が local-tts を使えないと答え、声を作れないまま作成の AI が終えたときの失敗の要約
	// （人が決めた（2026-12-12、#311）。文は作業役の案）
	summaryTTSNotReady = "声の仕組み（local-tts）を使えず、声を作れなかった。設定の「声」の画面で理由を確かめてから、もう一度試す"
	noticeMissingTools = "作成に要る道具が足りないため、作成を止めています。"
	noticeToolCheck    = "作成に要る道具を確かめられないため、作成を止めています。ターミナルを開き、シェルの設定に誤りが無いか確かめてください。"
	noticeWorkerFailed = "作成キューの記録を読み書きできませんでした。PCアプリを開き直してください。"
	noticeBackupFailed = "声の作り直しの前の動画に戻せませんでした。PCアプリを開き直してください。"
	// noticeInstructBackupFailed は、指示での手直しが完了せずに終わり、写しで戻せなかったときの知らせ
	noticeInstructBackupFailed = "手直しの前の動画に戻せませんでした。PCアプリを開き直してください。"
)

// QueueWorkerRecords は、QueueWorker が読み書きする記録。
type QueueWorkerRecords struct {
	Requests     RequestQueueRepository
	Videos       VideoRepository
	Projects     ProjectRepository
	Settings     AppSettingRepository
	QueueControl QueueControlRepository
	Logs         RequestLogRepository
	Fixes        VideoFixRepository
	// Params は、YouTube に上げる依頼の送信先の場所を、本体を送る前に記録するのに使う
	Params RequestParamsRepository
	// YouTubeUploads は、上げ終えた動画と、設定を変えた後の公開の設定を記録するのに使う
	YouTubeUploads YouTubeUploadRepository
	// YouTubeUpdateRequests は、取り消しより先に上げ終えた動画を非公開にする依頼を作るのに使う
	YouTubeUpdateRequests RequestEnqueueRepository
	// Reuploads は、限定公開に戻す依頼か題を変える依頼で YouTube に動画が無かったときに、上げ直す依頼を同じ run に足すのに使う
	Reuploads RunRequestCreator
	// Publications は、YouTube の説明文に入れる公開ページの住所（slug）を読むのに使う
	Publications PublicationRepository
	// Notifications は、スマホから頼んだ依頼が完了か失敗になったときに、取り次ぎ役へ送る知らせを同じトランザクションで置くのに使う
	Notifications RequestNotificationRepository
}

// QueueWorkerClients は、QueueWorker が呼ぶ外とのつなぎ。
// Decks・TTS・Files は、画面での手直しの反映で声を作り直し、動画のフォルダの写しを作って戻すのに使う。
type QueueWorkerClients struct {
	Agents   AgentSessionClient
	Commands CommandRunner
	Folders  FolderClient
	// Images は、作成を終えた後に、画面の画像の処理役に始まりと切り出し点の画面を撮るよう頼むのに使う。
	Images ImageWaker
	Decks  MotionDeckClient
	TTS    LocalTTSClient
	Files  VideoFileClient
	// YouTube と Credentials は YouTube に上げるのに、Voicevox は説明文の VOICEVOX の話者の表記を作るのに使う
	YouTube     YouTubeUploadClient
	Credentials YouTubeCredentialFinder
	Voicevox    VoicevoxClient
	// YouTubeUpdate は YouTube の設定を変えるのに使う（アクセスの鍵は YouTube の Refresh で得る）
	YouTubeUpdate YouTubeUpdateClient
	// Relay は公開ページの住所の取り次ぎ役の住所を読むのに、Publisher は YouTube に上げ終えた後に公開の処理を進めるよう
	// 公開の処理役に頼むのに使う
	Relay     PublicMapCredentials
	Publisher PublicationWaker
	// Notifier は、知らせを置いた後に、知らせを送る処理役に送るよう頼むのに使う
	Notifier NotificationWaker
}

// QueueWorker は、作成キューの待ちの依頼を1本ずつ取り出して作る処理役（設計書の「作成の処理役が依頼を1本ずつ処理する」）。
// アプリに1つだけ置く。取り出し・外への呼び出し・結果の保存を、3つに分けて行う。
type QueueWorker struct {
	records  QueueWorkerRecords
	clients  QueueWorkerClients
	tx       TxManager
	notifier Notifier
	now      func() time.Time
	after    func(d time.Duration) <-chan time.Time
	newKey   func() string
	wake     chan struct{}

	mu         sync.Mutex
	running    *runProgress
	limits     map[agentconnection.Agent]time.Time
	lastNotice string
}

// runProgress は、作成中の依頼の進み具合と、その実行を止める関数。メモリにだけ持つ。
type runProgress struct {
	requestID  request.ID
	stage      request.Stage
	lastLine   string
	notifiedAt time.Time
	// cancel は、依頼の実行の ctx を、理由を ErrRequestCanceled にして止める（Cancel）。
	cancel context.CancelCauseFunc
	// done は、依頼の実行の ctx が止まると閉じる（実行の終わりと取り消し）。
	done <-chan struct{}
	// toolKey と folder は、このセッションのアプリの道具の鍵と出力先。セッションを開く前は空。
	toolKey string
	folder  string
	// work は、このセッションでアプリの道具が中核で続けている作業。実行の終わりに締め切って、止まりきるまで待つ。
	work *AppToolWork
	// voice は、このセッションで声の道具が最後に TTS_NOT_READY を返したか。作り終えたときに立っていれば失敗にする。
	voice *AppToolVoice
}

// outcome は、1本の実行の結果。deckTitle は、作り終えたデッキの script.json の title（無ければ空）。
// outputs と title は、書き出しを終えたときの、書き出したファイルの絶対パスと動画の題（完了の知らせに使う）。
type outcome struct {
	kind       outcomeKind
	summary    string
	durationMs int64
	deckTitle  string
	resetAt    time.Time
	outputs    []string
	title      string
	// youtubeVideoID と contentRevision は、YouTube に上げ終えた動画の ID と、上げた MP4 の内容の版
	youtubeVideoID  youtubeupload.ID
	contentRevision int64
	// privacy は、YouTube の設定を変える依頼で、YouTube が返した変えた後の公開の設定。題だけを変えたときは空
	privacy youtubeupload.Privacy
	// retitled は、YouTube の設定を変える依頼で、題を変え終えたか
	retitled bool
	// reupload は、YouTube の設定を変える依頼で動画が無かったので、上げ直す依頼に切り替えるか
	reupload bool
	// narration は、ナレーションを作った声（声を作り直した反映の依頼）。nil なら動画の声を変えない
	narration *voice.Selection
}

type outcomeKind int

const (
	outcomeDone outcomeKind = iota
	outcomeFailed
	outcomePostponed
	outcomeCanceled
)

// NewQueueWorker は QueueWorker を作る。
func NewQueueWorker(
	records QueueWorkerRecords,
	clients QueueWorkerClients,
	tx TxManager,
	notifier Notifier,
) *QueueWorker {
	return &QueueWorker{
		records:  records,
		clients:  clients,
		tx:       tx,
		notifier: notifier,
		now:      time.Now,
		after:    time.After,
		newKey:   rand.Text,
		wake:     make(chan struct{}, 1),
		limits:   make(map[agentconnection.Agent]time.Time, len(agentconnection.Agents())),
	}
}

// Wake は処理役を起こす。もう起こしてあれば何もしない。
func (w *QueueWorker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run は、初めに起動の回復処理で前に止まったときの作成中の依頼を失敗にし、それから起こされるたびに取り出せる依頼を1本ずつ作る。
// 待ちが無ければ、Wake か上限が戻る時刻か ctx の停止まで待つ。回復処理ができなければ、依頼を取り出さずに戻る。
// ctx が止まったら新しい依頼を取り出さず、作成中の依頼を止めて失敗にし、音声のサーバーを止めてから戻る（終了の手順8）。
func (w *QueueWorker) Run(ctx context.Context) error {
	if err := w.failLeftRunning(ctx); err != nil {
		return fmt.Errorf("recover queue: %w", err)
	}

	w.restoreLeftBackups(ctx)

	for {
		w.drain(ctx)

		if ctx.Err() != nil {
			break
		}

		select {
		case <-ctx.Done():
		case <-w.wake:
		case <-w.limitTimer():
		}

		if ctx.Err() != nil {
			break
		}
	}

	if err := w.clients.Commands.StopVoiceServer(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("stop voice server: %w", err)
	}

	return nil
}

// Cancel は、取り消し中にした依頼 id を実行していれば、その実行の ctx を止める（設計書の「作成のAIに取り消しを送る」）。
// 作成の AI のつなぎは session/cancel を送り、10秒待ってから部品を止める。止まった後に、処理役が依頼を取り消し済みにする。
// 実行していなければ何もしない。取り出してから実行を終えるまで id を覚えているので、取り出しの確定と取り消しが前後しても漏れない。
func (w *QueueWorker) Cancel(id request.ID) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if p := w.running; p != nil && p.requestID == id {
		p.cancel(ErrRequestCanceled)
	}
}

// Progress は、作成中の依頼の段階と作成の AI の最後の1行と、いま利用の上限に当たっている作成の AI と戻る時刻を返す。
func (w *QueueWorker) Progress() QueueProgress {
	w.mu.Lock()
	defer w.mu.Unlock()

	out := QueueProgress{Limits: make(map[agentconnection.Agent]time.Time, len(w.limits))}

	if p := w.running; p != nil {
		out.RequestID = p.requestID
		out.Stage = p.stage
		out.LastLine = p.lastLine
	}

	now := w.now()

	for a, reset := range w.limits {
		if now.Before(reset) {
			out.Limits[a] = reset
		}
	}

	return out
}

// AppToolSession は、作成中の依頼のセッションに渡したアプリの道具の鍵と出力先を返す。作成中でなければゼロの値を返す。
func (w *QueueWorker) AppToolSession() AppToolSession {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.running == nil || w.running.toolKey == "" {
		return AppToolSession{}
	}

	return AppToolSession{
		RequestID: w.running.requestID, Key: w.running.toolKey, Folder: w.running.folder, Done: w.running.done,
		Work: w.running.work, Voice: w.running.voice,
	}
}

// failLeftRunning は、起動の回復処理（回復「作成中の依頼の実行中に、PCアプリかOSが止まった」・
// 回復「取り消し中の依頼の停止を待つ間に、PCアプリが止まった」）を行う。Run の初めに1回だけ行う。
// 作成中の依頼を失敗にしてログに中断の理由を書き、取り消し中の依頼を取り消し済みにして作成中の動画の行を消し、実行枠を空ける。
// 確定の後に、取り消し済みにした依頼の作りかけのフォルダを消す。
func (w *QueueWorker) failLeftRunning(ctx context.Context) error {
	var (
		failed   []failedLeft
		canceled []canceledLeft
	)

	err := w.tx.Do(ctx, func(ctx context.Context) error {
		now := w.now()

		left, err := w.failInterrupted(ctx, now)
		if err != nil {
			return err
		}

		failed = left

		canceled, err = w.cancelLeftCanceling(ctx, now)
		if err != nil {
			return err
		}

		return w.releaseHeldSlot(ctx, now)
	})
	if err != nil {
		return err
	}

	// 失敗にした依頼は、作成の処理役の失敗（finish）と同じく、帯の「失敗」を付けるために map_changed も出す
	// （common.md の TR003）
	for _, f := range failed {
		w.notifier.QueueChanged(ctx, f.requestID)
		w.notifier.MapChanged(ctx, f.projectID)
	}

	for _, c := range canceled {
		w.notifier.QueueChanged(ctx, c.requestID)
		w.notifier.MapChanged(ctx, c.projectID)
		removeLeftFolder(ctx, w.clients.Folders, c.folder)
	}

	w.sendNotification(slices.ContainsFunc(failed, func(f failedLeft) bool { return f.notified }))

	return nil
}

// failedLeft は、起動の回復処理で失敗にした依頼と、その依頼のプロジェクト。notified は、スマホへの知らせを置いたか。
type failedLeft struct {
	requestID string
	projectID string
	notified  bool
}

// canceledLeft は、起動の回復処理で取り消し済みにした依頼と、確定の後に消す作りかけのフォルダ。
type canceledLeft struct {
	requestID string
	projectID string
	folder    string
}

// cancelLeftCanceling は、取り消し中のまま残った依頼を取り消し済みにし、作成中の動画の行を消す。
func (w *QueueWorker) cancelLeftCanceling(ctx context.Context, now time.Time) ([]canceledLeft, error) {
	left, err := w.records.Requests.ListByState(ctx, request.StateCanceling)
	if err != nil {
		return nil, fmt.Errorf("list canceling requests: %w", err)
	}

	out := make([]canceledLeft, 0, len(left))

	for _, r := range left {
		folder, err := w.finishCancel(ctx, r, now)
		if err != nil {
			return nil, err
		}

		if err = w.records.Requests.UpdateState(ctx, r); err != nil {
			return nil, fmt.Errorf("cancel left request: %w", err)
		}

		out = append(out, canceledLeft{requestID: r.ID().String(), projectID: r.ProjectID().String(), folder: folder})
	}

	return out, nil
}

// drain は、取り出せる依頼が無くなるか ctx が止まるまで、1本ずつ作る。道具を確かめられないか記録を読み書きできなければ、
// 画面に知らせて待つ。知らせの文は学習者向けにし、誤りの中身は知らせの cause でログにだけ残す。
func (w *QueueWorker) drain(ctx context.Context) {
	for ctx.Err() == nil {
		more, err := w.runOnce(ctx)
		if err != nil {
			message := noticeWorkerFailed
			if errors.Is(err, errToolCheck) {
				message = noticeToolCheck
			}

			w.notifier.Notice(ctx, message, err)

			return
		}

		if !more {
			return
		}
	}
}

// runOnce は、取り出せる依頼があれば1本を取り出して作り、作ったかを返す。
func (w *QueueWorker) runOnce(ctx context.Context) (bool, error) {
	qc, err := w.records.QueueControl.Find(ctx)
	if err != nil {
		return false, fmt.Errorf("find queue control: %w", err)
	}

	if !qc.CanClaim() {
		return false, nil
	}

	waiting, err := w.records.Requests.ListByState(ctx, request.StateWaiting)
	if err != nil {
		return false, fmt.Errorf("list waiting requests: %w", err)
	}

	picked := w.pick(waiting)
	if picked == nil {
		return false, nil
	}

	if ok, readyErr := w.toolsReady(ctx); !ok || readyErr != nil {
		return false, readyErr
	}

	settings, err := w.records.Settings.List(ctx)
	if err != nil {
		return false, fmt.Errorf("list settings: %w", err)
	}

	// 取り出しを確定する前に、実行を止める関数を覚えておく。確定した直後に取り消されても、Cancel がこの実行を止められるように
	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	w.mu.Lock()
	w.running = &runProgress{
		requestID: picked.ID(), stage: picked.FirstStage(), cancel: cancel, done: runCtx.Done(), work: &AppToolWork{},
		voice: &AppToolVoice{},
	}
	w.mu.Unlock()

	r, err := w.claim(
		ctx,
		picked.ID(),
		appsetting.AutoAdvanceQueue(findSetting(settings, appsetting.KeyAutoAdvanceQueue)),
	)
	if err != nil {
		w.mu.Lock()
		w.running = nil
		w.mu.Unlock()

		if errors.Is(err, errClaimLost) {
			return false, nil
		}

		return false, err
	}

	w.notifier.QueueChanged(ctx, r.ID().String())
	w.execute(ctx, runCtx, r)

	return true, nil
}

// pick は、待ちの依頼を並びの順に見て、最初に実行できるものを返す（設計書の「作成の処理役が依頼を1本ずつ処理する」の3）。
// 作成の AI が要る依頼は、その AI とつながっていて上限に当たっていないときだけ選び、ほかの AI へは移さない。
func (w *QueueWorker) pick(waiting []*request.Request) *request.Request {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.now()

	for _, r := range waiting {
		if !r.NeedsAgent() {
			return r
		}

		a := agentconnection.Agent(r.Agent())
		if reset, ok := w.limits[a]; ok && now.Before(reset) {
			continue
		}

		if w.clients.Agents.Connected(a) {
			return r
		}
	}

	return nil
}

// toolsReady は、このPCに要る道具がそろっているかを確かめる。足りなければ画面に足りない道具と入れ方を知らせる。
// 同じ知らせは続けて送らない。
func (w *QueueWorker) toolsReady(ctx context.Context) (bool, error) {
	missing, err := w.clients.Commands.MissingTools(ctx)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errToolCheck, err)
	}

	message := ""
	if len(missing) > 0 {
		message = noticeMissingTools + strings.Join(missing, " ")
	}

	w.mu.Lock()
	changed := message != w.lastNotice
	w.lastNotice = message
	w.mu.Unlock()

	if message != "" && changed {
		w.notifier.Notice(ctx, message, nil)
	}

	return message == "", nil
}

// failInterrupted は、作成中のまま残った依頼を失敗にし、ログに中断の理由を書いて、その ID とプロジェクトを返す。
func (w *QueueWorker) failInterrupted(ctx context.Context, now time.Time) ([]failedLeft, error) {
	running, err := w.records.Requests.ListByState(ctx, request.StateRunning)
	if err != nil {
		return nil, fmt.Errorf("list running requests: %w", err)
	}

	out := make([]failedLeft, 0, len(running))

	for _, r := range running {
		if err = r.Fail(summaryInterrupted, now); err != nil {
			return nil, err
		}

		notified, err := w.saveFinished(ctx, r, now)
		if err != nil {
			return nil, fmt.Errorf("fail interrupted request: %w", err)
		}

		if err = w.appendLog(ctx, r.ID(), requestlog.LevelError, summaryInterrupted); err != nil {
			return nil, err
		}

		out = append(out, failedLeft{requestID: r.ID().String(), projectID: r.ProjectID().String(), notified: notified})
	}

	return out, nil
}

// releaseHeldSlot は、実行枠が埋まったままなら空ける。
func (w *QueueWorker) releaseHeldSlot(ctx context.Context, now time.Time) error {
	qc, err := w.records.QueueControl.Find(ctx)
	if err != nil {
		return fmt.Errorf("find queue control: %w", err)
	}

	held := qc.RunningRequestID()
	if held == "" {
		return nil
	}

	if err = qc.Release(now); err != nil {
		return err
	}

	if err = w.records.QueueControl.Release(ctx, qc, held); err != nil {
		return fmt.Errorf("release slot: %w", err)
	}

	return nil
}

// claim は、1つのトランザクションで、実行枠を依頼で埋めて依頼を作成中にする（設計書の「作成の処理役が依頼を1本ずつ処理する」の4）。
// 同時に別の取り出しが勝ったか、依頼が変わっていたら、何もせずに errClaimLost を返す。
func (w *QueueWorker) claim(ctx context.Context, id request.ID, autoAdvance bool) (*request.Request, error) {
	var claimed *request.Request

	err := w.tx.Do(ctx, func(ctx context.Context) error {
		r, err := w.records.Requests.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find request: %w", err)
		}

		qc, err := w.records.QueueControl.Find(ctx)
		if err != nil {
			return fmt.Errorf("find queue control: %w", err)
		}

		now := w.now()
		if err := r.Start(now); err != nil {
			return err
		}

		if err := qc.Claim(r.ID(), autoAdvance, now); err != nil {
			return err
		}

		if err := w.records.Requests.UpdateState(ctx, r); err != nil {
			return fmt.Errorf("start request: %w", err)
		}

		if err := w.records.QueueControl.Claim(ctx, qc); err != nil {
			return fmt.Errorf("claim slot: %w", err)
		}

		claimed = r

		return nil
	})

	switch {
	case errors.Is(err, queuecontrol.ErrSlotTaken), errors.Is(err, request.ErrInvalidTransition),
		errors.Is(err, ErrRevisionConflict), errors.Is(err, request.ErrNotFound):
		return nil, errClaimLost
	case err != nil:
		return nil, err
	}

	return claimed, nil
}

// execute は、取り出した依頼を種類に応じて runCtx で実行し、結果を保存する。保存は ctx が止まっていても行う。
// runCtx は ctx から作った依頼の実行の ctx で、取り消しで止まる。
func (w *QueueWorker) execute(ctx, runCtx context.Context, r *request.Request) {
	var o outcome

	switch r.Kind() {
	case request.KindRootCreate, request.KindDeriveCreate:
		o = w.runAgent(runCtx, ctx.Done(), r)
	case request.KindExport:
		o = w.runExport(runCtx, r)
	case request.KindYouTubeUpload:
		o = w.runYouTubeUpload(runCtx, r)
	case request.KindYouTubeUpdate:
		o = w.runYouTubeUpdate(runCtx, r)
	case request.KindApplyFix:
		o = w.runApplyFix(runCtx, r)
	case request.KindInstructFix:
		o = w.runInstructFix(runCtx, ctx.Done(), r)
	default:
		o = failed(summaryNoKind)
	}

	// 写しで戻すか作りかけのフォルダを消す前に、作成の AI が始めた道具の作業を止めて、止まりきるまで待つ
	w.endToolSession(r.ID())

	saveCtx := context.WithoutCancel(ctx)
	if err := w.finish(saveCtx, r, o); err != nil {
		w.notifier.Notice(saveCtx, noticeWorkerFailed, err)
	}

	w.mu.Lock()
	w.running = nil
	w.mu.Unlock()

	if ctx.Err() == nil {
		w.stopIdleVoiceServer(saveCtx, r)
	}
}

// endToolSession は、依頼 id のアプリの道具のセッションを閉じる。鍵を捨てて新しい呼出しを断り、実行の ctx を止めて
// 道具が中核で続けている作業（voice_speak・deck_voice）を止め、それらが止まりきるまで待つ。
func (w *QueueWorker) endToolSession(id request.ID) {
	w.mu.Lock()

	p := w.running
	if p == nil || p.requestID != id {
		w.mu.Unlock()

		return
	}

	p.toolKey = ""
	cancel, work := p.cancel, p.work
	w.mu.Unlock()

	cancel(errRunEnded)
	work.Close()
}

// runAgent は、作成の AI のセッションで指示文を送り、作り終えたら出力先のフォルダを確かめる
// （設計書の「作成のAIのセッションで指示文を送る」）。
func (w *QueueWorker) runAgent(ctx context.Context, shutdown <-chan struct{}, r *request.Request) outcome {
	p, err := w.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return failed(fmt.Sprintf("プロジェクトを読めない: %v", err))
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return failed(fmt.Sprintf("動画を読めない: %v", err))
	}

	if err = w.clients.Folders.CheckWritable(ctx, p.FolderPath()); err != nil {
		return failed("作業の場所が無いか書き込めない: " + osReason(err))
	}

	folder := filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName()))

	// 作りかけのフォルダは失敗の後も残すので、作る前に中身を消す（設計書の「作成の処理役が依頼を1本ずつ処理する」の9）
	if err = w.clients.Folders.RemoveAll(ctx, folder); err != nil {
		return failed("前の作りかけのフォルダを消せない: " + osReason(err))
	}

	o := w.promptAgent(ctx, shutdown, r, agentWork{cwd: p.FolderPath(), folder: folder, voice: p.Voice()})

	switch o.kind {
	case outcomePostponed:
		// 上限で待ちに戻すときは、作りかけのフォルダを消して、次は初めから作る。消す前に、作成の AI が始めた道具の作業を
		// 止めて止まりきるまで待つ（消した後に書き戻さないように。execute がもう一度呼んでもすぐ戻る）
		w.endToolSession(r.ID())

		if rmErr := w.clients.Folders.RemoveAll(ctx, folder); rmErr != nil {
			return failed("作りかけのフォルダを消せない: " + osReason(rmErr))
		}

		return o

	case outcomeFailed, outcomeCanceled:
		return o
	case outcomeDone:
	}

	got, err := w.clients.Commands.InspectVideo(ctx, folder)
	if err != nil {
		return failed("出力先のフォルダに動画がそろっていない: " + err.Error())
	}

	return outcome{kind: outcomeDone, durationMs: got.DurationMs, deckTitle: got.Title}
}

// agentWork は、作成の AI のセッションの作業の場所（cwd）と出力先のフォルダと、使う声。
type agentWork struct {
	cwd    string
	folder string
	voice  string
}

// promptAgent は、依頼の作成の AI の新しいセッションを work.cwd で開いて指示文を送り、作成の AI が作り終えたか
// （end_turn で止まったか）までを結果にする。出力先のフォルダの中身は確かめない（呼び手が確かめる）。
// 作り終えたら kind が outcomeDone の結果を返す。上限に当たったら待ちに戻す結果を返す。
func (w *QueueWorker) promptAgent(
	ctx context.Context,
	shutdown <-chan struct{},
	r *request.Request,
	work agentWork,
) outcome {
	// アプリの道具の鍵は依頼ごとに作り、作成中の間だけ持つ（設計書の「作成のAIにアプリの道具を提供する」）
	key := w.newKey()

	w.mu.Lock()
	if w.running != nil && w.running.requestID == r.ID() {
		w.running.toolKey = key
		w.running.folder = work.folder
	}
	w.mu.Unlock()

	res, err := w.clients.Agents.Prompt(ctx, AgentPrompt{
		Agent:        agentconnection.Agent(r.Agent()),
		Cwd:          work.cwd,
		OutputFolder: work.folder,
		Text:         r.Prompt(work.folder, work.voice),
		Model:        r.Model(),
		Shutdown:     shutdown,
		RequestID:    r.ID().String(),
		ToolKey:      key,
	}, func(u AgentUpdate) { w.recordUpdate(ctx, r.ID(), u) })

	if ctx.Err() != nil {
		if errors.Is(context.Cause(ctx), ErrRequestCanceled) {
			return outcome{kind: outcomeCanceled, summary: summaryCanceled}
		}

		return failed(summaryShutdown)
	}

	if err != nil {
		return w.sessionFailed(err)
	}

	if res.Rejected != "" {
		// Codex は断った後のターンを取り消しの終わり方で終えるが、取り消しではなく失敗にする（#8 の試し）
		return failed("許可しない操作を求めたため止めた: " + res.Rejected)
	}

	if res.StopReason != "end_turn" {
		return failed("作成のAIが作り終えずに止まった: " + res.StopReason)
	}

	// 声の道具が local-tts を使えないと答え、その後に声を作れないまま作り終えたら、声の無い動画を完了にしない
	if w.voiceUnready(r.ID()) {
		return failed(summaryTTSNotReady)
	}

	return outcome{kind: outcomeDone}
}

// voiceUnready は、依頼 id の実行中のセッションで、声の道具が最後に TTS_NOT_READY を返したかを返す。
func (w *QueueWorker) voiceUnready(id request.ID) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.running != nil && w.running.requestID == id && w.running.voice.Unready()
}

// sessionFailed は、セッションが答えを返せなかったときの結果を決める。上限なら待ちに戻す（作りかけの片付けは呼び手が行う）。
func (w *QueueWorker) sessionFailed(err error) outcome {
	se, ok := errors.AsType[*agentconnection.SessionError](err)
	if !ok {
		return failed("作成のAIに指示文を送れない: " + err.Error())
	}

	switch se.Failure {
	case agentconnection.FailureUsageLimited:
		// 戻る時刻が無いか今より後でなければ（時計のずれや古い文）、すぐ取り出し直さないよう1時間後にする
		reset := se.ResetAt
		if now := w.now(); !reset.After(now) {
			reset = now.Add(usageLimitRetry)
		}

		return outcome{kind: outcomePostponed, resetAt: reset}

	case agentconnection.FailureLoginRequired:
		return failed(summaryLoginNeeded)
	case agentconnection.FailureDisconnected:
		return failed(summaryDisconnected)
	case agentconnection.FailureModelUnavailable:
		// 黙って別のモデルで作らない（設計書の判断「作成のAIのモデルは依頼ごとに選び…」）
		return failed(summaryModelUnavailable)
	case agentconnection.FailureRPCError:
		return failed("作成のAIがエラーを返した: " + se.Error())
	}

	return failed(se.Error())
}

// recordUpdate は、セッションの進み具合を、ログに書き、作成中の段階と最後の1行に写す。
// 段階が変わったときと、前の知らせから progressInterval 過ぎたときだけ画面へ知らせる。
func (w *QueueWorker) recordUpdate(ctx context.Context, id request.ID, u AgentUpdate) {
	//nolint:errcheck // 進み具合の1行で、書けずに落ちても依頼の結果は変わらないので、作成を続ける
	_ = w.appendLog(context.WithoutCancel(ctx), id, requestlog.LevelInfo, string(u.Kind)+": "+u.Text)

	now := w.now()

	w.mu.Lock()

	p := w.running
	if p == nil || p.requestID != id {
		w.mu.Unlock()

		return
	}

	stageChanged := false

	switch u.Kind {
	case AgentUpdateMessage:
		if line := strings.TrimSpace(u.Text); line != "" {
			p.lastLine = line
		}

	case AgentUpdateTool:
		if s := request.StageForTool(u.Text); s != p.stage {
			p.stage = s
			stageChanged = true
		}

	case AgentUpdatePermission:
	}

	notify := stageChanged || now.Sub(p.notifiedAt) >= progressInterval
	if notify {
		p.notifiedAt = now
	}

	w.mu.Unlock()

	if notify {
		w.notifier.QueueChanged(ctx, id.String())
	}
}

// finish は、1つのトランザクションで、結果と依頼の状態を保存し、実行枠を空ける（設計書の「作成の処理役が依頼を1本ずつ処理する」の8・9と6）。
// 実行の間に取り消し中になっていたら、結果にかかわらず取り消し済みにし（遷移「canceling → canceled（実行が止まった）」。
// 設計書の確認「取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない」）、
// 作成中の動画の行を消して、確定の後に作りかけのフォルダを消す。
func (w *QueueWorker) finish(ctx context.Context, claimed *request.Request, o outcome) error {
	var (
		projectID     string
		folder        string
		restoreFailed bool
		notified      bool
	)

	err := w.tx.Do(ctx, func(ctx context.Context) error {
		r, err := w.records.Requests.FindByID(ctx, claimed.ID())
		if err != nil {
			return fmt.Errorf("find request: %w", err)
		}

		now := w.now()

		o, folder, err = w.settleOrCancel(ctx, r, o, now)
		if err != nil {
			return err
		}

		// 写しを作る依頼が完了しなかったら、状態を確定する前に写しで戻す。確定した後だと、戻すまでの間に画面の保存が通るため
		restoreFailed = w.restoreUnsettledBackup(ctx, r, o.kind)

		if notified, err = w.saveFinished(ctx, r, now); err != nil {
			return fmt.Errorf("save request state: %w", err)
		}

		qc, err := w.records.QueueControl.Find(ctx)
		if err != nil {
			return fmt.Errorf("find queue control: %w", err)
		}

		if err := qc.Release(now); err != nil {
			return err
		}

		if err := w.records.QueueControl.Release(ctx, qc, r.ID()); err != nil {
			return fmt.Errorf("release slot: %w", err)
		}

		projectID = r.ProjectID().String()

		return nil
	})
	if err != nil {
		return err
	}

	w.notifier.QueueChanged(ctx, claimed.ID().String())
	w.removeSettledBackup(ctx, claimed, o.kind)

	w.sendNotification(notified)

	if restoreFailed {
		// 写しが残る間は画面の保存を断るので、抜ける道（開き直すと起動の回復が戻す）を知らせる
		w.notifier.Notice(ctx, backupFailedNotice(claimed), nil)
	}

	switch o.kind {
	case outcomeDone, outcomeFailed:
		// 失敗も、マップの帯に「失敗」を付けるので知らせる（設計書の「作成の処理役が依頼を1本ずつ処理する」の結果）
		w.notifier.MapChanged(ctx, projectID)
		w.noticeExported(ctx, claimed, o)
		w.wantImages(claimed, o, projectID)
		w.advancePublication(claimed, o)

	case outcomeCanceled:
		w.notifier.MapChanged(ctx, projectID)
		removeLeftFolder(ctx, w.clients.Folders, folder)
	case outcomePostponed:
		w.mu.Lock()
		w.limits[agentconnection.Agent(claimed.Agent())] = o.resetAt
		w.mu.Unlock()
	}

	return nil
}

// saveFinished は、依頼の状態を保存し、スマホから頼んだ依頼が完了か失敗になったら、同じトランザクションで知らせを置く。
// 結果（動画の題など）を書いた後に呼ぶので、派生で作成の AI が付けた題が知らせに入る。知らせを置いたかを返す。
func (w *QueueWorker) saveFinished(ctx context.Context, r *request.Request, now time.Time) (bool, error) {
	if err := w.records.Requests.UpdateState(ctx, r); err != nil {
		return false, err
	}

	return w.placeNotification(ctx, r, now)
}

// sendNotification は、知らせを置いたら（notified）、確定の後に、知らせを送る処理役に送るよう頼む。
func (w *QueueWorker) sendNotification(notified bool) {
	if notified {
		w.clients.Notifier.SendPending()
	}
}

// placeNotification は、スマホから頼んだ依頼が完了か失敗になったら、取り次ぎ役へ送る知らせを置き、置いたかを返す（設計書の
// 「完了と失敗をスマホに知らせる」）。状態を変えるのと同じトランザクションで呼ぶ。PC から頼んだ依頼と、完了でも失敗でもない
// 依頼（取り消し・利用の上限で待ちに戻した）では置かない。記録を読み書きできなければ誤りを返す。
func (w *QueueWorker) placeNotification(ctx context.Context, r *request.Request, now time.Time) (bool, error) {
	if r.State() != request.StateDone && r.State() != request.StateFailed {
		return false, nil
	}

	target, err := w.records.Notifications.FindNotificationTarget(ctx, r.ID())
	if err != nil {
		return false, fmt.Errorf("find notification target: %w", err)
	}

	if target.DeviceID == "" {
		return false, nil
	}

	// 状態とスマホの ID は上で確かめたので作れる。題は長ければ切るので、題で断ることもない
	n, err := pendingnotification.New(r.ID(), target.DeviceID, r.State(), target.Title, now)
	if err != nil {
		return false, err
	}

	if err := w.records.Notifications.Add(ctx, n); err != nil {
		return false, fmt.Errorf("add pending notification: %w", err)
	}

	return true, nil
}

// wantImages は、動画の中身を作り終えたら（書き出しと YouTube の2種類のほか）、すぐに始まりと切り出し点の画面を撮るよう画面の画像の処理役に頼む
// （人が決めた（2026-12-08、PR #221 の質問で答えた））。撮るのは確定と知らせの後で、撮れなくても動画は完了のままにする。
func (w *QueueWorker) wantImages(claimed *request.Request, o outcome, projectID string) {
	switch claimed.Kind() {
	case request.KindExport, request.KindYouTubeUpload, request.KindYouTubeUpdate:
		return
	case request.KindRootCreate, request.KindDeriveCreate, request.KindApplyFix, request.KindInstructFix:
	}

	if o.kind == outcomeDone {
		w.clients.Images.WantImages(projectID)
	}
}

// settle は、結果に応じて依頼（と完了なら動画）を次の状態にし、ログを書く。
func (w *QueueWorker) settle(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	switch o.kind {
	case outcomeDone:
		switch r.Kind() {
		case request.KindExport:
			return w.settleExport(ctx, r, o, now)
		case request.KindYouTubeUpload:
			return w.settleYouTubeUpload(ctx, r, o, now)
		case request.KindYouTubeUpdate:
			return w.settleYouTubeUpdate(ctx, r, o, now)
		case request.KindApplyFix, request.KindInstructFix:
			return w.settleFixed(ctx, r, o, now)
		case request.KindRootCreate, request.KindDeriveCreate:
		}

		return w.settleCreated(ctx, r, o, now)

	case outcomePostponed:
		if err := r.Postpone(); err != nil {
			return err
		}

		return w.appendLog(ctx, r.ID(), requestlog.LevelWarn,
			"作成のAIが利用の上限に当たったため待ちに戻した。戻る時刻: "+o.resetAt.Format(time.RFC3339))

	case outcomeFailed, outcomeCanceled:
	}

	if err := r.Fail(o.summary, now); err != nil {
		return err
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelError, o.summary)
}

// settleCreated は、元の動画か派生の作成を終えた依頼を完了にし、動画を完了にする。作った声も動画に記録する。
func (w *QueueWorker) settleCreated(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return fmt.Errorf("find video: %w", err)
	}

	// 派生は、学習者がまだ題を変えていなければ、作成の AI がデッキに書いた題にする（設計書の「用語と時刻から派生の作成を頼む」の4）
	v.AdoptDeckTitle(o.deckTitle)

	// 作った声（設計書の遷移「running → done」の videos.voice）。作成の AI は deck_voice でプロジェクトの声を使うので、
	// 完了にする時のプロジェクトの声を記録する
	sel, err := w.projectVoice(ctx, r.ProjectID())
	if err != nil {
		return err
	}

	v.NarrateWith(sel)

	if err := v.MarkReady(o.durationMs, now); err != nil {
		return err
	}

	if err := w.records.Videos.MarkReady(ctx, v); err != nil {
		return fmt.Errorf("mark video ready: %w", err)
	}

	if err := r.Complete(now); err != nil {
		return err
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelInfo, "完了した")
}

// projectVoice は、プロジェクトの声の参照と VOICEVOX ENGINE の場所から、ナレーションを作る声を決める（deck_voice と同じ）。
func (w *QueueWorker) projectVoice(ctx context.Context, projectID project.ID) (voice.Selection, error) {
	p, err := w.records.Projects.FindByID(ctx, projectID)
	if err != nil {
		return voice.Selection{}, fmt.Errorf("find project: %w", err)
	}

	settings, err := w.records.Settings.List(ctx)
	if err != nil {
		return voice.Selection{}, fmt.Errorf("list app settings: %w", err)
	}

	return voice.FromSettings(p.Voice(), findSetting(settings, appsetting.KeyVoicevoxURL)), nil
}

// settleOrCancel は、取り消し中なら結果にかかわらず取り消し済みにして、取り消しの結果と作りかけのフォルダを返す。
// 取り消し中でなければ、結果に応じて次の状態にし（settle）、結果をそのまま返す。
func (w *QueueWorker) settleOrCancel(
	ctx context.Context,
	r *request.Request,
	o outcome,
	now time.Time,
) (outcome, string, error) {
	if r.State() != request.StateCanceling {
		return o, "", w.settle(ctx, r, o, now)
	}

	// 取り消しより先に YouTube に上げ終えていたら、取り消しを優先しつつ、上がった動画は記録して非公開にする依頼を入れる（公開の設計の
	// 「YouTubeに動画を上げる」の canceling → canceled の success）
	if err := w.recordYouTubeUpload(ctx, r, o, now); err != nil {
		return o, "", err
	}

	if err := w.hideCanceledUpload(ctx, r, o, now); err != nil {
		return o, "", err
	}

	// 取り消しより先に YouTube の設定を変え終えていたら、記録も変える（YouTube と記録が食い違わないように）
	if err := w.recordYouTubeChange(ctx, r, o, now); err != nil {
		return o, "", err
	}

	folder, err := w.finishCancel(ctx, r, now)

	return outcome{kind: outcomeCanceled}, folder, err
}

// finishCancel は、取り消し中の依頼を取り消し済みにし、作成中の動画の行を消してログを書き、作りかけのフォルダの絶対パスを返す
// （遷移「canceling → canceled（実行が止まった）」の後始末）。状態は呼び手が保存する。
func (w *QueueWorker) finishCancel(ctx context.Context, r *request.Request, now time.Time) (string, error) {
	if err := r.FinishCancel(now); err != nil {
		return "", err
	}

	folder, err := discardMakingVideo(ctx, w.records.Projects, w.records.Videos, r)
	if err != nil {
		return "", err
	}

	if err = w.appendLog(ctx, r.ID(), requestlog.LevelInfo, "取り消した"); err != nil {
		return "", err
	}

	return folder, nil
}

// advancePublication は、YouTube に上げる依頼か設定を変える依頼が完了したら、run の依頼が全て完了したかを公開の処理役に見てもらう
// （公開の設計の「公開する・反映する・公開をやめる」の4）。
func (w *QueueWorker) advancePublication(r *request.Request, o outcome) {
	if o.kind == outcomeDone && (r.Kind() == request.KindYouTubeUpload || r.Kind() == request.KindYouTubeUpdate) {
		w.clients.Publisher.Advance()
	}
}

// stopIdleVoiceServer は、作成の AI の作成か画面での手直しの反映が終わったときに、待ちと実行中の依頼が無ければ音声のサーバーを止める
// （設計書の「作成の処理役が依頼を1本ずつ処理する」の10）。止められなければ、その依頼のログに残す。
func (w *QueueWorker) stopIdleVoiceServer(ctx context.Context, r *request.Request) {
	if !r.RemakesVoice() {
		return
	}

	n, err := w.records.Requests.CountActive(ctx)
	if err != nil || n > 0 {
		return
	}

	if err := w.clients.Commands.StopVoiceServer(ctx); err != nil {
		//nolint:errcheck // 片付けの記録なので、書けなくても依頼の結果は変わらない
		_ = w.appendLog(ctx, r.ID(), requestlog.LevelWarn, "音声のサーバーを止められない: "+err.Error())
	}
}

// limitTimer は、いちばん早く戻る上限の時刻に届くチャネルを返す。上限が無ければ届かないチャネル（nil）を返す。
func (w *QueueWorker) limitTimer() <-chan time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.now()

	var next time.Time

	for a, reset := range w.limits {
		if !now.Before(reset) {
			delete(w.limits, a)

			continue
		}

		if next.IsZero() || reset.Before(next) {
			next = reset
		}
	}

	if next.IsZero() {
		return nil
	}

	return w.after(next.Sub(now))
}

func (w *QueueWorker) appendLog(ctx context.Context, id request.ID, level requestlog.Level, message string) error {
	l, err := requestlog.New(id, level, message, w.now())
	if err != nil {
		return err
	}

	if err := w.records.Logs.Append(ctx, l); err != nil {
		return fmt.Errorf("append request log: %w", err)
	}

	return nil
}

func failed(summary string) outcome {
	return outcome{kind: outcomeFailed, summary: summary}
}
