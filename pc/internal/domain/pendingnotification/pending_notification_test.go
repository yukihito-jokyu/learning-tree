package pendingnotification_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

const (
	testDeviceID  device.ID  = "6f1c2b9e-3d4a-4b5c-8d6e-7f8091a2b3c4"
	testRequestID request.ID = "0b9f6c3a-1d2e-4f50-8a6b-7c8d9e0f1a2b"
)

var testNow = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		deviceID  device.ID
		state     request.State
		title     string
		wantKind  pendingnotification.Kind
		wantTitle string
		wantErr   error
	}{
		{
			name: "完了した依頼は done", deviceID: testDeviceID, state: request.StateDone, title: "行列",
			wantKind: pendingnotification.KindDone, wantTitle: "行列",
		},
		{
			name: "失敗した依頼は failed", deviceID: testDeviceID, state: request.StateFailed, title: "行列",
			wantKind: pendingnotification.KindFailed, wantTitle: "行列",
		},
		{
			name: "題が100文字ならそのまま", deviceID: testDeviceID, state: request.StateDone, title: strings.Repeat("あ", 100),
			wantKind: pendingnotification.KindDone, wantTitle: strings.Repeat("あ", 100),
		},
		{
			name:     "題が101文字なら100文字で切る",
			deviceID: testDeviceID,
			state:    request.StateDone,
			title: strings.Repeat(
				"あ",
				100,
			) + "い",
			wantKind:  pendingnotification.KindDone,
			wantTitle: strings.Repeat("あ", 100),
		},
		{
			name: "題が空でも置く", deviceID: testDeviceID, state: request.StateFailed, title: "",
			wantKind: pendingnotification.KindFailed, wantTitle: "",
		},
		{
			name: "PC から頼んだ依頼（スマホの ID が空）", state: request.StateDone, title: "行列",
			wantErr: pendingnotification.ErrInvalidDeviceID,
		},
		{
			name: "取り消した依頼は知らせない", deviceID: testDeviceID, state: request.StateCanceled, title: "行列",
			wantErr: pendingnotification.ErrInvalidKind,
		},
		{
			name: "待ちに戻した依頼（利用の上限）は知らせない", deviceID: testDeviceID, state: request.StateWaiting,
			title: "行列", wantErr: pendingnotification.ErrInvalidKind,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := pendingnotification.New(testRequestID, tt.deviceID, tt.state, tt.title, testNow)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Kind() != tt.wantKind || got.Title() != tt.wantTitle || got.DeviceID() != tt.deviceID ||
				got.RequestID() != testRequestID || !got.CreatedAt().Equal(testNow) || got.ID() == "" {
				t.Errorf("New() = {%s %q %s %s %v %s}, want {%s %q %s %s %v 新しい ID}",
					got.Kind(), got.Title(), got.DeviceID(), got.RequestID(), got.CreatedAt(), got.ID(),
					tt.wantKind, tt.wantTitle, tt.deviceID, testRequestID, testNow)
			}
		})
	}
}

func TestPendingNotification_Expired(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "置いた直後", now: testNow, want: false},
		{name: "24時間の1ミリ秒前", now: testNow.Add(24*time.Hour - time.Millisecond), want: false},
		{name: "ちょうど24時間", now: testNow.Add(24 * time.Hour), want: true},
		{name: "24時間を過ぎた", now: testNow.Add(25 * time.Hour), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			n := pendingnotification.Reconstruct(pendingnotification.Record{
				ID: pendingnotification.NewID(), DeviceID: testDeviceID, Kind: pendingnotification.KindDone,
				Title: "行列", RequestID: testRequestID, CreatedAt: testNow,
			})

			if got := n.Expired(tt.now); got != tt.want {
				t.Errorf("Expired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		s           string
		want        pendingnotification.Outcome
		wantSettles bool
		wantErr     error
	}{
		{name: "sent は行を消す", s: "sent", want: pendingnotification.OutcomeSent, wantSettles: true},
		{name: "skipped は行を消す", s: "skipped", want: pendingnotification.OutcomeSkipped, wantSettles: true},
		{name: "failed は行を残す", s: "failed", want: pendingnotification.OutcomeFailed, wantSettles: false},
		{name: "知らない答え", s: "queued", wantErr: pendingnotification.ErrInvalidOutcome},
		{name: "空", s: "", wantErr: pendingnotification.ErrInvalidOutcome},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := pendingnotification.ParseOutcome(tt.s)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseOutcome() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want || got.Settles() != tt.wantSettles {
				t.Errorf(
					"ParseOutcome() = %s (Settles %v), want %s (Settles %v)",
					got,
					got.Settles(),
					tt.want,
					tt.wantSettles,
				)
			}
		})
	}
}
