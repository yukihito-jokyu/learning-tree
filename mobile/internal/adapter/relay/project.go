package relay

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// listProjectsRequest は list_projects の payload。cursor は続きを取るときだけ送る。
type listProjectsRequest struct {
	Cursor string `json:"cursor,omitempty"`
}

// listProjectsResponse は list_projects の result（人が決めた（2026-12-09、PR #260 の質問で答えた））。
type listProjectsResponse struct {
	Items      []projectItem `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

// projectItem は list_projects の1件。default_root_template_id・default_derive_template_id は、選んでいなければ null。
type projectItem struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Description             string  `json:"description"`
	VideoCount              int64   `json:"video_count"`
	Making                  bool    `json:"making"`
	DefaultRootTemplateID   *string `json:"default_root_template_id"`
	DefaultDeriveTemplateID *string `json:"default_derive_template_id"`
}

// ListProjects は、PC のプロジェクトの一覧の1回分を頼む。
func (c *Client) ListProjects(
	ctx context.Context,
	d *device.Device,
	p usecase.ListProjectsParams,
) (*usecase.ListProjectsResult, error) {
	var res listProjectsResponse
	if err := c.op(ctx, d, "list_projects", listProjectsRequest{Cursor: p.Cursor}, &res); err != nil {
		return nil, err
	}

	out := &usecase.ListProjectsResult{
		Items:      make([]usecase.ProjectSummary, 0, len(res.Items)),
		NextCursor: stringOf(res.NextCursor),
	}
	for _, item := range res.Items {
		out.Items = append(out.Items, usecase.ProjectSummary{
			ID:                      item.ID,
			Name:                    item.Name,
			Description:             item.Description,
			VideoCount:              item.VideoCount,
			Making:                  item.Making,
			DefaultRootTemplateID:   stringOf(item.DefaultRootTemplateID),
			DefaultDeriveTemplateID: stringOf(item.DefaultDeriveTemplateID),
		})
	}

	return out, nil
}
