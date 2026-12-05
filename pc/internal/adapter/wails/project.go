package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// projectUsecase は ProjectService が使うプロジェクトの操作。
type projectUsecase interface {
	Create(ctx context.Context, in usecase.CreateProjectInput) (*usecase.ProjectOutput, error)
}

// ProjectService は画面から呼ぶプロジェクトの操作。
type ProjectService struct {
	uc projectUsecase
}

// NewProjectService は ProjectService を作る。
func NewProjectService(uc projectUsecase) *ProjectService {
	return &ProjectService{uc: uc}
}

// Create はプロジェクトを作る（設計書の「プロジェクトを作る・直す」の op=create）。
func (s *ProjectService) Create(ctx context.Context, req CreateProjectRequest) (*ProjectResponse, error) {
	in := usecase.CreateProjectInput{Name: req.Name}
	// 説明の null は空とする（設計書）
	if req.Description != nil {
		in.Description = *req.Description
	}

	out, err := s.uc.Create(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &ProjectResponse{ProjectID: out.ID, Revision: out.Revision}, nil
}
