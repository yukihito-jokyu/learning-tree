package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// projectUsecase は ProjectService が使う、PC のプロジェクトを見る操作。
type projectUsecase interface {
	List(ctx context.Context) (*usecase.ProjectListOutput, error)
}

// ProjectService は、画面から呼ぶプロジェクトの操作（ui.md の「スマホアプリ プロジェクトと動画」）。
type ProjectService struct {
	uc projectUsecase
}

// NewProjectService は ProjectService を作る。
func NewProjectService(uc projectUsecase) *ProjectService {
	return &ProjectService{uc: uc}
}

// List は、PC のプロジェクトの一覧を返す（設計書の「スマホの操作を取り次ぐ」の list_projects）。
// 読めなければ DEVICE_NOT_PAIRED・UNAUTHORIZED・PC_OFFLINE・RESULT_UNKNOWN・RELAY_UNAVAILABLE か、PC のコードを返す。
func (s *ProjectService) List(ctx context.Context) (*ProjectListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	res := newProjectListResponse(out)

	return &res, nil
}
