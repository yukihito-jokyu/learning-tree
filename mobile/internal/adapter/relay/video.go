package relay

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// listVideosRequest は list_videos の payload。cursor は続きを取るときだけ送る。
type listVideosRequest struct {
	ProjectID string `json:"project_id"`
	Cursor    string `json:"cursor,omitempty"`
}

// listVideosResponse は list_videos の result（人が決めた（2026-12-09、PR #260 の質問で答えた））。
// 元の動画では parent_video_id・cut_time_ms・term が null、YouTube に上がっていなければ youtube_video_id が null。
// reflect は次の反映で載る動画の理由（fixed か new。ほかは null。この2つに反映の文を出すことは人が決めた（2026-12-12、
// #306 の質問で答えた）。名前は作業役の案（人の確認待ち、#306））。項目の無い前の版の PC からは空で読む。
type listVideosResponse struct {
	Items      []videoItem `json:"items"`
	NextCursor *string     `json:"next_cursor"`
}

// videoItem は list_videos の1件。
type videoItem struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	State          string  `json:"state"`
	ParentVideoID  *string `json:"parent_video_id"`
	CutTimeMs      *int64  `json:"cut_time_ms"`
	Term           *string `json:"term"`
	DurationMs     int64   `json:"duration_ms"`
	Depth          int64   `json:"depth"`
	YouTubeVideoID *string `json:"youtube_video_id"`
	Reflect        *string `json:"reflect"`
	Failed         bool    `json:"failed"`
}

// ListVideos は、プロジェクトの動画の一覧の1回分を頼む。
func (c *Client) ListVideos(
	ctx context.Context,
	d *device.Device,
	p usecase.ListVideosParams,
) (*usecase.ListVideosResult, error) {
	var res listVideosResponse

	req := listVideosRequest{ProjectID: p.ProjectID, Cursor: p.Cursor}
	if err := c.op(ctx, d, "list_videos", req, &res); err != nil {
		return nil, err
	}

	out := &usecase.ListVideosResult{
		Items:      make([]usecase.VideoSummary, 0, len(res.Items)),
		NextCursor: stringOf(res.NextCursor),
	}
	for _, item := range res.Items {
		out.Items = append(out.Items, usecase.VideoSummary{
			ID:             item.ID,
			Title:          item.Title,
			State:          item.State,
			ParentVideoID:  stringOf(item.ParentVideoID),
			CutTimeMs:      int64Of(item.CutTimeMs),
			Term:           stringOf(item.Term),
			DurationMs:     item.DurationMs,
			Depth:          item.Depth,
			YouTubeVideoID: stringOf(item.YouTubeVideoID),
			Reflect:        stringOf(item.Reflect),
			Failed:         item.Failed,
		})
	}

	return out, nil
}
