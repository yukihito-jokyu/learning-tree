package relay

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const testQueueRequestID = "33333333-3333-4333-8333-333333333333"

// fakeQueueOperator は、作成キューの一覧・取り消し・もう一度試すの usecase の差し替え。受けた入力を残し、err があれば返す。
type fakeQueueOperator struct {
	mu      sync.Mutex
	items   []usecase.RequestOutput
	cancels []usecase.CancelRequestInput
	retries []usecase.RetryRequestInput
	err     error
}

func (f *fakeQueueOperator) List(context.Context) (*usecase.RequestListOutput, error) {
	return &usecase.RequestListOutput{Items: f.items}, nil
}

func (f *fakeQueueOperator) Cancel(
	_ context.Context,
	in usecase.CancelRequestInput,
) (*usecase.CancelRequestOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.cancels = append(f.cancels, in)
	if f.err != nil {
		return nil, f.err
	}

	return &usecase.CancelRequestOutput{State: "canceling"}, nil
}

func (f *fakeQueueOperator) Retry(
	_ context.Context,
	in usecase.RetryRequestInput,
) (*usecase.RetryRequestOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.retries = append(f.retries, in)
	if f.err != nil {
		return nil, f.err
	}

	return &usecase.RetryRequestOutput{QueuePosition: 7}, nil
}

