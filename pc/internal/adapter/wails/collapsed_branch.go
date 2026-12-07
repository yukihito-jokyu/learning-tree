package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// collapsedBranchUsecase は CollapsedBranchService が使う、枝を折りたたむ・開く操作。
type collapsedBranchUsecase interface {
	Collapse(ctx context.Context, in usecase.CollapseBranchInput) error
	Expand(ctx context.Context, in usecase.ExpandBranchInput) error
	CollapseAll(ctx context.Context, in usecase.CollapseAllBranchesInput) error
}

// CollapsedBranchService は、画面から呼ぶ、マップの枝を折りたたむ・開く操作（設計書の「表示の記録を保存する」の
// op=collapse・expand・collapse_all）。op ごとにメソッドを分ける。
type CollapsedBranchService struct {
	uc collapsedBranchUsecase
}

// NewCollapsedBranchService は CollapsedBranchService を作る。
func NewCollapsedBranchService(uc collapsedBranchUsecase) *CollapsedBranchService {
	return &CollapsedBranchService{uc: uc}
}

// Collapse は枝を閉じる（op=collapse）。
func (s *CollapsedBranchService) Collapse(ctx context.Context, req CollapseBranchRequest) error {
	if err := s.uc.Collapse(ctx, usecase.CollapseBranchInput(req)); err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}

// Expand は枝を開く（op=expand）。
func (s *CollapsedBranchService) Expand(ctx context.Context, req ExpandBranchRequest) error {
	if err := s.uc.Expand(ctx, usecase.ExpandBranchInput(req)); err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}

// CollapseAll は、元の動画から出る枝を全て閉じる（op=collapse_all。ui.md の「すべて閉じる」）。
func (s *CollapsedBranchService) CollapseAll(ctx context.Context, req CollapseAllBranchesRequest) error {
	if err := s.uc.CollapseAll(ctx, usecase.CollapseAllBranchesInput(req)); err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}
