package relay

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

var errUnknownKind = errors.New("relay: unknown request kind")

// createRootPayload は、元の動画の create_request の payload（設計書の「作成キューに入れる依頼を作る」の kind=root の項目）。
// agent は空なら送らず、PC の設定の既定にする。スマホは model を送らない。
type createRootPayload struct {
	Kind        string `json:"kind"`
	ProjectID   string `json:"project_id"`
	TemplateID  string `json:"template_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Agent       string `json:"agent,omitempty"`
}

// createDerivePayload は、派生の create_request の payload（kind=derive の項目）。
type createDerivePayload struct {
	Kind          string `json:"kind"`
	ProjectID     string `json:"project_id"`
	TemplateID    string `json:"template_id"`
	ParentVideoID string `json:"parent_video_id"`
	CutTimeMs     int64  `json:"cut_time_ms"`
	Term          string `json:"term"`
	Agent         string `json:"agent,omitempty"`
}

// createInstructFixPayload は、指示での手直しの create_request の payload（kind=instruct_fix の項目。テンプレートは送らない）。
type createInstructFixPayload struct {
	Kind        string `json:"kind"`
	ProjectID   string `json:"project_id"`
	VideoID     string `json:"video_id"`
	Instruction string `json:"instruction"`
	Agent       string `json:"agent,omitempty"`
}

// createRequestResponse は create_request の result（duplicate は人が決めた（2026-12-10、PR #270 の質問で答えた））。
type createRequestResponse struct {
	RequestID string `json:"request_id"`
	VideoID   string `json:"video_id"`
	Duplicate bool   `json:"duplicate"`
}

// CreateRequest は、PC の作成キューに依頼を入れるよう頼む。client_request_id を付けて送る。
// root・derive・instruct_fix のほかの kind は送らずに usecase.ErrInvalidInput を返す。
func (c *Client) CreateRequest(
	ctx context.Context,
	d *device.Device,
	p usecase.CreateRequestParams,
) (*usecase.CreateRequestResult, error) {
	var payload any

	switch p.Kind {
	case "root":
		payload = createRootPayload{
			Kind: p.Kind, ProjectID: p.ProjectID, TemplateID: p.TemplateID, Title: p.Title, Description: p.Description,
			Agent: p.Agent,
		}

	case "derive":
		payload = createDerivePayload{
			Kind: p.Kind, ProjectID: p.ProjectID, TemplateID: p.TemplateID, ParentVideoID: p.ParentVideoID,
			CutTimeMs: p.CutTimeMs, Term: p.Term, Agent: p.Agent,
		}

	case "instruct_fix":
		payload = createInstructFixPayload{
			Kind: p.Kind, ProjectID: p.ProjectID, VideoID: p.VideoID, Instruction: p.Instruction, Agent: p.Agent,
		}

	default:
		return nil, fmt.Errorf("%w: %q: %w", errUnknownKind, p.Kind, usecase.ErrInvalidInput)
	}

	var res createRequestResponse

	req := opRequest{Op: "create_request", Payload: payload, ClientRequestID: p.ClientRequestID}
	if err := c.send(ctx, d, req, &res); err != nil {
		return nil, err
	}

	out := usecase.CreateRequestResult(res)

	return &out, nil
}
