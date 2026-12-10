package usecase

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// スマホの手直しの画面が、get_fix_content で場面ごとの文字とナレーションの文と内容の版を読む（ui.md の「スマホアプリ 手直し」）。
func TestVideoUsecase_ListFixContent(t *testing.T) {
	t.Parallel()

	content := &GetFixContentResult{
		ContentRevision: 2,
		Scenes: []FixScene{{
			SceneID:    "intro",
			Texts:      []FixElement{{ElementID: "0:aa", Kind: "text", Value: "はじめに"}},
			Narrations: []FixElement{{ElementID: "0:bb", Kind: "narration", Value: "最初の文"}},
		}},
	}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        *VideoFixContentOutput
		wantSent    []string
		wantErr     error
		wantCode    string
		wantDeleted int
	}{
		{
			name:     "場面と内容の版を返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{fixContent: content},
			want:     &VideoFixContentOutput{ContentRevision: 2, Scenes: content.Scenes},
			wantSent: []string{"get_fix_content v1"},
		},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    []string{"get_fix_content v1"},
			wantErr:     device.ErrUnauthorized,
			wantDeleted: 1,
		},
		{
			name:     "無い動画は PC のコードのまま返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{err: &RejectedError{Code: "VIDEO_NOT_FOUND"}},
			wantSent: []string{"get_fix_content v1"},
			wantCode: "VIDEO_NOT_FOUND",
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

			uc := NewVideoUsecase(tt.store, tt.pc)

			got, err := uc.ListFixContent(t.Context(), ListFixContentVideoInput{VideoID: "v1"})

			checkOpErr(t, err, tt.wantErr, tt.wantCode)

			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ListFixContent() = %+v, want %+v", got, tt.want)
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

// スマホで直した文を save_fix で保存する。画面が作った client_request_id のまま送る（mobile-implement の rules 3）。
func TestVideoUsecase_Update(t *testing.T) {
	t.Parallel()

	input := UpdateVideoInput{
		ClientRequestID:         testClientRequestID,
		VideoID:                 "v1",
		ExpectedContentRevision: 2,
		Edits:                   []FixEdit{{SceneID: "intro", Target: "narration", ElementID: "0:bb", Value: "直した文"}},
	}
	sent := []string{"save_fix " + testClientRequestID + " v1 2 intro/narration/0:bb=直した文"}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pc          *fakePCClient
		want        *UpdateVideoOutput
		wantSent    []string
		wantErr     error
		wantCode    string
		wantState   string
		wantDeleted int
	}{
		{
			name:     "保存後の内容の版と声の作り直しの依頼の ID を返す",
			store:    &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:       &fakePCClient{saved: &SaveFixResult{ContentRevision: 3, RequestID: "rq"}},
			want:     &UpdateVideoOutput{ContentRevision: 3, RequestID: "rq"},
			wantSent: sent,
		},
		{
			name:  "写しが残って断られたら、PC のコードと今の状態をそのまま返す",
			store: &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc: &fakePCClient{
				err: &RejectedError{Code: "STATE_CONFLICT", CurrentState: "failed"},
			},
			wantSent:  sent,
			wantCode:  "STATE_CONFLICT",
			wantState: "failed",
		},
		{
			name:        "鍵を断られたら保管から鍵を消す",
			store:       &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			pc:          &fakePCClient{err: device.ErrUnauthorized},
			wantSent:    sent,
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

			uc := NewVideoUsecase(tt.store, tt.pc)

			got, err := uc.Update(t.Context(), input)

			checkOpErr(t, err, tt.wantErr, tt.wantCode)
			checkRejectedState(t, err, tt.wantState)

			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Update() = %+v, want %+v", got, tt.want)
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

// checkRejectedState は、want があれば、PC の断りの今の状態が want であることを確かめる。
func checkRejectedState(t *testing.T, err error, want string) {
	t.Helper()

	if want == "" {
		return
	}

	rejected, ok := errors.AsType[*RejectedError](err)
	if !ok || rejected.CurrentState != want {
		t.Errorf("err = %v, want RejectedError の今の状態 %s", err, want)
	}
}
