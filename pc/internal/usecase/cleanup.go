package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// CleanupRecords は、30日後の掃除が読み書きする記録。
type CleanupRecords struct {
	Videos   VideoCleanupRepository
	Projects ProjectRepository
	// YouTubeUploads と Requests は、消す動画の限定公開のままの YouTube の動画を非公開にする依頼を作るのに使う
	YouTubeUploads YouTubeUploadRepository
	Requests       RequestEnqueueRepository
	// Publishing は、公開中のプロジェクトの動画を消すときに、その動画を外した公開の情報を置き直すのに使う
	Publishing CleanupPublishing
}

// Cleanup は、削除から30日たった動画を消す30日後の掃除（設計書の「題を変える・削除する・元に戻す・30日後に消す」の5）。
// 起動時と、起動している間の24時間ごとに main.go が Run を呼ぶ。
type Cleanup struct {
	records  CleanupRecords
	tx       TxManager
	folders  FolderClient
	notifier Notifier
	waker    QueueWaker
	now      func() time.Time
}

// CleanupPublishing は、30日後の掃除が公開中のプロジェクトの動画を消すときに、その動画を外した公開の情報を置き直すのに使う
// （公開の設計の「公開する・反映する・公開をやめる」の8）。Videos は、残る動画の今の切り出し元・長さ・画像を読むのに使う。
type CleanupPublishing struct {
	Publications PublicationRepository
	Videos       VideoRepository
	Maps         PublicMapClients
	Notifier     PublicationNotifier
	Tx           TxManager
}

// NewCleanup は Cleanup を作る。
func NewCleanup(
	records CleanupRecords,
	tx TxManager,
	folders FolderClient,
	notifier Notifier,
	waker QueueWaker,
) *Cleanup {
	return &Cleanup{records: records, tx: tx, folders: folders, notifier: notifier, waker: waker, now: time.Now}
}

// Run は、削除した時刻+30日が今以下の削除のまとまりを選び、まとまりごとにフォルダを消してから行を消す（1回だけ掃除する）。
// フォルダを消せなかったまとまりは行を残し、次の掃除で同じまとまりを選んで続きから消す（回復「30日後の掃除で、フォルダを消した後、
// 行を消す前に止まった」）。消せなかった理由はまとめて返し、ほかのまとまりは続けて消す。ctx が止まったら、残りのまとまりは次に回す。
func (c *Cleanup) Run(ctx context.Context) error {
	cutoff := video.CleanupCutoff(c.now())

	groups, err := c.records.Videos.ListExpiredGroups(ctx, cutoff)
	if err != nil {
		return fmt.Errorf("list expired delete groups: %w", err)
	}

	errs := make([]error, 0, len(groups))

	for _, group := range groups {
		if ctx.Err() != nil {
			errs = append(errs, fmt.Errorf("cleanup stopped: %w", ctx.Err()))

			break
		}

		errs = append(errs, c.cleanGroup(ctx, group, cutoff))
	}

	return errors.Join(errs...)
}

