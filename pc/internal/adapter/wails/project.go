package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// projectUsecase は ProjectService が使うプロジェクトの操作。
type projectUsecase interface {
	Create(ctx context.Context, in usecase.CreateProjectInput) (*usecase.ProjectOutput, error)
	Update(ctx context.Context, in usecase.UpdateProjectInput) (*usecase.ProjectOutput, error)
	List(ctx context.Context) (*usecase.ProjectListOutput, error)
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
func (s *ProjectService) Create(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error) {
	in := usecase.CreateProjectInput{Name: req.Name}
	// 説明の null は空とする（設計書）
	if req.Description != nil {
		in.Description = *req.Description
	}

	out, err := s.uc.Create(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &CreateProjectResponse{ProjectID: out.ID, Revision: out.Revision}, nil
}

// Update はプロジェクトの名前と説明を直す（設計書の「プロジェクトを作る・直す」の op=update）。
func (s *ProjectService) Update(ctx context.Context, req UpdateProjectRequest) (*UpdateProjectResponse, error) {
	in := usecase.UpdateProjectInput{ProjectID: req.ProjectID, Name: req.Name, ExpectedRevision: req.ExpectedRevision}
	// 説明の null は空とする（設計書）
	if req.Description != nil {
		in.Description = *req.Description
	}

	out, err := s.uc.Update(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &UpdateProjectResponse{ProjectID: out.ID, Revision: out.Revision}, nil
}

// List はプロジェクトを最近開いた順にすべて返す（設計書の「記録を読み取る」の op=projects）。
func (s *ProjectService) List(ctx context.Context) (*ProjectListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newProjectListResponse(out)

	return &res, nil
}
