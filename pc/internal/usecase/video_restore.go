package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// RestoreVideoInput は、削除した動画を元に戻すときの入力（設計書の「削除した動画を元に戻す」の delete_group_id）。
type RestoreVideoInput struct {
	DeleteGroupID string
}

// RestoreVideoOutput は、元に戻した本数（設計書の「削除した動画を元に戻す」の restored_count）。
type RestoreVideoOutput struct {
	RestoredCount int64
}

// ListDeletedVideoInput は、削除した動画の一覧を読むプロジェクト（設計書の「記録を読み取る」の op=deleted_videos）。
type ListDeletedVideoInput struct {
	ProjectID string
}

// DeletedVideoOutput は、元に戻せる削除のまとまりの1つ。Title はまとまりの最上位の動画（削除した動画）の題で、
// DescendantCount は一緒に削除した派生の本数。RestoreDeadline は元に戻せる期限で、今がこれより前なら元に戻せる。
type DeletedVideoOutput struct {
	DeleteGroupID   string
	Title           string
	DescendantCount int64
	RestoreDeadline time.Time
}

// DeletedVideoListOutput は、プロジェクトの元に戻せる削除のまとまりの一覧。
type DeletedVideoListOutput struct {
	Items []DeletedVideoOutput
}

// Restore は、削除のまとまりの動画を全て完了に戻す（設計書の「削除した動画を元に戻す」と遷移「deleted → ready（元に戻す）」）。
// 検査は、ID の形、まとまりの有無、今が期限より前か、最上位の動画の切り出し元が削除されていないか、の順にする。
// 1つのトランザクションで全ての削除の印を外し、関係と位置はそのまま戻す。確定の後にマップが変わったことを知らせる。
// 戻すと削除のまとまりの ID は空になるので、同じまとまりをもう一度送ると video.ErrNotFound になる。
func (uc *VideoUsecase) Restore(ctx context.Context, in RestoreVideoInput) (*RestoreVideoOutput, error) {
	group, err := video.ParseDeleteGroupID(in.DeleteGroupID)
	if err != nil {
		return nil, err
	}

	var (
		out       RestoreVideoOutput
		projectID string
	)

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		var txErr error

		out.RestoredCount, projectID, txErr = uc.restoreGroup(ctx, group)

		return txErr
	})
	if err != nil {
		return nil, err
	}

	uc.notifier.MapChanged(ctx, projectID)

	return &out, nil
}

// ListDeleted は、プロジェクトの元に戻せる削除のまとまりを、削除した時刻の新しい順に返す（設計書の「記録を読み取る」の
// op=deleted_videos と、ui.md の「ツリー」の「削除した動画」）。期限を過ぎたまとまりは、30日後の掃除を待つ間も返さない。
func (uc *VideoUsecase) ListDeleted(ctx context.Context, in ListDeletedVideoInput) (*DeletedVideoListOutput, error) {
	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	if _, err = uc.projects.FindByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	videos, err := uc.deletions.ListDeleted(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list deleted videos: %w", err)
	}

	var groups []video.DeleteGroupID

	members := map[video.DeleteGroupID][]*video.Video{}

	for _, v := range videos {
		g := v.DeleteGroupID()
		if _, ok := members[g]; !ok {
			groups = append(groups, g)
		}

		members[g] = append(members[g], v)
	}

	now := uc.now()
	out := &DeletedVideoListOutput{Items: make([]DeletedVideoOutput, 0, len(groups))}

	for _, g := range groups {
		top := groupTop(members[g])
		if !now.Before(top.RestoreDeadline()) {
			continue
		}

		out.Items = append(out.Items, DeletedVideoOutput{
			DeleteGroupID:   g.String(),
			Title:           top.Title(),
			DescendantCount: int64(len(members[g]) - 1),
			RestoreDeadline: top.RestoreDeadline(),
		})
	}

	return out, nil
}

// restoreGroup は、まとまりを読んで元に戻せるかを確かめ、全ての動画の削除の印を外して保存する。戻した本数とプロジェクトの ID を返す。
func (uc *VideoUsecase) restoreGroup(ctx context.Context, group video.DeleteGroupID) (int64, string, error) {
	videos, err := uc.deletions.ListGroup(ctx, group)
	if err != nil {
		return 0, "", fmt.Errorf("list delete group: %w", err)
	}

	if len(videos) == 0 {
		return 0, "", video.ErrNotFound
	}

	top := groupTop(videos)
	now := uc.now()

	// 期限は最上位の動画で調べる（まとまりは同じ時刻に削除の印を付けている）。親より先に調べる（設計書の検査順）
	if err = top.Restore(now); err != nil {
		return 0, "", restoreError(top, err)
	}

	if err = uc.checkParent(ctx, top); err != nil {
		return 0, "", err
	}

	for _, v := range videos {
		if v != top {
			if err = v.Restore(now); err != nil {
				return 0, "", restoreError(v, err)
			}
		}

		if err = uc.deletions.Restore(ctx, v); err != nil {
			return 0, "", fmt.Errorf("restore video: %w", err)
		}
	}

	return int64(len(videos)), top.ProjectID().String(), nil
}

// checkParent は、まとまりの最上位の動画の切り出し元が削除されていないかを確かめる。元の動画は切り出し元を持たないので通す。
// 切り出し元が削除済みか無ければ ErrParentDeleted を返す（先に親を戻す）。
func (uc *VideoUsecase) checkParent(ctx context.Context, top *video.Video) error {
	cut, ok := top.Cut()
	if !ok {
		return nil
	}

	parent, err := uc.videos.FindByID(ctx, cut.ParentID)
	if errors.Is(err, video.ErrNotFound) {
		return ErrParentDeleted
	}

	if err != nil {
		return fmt.Errorf("find parent video: %w", err)
	}

	if parent.State() == video.StateDeleted {
		return ErrParentDeleted
	}

	return nil
}

// groupTop は、まとまりの最上位の動画（切り出し元がまとまりの外にある動画。削除の操作で選んだ動画）を返す。
// まとまりは削除した動画とその子孫なので1本に決まる。videos は空でないこと。
func groupTop(videos []*video.Video) *video.Video {
	for _, v := range videos {
		cut, ok := v.Cut()
		if !ok || !slices.ContainsFunc(videos, func(other *video.Video) bool { return other.ID() == cut.ParentID }) {
			return v
		}
	}

	return videos[0]
}

// restoreError は、domain の Restore の誤りを境界の誤りにする。期限切れはそのまま、遷移の誤り（削除済みでない）は今の状態を付ける。
func restoreError(v *video.Video, err error) error {
	if errors.Is(err, video.ErrInvalidTransition) {
		return &StateConflictError{CurrentState: string(v.State())}
	}

	return err
}
