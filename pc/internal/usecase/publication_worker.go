package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const (
	// publishRetryFirst と publishRetryMax は、公開の情報を置けなかったときに送り直す間隔の始まりと上限
	// （公開の設計の回復「公開の情報を置く答えが届かなかった」の「1秒から始めて2倍ずつ、最大60秒」）。
	publishRetryFirst = time.Second
	publishRetryMax   = time.Minute
	// publishRetryFactor は、続けて置けなかったときに間隔を何倍にするか
	publishRetryFactor = 2
)

// PublicationWorkerRecords は、PublicationWorker が読み書きする記録。
type PublicationWorkerRecords struct {
	Publications PublicationRepository
	Requests     PublishRequestRepository
	Projects     ProjectRepository
	Videos       VideoRepository
	Uploads      YouTubeUploadRepository
	// Hides は、反映で外れた動画と上げ直した動画の前のアップロードを非公開にする依頼を入れるのに使う
	Hides RequestEnqueueRepository
	// FolderDeletions と Folders は、削除中のプロジェクトの動画を非公開にし終えたときに、行を消してフォルダを消すのに使う
	FolderDeletions FolderDeletionRepository
	Folders         FolderClient
	// RequestStates は、削除中のプロジェクトの行を消す前に、進行中の依頼が無いかを見るのに使う
	RequestStates RequestStateRepository
}

// PublicationWorker は、準備中か反映中の公開の処理を、run の依頼が全て完了した後に進める処理役（公開の設計の
// 「公開する・反映する・公開をやめる」の4）。画像と公開の情報を取り次ぎ役に置き、置けたら公開中にする。公開をやめている公開は、
// 公開の情報を消し、非公開にする依頼が全て完了したら公開していないにする（同じ6）。アプリに1つだけ置く。
// 起動したときと、頼まれたとき（Advance）に、全ての準備中・反映中・公開をやめている公開を見る（回復「公開の処理で、run_idの依頼が全てdoneに
// なった後、画像や…」）。置けなければ、1秒から2倍ずつ、最大60秒の間隔で送り直す。
type PublicationWorker struct {
	records  PublicationWorkerRecords
	clients  PublicMapClients
	tx       TxManager
	notifier PublicationNotifier
	queue    QueueWaker
	now      func() time.Time
	after    func(d time.Duration) <-chan time.Time
	wake     chan struct{}

	// noticed は、プロジェクトごとに、置けたときから後に知らせた文。同じ文を送り直しのたびに知らせないために持つ
	mu      sync.Mutex
	noticed map[project.ID][]string
}

var _ PublicationWaker = (*PublicationWorker)(nil)

// NewPublicationWorker は PublicationWorker を作る。
func NewPublicationWorker(
	records PublicationWorkerRecords,
	clients PublicMapClients,
	tx TxManager,
	notifier PublicationNotifier,
	queue QueueWaker,
) *PublicationWorker {
	return &PublicationWorker{
		records:  records,
		clients:  clients,
		tx:       tx,
		notifier: notifier,
		queue:    queue,
		now:      time.Now,
		after:    time.After,
		wake:     make(chan struct{}, 1),
		noticed:  map[project.ID][]string{},
	}
}

// failedNotice は、公開の情報を置けなかったときに学習者に知らせる文（公開の設計の回復「公開の処理で、run_idの依頼が全てdoneに
// なった後、画像や…」の「取り次ぎ役につながったら続けます」）。
func failedNotice(name string) string {
	return fmt.Sprintf("「%s」の公開の情報を取り次ぎ役に置けませんでした。取り次ぎ役につながったら続けます。", name)
}

// deleteFailedNotice は、公開をやめるときに取り次ぎ役の公開の情報を消せなかったときに学習者に知らせる文（公開の設計の回復
// 「…stoppingで公開の情報の削除の答えが届かなかった」の「取り次ぎ役につながったら続けます」。文は人が決めた（2026-12-09、PR #257 の質問で答えた））。
func deleteFailedNotice(name string) string {
	return fmt.Sprintf("「%s」の公開の情報を取り次ぎ役から消せませんでした。取り次ぎ役につながったら続けます。", name)
}

