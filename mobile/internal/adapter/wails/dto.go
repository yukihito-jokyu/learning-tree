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
type ProjectResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	VideoCount  int64  `json:"videoCount"`
	Making      bool   `json:"making"`
}

// ProjectListResponse は、画面に返すプロジェクトの一覧（PC で最近開いた順）。
type ProjectListResponse struct {
	Items []ProjectResponse `json:"items"`
}

func newProjectListResponse(out *usecase.ProjectListOutput) ProjectListResponse {
	res := ProjectListResponse{Items: make([]ProjectResponse, 0, len(out.Items))}
	for _, p := range out.Items {
		res.Items = append(res.Items, ProjectResponse(p))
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
