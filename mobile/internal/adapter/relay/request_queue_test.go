package relay

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

const testQueueRequestID = "33333333-3333-4333-8333-333333333333"

// list_queue は cursor を送り、作成中の段階と始めた時刻、失敗の要約を読む。null は空とゼロの値にする。
func TestClient_ListQueue(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(t, http.StatusOK, `{"result":{"items":[`+
		`{"id":"r1","kind":"derive_create","state":"running","title":"io.Copy","queue_position":1,`+
		`"stage":"voice","started_at":"2026-12-09T16:02:03.456Z","error_summary":null},`+
		`{"id":"r2","kind":"root_create","state":"failed","title":"第4回","queue_position":2,`+
		`"stage":null,"started_at":null,"error_summary":"声を作れなかった"}`+
		`],"next_cursor":null}}`)

	got, err := New(server.Client(), server.URL).
		ListQueue(t.Context(), testDevice(), usecase.ListQueueParams{Cursor: "100"})
	if err != nil {
		t.Fatalf("ListQueue: %v", err)
	}

	checkOpRequest(t, <-received, `{"op":"list_queue","payload":{"cursor":"100"}}`)

	want := []usecase.RequestSummary{
		{
			ID: "r1", Kind: "derive_create", State: "running", Title: "io.Copy", QueuePosition: 1, Stage: "voice",
			StartedAt: time.Date(2026, time.December, 9, 16, 2, 3, 456000000, time.UTC),
		},
		{ID: "r2", Kind: "root_create", State: "failed", Title: "第4回", QueuePosition: 2, ErrorSummary: "声を作れなかった"},
	}
	if !slices.EqualFunc(got.Items, want, sameRequestSummary) || got.NextCursor != "" {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// 始めた時刻が読めない答えは、取り次ぎ役が正しく答えないものとする。
func TestClient_ListQueueBadStartedAt(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(t, http.StatusOK, `{"result":{"items":[`+
		`{"id":"r1","kind":"root_create","state":"running","title":"t","queue_position":1,`+
		`"stage":"script","started_at":"きのう","error_summary":null}],"next_cursor":null}}`)

	_, err := New(server.Client(), server.URL).ListQueue(t.Context(), testDevice(), usecase.ListQueueParams{})

	<-received
	checkOpError(t, err, usecase.ErrRelayUnavailable, "", "")
}

// cancel_request と retry_request は request_id を送り、PC の答え（今の状態・新しい待ちの並び）を読む。断りはコードのまま返す。
func TestClient_CancelRetryRequest(t *testing.T) {
	t.Parallel()

	wantPayload := `"payload":{"request_id":"` + testQueueRequestID + `"}}`

	t.Run("取り消すと今の状態を読む", func(t *testing.T) {
		t.Parallel()

		server, received := newOpServer(t, http.StatusOK, `{"result":{"state":"canceling"}}`)

		got, err := New(server.Client(), server.URL).
			CancelRequest(t.Context(), testDevice(), usecase.CancelRequestParams{RequestID: testQueueRequestID})
		if err != nil {
			t.Fatalf("CancelRequest: %v", err)
		}

		checkOpRequest(t, <-received, `{"op":"cancel_request",`+wantPayload)

		if got.State != "canceling" {
			t.Errorf("state = %q, want canceling", got.State)
		}
	})

	t.Run("もう一度試すと新しい待ちの並びを読む", func(t *testing.T) {
		t.Parallel()

		server, received := newOpServer(t, http.StatusOK, `{"result":{"queue_position":7}}`)

		got, err := New(server.Client(), server.URL).
			RetryRequest(t.Context(), testDevice(), usecase.RetryRequestParams{RequestID: testQueueRequestID})
		if err != nil {
			t.Fatalf("RetryRequest: %v", err)
		}

		checkOpRequest(t, <-received, `{"op":"retry_request",`+wantPayload)

		if got.QueuePosition != 7 {
			t.Errorf("queue_position = %d, want 7", got.QueuePosition)
		}
	})

	t.Run("409 は PC が断ったコードを返す", func(t *testing.T) {
		t.Parallel()

		server, received := newOpServer(t, http.StatusConflict, `{"code":"AGENT_OFFLINE","detail":null}`)

		_, err := New(server.Client(), server.URL).
			RetryRequest(t.Context(), testDevice(), usecase.RetryRequestParams{RequestID: testQueueRequestID})

		checkOpRequest(t, <-received, `{"op":"retry_request",`+wantPayload)
		checkOpError(t, err, nil, "AGENT_OFFLINE", "")
	})
}

func sameRequestSummary(a, b usecase.RequestSummary) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.State == b.State && a.Title == b.Title &&
		a.QueuePosition == b.QueuePosition && a.Stage == b.Stage && a.StartedAt.Equal(b.StartedAt) &&
		a.ErrorSummary == b.ErrorSummary
}
