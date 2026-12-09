package usecase

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

func TestProjectUsecase_List(t *testing.T) {
	t.Parallel()

	paired := func() *fakeDeviceStore {
		return &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")}
	}
	twoPages := map[string]*ListProjectsResult{
		"": {
			Items:      []ProjectSummary{{ID: "p1", Name: "Go", Description: "標準", VideoCount: 3, Making: true}},
			NextCursor: "100",
		},
		"100": {Items: []ProjectSummary{{ID: "p2", Name: "HTTP"}}},
	}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        []ProjectOutput
		wantSent    []string
		wantErr     error
		wantCode    string
		wantDeleted int
	}{
		{
			name:  "続きの位置が無くなるまで読み、全てを返す",
			store: paired(),
			pc:    &fakePCClient{projects: twoPages},
			want: []ProjectOutput{
				{ID: "p1", Name: "Go", Description: "標準", VideoCount: 3, Making: true},
				{ID: "p2", Name: "HTTP"},
			},
			wantSent: []string{"list_projects - ", "list_projects - 100"},
		},
		{name: "つないでいなければ送らない", store: &fakeDeviceStore{}, pc: &fakePCClient{}, wantErr: device.ErrNotPaired},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			store:       paired(),
			pc:          &fakePCClient{err: fmt.Errorf("op: %w", device.ErrUnauthorized)},
			wantSent:    []string{"list_projects - "},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
		{
			name:     "PC がつながっていなければ ErrPCOffline",
			store:    paired(),
			pc:       &fakePCClient{err: ErrPCOffline},
			wantSent: []string{"list_projects - "},
			wantErr:  ErrPCOffline,
		},
		{
			name:     "PC が断ったらコードをそのまま返す",
			store:    paired(),
			pc:       &fakePCClient{err: &RejectedError{Code: "INVALID_INPUT", Detail: "cursor"}},
			wantSent: []string{"list_projects - "},
			wantCode: "INVALID_INPUT",
		},
		{
			name:  "続きの位置が進まない答えは取り次ぎ役が正しく答えないものとする",
			store: paired(),
			pc: &fakePCClient{projects: map[string]*ListProjectsResult{
				"":  {Items: []ProjectSummary{{ID: "p1"}}, NextCursor: "x"},
				"x": {Items: []ProjectSummary{{ID: "p2"}}, NextCursor: "x"},
			}},
			wantSent: []string{"list_projects - ", "list_projects - x"},
			wantErr:  ErrRelayUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewProjectUsecase(tt.store, tt.pc)

			got, err := uc.List(t.Context())

			checkOpErr(t, err, tt.wantErr, tt.wantCode)

			if err == nil && !slices.Equal(got.Items, tt.want) {
				t.Errorf("Items = %v, want %v", got.Items, tt.want)
			}

			checkOpCalls(t, tt.pc, tt.store, tt.wantSent, tt.wantDeleted)
		})
	}
}

// checkOpCalls は、PC へ送った op と鍵と、保管から鍵を消した回数を確かめる。
func checkOpCalls(t *testing.T, pc *fakePCClient, store *fakeDeviceStore, wantSent []string, wantDeleted int) {
	t.Helper()

	if !slices.Equal(pc.sent, wantSent) {
		t.Errorf("sent = %v, want %v", pc.sent, wantSent)
	}

	for _, token := range pc.tokens {
		if token != testDeviceToken {
			t.Errorf("token = %q, want %q", token, testDeviceToken)
		}
	}

	if store.deleted != wantDeleted {
		t.Errorf("deleted = %d, want %d", store.deleted, wantDeleted)
	}
}

// checkOpErr は、PC への操作のエラーが wantErr か、PC が断ったコード wantCode であることを確かめる。
func checkOpErr(t *testing.T, err, wantErr error, wantCode string) {
	t.Helper()

	if wantCode != "" {
		rejected, ok := errors.AsType[*RejectedError](err)
		if !ok || rejected.Code != wantCode {
			t.Fatalf("err = %v, want RejectedError %s", err, wantCode)
		}

		return
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
}