// unauthorizedNotice は、取り次ぎ役が PC の鍵が合わないと断ったときに学習者に知らせる文。置くときも消すときもこの文で知らせ、
// 鍵を作り直すまで待つ（人が決めた（2026-12-09、PR #257 の質問で答えた））。
func unauthorizedNotice(name string) string {
	return fmt.Sprintf("取り次ぎ役の鍵が合わないため、「%s」の公開の情報を送れません。配備の命令で鍵を作り直してください。直したら続けます。", name)
}

// Advance は、公開の処理を後で進めるよう頼んで、すぐ戻る。何度呼んでも、まだ見ていない頼みは1つにまとめる。
func (w *PublicationWorker) Advance() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run は、ctx が止まるまで公開の処理を進め続ける。進められなかった公開があれば間隔を空けて見直し、無ければ頼まれるまで待つ。
func (w *PublicationWorker) Run(ctx context.Context) error {
	var backoff time.Duration

	for {
		var retry <-chan time.Time

		if w.AdvanceAll(ctx) != nil {
			backoff = min(max(backoff*publishRetryFactor, publishRetryFirst), publishRetryMax)
			retry = w.after(backoff)
		} else {
			backoff = 0
		}

		select {
		case <-ctx.Done():
			return nil
		case <-w.wake:
		case <-retry:
		}
	}
}

// AdvanceAll は、全ての準備中・反映中・公開をやめている公開を1回ずつ進める。進められなかった公開の理由をまとめて返す。
func (w *PublicationWorker) AdvanceAll(ctx context.Context) error {
	pubs, err := w.records.Publications.List(ctx)
	if err != nil {
		return fmt.Errorf("list publications: %w", err)
	}

	var errs []error

	for _, listed := range pubs {
		if !listed.InProgress() && !listed.Stopping() {
			continue
		}

		// 掃除と削除と同じ次の revision を取り合わないよう、順番の中で読み直してから進める
		advanceErr := w.clients.Turn.Exclusive(func() error {
			pub, findErr := w.records.Publications.FindByProject(ctx, listed.ProjectID())
			if findErr != nil {
				return fmt.Errorf("find publication: %w", findErr)
			}

			switch {
			case pub.InProgress():
				return w.advanceOne(ctx, pub)
			case pub.Stopping():
				return w.advanceStopping(ctx, pub)
			default:
				return nil
			}
		})

		w.report(ctx, listed, advanceErr)

		errs = append(errs, advanceErr)
	}

	return errors.Join(errs...)
}

// advanceOne は、pub の run の依頼が全て完了していれば、載せる動画の画像と公開の情報を置き、置けたら1つのトランザクションで
// 公開中にして最後に反映した動画の一覧を置き換える。完了していない依頼があれば何もしない（失敗はもう一度試す、取り消しは
// もう一度「公開する」「反映する」を押すのを待つ）。取り次ぎ役により新しい公開の情報があれば（stale）、答えの今の版の次の版で置き直す。
func (w *PublicationWorker) advanceOne(ctx context.Context, pub *publication.Publication) error {
	done, err := w.runDone(ctx, pub.RunID())
	if err != nil || !done {
		return err
	}

	in, err := w.mapInput(ctx, pub)
	if err != nil {
		return err
	}

	revision, err := putPublicMap(ctx, w.clients, in)
	if err != nil {
		return err
	}

	hidden := 0

	err = w.tx.Do(ctx, func(ctx context.Context) error {
		n, reflectErr := w.reflect(ctx, pub, revision, in.entries)
		hidden = n

		return reflectErr
	})
	if err != nil {
		return err
	}

	w.notifier.PublicationChanged(ctx, pub.ProjectID().String())

	if hidden > 0 {
		w.notifier.QueueChanged(ctx, "")
		w.queue.Wake()
	}

	return nil
}

