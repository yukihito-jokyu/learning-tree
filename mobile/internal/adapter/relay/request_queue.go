package relay

import (
	"context"
	"time"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// listQueueRequest は list_queue の payload。cursor は続きを取るときだけ送る。
type listQueueRequest struct {
	Cursor string `json:"cursor,omitempty"`
}

// listQueueResponse は list_queue の result。
type listQueueResponse struct {
	Items      []queueItem `json:"items"`
	NextCursor *string     `json:"next_cursor"`
}

// queueItem は list_queue の1件。stage・started_at は作成中だけ、error_summary は失敗の要約が在るときだけ入り、ほかは null
// （人が決めた（2026-12-10、PR #276 の質問で答えた））。started_at は RFC 3339 で、読めなければ答え全体を読めないものとする。
type queueItem struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	State         string     `json:"state"`
	Title         string     `json:"title"`
	QueuePosition int64      `json:"queue_position"`
	Stage         *string    `json:"stage"`
	StartedAt     *time.Time `json:"started_at"`
	ErrorSummary  *string    `json:"error_summary"`
}

// requestIDPayload は cancel_request と retry_request の payload（設計書の「依頼を取り消す」「失敗した依頼をもう一度試す」）。
type requestIDPayload struct {
	RequestID string `json:"request_id"`
}

// cancelRequestResponse は cancel_request の result。
type cancelRequestResponse struct {
	State string `json:"state"`
}

// retryRequestResponse は retry_request の result。
type retryRequestResponse struct {
	QueuePosition int64 `json:"queue_position"`
}

// ListQueue は、PC の作成キューの依頼の一覧の1回分を頼む。
func (c *Client) ListQueue(
	ctx context.Context,
	d *device.Device,
	p usecase.ListQueueParams,
) (*usecase.ListQueueResult, error) {
	var res listQueueResponse
	if err := c.op(ctx, d, "list_queue", listQueueRequest(p), &res); err != nil {
		return nil, err
	}

	out := &usecase.ListQueueResult{
		Items:      make([]usecase.RequestSummary, 0, len(res.Items)),
		NextCursor: stringOf(res.NextCursor),
	}
	for _, item := range res.Items {
		summary := usecase.RequestSummary{
			ID:            item.ID,
			Kind:          item.Kind,
			State:         item.State,
			Title:         item.Title,
			QueuePosition: item.QueuePosition,
			Stage:         stringOf(item.Stage),
			ErrorSummary:  stringOf(item.ErrorSummary),
		}
		if item.StartedAt != nil {
			summary.StartedAt = *item.StartedAt
		}

		out.Items = append(out.Items, summary)
	}

	return out, nil
}

// CancelRequest は、PC に依頼を取り消すよう頼む。
func (c *Client) CancelRequest(
	ctx context.Context,
	d *device.Device,
	p usecase.CancelRequestParams,
) (*usecase.CancelRequestResult, error) {
	var res cancelRequestResponse
	if err := c.op(ctx, d, "cancel_request", requestIDPayload(p), &res); err != nil {
		return nil, err
	}

	return &usecase.CancelRequestResult{State: res.State}, nil
}

// RetryRequest は、PC に失敗した依頼をもう一度試すよう頼む。
func (c *Client) RetryRequest(
	ctx context.Context,
	d *device.Device,
	p usecase.RetryRequestParams,
) (*usecase.RetryRequestResult, error) {
	var res retryRequestResponse
	if err := c.op(ctx, d, "retry_request", requestIDPayload(p), &res); err != nil {
		return nil, err
	}

	return &usecase.RetryRequestResult{QueuePosition: res.QueuePosition}, nil
}
