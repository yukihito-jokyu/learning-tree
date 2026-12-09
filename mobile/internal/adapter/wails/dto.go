package wails

import "github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"

// PairDeviceRequest は、コードでスマホをつなぐときの入力。
type PairDeviceRequest struct {
	Code string `json:"code"`
}

// DeviceResponse は、画面に返すこのスマホのつなぎ込みの状態。鍵は渡さない。
type DeviceResponse struct {
	Paired bool `json:"paired"`
}

func newDeviceResponse(out *usecase.DeviceOutput) DeviceResponse {
	return DeviceResponse{Paired: out.Paired}
}

// ProjectResponse は、画面に返すプロジェクトの一覧の1件。videoCount は動画の本数、making は作成中の動画があるか。
// defaultRootTemplateId・defaultDeriveTemplateId は頼む画面のテンプレートの初めの選択に使う既定で、選んでいなければ null。
type ProjectResponse struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Description             string  `json:"description"`
	VideoCount              int64   `json:"videoCount"`
	Making                  bool    `json:"making"`
	DefaultRootTemplateID   *string `json:"defaultRootTemplateId"`
	DefaultDeriveTemplateID *string `json:"defaultDeriveTemplateId"`
}

// ProjectListResponse は、画面に返すプロジェクトの一覧（PC で最近開いた順）。
type ProjectListResponse struct {
	Items []ProjectResponse `json:"items"`
}

func newProjectListResponse(out *usecase.ProjectListOutput) ProjectListResponse {
	res := ProjectListResponse{Items: make([]ProjectResponse, 0, len(out.Items))}
	for _, p := range out.Items {
		res.Items = append(res.Items, ProjectResponse{
			ID:                      p.ID,
			Name:                    p.Name,
			Description:             p.Description,
			VideoCount:              p.VideoCount,
			Making:                  p.Making,
			DefaultRootTemplateID:   nullIfEmpty(p.DefaultRootTemplateID),
			DefaultDeriveTemplateID: nullIfEmpty(p.DefaultDeriveTemplateID),
		})
	}

	return res
}

// ListVideoRequest は、動画の一覧を見るプロジェクト。
type ListVideoRequest struct {
	ProjectID string `json:"projectId"`
}

// VideoResponse は、画面に返す動画の一覧の1件。元の動画では parentVideoId・cutTimeMs・term が null、
// YouTube に上がっていなければ youtubeVideoId が null。depth は元の動画を0とした深さ。failed は作成の依頼が失敗した作成中の動画。
type VideoResponse struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	State          string  `json:"state"`
	ParentVideoID  *string `json:"parentVideoId"`
	CutTimeMs      *int64  `json:"cutTimeMs"`
	Term           *string `json:"term"`
	DurationMs     int64   `json:"durationMs"`
	Depth          int64   `json:"depth"`
	YouTubeVideoID *string `json:"youTubeVideoId"`
	Failed         bool    `json:"failed"`
}

// VideoListResponse は、画面に返す動画の一覧（親の下に派生が続く順）。
type VideoListResponse struct {
	Items []VideoResponse `json:"items"`
}

func newVideoListResponse(out *usecase.VideoListOutput) VideoListResponse {
	res := VideoListResponse{Items: make([]VideoResponse, 0, len(out.Items))}
	for _, v := range out.Items {
		item := VideoResponse{
			ID:         v.ID,
			Title:      v.Title,
			State:      v.State,
			DurationMs: v.DurationMs,
			Depth:      v.Depth,
			Failed:     v.Failed,
		}

		if v.ParentVideoID != "" {
			item.ParentVideoID = &v.ParentVideoID
			item.CutTimeMs = &v.CutTimeMs
			item.Term = &v.Term
		}

		if v.YouTubeVideoID != "" {
			item.YouTubeVideoID = &v.YouTubeVideoID
		}

		res.Items = append(res.Items, item)
	}

	return res
}

// ListTemplateRequest は、頼む画面のテンプレートの種類（root か derive）。
type ListTemplateRequest struct {
	Kind string `json:"kind"`
}

// TemplateResponse は、画面に返すテンプレートの選択肢の1件。isDefault は、どれかのプロジェクトの既定か。
type TemplateResponse struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	LengthLabel string `json:"lengthLabel"`
	IsDefault   bool   `json:"isDefault"`
}

// TemplateListResponse は、画面に返す PC の保存済みのテンプレートの一覧。
type TemplateListResponse struct {
	Items []TemplateResponse `json:"items"`
}

func templateResponses(out *usecase.TemplateListOutput) []TemplateResponse {
	items := make([]TemplateResponse, 0, len(out.Items))
	for _, t := range out.Items {
		items = append(items, TemplateResponse(t))
	}

	return items
}

// CreateRequestRequest は、頼む画面から送る依頼。clientRequestId は画面が作った UUID で、答えが分からなかった送り直しでは
// 同じ値を送る。title・description は root だけ、parentVideoId・cutTimeMs・term は derive だけで使う。agent は null なら
// PC の設定の既定の作成の AI にする。
type CreateRequestRequest struct {
	ClientRequestID string  `json:"clientRequestId"`
	Kind            string  `json:"kind"`
	ProjectID       string  `json:"projectId"`
	TemplateID      string  `json:"templateId"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	ParentVideoID   string  `json:"parentVideoId"`
	CutTimeMs       int64   `json:"cutTimeMs"`
	Term            string  `json:"term"`
	Agent           *string `json:"agent"`
}

// CreateRequestResponse は、PC の作成キューに入った依頼と動画の ID。duplicate は、前に送った同じ依頼が返ったこと。
type CreateRequestResponse struct {
	RequestID string `json:"requestId"`
	VideoID   string `json:"videoId"`
	Duplicate bool   `json:"duplicate"`
}

// nullIfEmpty は、空の文字列を null にする。
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
