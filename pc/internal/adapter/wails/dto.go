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

// UpdateProjectRequest はプロジェクトの名前と説明を直すときの入力。ExpectedRevision は画面が持っている版。
// 既定のテンプレート（#26）と声はまだ受けない。
type UpdateProjectRequest struct {
	ProjectID        string  `json:"projectId"`
	Name             string  `json:"name"`
	Description      *string `json:"description"`
	ExpectedRevision int64   `json:"expectedRevision"`
}

// UpdateProjectResponse は画面に返す、直したプロジェクトの ID と保存後の版（設計書の「プロジェクトを作る・直す」の success の項目）。
type UpdateProjectResponse struct {
	ProjectID string `json:"projectId"`
	Revision  int64  `json:"revision"`
}

// PreviewDeleteProjectRequest は、プロジェクトを削除する前に本数を数えるときの入力（設計書の「プロジェクトを削除する」の confirm=false）。
// confirm の値で答えの形が変わるので、op の値ごとに関数を分ける決まりにならって、confirm の値ごとに関数を分ける。
type PreviewDeleteProjectRequest struct {
	ProjectID string `json:"projectId"`
}

// PreviewDeleteProjectResponse は画面に返す、削除すると一緒に消える本数（設計書の「プロジェクトを削除する」の preview の項目）。
type PreviewDeleteProjectResponse struct {
	RootCount    int64 `json:"rootCount"`
	DerivedCount int64 `json:"derivedCount"`
}

// DeleteProjectRequest はプロジェクトを削除するときの入力（設計書の「プロジェクトを削除する」の confirm=true）。
type DeleteProjectRequest struct {
	ProjectID string `json:"projectId"`
}

// ProjectResponse は画面に返すプロジェクトの一覧の1件（設計書の「記録を読み取る」の op=projects の、表示に要る列）。
// 一覧の画面から直すので、直すときに送る版（revision）も入れる。
type ProjectResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Revision    int64  `json:"revision"`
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
		Revision:    out.Revision,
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
