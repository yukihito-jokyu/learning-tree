package relay

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// getFixContentRequest は get_fix_content の payload（設計書の「記録を読み取る」の op=fix_content の video_id）。
type getFixContentRequest struct {
	VideoID string `json:"video_id"`
}

// getFixContentResponse は get_fix_content の result（場面の配列と内容の版）。
type getFixContentResponse struct {
	ContentRevision int64          `json:"content_revision"`
	Scenes          []fixSceneItem `json:"scenes"`
}

// fixSceneItem は、手直しの中身の1つの場面。
type fixSceneItem struct {
	SceneID    string           `json:"scene_id"`
	Texts      []fixElementItem `json:"texts"`
	Narrations []fixElementItem `json:"narrations"`
}

// fixElementItem は、手直しの中身の1つの要素（kind は text・code・narration）。
type fixElementItem struct {
	ElementID string `json:"element_id"`
	Kind      string `json:"kind"`
	Value     string `json:"value"`
}

// saveFixRequest は save_fix の payload（設計書の「手直しを保存する（画面で直す）」の要求の項目）。
type saveFixRequest struct {
	VideoID                 string        `json:"video_id"`
	ExpectedContentRevision int64         `json:"expected_content_revision"`
	Edits                   []fixEditItem `json:"edits"`
}

// fixEditItem は、save_fix の直した1つの要素。
type fixEditItem struct {
	SceneID   string `json:"scene_id"`
	Target    string `json:"target"`
	ElementID string `json:"element_id"`
	Value     string `json:"value"`
}

// saveFixResponse は save_fix の result。request_id は文字だけの直しなら null。
type saveFixResponse struct {
	ContentRevision int64   `json:"content_revision"`
	RequestID       *string `json:"request_id"`
}

// GetFixContent は、動画の手直しの中身を頼む。
func (c *Client) GetFixContent(
	ctx context.Context,
	d *device.Device,
	p usecase.GetFixContentParams,
) (*usecase.GetFixContentResult, error) {
	var res getFixContentResponse
	if err := c.op(ctx, d, "get_fix_content", getFixContentRequest(p), &res); err != nil {
		return nil, err
	}

	out := &usecase.GetFixContentResult{
		ContentRevision: res.ContentRevision,
		Scenes:          make([]usecase.FixScene, 0, len(res.Scenes)),
	}
	for _, s := range res.Scenes {
		out.Scenes = append(out.Scenes, usecase.FixScene{
			SceneID:    s.SceneID,
			Texts:      fixElementsOf(s.Texts),
			Narrations: fixElementsOf(s.Narrations),
		})
	}

	return out, nil
}

func fixElementsOf(items []fixElementItem) []usecase.FixElement {
	out := make([]usecase.FixElement, 0, len(items))
	for _, item := range items {
		out = append(out, usecase.FixElement(item))
	}

	return out
}

// SaveFix は、直した文の保存を頼む。client_request_id を付けて送る。
func (c *Client) SaveFix(
	ctx context.Context,
	d *device.Device,
	p usecase.SaveFixParams,
) (*usecase.SaveFixResult, error) {
	payload := saveFixRequest{
		VideoID:                 p.VideoID,
		ExpectedContentRevision: p.ExpectedContentRevision,
		Edits:                   make([]fixEditItem, 0, len(p.Edits)),
	}
	for _, e := range p.Edits {
		payload.Edits = append(payload.Edits, fixEditItem(e))
	}

	var res saveFixResponse

	req := opRequest{Op: "save_fix", Payload: payload, ClientRequestID: p.ClientRequestID}
	if err := c.send(ctx, d, req, &res); err != nil {
		return nil, err
	}

	return &usecase.SaveFixResult{ContentRevision: res.ContentRevision, RequestID: stringOf(res.RequestID)}, nil
}
