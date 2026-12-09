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

// listProjectsResponse は list_projects の result（作業役の案（人の確認待ち、#78））。
type listProjectsResponse struct {
	Items      []projectItem `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

// projectItem は list_projects の1件。
type projectItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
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
		out.Items = append(
			out.Items,
			usecase.ProjectSummary{ID: item.ID, Name: item.Name, Description: item.Description},
		)
	}

	return out, nil
}
