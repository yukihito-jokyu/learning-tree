package usecase

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// スマホの操作の検査順の「スマホの鍵（PC）」（設計書「スマホの操作を取り次ぐ」）。取り次ぎ役が付けた device_id が
// PC の devices で paired のときだけ通し、revoked か無ければ device.ErrNotFound を返す。
func TestDeviceUsecase_Authorize(t *testing.T) {
	t.Parallel()

	revokedAt := devicePairedAt.Add(time.Hour)
	errRead := errors.New("read failed")

	tests := []struct {
		name     string
		existing []*device.Device
		listErr  error
		input    AuthorizeDeviceInput
		wantErr  error
	}{
		{
			name:     "paired のスマホは通す",
			existing: []*device.Device{pairedDevice(t, testDeviceID1), pairedDevice(t, testDeviceID2)},
			input:    AuthorizeDeviceInput{DeviceID: testDeviceID2},
		},
		{
			name:     "PC で外した（revoked の）スマホは断る",
			existing: []*device.Device{revokedDevice(t, testDeviceID1, revokedAt)},
			input:    AuthorizeDeviceInput{DeviceID: testDeviceID1},
			wantErr:  device.ErrNotFound,
		},
		{
			name:     "PC に無いスマホは断る",
			existing: []*device.Device{pairedDevice(t, testDeviceID1)},
			input:    AuthorizeDeviceInput{DeviceID: testDeviceID3},
			wantErr:  device.ErrNotFound,
		},
		{
			name:    "UUID でない device_id は断る",
			input:   AuthorizeDeviceInput{DeviceID: "x"},
			wantErr: device.ErrNotFound,
		},
		{
			name:    "記録を読めなければその誤りを返す",
			listErr: errRead,
			input:   AuthorizeDeviceInput{DeviceID: testDeviceID1},
			wantErr: errRead,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.listErr = tt.listErr
			uc := NewDeviceUsecase(repo, &fakeTxManager{}, nil, nil)

			err := uc.Authorize(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Authorize() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func pairedDevice(t *testing.T, id string) *device.Device {
	t.Helper()

	d, err := device.New(id, "Pixel 8", devicePairedAt)
	if err != nil {
		t.Fatalf("device.New: %v", err)
	}

	return d
}

func revokedDevice(t *testing.T, id string, revokedAt time.Time) *device.Device {
	t.Helper()

	parsed, err := device.ParseID(id)
	if err != nil {
		t.Fatalf("device.ParseID: %v", err)
	}

	return device.Reconstruct(device.Record{
		ID:        parsed,
		Name:      "Pixel 8",
		State:     device.StateRevoked,
		PairedAt:  devicePairedAt,
		RevokedAt: revokedAt,
	})
}