// advanceStopping は、公開をやめている pub を進める。まず1つのトランザクションで、run に非公開にする依頼の無い限定公開の
// アップロードに依頼を足す（取り次ぎ役につながらなくても、後から上げ終えた動画を非公開にするため）。次に公開の情報を取り次ぎ役から
// 消し（何度送っても同じ結果なので、見るたびに送る）、消せたら2つ目のトランザクションで、消している間に上げ終えた動画の非公開に
// する依頼を足し（足したら、やめ終えずに戻る。人が決めた（2026-12-09、PR #257 の質問で答えた））、run の依頼が全て完了していれば、遷移
// 「stopping → unpublished（公開をやめ終えた）」で公開していないにして最後に反映した一覧を消す（見直しの案。人が決めた（2026-12-09、PR #257 の質問で答えた））。
// 取り次ぎ役の資格情報が無く、今の公開でまだ公開の情報を置けていなければ（最後に反映した時刻が空）、今回は何も載せていないので
// 消さずに進める（人が決めた（2026-12-09、PR #257 の質問で答えた））。置けていれば、資格情報が戻るまで公開をやめているのままにする。
// 鍵が合わないと断られたときも、鍵を作り直すまで公開をやめているのままにする。
func (w *PublicationWorker) advanceStopping(ctx context.Context, pub *publication.Publication) error {
	if err := w.enqueueMissingHides(ctx, pub); err != nil {
		return err
	}

	revision, err := deletePublicMap(ctx, w.clients.Maps, w.clients.Credentials, pub)
	if errors.Is(err, relaycredential.ErrNotFound) && pub.LastReflectedAt().IsZero() {
		revision, err = pub.MapRevision(), nil
	}

	if err != nil {
		return err
	}

	var (
		finished bool
		created  int
		deletion *folderdeletion.FolderDeletion
	)

	err = w.tx.Do(ctx, func(ctx context.Context) error {
		current, ok, findErr := w.stillStopping(ctx, pub)
		if findErr != nil || !ok {
			return findErr
		}

		// 消している間に上げ終えた動画があれば、その非公開にする依頼を足し、やめ終えずに戻る
		created, findErr = enqueueStopHides(ctx, w.stopHideRecords(), current, w.now())
		if findErr != nil || created > 0 {
			return findErr
		}

		deletion, finished, findErr = w.finishStopping(ctx, current, revision)

		return findErr
	})
	if err != nil {
		return err
	}

	if created > 0 {
		w.notifier.QueueChanged(ctx, "")
		w.queue.Wake()
	}

	if finished {
		w.notifier.PublicationChanged(ctx, pub.ProjectID().String())
	}

	if deletion != nil {
		// 行の削除は確定している。フォルダを消せなかったときは folder_deletions の行が残り、次の起動で消し直す
		// （回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」）
		folders, deletions := w.records.Folders, w.records.FolderDeletions
		_ = removeFolder(ctx, folders, deletions, deletion) //nolint:errcheck // 失敗は次の起動で消し直すため
	}

	return nil
}

// enqueueMissingHides は、1つのトランザクションで、公開をやめている pub の run に非公開にする依頼の無い限定公開のアップロードに
// 依頼を足し、足したら作成キューを起こす。
// 削除中のプロジェクトで run に取り消しの依頼があれば、先に新しい run で作り直す（rerunDeleting）。作り直したら、今の run で
// もう一度見るよう自分を起こす。
func (w *PublicationWorker) enqueueMissingHides(ctx context.Context, pub *publication.Publication) error {
	var (
		created int
		rerun   bool
	)

	err := w.tx.Do(ctx, func(ctx context.Context) error {
		current, ok, err := w.stillStopping(ctx, pub)
		if err != nil || !ok {
			return err
		}

		if rerun, err = w.rerunDeleting(ctx, current); err != nil {
			return err
		}

		created, err = enqueueStopHides(ctx, w.stopHideRecords(), current, w.now())

		return err
	})
	if err != nil {
		return err
	}

	if created > 0 || rerun {
		w.notifier.QueueChanged(ctx, "")
		w.queue.Wake()
	}

	if rerun {
		w.Advance()
	}

	return nil
}

// rerunDeleting は、トランザクションの中で、公開をやめている pub のプロジェクトが削除中で、run に取り消しの依頼があれば、
// 「公開をやめる」をもう一度押したときと同じく、新しい run を付けて前の run の依頼を片付け（stopRequests）、作り直したかを返す。
// 削除中のプロジェクトは一覧から隠れて「公開をやめる」を押せないので、取り消しで止まらないよう処理役が作り直す（人が決めた（2026-12-10、PR #264 の質問で答えた））。
// 失敗の依頼は作り直さず、作成キューの「もう一度」を待つ（人が決めた（2026-12-09、#259 の質問で答えた））。
func (w *PublicationWorker) rerunDeleting(ctx context.Context, pub *publication.Publication) (bool, error) {
	p, err := w.records.Projects.FindByID(ctx, pub.ProjectID())
	if err != nil {
		return false, fmt.Errorf("find project: %w", err)
	}

	if !p.Deleting() {
		return false, nil
	}

	inRun, err := w.records.Requests.ListByRun(ctx, pub.RunID())
	if err != nil {
		return false, fmt.Errorf("list requests of run: %w", err)
	}

	if !slices.ContainsFunc(inRun, func(r *request.Request) bool { return r.State() == request.StateCanceled }) {
		return false, nil
	}

	if err = pub.Unpublish(); err != nil {
		return false, fmt.Errorf("unpublish: %w", err)
	}

	if err = w.records.Publications.Update(ctx, pub); err != nil {
		return false, fmt.Errorf("save publication: %w", err)
	}

	if _, err = stopRequests(ctx, w.records.Requests, pub, w.now()); err != nil {
		return false, err
	}

	return true, nil
}

