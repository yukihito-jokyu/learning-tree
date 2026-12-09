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
	PreviewDelete(
		ctx context.Context,
		in usecase.PreviewDeleteProjectInput,
	) (*usecase.PreviewDeleteProjectOutput, error)
	Delete(ctx context.Context, in usecase.DeleteProjectInput) (*usecase.DeleteProjectOutput, error)
	Open(ctx context.Context, in usecase.OpenProjectInput) error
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
	in := usecase.CreateProjectInput{
		Name:                    req.Name,
		Description:             valueOrEmpty(req.Description), // 説明の null は空とする（設計書）
		DefaultRootTemplateID:   req.DefaultRootTemplateID,
		DefaultDeriveTemplateID: req.DefaultDeriveTemplateID,
		Voice:                   req.Voice,
	}

	out, err := s.uc.Create(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &CreateProjectResponse{ProjectID: out.ID, Revision: out.Revision}, nil
}

// Update はプロジェクトの名前・説明・既定のテンプレートを直す（設計書の「プロジェクトを作る・直す」の op=update）。
func (s *ProjectService) Update(ctx context.Context, req UpdateProjectRequest) (*UpdateProjectResponse, error) {
	in := usecase.UpdateProjectInput{
		ProjectID:               req.ProjectID,
		Name:                    req.Name,
		Description:             valueOrEmpty(req.Description), // 説明の null は空とする（設計書）
		DefaultRootTemplateID:   req.DefaultRootTemplateID,
		DefaultDeriveTemplateID: req.DefaultDeriveTemplateID,
		ExpectedRevision:        req.ExpectedRevision,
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

// Open は、PC の画面でプロジェクトを開いたことを記録する（設計書の「表示の記録を保存する」の op=open）。
// 画面がプロジェクトの画面に入ったときに1回だけ呼ぶ。
func (s *ProjectService) Open(ctx context.Context, req OpenProjectRequest) error {
	if err := s.uc.Open(ctx, usecase.OpenProjectInput{ProjectID: req.ProjectID}); err != nil {
		return toAppError(ctx, err, fallbackSaveFailed)
	}

	return nil
}

// PreviewDelete は、削除すると一緒に消える元の動画と派生の本数を返す（設計書の「プロジェクトを削除する」の confirm=false）。
func (s *ProjectService) PreviewDelete(
	ctx context.Context,
	req PreviewDeleteProjectRequest,
) (*PreviewDeleteProjectResponse, error) {
	out, err := s.uc.PreviewDelete(ctx, usecase.PreviewDeleteProjectInput{ProjectID: req.ProjectID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &PreviewDeleteProjectResponse{RootCount: out.RootCount, DerivedCount: out.DerivedCount}, nil
}

// Delete はプロジェクトを削除する（設計書の「プロジェクトを削除する」の confirm=true）。公開中だったときは、行をまだ消さずに
// 削除中にしたと答える。
func (s *ProjectService) Delete(ctx context.Context, req DeleteProjectRequest) (*DeleteProjectResponse, error) {
	out, err := s.uc.Delete(ctx, usecase.DeleteProjectInput{ProjectID: req.ProjectID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &DeleteProjectResponse{Deleting: out.Deleting}, nil
}
