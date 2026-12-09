package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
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
}

// PublicationWorker は、準備中か反映中の公開の処理を、run の依頼が全て完了した後に進める処理役（公開の設計の
// 「公開する・反映する・公開をやめる」の4）。画像と公開の情報を取り次ぎ役に置き、置けたら公開中にする。アプリに1つだけ置く。
// 起動したときと、頼まれたとき（Advance）に、全ての準備中か反映中の公開を見る（回復「公開の処理で、run_idの依頼が全てdoneに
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

// staleNotice は、取り次ぎ役により新しい公開の情報があったときに学習者に知らせる文（設計書の「公開の情報を置く・消す」の stale の
// 「原因をログに残す」）。消してから置き直す（作業役の案（人の確認待ち、#86））。
func staleNotice(name string) string {
	return fmt.Sprintf("「%s」の公開ページに、より新しい情報がありました。消してから置き直します。", name)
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

// AdvanceAll は、全ての準備中か反映中の公開を1回ずつ進める。進められなかった公開の理由をまとめて返す。
func (w *PublicationWorker) AdvanceAll(ctx context.Context) error {
	pubs, err := w.records.Publications.List(ctx)
	if err != nil {
		return fmt.Errorf("list publications: %w", err)
	}

	var errs []error

	for _, listed := range pubs {
		if !listed.InProgress() {
			continue
		}

		// 掃除と削除と同じ次の revision を取り合わないよう、順番の中で読み直してから進める
		advanceErr := w.clients.Turn.Exclusive(func() error {
			pub, findErr := w.records.Publications.FindByProject(ctx, listed.ProjectID())
			if findErr != nil {
				return fmt.Errorf("find publication: %w", findErr)
			}

			if !pub.InProgress() {
				return nil
			}

			return w.advanceOne(ctx, pub)
		})

		w.report(ctx, listed.ProjectID(), advanceErr)

		errs = append(errs, advanceErr)
	}

	return errors.Join(errs...)
}

// advanceOne は、pub の run の依頼が全て完了していれば、載せる動画の画像と公開の情報を置き、置けたら1つのトランザクションで
// 公開中にして最後に反映した動画の一覧を置き換える。完了していない依頼があれば何もしない（失敗はもう一度試す、取り消しは
// もう一度「公開する」「反映する」を押すのを待つ）。取り次ぎ役により新しい公開の情報があれば（stale）、知らせてから消して置き直す。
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
	if errors.Is(err, ErrPublicMapStale) {
		w.notice(ctx, pub.ProjectID(), staleNotice(in.proj.Name()), err)

		revision, err = w.replaceStale(ctx, in)
	}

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

// replaceStale は、取り次ぎ役により新しい公開の情報があったときに、取り次ぎ役が受ける最大の版でそれを消してから、画像と公開の
// 情報を置き直す。取り次ぎ役がより新しい版を持つのは、置けた答えが届かずに記録の版が遅れたときか、PC の記録を前の写しに戻した
// ときで、そのままでは公開の処理が進まず、学習者が抜け出せないため（作業役の案（人の確認待ち、#86））。消した行は版を持たないので、
// 置き直しは記録の次の版で受けられる。置き直す間は、公開ページが一時的に開けない。
func (w *PublicationWorker) replaceStale(ctx context.Context, in publicMapInput) (int64, error) {
	cred, err := w.clients.Credentials.FindRelay(ctx)
	if err != nil {
		return 0, fmt.Errorf("find relay credential: %w", err)
	}

	if err = w.clients.Maps.DeleteMap(ctx, cred, in.pub.Slug(), maxPublicMapRevision); err != nil {
		return 0, fmt.Errorf("delete stale public map: %w", err)
	}

	return putPublicMap(ctx, w.clients, in)
}

// report は、公開を進めた結果を残す。進められなければ、その理由を、置けたときから後でまだ知らせていなければ知らせる。
// 完了していない依頼を待つだけのときは err が nil で、知らせを初めからにする。
func (w *PublicationWorker) report(ctx context.Context, id project.ID, err error) {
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

	w.notice(ctx, id, failedNotice(name), err)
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
		published = append(published, publication.PublishedVideo{
			VideoID:         e.video.ID(),
			YouTubeVideoID:  e.youtubeVideoID,
			Title:           e.title,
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
// 「公開する・反映する・公開をやめる」の5）。依頼は公開の処理の run に入れない（作業役の案（人の確認待ち、#86））。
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

	position, err := w.records.Hides.MaxQueuePosition(ctx)
	if err != nil {
		return 0, fmt.Errorf("max queue position: %w", err)
	}

	count := 0

	for _, u := range unlisted {
		if slices.ContainsFunc(entries, func(e mapEntry) bool { return e.youtubeVideoID == u.ID() }) {
			continue
		}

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
			contentRevision: u.ContentRevision(),
		})
	}

	return entries
}