// stopHideRecords は、enqueueStopHides が読み書きする処理役の記録。
func (w *PublicationWorker) stopHideRecords() stopHideRecords {
	return stopHideRecords{requests: w.records.Requests, uploads: w.records.Uploads, videos: w.records.Videos}
}

// stillStopping は、トランザクションの中で pub を読み直し、読み直した公開と、まだ同じ run で公開をやめているかを返す（消している
// 間に、もう一度「公開をやめる」が押されて run が替わっていたら、今の run で見直すのを待つ）。
func (w *PublicationWorker) stillStopping(
	ctx context.Context, pub *publication.Publication,
) (*publication.Publication, bool, error) {
	current, err := w.records.Publications.FindByProject(ctx, pub.ProjectID())
	if err != nil {
		return nil, false, fmt.Errorf("find publication: %w", err)
	}

	return current, current.Stopping() && current.RunID() == pub.RunID(), nil
}

// finishStopping は、トランザクションの中で、公開をやめている pub の run の依頼が全て完了していれば、公開の情報を revision で
// 消したことを記録して公開していないにし、最後に反映した動画の一覧を消す。やめ終えたかを返す。
// プロジェクトが削除中なら、公開していないにせずに、同じトランザクションでプロジェクトの行を消してフォルダを後で消すフォルダに入れ
// （公開の行は参照の制約で一緒に消える）、コミットの後に消すフォルダを返す。進行中の依頼があれば消さずに待つ（deleteIdleProject）。非公開にし終えてから行を消すことは人が決めた
// （2026-12-09、#259 の質問で答えた）。この処理役が消すことは人が決めた（2026-12-10、PR #264 の質問で答えた）。
func (w *PublicationWorker) finishStopping(
	ctx context.Context, pub *publication.Publication, revision int64,
) (*folderdeletion.FolderDeletion, bool, error) {
	done, err := w.runDone(ctx, pub.RunID())
	if err != nil || !done {
		return nil, false, err
	}

	p, err := w.records.Projects.FindByID(ctx, pub.ProjectID())
	if err != nil {
		return nil, false, fmt.Errorf("find project: %w", err)
	}

	if p.Deleting() {
		return w.deleteIdleProject(ctx, p)
	}

	if err = pub.FinishUnpublish(pub.RunID(), max(revision, pub.MapRevision())); err != nil {
		return nil, false, fmt.Errorf("finish unpublish: %w", err)
	}

	if err = w.records.Publications.Update(ctx, pub); err != nil {
		return nil, false, fmt.Errorf("save publication: %w", err)
	}

	if err = w.records.Publications.ReplacePublishedVideos(ctx, pub.ProjectID(), nil); err != nil {
		return nil, false, fmt.Errorf("clear published videos: %w", err)
	}

	return nil, true, nil
}

// deleteIdleProject は、トランザクションの中で、削除中のプロジェクト p に待ち・作成中・取り消し中の依頼が無ければ、行を消して
// フォルダを後で消すフォルダに入れ、消すフォルダと消したかを返す。進行中の依頼があれば、消える行やフォルダに書かれないよう、
// 消さずに次に起こされるのを待つ（人が決めた（2026-12-10、PR #264 の質問で答えた））。
func (w *PublicationWorker) deleteIdleProject(
	ctx context.Context, p *project.Project,
) (*folderdeletion.FolderDeletion, bool, error) {
	states, err := w.records.RequestStates.ListStatesByProject(ctx, p.ID())
	if err != nil {
		return nil, false, fmt.Errorf("list request states: %w", err)
	}

	if slices.ContainsFunc(states, func(s request.State) bool { return s.IsActive() }) {
		return nil, false, nil
	}

	deletion, err := deleteProjectRows(ctx, w.records.Projects, w.records.FolderDeletions, p, w.now())

	return deletion, err == nil, err
}

