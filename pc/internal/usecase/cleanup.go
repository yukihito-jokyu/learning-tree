package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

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
