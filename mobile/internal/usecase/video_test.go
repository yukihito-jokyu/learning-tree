package usecase

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

func TestVideoUsecase_List(t *testing.T) {
	t.Parallel()

	root := VideoSummary{ID: "r1", Title: "第1回", State: "ready", DurationMs: 420000, YouTubeVideoID: "dQw4w9WgXcQ"}
	child := VideoSummary{
		ID:            "c1",
		Title:         "io.Readerとは",
		State:         "making",
		ParentVideoID: "r1",
		CutTimeMs:     134000,
		Term:          "io.Reader",
		Depth:         1,
		Failed:        true,
	}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		input       ListVideoInput
		want        []VideoOutput
		wantSent    []string
		wantErr     error
		wantCode    string
		wantDeleted int
	}{
		{
			name:  "プロジェクトの動画を続きまで読み、並びのまま返す",
			store: &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc: &fakePCClient{videos: map[string]*ListVideosResult{
				"":    {Items: []VideoSummary{root}, NextCursor: "100"},
				"100": {Items: []VideoSummary{child}},
			}},
			input: ListVideoInput{ProjectID: "p1"},
			want: []VideoOutput{
				{ID: "r1", Title: "第1回", State: "ready", DurationMs: 420000, YouTubeVideoID: "dQw4w9WgXcQ"},
				{
					ID: "c1", Title: "io.Readerとは", State: "making", ParentVideoID: "r1", CutTimeMs: 134000,
					Term: "io.Reader", Depth: 1, Failed: true,
				},
			},
			wantSent: []string{"list_videos p1 ", "list_videos p1 100"},
		},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			input:       ListVideoInput{ProjectID: "p1"},
			wantSent:    []string{"list_videos p1 "},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
		{
			name:     "無いプロジェクトは PC のコードのまま返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: &RejectedError{Code: "PROJECT_NOT_FOUND"}},
			input:    ListVideoInput{ProjectID: "none"},
			wantSent: []string{"list_videos none "},
			wantCode: "PROJECT_NOT_FOUND",
		},
		{
			name:    "つないでいなければ送らない",
			store:   &fakeDeviceStore{},
			pc:      &fakePCClient{},
			input:   ListVideoInput{ProjectID: "p1"},
			wantErr: device.ErrNotPaired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewVideoUsecase(tt.store, tt.pc)

			got, err := uc.List(t.Context(), tt.input)

			checkOpErr(t, err, tt.wantErr, tt.wantCode)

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
