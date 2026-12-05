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
