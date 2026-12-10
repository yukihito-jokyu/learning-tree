package usecase

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

const testClientRequestID = "22222222-2222-4222-8222-222222222222"

// スマホから作成を頼む（設計書の「スマホから頼む・キューを見る・操作する」）。画面が作った client_request_id のまま create_request を送る。
func TestRequestUsecase_Create(t *testing.T) {
	t.Parallel()

	derive := CreateRequestInput{
		ClientRequestID: testClientRequestID, Kind: "derive", ProjectID: "p1", TemplateID: "t1",
		ParentVideoID: "v1", CutTimeMs: 310000, Term: "io.Copy", Agent: "codex",
	}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        CreateRequestOutput
		wantSent    []string
		wantErr     error
		wantCode    string
		wantDeleted int
	}{
		{
			name:     "create_request を送り、作った依頼と動画の ID を返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{created: &CreateRequestResult{RequestID: "rq", VideoID: "vd"}},
			want:     CreateRequestOutput{RequestID: "rq", VideoID: "vd"},
			wantSent: []string{"create_request " + testClientRequestID + " derive p1 t1 v1 310000 io.Copy codex"},
		},
		{
			name:     "送り直しで前の依頼が返ったら duplicate を付ける",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{created: &CreateRequestResult{RequestID: "rq", VideoID: "vd", Duplicate: true}},
			want:     CreateRequestOutput{RequestID: "rq", VideoID: "vd", Duplicate: true},
			wantSent: []string{"create_request " + testClientRequestID + " derive p1 t1 v1 310000 io.Copy codex"},
		},
		{
			name:     "PC の断り（AGENT_OFFLINE）はコードのまま返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: &RejectedError{Code: "AGENT_OFFLINE"}},
			wantSent: []string{"create_request " + testClientRequestID + " derive p1 t1 v1 310000 io.Copy codex"},
			wantCode: "AGENT_OFFLINE",
		},
		{
			name:     "答えが分からなければ ErrResultUnknown",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: ErrResultUnknown},
			wantSent: []string{"create_request " + testClientRequestID + " derive p1 t1 v1 310000 io.Copy codex"},
			wantErr:  ErrResultUnknown,
		},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    []string{"create_request " + testClientRequestID + " derive p1 t1 v1 310000 io.Copy codex"},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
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

			got, err := NewRequestUsecase(tt.store, tt.pc).Create(t.Context(), derive)

			checkOpErr(t, err, tt.wantErr, tt.wantCode)

			if err == nil && *got != tt.want {
				t.Errorf("Create() = %+v, want %+v", *got, tt.want)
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

// 頼む画面のテンプレートの選択肢を、種類で絞って続きまで読む。
func TestTemplateUsecase_List(t *testing.T) {
	t.Parallel()

	first := TemplateSummary{ID: "d1", Kind: "derive", Name: "用語", LengthLabel: "1分", IsDefault: true}
	second := TemplateSummary{ID: "d2", Kind: "derive", Name: "比べる", LengthLabel: "3分"}

	tests := []struct {
		name        string
		kind        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        []TemplateOutput
		wantSent    []string
		wantErr     error
		wantDeleted int
	}{
		{
			name:  "種類を送り、続きまで読んで並びのまま返す",
			kind:  "derive",
			store: &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc: &fakePCClient{templates: map[string]*ListTemplatesResult{
				"":    {Items: []TemplateSummary{first}, NextCursor: "100"},
				"100": {Items: []TemplateSummary{second}},
			}},
			want:     []TemplateOutput{TemplateOutput(first), TemplateOutput(second)},
			wantSent: []string{"list_templates derive ", "list_templates derive 100"},
		},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			kind:        "derive",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    []string{"list_templates derive "},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
		{
			name:    "つないでいなければ送らない",
			kind:    "derive",
			store:   &fakeDeviceStore{},
			pc:      &fakePCClient{},
			wantErr: device.ErrNotPaired,
		},
		{
			name:    "root・derive・空のほかの種類は送らない",
			kind:    "instruct_fix",
			store:   &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:      &fakePCClient{},
			wantErr: ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewTemplateUsecase(tt.store, tt.pc).List(t.Context(), ListTemplateInput{Kind: tt.kind})

			checkOpErr(t, err, tt.wantErr, "")

			if err == nil && !slices.Equal(got.Items, tt.want) {
				t.Errorf("Items = %v, want %v", got.Items, tt.want)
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