// report は、公開を進めた結果を残す。進められなければ、その理由を、置けたときから後でまだ知らせていなければ知らせる。
// 完了していない依頼を待つだけのときは err が nil で、知らせを初めからにする。
func (w *PublicationWorker) report(ctx context.Context, listed *publication.Publication, err error) {
	id := listed.ProjectID()

	if err == nil {
		w.mu.Lock()
		delete(w.noticed, id)
		w.mu.Unlock()

		return
	}

	name := "公開"

	if p, findErr := w.records.Projects.FindByID(ctx, id); findErr == nil {
		name = p.Name()
	}

	message := failedNotice(name)

	switch {
	case errors.Is(err, ErrPublicMapUnauthorized):
		message = unauthorizedNotice(name)
	case listed.Stopping():
		message = deleteFailedNotice(name)
	}

	w.notice(ctx, id, message, err)
}

// notice は、プロジェクト id について、置けたときから後でまだ知らせていない文なら、cause を付けて知らせる。
func (w *PublicationWorker) notice(ctx context.Context, id project.ID, message string, cause error) {
	w.mu.Lock()
	seen := slices.Contains(w.noticed[id], message)

	if !seen {
		w.noticed[id] = append(w.noticed[id], message)
	}
	w.mu.Unlock()

	if !seen {
		w.notifier.Notice(ctx, message, cause)
	}
}

// runDone は、公開の処理 run の依頼が全て完了したか（依頼が無いときも完了）を返す。
func (w *PublicationWorker) runDone(ctx context.Context, run publication.RunID) (bool, error) {
	states, err := w.records.Requests.ListStatesByRun(ctx, run)
	if err != nil {
		return false, fmt.Errorf("list request states of run: %w", err)
	}

	for _, s := range states {
		if s != request.StateDone {
			return false, nil
		}
	}

	return true, nil
}

// mapInput は、pub のプロジェクトの記録から、置く公開の情報の元を読む。
func (w *PublicationWorker) mapInput(ctx context.Context, pub *publication.Publication) (publicMapInput, error) {
	proj, err := w.records.Projects.FindByID(ctx, pub.ProjectID())
	if err != nil {
		return publicMapInput{}, fmt.Errorf("find project: %w", err)
	}

	videos, err := w.records.Videos.ListByProject(ctx, pub.ProjectID())
	if err != nil {
		return publicMapInput{}, fmt.Errorf("list videos: %w", err)
	}

	uploads, err := w.records.Uploads.ListCurrentByProject(ctx, pub.ProjectID())
	if err != nil {
		return publicMapInput{}, fmt.Errorf("list youtube uploads: %w", err)
	}

	return publicMapInput{pub: pub, proj: proj, videos: videos, entries: runEntries(pub, videos, uploads)}, nil
}

// reflect は、トランザクションの中で、pub の run の公開の情報を revision で置けたことを記録し、最後に反映した動画の一覧を
// entries に置き換える。反映（updating）なら、外れた動画と上げ直した動画の前のアップロードを非公開にする依頼も入れ、その本数を
// 返す（遷移「updating → published（公開の情報を置けた）」）。置いている間に公開の処理が始め直されていたら、この run では進めず、
// 今の run で置き直すのを待つ（並行制御「公開の処理の各段階は、run_idが今のrun_idと等しいときだけ進める」）。
func (w *PublicationWorker) reflect(
	ctx context.Context, pub *publication.Publication, revision int64, entries []mapEntry,
) (int, error) {
	current, err := w.records.Publications.FindByProject(ctx, pub.ProjectID())
	if err != nil {
		return 0, fmt.Errorf("find publication: %w", err)
	}

	if !current.InProgress() || current.RunID() != pub.RunID() {
		return 0, nil
	}

	updating := current.State() == publication.StateUpdating

	before, err := w.records.Publications.ListPublishedVideos(ctx, pub.ProjectID())
	if err != nil {
		return 0, fmt.Errorf("list published videos: %w", err)
	}

	now := w.now()

	if err = current.Reflect(pub.RunID(), revision, now); err != nil {
		return 0, fmt.Errorf("reflect publication: %w", err)
	}

	if err = w.records.Publications.Update(ctx, current); err != nil {
		return 0, fmt.Errorf("save publication: %w", err)
	}

	published := make([]publication.PublishedVideo, 0, len(entries))
	for _, e := range entries {
		// 最後に反映した題は YouTube に送った題にする（反映の前に題を変えても、次の反映で題を変える依頼を作るため。
		// 人が決めた（2026-12-09、PR #253 の質問で答えた））。送った題を記録していなければ今の題を YouTube の形にする
		sent := e.sentTitle
		if sent == "" {
			sent = youtubeupload.NewTitle(e.title)
		}

		published = append(published, publication.PublishedVideo{
			VideoID:         e.video.ID(),
			YouTubeVideoID:  e.youtubeVideoID,
			Title:           sent,
			ContentRevision: e.contentRevision,
			ReflectedAt:     now,
		})
	}

	if err = w.records.Publications.ReplacePublishedVideos(ctx, pub.ProjectID(), published); err != nil {
		return 0, fmt.Errorf("replace published videos: %w", err)
	}

	if !updating {
		return 0, nil
	}

	return w.hideUnreflected(ctx, pub.ProjectID(), before, entries)
}

