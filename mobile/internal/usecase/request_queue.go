package usecase

import (
	"context"
	"time"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// RequestOutput は、キューの画面の依頼の1件。RequestSummary と同じ項目。
type RequestOutput struct {
	ID            string
	Kind          string
	State         string
	Title         string
	QueuePosition int64
	Stage         string
	StartedAt     time.Time
	ErrorSummary  string
}

// RequestListOutput は、PC の作成キューの依頼の一覧（PC の待ちの並びの順。取り消し済みは含まない）。
type RequestListOutput struct {
	Items []RequestOutput
}

// CancelRequestInput は、取り消す依頼。
type CancelRequestInput struct {
	RequestID string
}

// CancelRequestOutput は、取り消した後の依頼の状態。すぐ取り消したら canceled、作成中を止め始めたら canceling。
type CancelRequestOutput struct {
	State string
}

// RetryRequestInput は、もう一度試す失敗した依頼。
type RetryRequestInput struct {
	RequestID string
}

// RetryRequestOutput は、待ちに戻した依頼の新しい待ちの並び。
type RetryRequestOutput struct {
	QueuePosition int64
}

// List は、PC の作成キューの依頼を list_queue で全て読む（ui.md の「スマホアプリ キューと設定」）。つないでいなければ
// device.ErrNotPaired を返し、送らない。鍵を断られたら保管から鍵を消す。
func (uc *RequestUsecase) List(ctx context.Context) (*RequestListOutput, error) {
	items, err := listAll(ctx, uc.store, "list queue",
		func(d *device.Device, cursor string) (listPage[RequestSummary], error) {
			return uc.pc.ListQueue(ctx, d, ListQueueParams{Cursor: cursor})
		},
		func(r RequestSummary) RequestOutput { return RequestOutput(r) },
	)
	if err != nil {
		return nil, err
	}

	return &RequestListOutput{Items: items}, nil
}

// Cancel は、cancel_request で依頼を取り消す。PC の断りは RejectedError のまま返す。
func (uc *RequestUsecase) Cancel(ctx context.Context, in CancelRequestInput) (*CancelRequestOutput, error) {
	return sendWithDevice(ctx, uc.store, "cancel request", func(d *device.Device) (*CancelRequestOutput, error) {
		res, err := uc.pc.CancelRequest(ctx, d, CancelRequestParams(in))

		return (*CancelRequestOutput)(res), err
	})
}

// Retry は、retry_request で失敗した依頼をもう一度試す。PC の断り（作成の AI とつながっていないときの AGENT_OFFLINE など）は
// RejectedError のまま返す。
func (uc *RequestUsecase) Retry(ctx context.Context, in RetryRequestInput) (*RetryRequestOutput, error) {
	return sendWithDevice(ctx, uc.store, "retry request", func(d *device.Device) (*RetryRequestOutput, error) {
		res, err := uc.pc.RetryRequest(ctx, d, RetryRequestParams(in))

		return (*RetryRequestOutput)(res), err
	})
}
