package usecase

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

const testQueueRequestID = "33333333-3333-4333-8333-333333333333"

// スマホのキューの画面の一覧（ui.md の「スマホアプリ キューと設定」）。list_queue を続きまで読み、PC の並びのまま返す。
func TestRequestUsecase_List(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, time.December, 10, 1, 2, 3, 0, time.UTC)
	running := RequestSummary{
		ID: "r1", Kind: "derive_create", State: "running", Title: "io.Copy", QueuePosition: 1,
		Stage: "voice", StartedAt: started,
	}
	failed := RequestSummary{
		ID: "r2", Kind: "root_create", State: "failed", Title: "第4回", QueuePosition: 2, ErrorSummary: "声を作れなかった",
	}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        []RequestOutput
		wantSent    []string
		wantErr     error
		wantDeleted int
	}{
		{
			name:  "続きまで読んで並びのまま返す",
			store: &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc: &fakePCClient{queue: map[string]*ListQueueResult{
				"":    {Items: []RequestSummary{running}, NextCursor: "100"},
				"100": {Items: []RequestSummary{failed}},
			}},
			want:     []RequestOutput{RequestOutput(running), RequestOutput(failed)},
			wantSent: []string{"list_queue - ", "list_queue - 100"},
		},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    []string{"list_queue - "},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
		{
			name:     "PC がつながっていなければ ErrPCOffline",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: ErrPCOffline},
			wantSent: []string{"list_queue - "},
			wantErr:  ErrPCOffline,
		},
		{
			name:    "つないでいなければ送らない",
			store:   &fakeDeviceStore{},
			pc:      &fakePCClient{},
			wantErr: device.ErrNotPaired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewRequestUsecase(tt.store, tt.pc).List(t.Context())

			checkOpErr(t, err, tt.wantErr, "")

			if err == nil && !slices.Equal(got.Items, tt.want) {
				t.Errorf("List() = %+v, want %+v", got.Items, tt.want)
			}

			if !slices.Equal(tt.pc.sent, tt.wantSent) {
				t.Errorf("sent = %v, want %v", tt.pc.sent, tt.wantSent)
			}

			if tt.store.deleted != tt.wantDeleted {
				t.Errorf("deleted = %d, want %d", tt.store.deleted, tt.wantDeleted)
			}
		})
	}
}

// キューの画面から依頼を取り消す・もう一度試す（cancel_request・retry_request）。依頼の ID のまま送り、PC の答えを返す。
func TestRequestUsecase_CancelRetry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		retry       bool
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        string // 取り消しは今の状態、もう一度試すは新しい待ちの並び
		wantSent    []string
		wantErr     error
		wantCode    string
		wantDeleted int
	}{
		{
			name:     "取り消すと今の状態を返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{canceled: &CancelRequestResult{State: "canceling"}},
			want:     "canceling",
			wantSent: []string{"cancel_request " + testQueueRequestID},
		},
		{
			name:     "取り消しの断り（STATE_CONFLICT）はコードのまま返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: &RejectedError{Code: "STATE_CONFLICT"}},
			wantSent: []string{"cancel_request " + testQueueRequestID},
			wantCode: "STATE_CONFLICT",
		},
		{
			name:        "取り消しで鍵を断られたら保管から鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    []string{"cancel_request " + testQueueRequestID},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
		{
			name:    "つないでいなければ取り消しを送らない",
			store:   &fakeDeviceStore{},
			pc:      &fakePCClient{},
			wantErr: device.ErrNotPaired,
		},
		{
			name:     "もう一度試すと新しい待ちの並びを返す",
			retry:    true,
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{retried: &RetryRequestResult{QueuePosition: 7}},
			want:     "7",
			wantSent: []string{"retry_request " + testQueueRequestID},
		},
		{
			name:     "もう一度試すの断り（AGENT_OFFLINE）はコードのまま返す",
			retry:    true,
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: &RejectedError{Code: "AGENT_OFFLINE"}},
			wantSent: []string{"retry_request " + testQueueRequestID},
			wantCode: "AGENT_OFFLINE",
		},
		{
			name:        "もう一度試すで鍵を断られたら保管から鍵を消す",
			retry:       true,
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    []string{"retry_request " + testQueueRequestID},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := sendQueueOp(t, NewRequestUsecase(tt.store, tt.pc), tt.retry)

			checkOpErr(t, err, tt.wantErr, tt.wantCode)

			if got != tt.want {
				t.Errorf("got = %q, want %q", got, tt.want)
			}

			if !slices.Equal(tt.pc.sent, tt.wantSent) {
				t.Errorf("sent = %v, want %v", tt.pc.sent, tt.wantSent)
			}

			if tt.store.deleted != tt.wantDeleted {
				t.Errorf("deleted = %d, want %d", tt.store.deleted, tt.wantDeleted)
			}
		})
	}
}

// sendQueueOp は、retry ならもう一度試すを、ほかは取り消しを送り、答えを文字列にする（取り消しは今の状態、もう一度試すは新しい並び）。
func sendQueueOp(t *testing.T, uc *RequestUsecase, retry bool) (string, error) {
	t.Helper()

	if retry {
		out, err := uc.Retry(t.Context(), RetryRequestInput{RequestID: testQueueRequestID})
		if err != nil {
			return "", err
		}

		return strconv.FormatInt(out.QueuePosition, 10), nil
	}

	out, err := uc.Cancel(t.Context(), CancelRequestInput{RequestID: testQueueRequestID})
	if err != nil {
		return "", err
	}

	return out.State, nil
}
