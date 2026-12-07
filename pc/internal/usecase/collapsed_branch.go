package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// CollapseBranchInput は、閉じる枝（設計書の「表示の記録を保存する」の op=collapse）。VideoID は枝の先の派生。
type CollapseBranchInput struct {
	ProjectID string
	VideoID   string
}

// ExpandBranchInput は、開く枝（設計書の「表示の記録を保存する」の op=expand）。VideoID は枝の先の派生。
type ExpandBranchInput struct {
	ProjectID string
	VideoID   string
}

// CollapseAllBranchesInput は、すべての枝を閉じるプロジェクト（設計書の「表示の記録を保存する」の op=collapse_all）。
type CollapseAllBranchesInput struct {
	ProjectID string
}

// CollapsedBranchUsecase は、マップの枝を折りたたむ・開く操作。画面は答えでマップを読み直すので、知らせ（map_changed）は出さない。
type CollapsedBranchUsecase struct {
	branches CollapsedBranchRepository
	videos   VideoRepository
	projects ProjectRepository
	tx       TxManager
}

// NewCollapsedBranchUsecase は CollapsedBranchUsecase を作る。
func NewCollapsedBranchUsecase(
	branches CollapsedBranchRepository, videos VideoRepository, projects ProjectRepository, tx TxManager,
) *CollapsedBranchUsecase {
	return &CollapsedBranchUsecase{branches: branches, videos: videos, projects: projects, tx: tx}
}

// Collapse は枝を閉じる。検査は、ID の形、動画の有無、枝の有無（元の動画には枝が無い）の順に行う。
// 動画が無いか、削除済みか、ほかのプロジェクトの動画なら video.ErrNotFound を返す。もう閉じていても同じ結果にする。
func (uc *CollapsedBranchUsecase) Collapse(ctx context.Context, in CollapseBranchInput) error {
	err := uc.withBranch(
		ctx,
		in.ProjectID,
		in.VideoID,
		func(ctx context.Context, b *collapsedbranch.CollapsedBranch) error {
			if err := uc.branches.Add(ctx, b); err != nil {
				return fmt.Errorf("add collapsed branch: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("collapse branch: %w", err)
	}

	return nil
}

// Expand は枝を開く。検査は Collapse と同じにする。閉じていない枝を開いても同じ結果にする（再送しても変わらない）。
func (uc *CollapsedBranchUsecase) Expand(ctx context.Context, in ExpandBranchInput) error {
	err := uc.withBranch(
		ctx,
		in.ProjectID,
		in.VideoID,
		func(ctx context.Context, b *collapsedbranch.CollapsedBranch) error {
			err := uc.branches.Remove(ctx, b)
			if err != nil && !errors.Is(err, collapsedbranch.ErrNotFound) {
				return fmt.Errorf("remove collapsed branch: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("expand branch: %w", err)
	}

	return nil
}

// CollapseAll は、元の動画から出る枝を全て閉じ、どの派生もマップから隠す（ui.md の「すべて閉じる」）。
// 派生の派生へ出る枝の開き閉じは変えず、元の動画の枝を開いたときに前の形で出す。プロジェクトが無ければ project.ErrNotFound を返す。
func (uc *CollapsedBranchUsecase) CollapseAll(ctx context.Context, in CollapseAllBranchesInput) error {
	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return err
	}

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		return uc.collapseRoots(ctx, projectID)
	})
	if err != nil {
		return fmt.Errorf("collapse all branches: %w", err)
	}

	return nil
}

// collapseRoots は、プロジェクトを確かめてから、元の動画から出る枝を全て足す。TxManager.Do の中で呼ぶ。
func (uc *CollapsedBranchUsecase) collapseRoots(ctx context.Context, projectID project.ID) error {
	if _, err := uc.projects.FindByID(ctx, projectID); err != nil {
		return fmt.Errorf("find project: %w", err)
	}

	videos, err := uc.videos.ListByProject(ctx, projectID)
	if err != nil {
		return fmt.Errorf("list videos: %w", err)
	}

	for _, b := range collapsedbranch.RootBranches(videos) {
		if err := uc.branches.Add(ctx, b); err != nil {
			return fmt.Errorf("add collapsed branch: %w", err)
		}
	}

	return nil
}

// withBranch は、ID の形を確かめてから、トランザクションの中で動画を読み、その動画へ出る枝を fn に渡す。
func (uc *CollapsedBranchUsecase) withBranch(
	ctx context.Context,
	rawProjectID, rawVideoID string,
	fn func(ctx context.Context, b *collapsedbranch.CollapsedBranch) error,
) error {
	projectID, err := project.ParseID(rawProjectID)
	if err != nil {
		return err
	}

	videoID, err := video.ParseID(rawVideoID)
	if err != nil {
		return err
	}

	return uc.tx.Do(ctx, func(ctx context.Context) error {
		v, err := uc.videos.FindByID(ctx, videoID)
		if err != nil {
			return fmt.Errorf("find video: %w", err)
		}

		if v.ProjectID() != projectID || v.State() == video.StateDeleted {
			return video.ErrNotFound
		}

		b, err := collapsedbranch.New(v)
		if err != nil {
			return err
		}

		return fn(ctx, b)
	})
}
