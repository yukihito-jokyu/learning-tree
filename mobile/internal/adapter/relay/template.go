package relay

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// listTemplatesRequest は list_templates の payload。template_kind は絞るときだけ、cursor は続きを取るときだけ送る。
type listTemplatesRequest struct {
	TemplateKind string `json:"template_kind,omitempty"`
	Cursor       string `json:"cursor,omitempty"`
}

// listTemplatesResponse は list_templates の result（保存済みのテンプレートだけ。人が決めた（2026-12-10、PR #270 の質問で答えた））。
type listTemplatesResponse struct {
	Items      []templateItem `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

// templateItem は list_templates の1件。
type templateItem struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	LengthLabel string `json:"length_label"`
	IsDefault   bool   `json:"is_default"`
}

// ListTemplates は、PC の保存済みのテンプレートの一覧の1回分を頼む。
func (c *Client) ListTemplates(
	ctx context.Context,
	d *device.Device,
	p usecase.ListTemplatesParams,
) (*usecase.ListTemplatesResult, error) {
	var res listTemplatesResponse

	req := listTemplatesRequest{TemplateKind: p.Kind, Cursor: p.Cursor}
	if err := c.op(ctx, d, "list_templates", req, &res); err != nil {
		return nil, err
	}

	out := &usecase.ListTemplatesResult{
		Items:      make([]usecase.TemplateSummary, 0, len(res.Items)),
		NextCursor: stringOf(res.NextCursor),
	}
	for _, item := range res.Items {
		out.Items = append(out.Items, usecase.TemplateSummary(item))
	}

	return out, nil
}