// hideUnreflected は、前に反映した動画 before とプロジェクトの今の動画の、限定公開のアップロード（今のものでない前のアップロードを
// 含む）のうち、今回載せた entries に無いものを非公開にする依頼を作成キューの最後に入れ、入れた本数を返す（公開の設計の
// 「公開する・反映する・公開をやめる」の5）。依頼は公開の処理の run に入れない（人が決めた（2026-12-09、PR #253 の質問で答えた））。
func (w *PublicationWorker) hideUnreflected(
	ctx context.Context, id project.ID, before []publication.PublishedVideo, entries []mapEntry,
) (int, error) {
	videos, err := w.records.Videos.ListByProject(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("list videos: %w", err)
	}

	ids := make([]video.ID, 0, len(before)+len(videos))
	for _, pv := range before {
		ids = append(ids, pv.VideoID)
	}

	for _, v := range videos {
		if !slices.Contains(ids, v.ID()) {
			ids = append(ids, v.ID())
		}
	}

	unlisted, err := w.records.Uploads.ListUnlistedByVideos(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("list unlisted youtube uploads: %w", err)
	}

	// 前の反映で入れた非公開にする依頼が待ちか失敗のまま残っていれば、その動画には重ねない
	open, err := w.records.Requests.ListOpenByVideos(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("list open requests: %w", err)
	}

	unlisted = slices.DeleteFunc(unlisted, func(u *youtubeupload.YouTubeUpload) bool {
		return slices.ContainsFunc(entries, func(e mapEntry) bool { return e.youtubeVideoID == u.ID() }) ||
			slices.ContainsFunc(open, func(r *request.Request) bool { return hides(r, u) })
	})

	position, err := w.records.Hides.MaxQueuePosition(ctx)
	if err != nil {
		return 0, fmt.Errorf("max queue position: %w", err)
	}

	count := 0

	for _, u := range unlisted {
		position++

		r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
			ProjectID: id, VideoID: u.VideoID(), QueuePosition: position,
			Change: request.YouTubeChange{YouTubeVideoID: u.ID(), Privacy: youtubeupload.PrivacyPrivate},
		}, w.now())
		if err != nil {
			return 0, err
		}

		if err = w.records.Hides.Create(ctx, r); err != nil {
			return 0, fmt.Errorf("create youtube hide request: %w", err)
		}

		count++
	}

	return count, nil
}

// runEntries は、載せる動画のうち、限定公開の今のアップロードがある動画を、公開の情報に載せる形にする。
// アップロードが無い動画（run の依頼の後に完了した動画など）は、次の反映まで載せない。
func runEntries(
	pub *publication.Publication, videos []*video.Video, uploads []*youtubeupload.YouTubeUpload,
) []mapEntry {
	byVideo := make(map[video.ID]*youtubeupload.YouTubeUpload, len(uploads))
	for _, u := range uploads {
		if u.Current() && u.Privacy() == youtubeupload.PrivacyUnlisted {
			byVideo[u.VideoID()] = u
		}
	}

	var entries []mapEntry

	for _, v := range pub.Targets(videos) {
		u, ok := byVideo[v.ID()]
		if !ok {
			continue
		}

		entries = append(entries, mapEntry{
			video:           v,
			youtubeVideoID:  u.ID(),
			title:           v.Title(),
			sentTitle:       u.Title(),
			contentRevision: u.ContentRevision(),
		})
	}

	return entries
}
