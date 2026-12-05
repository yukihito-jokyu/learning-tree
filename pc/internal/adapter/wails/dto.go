package wails

import "github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"

// UpdateAppSettingRequest は設定を1つ保存するときの入力。
type UpdateAppSettingRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// AppSettingResponse は画面に返す設定の1つ。
type AppSettingResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// AppSettingListResponse は画面に返す設定の一覧。
type AppSettingListResponse struct {
	Items []AppSettingResponse `json:"items"`
}

func newAppSettingResponse(out usecase.AppSettingOutput) AppSettingResponse {
	return AppSettingResponse{Key: out.Key, Value: out.Value}
}

// CreateProjectRequest はプロジェクトを作るときの入力。既定のテンプレート（#26）と声はまだ受けない。
type CreateProjectRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// ProjectResponse は画面に返す、保存したプロジェクトの ID と版。
type ProjectResponse struct {
	ProjectID string `json:"projectId"`
	Revision  int64  `json:"revision"`
}

// OpenProjectRequest はプロジェクトを開くときの入力。
type OpenProjectRequest struct {
	ProjectID string `json:"projectId"`
}

// ProjectSummaryResponse は、一覧と開いた画面に出すプロジェクト（設計書の「記録を読み取る」の op=projects の、表示に要る列）。
type ProjectSummaryResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"createdAt"`
	OpenedAt    int64  `json:"openedAt"`
}

// ProjectListResponse は画面に返すプロジェクトの一覧。最近開いた順に並ぶ。
type ProjectListResponse struct {
	Items []ProjectSummaryResponse `json:"items"`
}

func newProjectSummaryResponse(out usecase.ProjectOutput) ProjectSummaryResponse {
	return ProjectSummaryResponse{
		ID:          out.ID,
		Name:        out.Name,
		Description: out.Description,
		CreatedAt:   out.CreatedAt.UnixMilli(),
		OpenedAt:    out.OpenedAt.UnixMilli(),
	}
}

func newProjectListResponse(out *usecase.ProjectListOutput) ProjectListResponse {
	res := ProjectListResponse{Items: make([]ProjectSummaryResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, newProjectSummaryResponse(item))
	}

	return res
}
