package usecase

import (
	"errors"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// 設定の「このスマホを外す」は、PC へ unpair_self を送り、外せなくても端末の鍵を消す（設計書「スマホとPCをつなぐ・外す」の4、
// data.md の phone_storage の削除の単位と順序）。
func TestDeviceUsecase_Unpair(t *testing.T) {
	t.Parallel()

	paired := func() *fakeDeviceStore {
		return &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")}
	}

	tests := []struct {
		name        string
		store       *fakeDeviceStore
		pcErr       error
		want        UnpairDeviceOutput
		wantSent    []string
		wantDeleted int
		wantErr     error
	}{
		{
			name:        "PC で外せたら鍵を消し、PC でも外したと返す",
			store:       paired(),
			want:        UnpairDeviceOutput{PCUnpaired: true},
			wantSent:    []string{"unpair_self"},
			wantDeleted: 1,
		},
		{
			name:        "PC で既に外してあった（UNAUTHORIZED）ら鍵を消し、PC でも外したと返す",
			store:       paired(),
			pcErr:       device.ErrUnauthorized,
			want:        UnpairDeviceOutput{PCUnpaired: true},
			wantSent:    []string{"unpair_self"},
			wantDeleted: 1,
		},
		{
			name:        "PC とつながっていなくても鍵を消し、PC では外せなかったと返す",
			store:       paired(),
			pcErr:       ErrPCOffline,
			want:        UnpairDeviceOutput{PCUnpaired: false},
			wantSent:    []string{"unpair_self"},
			wantDeleted: 1,
		},
		{
			name:        "PC の答えが分からなくても鍵を消し、PC では外せなかったと返す",
			store:       paired(),
			pcErr:       ErrResultUnknown,
			want:        UnpairDeviceOutput{PCUnpaired: false},
			wantSent:    []string{"unpair_self"},
			wantDeleted: 1,
		},
		{
			name:        "PC が断っても鍵を消し、PC では外せなかったと返す",
			store:       paired(),
			pcErr:       &RejectedError{Code: "DEVICE_NOT_FOUND"},
			want:        UnpairDeviceOutput{PCUnpaired: false},
			wantSent:    []string{"unpair_self"},
			wantDeleted: 1,
		},
		{
			name:        "取り次ぎ役が答えなくても鍵を消す",
			store:       paired(),
			pcErr:       ErrRelayUnavailable,
			want:        UnpairDeviceOutput{PCUnpaired: false},
			wantSent:    []string{"unpair_self"},
			wantDeleted: 1,
		},
		{name: "つないでいなければ送らない", store: &fakeDeviceStore{}, wantErr: device.ErrNotPaired},
		{name: "保管を読めなければ送らない", store: &fakeDeviceStore{err: errBroken}, wantErr: errBroken},
		{
			name: "鍵を消せなければ誤りを返す",
			store: &fakeDeviceStore{
				device:    device.Reconstruct(testDeviceID, testDeviceToken, ""),
				deleteErr: errBroken,
			},
			wantSent: []string{"unpair_self"},
			wantErr:  errBroken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pc := &fakePCClient{err: tt.pcErr}
			uc := NewDeviceUsecase(tt.store, &fakeRelayClient{}, pc, testDeviceName)

			got, err := uc.Unpair(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(pc.sent, tt.wantSent) {
				t.Errorf("送った = %v, want %v", pc.sent, tt.wantSent)
			}

			if tt.store.deleted != tt.wantDeleted {
				t.Errorf("鍵を消した回数 = %d, want %d", tt.store.deleted, tt.wantDeleted)
			}

			if tt.wantErr == nil && *got != tt.want {
				t.Errorf("output = %+v, want %+v", *got, tt.want)
			}
		})
	}
}
