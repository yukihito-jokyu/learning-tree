package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// スマホの操作の検査順の「スマホの鍵（PC）」（設計書「スマホの操作を取り次ぐ」）。取り次ぎ役が付けた device_id が
// PC の devices で paired のときだけ通し、最後に操作を受けた時刻を書く（人が決めた（2026-12-09、PR #260 の1回目の質問で答えた））。外した（revoked の）
// スマホは device.ErrRevoked、行が無いスマホは device.ErrNotFound で断る（PC が記録できなかったスマホに鍵を消させないため。
// unauthorized の条件は人が決めた（2026-12-09、PR #260 の1回目の質問で答えた）。行が無いときの扱いは人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。
// 時刻を書けなくても操作は止めず、学習者へ文で知らせる（人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。
func TestDeviceUsecase_Authorize(t *testing.T) {
	t.Parallel()

	revokedAt := devicePairedAt.Add(time.Hour)
	now := devicePairedAt.Add(2 * time.Hour)
	errRead := errors.New("read failed")
	errWrite := errors.New("write failed")

	tests := []struct {
		name         string
		existing     []*device.Device
		findErr      error
		lastSeenErr  error
		input        AuthorizeDeviceInput
		wantErr      error
		wantLastSeen time.Time
		wantNotices  []string
	}{
		{
			name:         "paired のスマホは通し、最後に操作を受けた時刻を書く",
			existing:     []*device.Device{pairedDevice(t, testDeviceID1), pairedDevice(t, testDeviceID2)},
			input:        AuthorizeDeviceInput{DeviceID: testDeviceID2},
			wantLastSeen: now,
		},
		{
			name:     "PC で外した（revoked の）スマホは ErrRevoked で断る",
			existing: []*device.Device{revokedDevice(t, testDeviceID1, revokedAt)},
			input:    AuthorizeDeviceInput{DeviceID: testDeviceID1},
			wantErr:  device.ErrRevoked,
		},
		{
			name:     "PC に無いスマホは ErrNotFound で断る",
			existing: []*device.Device{pairedDevice(t, testDeviceID1)},
			input:    AuthorizeDeviceInput{DeviceID: testDeviceID3},
			wantErr:  device.ErrNotFound,
		},
		{
			name:    "UUID でない device_id は ErrNotFound で断る",
			input:   AuthorizeDeviceInput{DeviceID: "x"},
			wantErr: device.ErrNotFound,
		},
		{
			name:    "記録を読めなければその誤りを返す",
			findErr: errRead,
			input:   AuthorizeDeviceInput{DeviceID: testDeviceID1},
			wantErr: errRead,
		},
		{
			name:        "時刻を書けなくても通し、学習者へ文で知らせる",
			existing:    []*device.Device{pairedDevice(t, testDeviceID1)},
			lastSeenErr: errWrite,
			input:       AuthorizeDeviceInput{DeviceID: testDeviceID1},
			wantNotices: []string{noticeLastSeenFailed},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.findErr = tt.findErr
			repo.lastSeenErr = tt.lastSeenErr
			notifier := &fakeDeviceNotifier{}
			uc := NewDeviceUsecase(repo, nil, &fakeTxManager{}, notifier, nil)
			uc.now = func() time.Time { return now }

			err := uc.Authorize(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Authorize() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && tt.lastSeenErr == nil {
				checkLastSeen(t, repo, tt.input.DeviceID, tt.wantLastSeen)
			}

			if !slices.Equal(notifier.notices, tt.wantNotices) {
				t.Errorf("notices = %v, want %v", notifier.notices, tt.wantNotices)
			}
		})
	}
}

// 接続が終わって ctx が止まった後は、時刻を書けなくても知らせない（取り次ぎ役との接続の後片付けの間に知らせを出さないため）。
func TestDeviceUsecase_AuthorizeCanceled(t *testing.T) {
	t.Parallel()

	repo := newFakeDeviceRepository(pairedDevice(t, testDeviceID1))
	repo.lastSeenErr = context.Canceled
	notifier := &fakeDeviceNotifier{}
	uc := NewDeviceUsecase(repo, nil, &fakeTxManager{}, notifier, nil)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := uc.Authorize(ctx, AuthorizeDeviceInput{DeviceID: testDeviceID1}); err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}

	if len(notifier.notices) != 0 {
		t.Errorf("notices = %v, want none", notifier.notices)
	}
}

// checkLastSeen は、repo の deviceID の行の最後に操作を受けた時刻が want であることを確かめる。
func checkLastSeen(t *testing.T, repo *fakeDeviceRepository, deviceID string, want time.Time) {
	t.Helper()

	id, err := device.ParseID(deviceID)
	if err != nil {
		t.Fatal(err)
	}

	if got := repo.stored(id).LastSeenAt(); !got.Equal(want) {
		t.Errorf("last_seen_at = %v, want %v", got, want)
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
