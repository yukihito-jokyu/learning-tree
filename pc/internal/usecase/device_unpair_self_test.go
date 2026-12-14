package usecase

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

func TestDeviceUsecase_UnpairSelf(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		existing  []*device.Device
		findErr   error
		updateErr error
		input     UnpairSelfDeviceInput
		// 終わった後の行の状態と relay_synced
		wantState  device.State
		wantSynced bool
		// 画面へ知らせた外したスマホ
		wantUnpaired []string
		wantErr      error
	}{
		{
			name:         "PC で外し、取り次ぎ役へは送らず、relay_synced を0にして画面へ知らせる",
			existing:     []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			input:        UnpairSelfDeviceInput{DeviceID: testDeviceID1},
			wantState:    device.StateRevoked,
			wantUnpaired: []string{testDeviceID1},
		},
		{
			name:       "既に外したスマホは変えず、知らせない",
			existing:   []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StateRevoked)},
			input:      UnpairSelfDeviceInput{DeviceID: testDeviceID1},
			wantState:  device.StateRevoked,
			wantSynced: true,
		},
		{name: "無いスマホは NOT_FOUND", input: UnpairSelfDeviceInput{DeviceID: testDeviceID2}, wantErr: device.ErrNotFound},
		{
			name:      "保存できなければ記録を変えず、知らせない",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			updateErr: errFake,
			input:     UnpairSelfDeviceInput{DeviceID: testDeviceID1},
			wantState: device.StatePaired,
			wantErr:   errFake,
		},
		{
			name:      "読めなければ誤りを包んで返す",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			findErr:   errFake,
			input:     UnpairSelfDeviceInput{DeviceID: testDeviceID1},
			wantState: device.StatePaired,
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.findErr = tt.findErr
			repo.updateErr = tt.updateErr
			relay := &fakeDeviceRelay{}
			notifier := &fakeDeviceNotifier{}
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, notifier, relay)
			uc.now = func() time.Time { return now }

			err := uc.UnpairSelf(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			// 取り次ぎ役は PC の答えを見て自分で外すので、revoke_device は送らない（設計書「スマホとPCをつなぐ・外す」の4）
			if len(relay.sent) != 0 {
				t.Errorf("送った = %v, want なし", relay.sent)
			}

			checkStoredState(t, repo.stored(device.ID(tt.input.DeviceID)), tt.wantState, tt.wantSynced)

			if !slices.Equal(notifier.unpaired, tt.wantUnpaired) {
				t.Errorf("知らせ = %v, want %v", notifier.unpaired, tt.wantUnpaired)
			}
		})
	}
}