// cleanGroup は、まとまりと、その子孫（行を消すと一緒に消える）のフォルダを消し（無ければ飛ばす）、次にまとまりの行を消す。
// 行を消すのと同じトランザクションで、消える動画の限定公開のままの YouTube の動画を非公開にする依頼を入れる（YouTube の動画は消さない）。
// 消したら、そのプロジェクトのマップが変わったことを知らせ、依頼を入れたら作成キューが変わったことを知らせて処理役を起こす。
// 公開中のプロジェクトで、消す動画を公開の情報に載せていれば、
// 先にその動画を外した公開の情報を置き直す。置き直せなければ消さずに残し、次の掃除でもう一度試す。
func (c *Cleanup) cleanGroup(ctx context.Context, group video.DeleteGroupID, cutoff time.Time) error {
	videos, err := c.records.Videos.ListGroupWithDescendants(ctx, group)
	if err != nil {
		return fmt.Errorf("list delete group %s: %w", group, err)
	}

	if len(videos) == 0 {
		return nil
	}

	// 親と子は同じプロジェクトに限るので、まとまりと子孫は1つのプロジェクトにある
	p, err := c.records.Projects.FindByID(ctx, videos[0].ProjectID())
	if err != nil {
		return fmt.Errorf("find project: %w", err)
	}

	// 公開の処理役と削除と同じ次の revision を取り合わないよう、順番の中で置き直す
	err = c.records.Publishing.Maps.Turn.Exclusive(func() error { return c.unpublish(ctx, p, videos) })
	if err != nil {
		return fmt.Errorf("unpublish delete group %s: %w", group, err)
	}

	for _, v := range videos {
		if err = c.folders.RemoveAll(ctx, videoFolder(v, p)); err != nil {
			return fmt.Errorf("remove video folder of delete group %s: %w", group, err)
		}
	}

	hidden := 0

	err = c.tx.Do(ctx, func(ctx context.Context) error {
		n, hideErr := c.hideUploads(ctx, videos)
		if hideErr != nil {
			return hideErr
		}

		hidden = n

		if deleteErr := c.records.Videos.DeleteGroup(ctx, group, cutoff); deleteErr != nil {
			return fmt.Errorf("delete video group %s: %w", group, deleteErr)
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.notifier.MapChanged(ctx, p.ID().String())

	if hidden > 0 {
		c.notifier.QueueChanged(ctx, "")
		c.waker.Wake()
	}

	return nil
}

// hideUploads は、videos の限定公開のままの YouTube の動画ごとに、非公開にする依頼を待ちの最後に入れ、入れた数を返す。
// 依頼の動画は空にする（行はこの後に消え、表でも video_id が NULL になる）。呼び手のトランザクションの中で呼ぶ。
func (c *Cleanup) hideUploads(ctx context.Context, videos []*video.Video) (int, error) {
	ids := make([]video.ID, len(videos))
	for i, v := range videos {
		ids[i] = v.ID()
	}

	uploads, err := c.records.YouTubeUploads.ListUnlistedByVideos(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("list unlisted youtube uploads: %w", err)
	}

	if len(uploads) == 0 {
		return 0, nil
	}

	position, err := c.records.Requests.MaxQueuePosition(ctx)
	if err != nil {
		return 0, fmt.Errorf("find max queue position: %w", err)
	}

	for i, u := range uploads {
		r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
			ProjectID:     u.ProjectID(),
			Change:        request.YouTubeChange{YouTubeVideoID: u.ID(), Privacy: youtubeupload.PrivacyPrivate},
			QueuePosition: position + int64(i) + 1,
		}, c.now())
		if err != nil {
			return 0, fmt.Errorf("new youtube update request: %w", err)
		}

		if err = c.records.Requests.Create(ctx, r); err != nil {
			return 0, fmt.Errorf("create youtube update request: %w", err)
		}
	}

	return len(uploads), nil
}

// unpublish は、プロジェクト p が取り次ぎ役に公開の情報を置いていて（公開中か反映中）、最後に反映した一覧に removed の動画が
// あれば、それらを外した公開の情報を、反映を待たずに revision を1増やして置き直し、最後に反映した一覧からも外す。
// 残す動画の題と YouTube の動画は反映したときのまま、切り出し元・長さ・画像は今の記録から作る。削除済みの動画は載せない。
// 取り次ぎ役により新しい公開の情報があれば（stale）、答えの今の版の次の版で置き直す。
func (c *Cleanup) unpublish(ctx context.Context, p *project.Project, removed []*video.Video) error {
	pub, err := c.records.Publishing.Publications.FindByProject(ctx, p.ID())
	if errors.Is(err, publication.ErrNotFound) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("find publication: %w", err)
	}

	published, err := c.records.Publishing.Publications.ListPublishedVideos(ctx, p.ID())
	if err != nil {
		return fmt.Errorf("list published videos: %w", err)
	}

	kept := withoutVideos(published, removed)
	if !pub.HasPublicMap() || len(kept) == len(published) {
		return nil
	}

	videos, err := c.records.Publishing.Videos.ListByProject(ctx, p.ID())
	if err != nil {
		return fmt.Errorf("list videos: %w", err)
	}

	// 今は削除済みの動画（まだ30日たっていない）も載せないので、最後に反映した一覧からも外す
	kept = slices.DeleteFunc(kept, func(pv publication.PublishedVideo) bool {
		return !slices.ContainsFunc(videos, func(v *video.Video) bool { return v.ID() == pv.VideoID })
	})

	revision, err := putPublicMap(ctx, c.records.Publishing.Maps, publicMapInput{
		pub: pub, proj: p, videos: videos, entries: keptEntries(kept, videos),
	})
	if err != nil {
		return err
	}

	err = c.records.Publishing.Tx.Do(ctx, func(ctx context.Context) error {
		return c.replaceMap(ctx, p.ID(), revision, kept)
	})
	if err != nil {
		return err
	}

	c.records.Publishing.Notifier.PublicationChanged(ctx, p.ID().String())

	return nil
}

// replaceMap は、トランザクションの中で、公開の情報を revision で置き直したことを記録し、最後に反映した一覧を kept にする。
func (c *Cleanup) replaceMap(
	ctx context.Context, id project.ID, revision int64, kept []publication.PublishedVideo,
) error {
	current, err := c.records.Publishing.Publications.FindByProject(ctx, id)
	if err != nil {
		return fmt.Errorf("find publication: %w", err)
	}

	if err = current.ReplaceMap(revision); err != nil {
		return fmt.Errorf("replace public map: %w", err)
	}

	if err = c.records.Publishing.Publications.Update(ctx, current); err != nil {
		return fmt.Errorf("save publication: %w", err)
	}

	if err = c.records.Publishing.Publications.ReplacePublishedVideos(ctx, id, kept); err != nil {
		return fmt.Errorf("replace published videos: %w", err)
	}

	return nil
}

// withoutVideos は、最後に反映した一覧 published から removed の動画を外した写しを返す。
func withoutVideos(published []publication.PublishedVideo, removed []*video.Video) []publication.PublishedVideo {
	gone := make(map[video.ID]bool, len(removed))
	for _, v := range removed {
		gone[v.ID()] = true
	}

	return slices.DeleteFunc(
		slices.Clone(published),
		func(v publication.PublishedVideo) bool { return gone[v.VideoID] },
	)
}

// keptEntries は、最後に反映した一覧 kept の動画（どれも videos にある）を、公開の情報に載せる形にする。
func keptEntries(kept []publication.PublishedVideo, videos []*video.Video) []mapEntry {
	entries := make([]mapEntry, 0, len(kept))

	for _, pv := range kept {
		i := slices.IndexFunc(videos, func(v *video.Video) bool { return v.ID() == pv.VideoID })

		// 最後に反映した題は YouTube に送った形（「<」と「>」が全角）なので、今の題が同じ題なら今の題の形で出す
		title := pv.Title
		if youtubeupload.NewTitle(videos[i].Title()) == pv.Title {
			title = videos[i].Title()
		}

		entries = append(entries, mapEntry{
			video:           videos[i],
			youtubeVideoID:  pv.YouTubeVideoID,
			title:           title,
			sentTitle:       pv.Title,
			contentRevision: pv.ContentRevision,
		})
	}

	return entries
}
