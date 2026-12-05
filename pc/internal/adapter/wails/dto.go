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

// CreateProjectResponse は画面に返す、作ったプロジェクトの ID と版（設計書の「プロジェクトを作る・直す」の success の項目）。
// 一覧の1件（ProjectResponse）と項目が違うので、動詞を付けて分ける（rules 4.2）。
type CreateProjectResponse struct {
	ProjectID string `json:"projectId"`
	Revision  int64  `json:"revision"`
}

// ProjectResponse は画面に返すプロジェクトの一覧の1件（設計書の「記録を読み取る」の op=projects の、表示に要る列）。
type ProjectResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"createdAt"`
	OpenedAt    int64  `json:"openedAt"`
}

// ProjectListResponse は画面に返すプロジェクトの一覧。最近開いた順に並ぶ。
type ProjectListResponse struct {
	Items []ProjectResponse `json:"items"`
}

func newProjectResponse(out usecase.ProjectOutput) ProjectResponse {
	return ProjectResponse{
		ID:          out.ID,
		Name:        out.Name,
		Description: out.Description,
		CreatedAt:   out.CreatedAt.UnixMilli(),
		OpenedAt:    out.OpenedAt.UnixMilli(),
	}
}

func newProjectListResponse(out *usecase.ProjectListOutput) ProjectListResponse {
	res := ProjectListResponse{Items: make([]ProjectResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, newProjectResponse(item))
	}

	return res
}