// スマホの list_queue は、作成キューの依頼をスマホのキューの画面に要る列で返す（設計書の「記録を読み取る」の op=queue）。
// 段階と始めた時刻は作成中だけ、失敗の要約は在るときだけ入れ、ほかは null にする。
func TestClient_OpListQueue(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, time.December, 10, 1, 2, 3, 456000000, time.FixedZone("JST", 9*60*60))
	items := []usecase.RequestOutput{
		{
			ID: "r1", Kind: "derive_create", State: "running", Title: "io.Copy", QueuePosition: 1,
			Stage: "voice", StartedAt: started, LastLine: "読み上げています", Agent: "codex",
		},
		{ID: "d1", Kind: "root_create", State: "done", Title: "第3回", QueuePosition: 2},
		{ID: "r2", Kind: "root_create", State: "waiting", Title: "第4回", QueuePosition: 2},
		{ID: "r3", Kind: "export", State: "failed", Title: "", QueuePosition: 3, ErrorSummary: "書き出せませんでした"},
	}

	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{
			name:    "作成キューの依頼を待ちの並びの順で返し、完了は除く",
			payload: `{}`,
			want: success(`{"items":[` +
				`{"id":"r1","kind":"derive_create","state":"running","title":"io.Copy","queue_position":1,` +
				`"stage":"voice","started_at":"2026-12-09T16:02:03.456Z","error_summary":null},` +
				`{"id":"r2","kind":"root_create","state":"waiting","title":"第4回","queue_position":2,` +
				`"stage":null,"started_at":null,"error_summary":null},` +
				`{"id":"r3","kind":"export","state":"failed","title":"","queue_position":3,` +
				`"stage":null,"started_at":null,"error_summary":"書き出せませんでした"}` +
				`],"next_cursor":null}`),
		},
		{
			name:    "cursor から続きを返す（完了を除いた並びで数える）",
			payload: `{"cursor":"2"}`,
			want: success(`{"items":[` +
				`{"id":"r3","kind":"export","state":"failed","title":"","queue_position":3,` +
				`"stage":null,"started_at":null,"error_summary":"書き出せませんでした"}` +
				`],"next_cursor":null}`),
		},
		{
			name:    "知らない項目は INVALID_INPUT",
			payload: `{"state":"failed"}`,
			want:    rejected("INVALID_INPUT", `{"field":"state"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ops := Ops{Devices: fakeDeviceAuthorizer{}, Queue: &fakeQueueOperator{items: items}}
			checkJSON(t, sendOp(t, ops, opMessageText("list_queue", tt.payload)), tt.want)
		})
	}
}

// スマホの cancel_request と retry_request は、request_id を PC の画面と同じ usecase に渡し、その答えを返す
// （設計書の「依頼を取り消す」「失敗した依頼をもう一度試す」）。もう一度試すにはスマホの ID を付け、作成の AI の接続を確かめさせる。
func TestClient_OpCancelRetry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		op          string
		payload     string
		err         error
		want        string
		wantCancels []usecase.CancelRequestInput
		wantRetries []usecase.RetryRequestInput
	}{
		{
			name:        "取り消すと今の状態を返す",
			op:          "cancel_request",
			payload:     `{"request_id":"` + testQueueRequestID + `"}`,
			want:        success(`{"state":"canceling"}`),
			wantCancels: []usecase.CancelRequestInput{{RequestID: testQueueRequestID}},
		},
		{
			name:        "取り消しの断りは境界のコードと今の状態",
			op:          "cancel_request",
			payload:     `{"request_id":"` + testQueueRequestID + `"}`,
			err:         &usecase.StateConflictError{CurrentState: "done"},
			want:        rejected("STATE_CONFLICT", `{"current_state":"done"}`),
			wantCancels: []usecase.CancelRequestInput{{RequestID: testQueueRequestID}},
		},
		{
			name:    "request_id が無ければ INVALID_INPUT で、usecase を呼ばない",
			op:      "cancel_request",
			payload: `{}`,
			want:    rejected("INVALID_INPUT", `{"field":"request_id"}`),
		},
		{
			name:    "知らない項目は INVALID_INPUT",
			op:      "cancel_request",
			payload: `{"request_id":"` + testQueueRequestID + `","revision":1}`,
			want:    rejected("INVALID_INPUT", `{"field":"revision"}`),
		},
		{
			name:        "もう一度試すと新しい待ちの並びを返し、スマホの ID を付ける",
			op:          "retry_request",
			payload:     `{"request_id":"` + testQueueRequestID + `"}`,
			want:        success(`{"queue_position":7}`),
			wantRetries: []usecase.RetryRequestInput{{RequestID: testQueueRequestID, DeviceID: testOpDeviceID}},
		},
		{
			name:        "作成の AI とつながっていなければ AGENT_OFFLINE",
			op:          "retry_request",
			payload:     `{"request_id":"` + testQueueRequestID + `"}`,
			err:         usecase.ErrAgentOffline,
			want:        rejected("AGENT_OFFLINE", `null`),
			wantRetries: []usecase.RetryRequestInput{{RequestID: testQueueRequestID, DeviceID: testOpDeviceID}},
		},
		{
			name:        "無い依頼は境界のコード",
			op:          "retry_request",
			payload:     `{"request_id":"` + testQueueRequestID + `"}`,
			err:         request.ErrNotFound,
			want:        rejected("REQUEST_NOT_FOUND", `null`),
			wantRetries: []usecase.RetryRequestInput{{RequestID: testQueueRequestID, DeviceID: testOpDeviceID}},
		},
		{
			name:    "request_id が文字列でなければ INVALID_INPUT",
			op:      "retry_request",
			payload: `{"request_id":1}`,
			want:    rejected("INVALID_INPUT", `{"field":"request_id"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			queue := &fakeQueueOperator{err: tt.err}
			ops := Ops{Devices: fakeDeviceAuthorizer{}, Queue: queue}
			checkJSON(t, sendOp(t, ops, opMessageText(tt.op, tt.payload)), tt.want)

			if !reflect.DeepEqual(queue.cancels, tt.wantCancels) {
				t.Errorf("Cancel inputs = %+v, want %+v", queue.cancels, tt.wantCancels)
			}

			if !reflect.DeepEqual(queue.retries, tt.wantRetries) {
				t.Errorf("Retry inputs = %+v, want %+v", queue.retries, tt.wantRetries)
			}
		})
	}
}
