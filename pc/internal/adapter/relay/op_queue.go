package relay

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// queueOperator は、作成キューの一覧・取り消し・もう一度試すの usecase（設計書の「記録を読み取る」の op=queue、
// 「依頼を取り消す」「失敗した依頼をもう一度試す」）。
type queueOperator interface {
	List(ctx context.Context) (*usecase.RequestListOutput, error)
	Cancel(ctx context.Context, in usecase.CancelRequestInput) (*usecase.CancelRequestOutput, error)
	Retry(ctx context.Context, in usecase.RetryRequestInput) (*usecase.RetryRequestOutput, error)
}

const (
	// fieldRequestID は、cancel_request と retry_request の依頼の項目。
	fieldRequestID = "request_id"
	// startedAtLayout は、started_at の形（UTC のミリ秒までの RFC 3339）。
	startedAtLayout = "2006-01-02T15:04:05.000Z07:00"
)

// queueItem は、list_queue の1件（設計書の op=queue の依頼の項目のうち、スマホのキューの画面に要るもの。
// stage・started_at は作成中だけ、error_summary は失敗の要約が在るときだけ入れ、ほかは null。人が決めた（2026-12-10、PR #276 の質問で答えた））。
type queueItem struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	State         string  `json:"state"`
	Title         string  `json:"title"`
	QueuePosition int64   `json:"queue_position"`
	Stage         *string `json:"stage"`
	StartedAt     *string `json:"started_at"`
	ErrorSummary  *string `json:"error_summary"`
}

// canceledItem は cancel_request の result（設計書の「依頼を取り消す」の canceled_now・cancel_started の state）。
type canceledItem struct {
	State string `json:"state"`
}

// retriedItem は retry_request の result（設計書の「失敗した依頼をもう一度試す」の success の queue_position）。
type retriedItem struct {
	QueuePosition int64 `json:"queue_position"`
}

// listQueue は、作成キューの依頼を、取り消し済みと完了を除いて待ちの並びの順で返す（設計書の「記録を読み取る」の op=queue）。
// スマホは完了を出さないので、PC の画面の一覧（完了を含む）から除いて送る（人が決めた（2026-12-10、PR #276 の質問で答えた））。
// payload は cursor だけ。
func listQueue(ctx context.Context, ops Ops, m opMessage) (any, error) {
	fields, err := readPayload(m.Payload, "cursor")
	if err != nil {
		return nil, err
	}

	cursor, err := readCursor(fields)
	if err != nil {
		return nil, err
	}

	out, err := ops.Queue.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list queue: %w", err)
	}

	items := make([]queueItem, 0, len(out.Items))
	for _, r := range out.Items {
		if r.State == string(request.StateDone) {
			continue
		}

		items = append(items, newQueueItem(r))
	}

	return pageOf(items, cursor), nil
}

func newQueueItem(r usecase.RequestOutput) queueItem {
	item := queueItem{
		ID:            r.ID,
		Kind:          r.Kind,
		State:         r.State,
		Title:         r.Title,
		QueuePosition: r.QueuePosition,
		ErrorSummary:  nullIfEmpty(r.ErrorSummary),
		Stage:         nullIfEmpty(r.Stage),
	}

	if !r.StartedAt.IsZero() {
		started := r.StartedAt.UTC().Format(startedAtLayout)
		item.StartedAt = &started
	}

	return item
}

// cancelRequest は、スマホから依頼を取り消す（設計書の「スマホの操作を取り次ぐ」の cancel_request）。payload は request_id だけ。
// 作成の AI とつながっていなくても受ける（設計書の許可状態）。
func cancelRequest(ctx context.Context, ops Ops, m opMessage) (any, error) {
	id, err := readRequestID(m)
	if err != nil {
		return nil, err
	}

	out, err := ops.Queue.Cancel(ctx, usecase.CancelRequestInput{RequestID: id})
	if err != nil {
		return nil, fmt.Errorf("cancel request: %w", err)
	}

	return canceledItem{State: out.State}, nil
}

// retryRequest は、スマホから失敗した依頼をもう一度試す（設計書の「スマホの操作を取り次ぐ」の retry_request）。payload は
// request_id だけ。スマホの ID を付けて、usecase にその依頼の作成の AI の接続を確かめさせる。
func retryRequest(ctx context.Context, ops Ops, m opMessage) (any, error) {
	id, err := readRequestID(m)
	if err != nil {
		return nil, err
	}

	out, err := ops.Queue.Retry(ctx, usecase.RetryRequestInput{RequestID: id, DeviceID: m.DeviceID})
	if err != nil {
		return nil, fmt.Errorf("retry request: %w", err)
	}

	return retriedItem{QueuePosition: out.QueuePosition}, nil
}

// readRequestID は、request_id だけを持つ payload から依頼の ID を読む。形（UUID）は usecase が確かめる。
func readRequestID(m opMessage) (string, error) {
	fields, err := readPayload(m.Payload, fieldRequestID)
	if err != nil {
		return "", err
	}

	return readString(fields, fieldRequestID)
}
