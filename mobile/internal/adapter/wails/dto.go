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

// UpdateNotifyRequest は、設定の「お知らせ」の区画のスイッチ「できたら知らせる」の、切り替えた後の値。
type UpdateNotifyRequest struct {
	Enabled bool `json:"enabled"`
}

// NotifyResponse は、設定の「お知らせ」の区画に示すもの。state は on（受け取る）・preparing（準備中）・off（受けない）、
// reason は受けない・準備中の理由（disabled・not_permitted・no_destination・not_paired・waiting_destination・not_sent。受け取るときは空）。
type NotifyResponse struct {
	Enabled bool   `json:"enabled"`
	State   string `json:"state"`
	Reason  string `json:"reason"`
}

func newNotifyResponse(out *usecase.DeviceNotifyOutput) NotifyResponse {
	return NotifyResponse{Enabled: out.Enabled, State: out.State, Reason: out.Reason}
}

// UnpairDeviceResponse は、このスマホを外した結果。端末の鍵は消してある。pcUnpaired は PC の記録でも外したかで、false なら
// 画面は「PCの一覧からも外してください」と示す。
type UnpairDeviceResponse struct {
	PCUnpaired bool `json:"pcUnpaired"`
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
// YouTube に上がっていなければ youtubeVideoId が null。youTubeOutdated は前の内容の版だけが YouTube に上がっている動画
// （公開中に手直しして、次の反映を待つ）。depth は元の動画を0とした深さ。failed は作成の依頼が失敗した作成中の動画。
type VideoResponse struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	State           string  `json:"state"`
	ParentVideoID   *string `json:"parentVideoId"`
	CutTimeMs       *int64  `json:"cutTimeMs"`
	Term            *string `json:"term"`
	DurationMs      int64   `json:"durationMs"`
	Depth           int64   `json:"depth"`
	YouTubeVideoID  *string `json:"youTubeVideoId"`
	YouTubeOutdated bool    `json:"youTubeOutdated"`
	Failed          bool    `json:"failed"`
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

			YouTubeOutdated: v.YouTubeOutdated,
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

// CreateRequestRequest は、頼む画面と手直しの画面から送る依頼。clientRequestId は画面が作った UUID で、答えが分からなかった
// 送り直しでは同じ値を送る。title・description は root だけ、parentVideoId・cutTimeMs・term は derive だけ、videoId・
// instruction は instruct_fix だけで使う。agent は null なら PC の設定の既定の作成の AI にする。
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
	VideoID         string  `json:"videoId"`
	Instruction     string  `json:"instruction"`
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

// RequestResponse は、キューの画面に返す作成キューの依頼の1件。kind・state・stage は PC の値のまま。stage と startedAt
// （処理役が取り出した日時。UTC のミリ秒）は作成中だけ、errorSummary は失敗の要約が在るときだけ入れ、ほかは null。
type RequestResponse struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	State         string  `json:"state"`
	Title         string  `json:"title"`
	QueuePosition int64   `json:"queuePosition"`
	Stage         *string `json:"stage"`
	StartedAt     *int64  `json:"startedAt"`
	ErrorSummary  *string `json:"errorSummary"`
}

// RequestListResponse は、キューの画面に返す PC の作成キューの依頼の一覧（PC の待ちの並びの順。取り消し済みは含まない）。
type RequestListResponse struct {
	Items []RequestResponse `json:"items"`
}

func newRequestListResponse(out *usecase.RequestListOutput) RequestListResponse {
	res := RequestListResponse{Items: make([]RequestResponse, 0, len(out.Items))}
	for _, r := range out.Items {
		item := RequestResponse{
			ID:            r.ID,
			Kind:          r.Kind,
			State:         r.State,
			Title:         r.Title,
			QueuePosition: r.QueuePosition,
			Stage:         nullIfEmpty(r.Stage),
			ErrorSummary:  nullIfEmpty(r.ErrorSummary),
		}
		if !r.StartedAt.IsZero() {
			started := r.StartedAt.UnixMilli()
			item.StartedAt = &started
		}

		res.Items = append(res.Items, item)
	}

	return res
}

// CancelRequestRequest は、キューの画面から取り消す依頼。
type CancelRequestRequest struct {
	RequestID string `json:"requestId"`
}

// CancelRequestResponse は、取り消した後の依頼の状態（canceled か canceling）。
type CancelRequestResponse struct {
	State string `json:"state"`
}

// RetryRequestRequest は、キューの画面からもう一度試す失敗した依頼。
type RetryRequestRequest struct {
	RequestID string `json:"requestId"`
}

// RetryRequestResponse は、待ちに戻した依頼の新しい待ちの並び（今の最大 + 1）。
type RetryRequestResponse struct {
	QueuePosition int64 `json:"queuePosition"`
}

// ListFixContentVideoRequest は、手直しの中身を読む動画。
type ListFixContentVideoRequest struct {
	VideoID string `json:"videoId"`
}

// VideoFixElementResponse は、画面に返す手直しの1つの要素。kind は text・code・narration のどれか。
type VideoFixElementResponse struct {
	ElementID string `json:"elementId"`
	Kind      string `json:"kind"`
	Value     string `json:"value"`
}

// VideoFixSceneResponse は、画面に返す手直しの1つの場面。texts は場面の文字、narrations はナレーションの文。
type VideoFixSceneResponse struct {
	SceneID    string                    `json:"sceneId"`
	Texts      []VideoFixElementResponse `json:"texts"`
	Narrations []VideoFixElementResponse `json:"narrations"`
}

// VideoFixContentResponse は、画面に返す手直しの中身（場面の配列と内容の版）。
type VideoFixContentResponse struct {
	ContentRevision int64                   `json:"contentRevision"`
	Scenes          []VideoFixSceneResponse `json:"scenes"`
}

// VideoEditRequest は、画面で直した1つの要素。target は text か narration。
type VideoEditRequest struct {
	SceneID   string `json:"sceneId"`
	Target    string `json:"target"`
	ElementID string `json:"elementId"`
	Value     string `json:"value"`
}

// UpdateVideoRequest は、手直しの画面から送る保存。clientRequestId は画面が作った UUID で、答えが分からなかった送り直しでは
// 同じ値を送る。expectedContentRevision は読んだときの内容の版。
type UpdateVideoRequest struct {
	ClientRequestID         string             `json:"clientRequestId"`
	VideoID                 string             `json:"videoId"`
	ExpectedContentRevision int64              `json:"expectedContentRevision"`
	Edits                   []VideoEditRequest `json:"edits"`
}

// UpdateVideoResponse は、保存後の内容の版と、ナレーションを直したときの声の作り直しの依頼の ID（文字だけなら null）。
type UpdateVideoResponse struct {
	ContentRevision int64   `json:"contentRevision"`
	RequestID       *string `json:"requestId"`
}

func newVideoFixContentResponse(out *usecase.VideoFixContentOutput) VideoFixContentResponse {
	scenes := make([]VideoFixSceneResponse, 0, len(out.Scenes))
	for _, s := range out.Scenes {
		scenes = append(scenes, VideoFixSceneResponse{
			SceneID:    s.SceneID,
			Texts:      newVideoFixElementResponses(s.Texts),
			Narrations: newVideoFixElementResponses(s.Narrations),
		})
	}

	return VideoFixContentResponse{ContentRevision: out.ContentRevision, Scenes: scenes}
}

func newVideoFixElementResponses(elements []usecase.FixElement) []VideoFixElementResponse {
	out := make([]VideoFixElementResponse, 0, len(elements))
	for _, e := range elements {
		out = append(out, VideoFixElementResponse(e))
	}

	return out
}
