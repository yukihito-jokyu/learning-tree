package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// Cleanup は、削除から30日たった動画を消す30日後の掃除（設計書の「題を変える・削除する・元に戻す・30日後に消す」の5）。
// 起動時と、起動している間の24時間ごとに main.go が Run を呼ぶ。
type Cleanup struct {
	videos   VideoCleanupRepository
	projects ProjectRepository
	folders  FolderClient
	notifier Notifier
	now      func() time.Time
}

// NewCleanup は Cleanup を作る。
func NewCleanup(
	videos VideoCleanupRepository,
	projects ProjectRepository,
	folders FolderClient,
	notifier Notifier,
) *Cleanup {
	return &Cleanup{videos: videos, projects: projects, folders: folders, notifier: notifier, now: time.Now}
}

// Run は、削除した時刻+30日が今以下の削除のまとまりを選び、まとまりごとにフォルダを消してから行を消す（1回だけ掃除する）。
// フォルダを消せなかったまとまりは行を残し、次の掃除で同じまとまりを選んで続きから消す（回復「30日後の掃除で、フォルダを消した後、
// 行を消す前に止まった」）。消せなかった理由はまとめて返し、ほかのまとまりは続けて消す。ctx が止まったら、残りのまとまりは次に回す。
func (c *Cleanup) Run(ctx context.Context) error {
	cutoff := video.CleanupCutoff(c.now())

	groups, err := c.videos.ListExpiredGroups(ctx, cutoff)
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
// 消したら、そのプロジェクトのマップが変わったことを知らせる。
func (c *Cleanup) cleanGroup(ctx context.Context, group video.DeleteGroupID, cutoff time.Time) error {
	videos, err := c.videos.ListGroupWithDescendants(ctx, group)
	if err != nil {
		return fmt.Errorf("list delete group %s: %w", group, err)
	}

	if len(videos) == 0 {
		return nil
	}

	// 親と子は同じプロジェクトに限るので、まとまりと子孫は1つのプロジェクトにある
	p, err := c.projects.FindByID(ctx, videos[0].ProjectID())
	if err != nil {
		return fmt.Errorf("find project: %w", err)
	}

	for _, v := range videos {
		if err := c.folders.RemoveAll(ctx, videoFolder(v, p)); err != nil {
			return fmt.Errorf("remove video folder of delete group %s: %w", group, err)
		}
	}

	if err := c.videos.DeleteGroup(ctx, group, cutoff); err != nil {
		return fmt.Errorf("delete video group %s: %w", group, err)
	}

	c.notifier.MapChanged(ctx, p.ID().String())

	return nil
}
