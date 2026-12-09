package device_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

const testID = "6f1c2b9e-3d4a-4b5c-8d6e-7f8091a2b3c4"

// 時刻の下限（1ミリ秒）と上限（9999-12-31T23:59:59.999Z）。
var (
	minTime = time.UnixMilli(1).UTC()
	maxTime = time.UnixMilli(253402300799999).UTC()
)

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		id       string
		devName  string
		now      time.Time
		wantID   device.ID
		wantName string
		wantErr  error
	}{
		{name: "版4の UUID と名前", id: testID, devName: "Pixel 8", now: now, wantID: testID, wantName: "Pixel 8"},
		{
			name:     "大文字の UUID は小文字にそろえ、名前の前後の空白を除く",
			id:       strings.ToUpper(testID),
			devName:  "  iPhone  ",
			now:      now,
			wantID:   testID,
			wantName: "iPhone",
		},
		{
			name:     "名前が40文字",
			id:       testID,
			devName:  strings.Repeat("あ", 40),
			now:      now,
			wantID:   testID,
			wantName: strings.Repeat("あ", 40),
		},
		{name: "名前が41文字", id: testID, devName: strings.Repeat("あ", 41), now: now, wantErr: device.ErrInvalidName},
		{name: "名前が空", id: testID, devName: "", now: now, wantErr: device.ErrInvalidName},
		{name: "名前が空白だけ", id: testID, devName: "   ", now: now, wantErr: device.ErrInvalidName},
		{name: "UUID でない", id: "abc", devName: "Pixel", now: now, wantErr: device.ErrInvalidDeviceID},
		{
			name:    "版7の UUID",
			id:      "018f3c1e-7b2a-7c3d-8e4f-5a6b7c8d9e0f",
			devName: "Pixel",
			now:     now,
			wantErr: device.ErrInvalidDeviceID,
		},
		{
			name:    "変種が RFC でない版4",
			id:      "6f1c2b9e-3d4a-4b5c-cd6e-7f8091a2b3c4",
			devName: "Pixel",
			now:     now,
			wantErr: device.ErrInvalidDeviceID,
		},
		{name: "時刻が下限ちょうど", id: testID, devName: "Pixel", now: minTime, wantID: testID, wantName: "Pixel"},
		{
			name:    "時刻が下限 - 1",
			id:      testID,
			devName: "Pixel",
			now:     time.UnixMilli(0).UTC(),
			wantErr: device.ErrInvalidPairedAt,
		},
		{name: "時刻が上限ちょうど", id: testID, devName: "Pixel", now: maxTime, wantID: testID, wantName: "Pixel"},
		{
			name:    "時刻が上限 + 1",
			id:      testID,
			devName: "Pixel",
			now:     maxTime.Add(time.Millisecond),
			wantErr: device.ErrInvalidPairedAt,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := device.New(tt.id, tt.devName, tt.now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != tt.wantID || got.Name() != tt.wantName || got.State() != device.StatePaired ||
				!got.RelaySynced() || !got.PairedAt().Equal(tt.now) ||
				!got.RevokedAt().IsZero() || !got.LastSeenAt().IsZero() {
				t.Errorf("got = %+v", *got)
			}
		})
	}
}

func TestDevice_UnpairForNewRelay(t *testing.T) {
	t.Parallel()

	pairedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := pairedAt.Add(time.Hour)

	tests := []struct {
		name    string
		state   device.State
		synced  bool
		now     time.Time
		wantErr error
	}{
		{name: "つないでいるスマホを外す", state: device.StatePaired, synced: true, now: now},
		{name: "時刻が上限ちょうど", state: device.StatePaired, synced: true, now: maxTime},
		{
			name:    "時刻が上限 + 1",
			state:   device.StatePaired,
			now:     maxTime.Add(time.Millisecond),
			wantErr: device.ErrInvalidRevokedAt,
		},
		{
			name:    "時刻が下限 - 1",
			state:   device.StatePaired,
			now:     time.UnixMilli(0).UTC(),
			wantErr: device.ErrInvalidRevokedAt,
		},
		{
			name:    "外したスマホは外せない",
			state:   device.StateRevoked,
			synced:  false,
			now:     now,
			wantErr: device.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := device.Reconstruct(device.Record{
				ID: testID, Name: "Pixel", State: tt.state, RelaySynced: tt.synced, PairedAt: pairedAt,
			})

			err := d.UnpairForNewRelay(tt.now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			// 誤りのときは変えない
			wantState, wantRevokedAt, wantSynced := device.StateRevoked, tt.now, true
			if tt.wantErr != nil {
				wantState, wantRevokedAt, wantSynced = tt.state, time.Time{}, tt.synced
			}

			if d.State() != wantState || !d.RevokedAt().Equal(wantRevokedAt) || d.RelaySynced() != wantSynced {
				t.Errorf("got = %+v", *d)
			}
		})
	}
}

func TestDevice_Unpair(t *testing.T) {
	t.Parallel()

	pairedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := pairedAt.Add(time.Hour)

	tests := []struct {
		name    string
		state   device.State
		now     time.Time
		wantErr error
	}{
		{name: "つないでいるスマホを外し、取り次ぎ役へはまだ送っていない", state: device.StatePaired, now: now},
		{name: "時刻が上限ちょうど", state: device.StatePaired, now: maxTime},
		{name: "時刻が下限ちょうど", state: device.StatePaired, now: minTime},
		{
			name:    "時刻が上限 + 1",
			state:   device.StatePaired,
			now:     maxTime.Add(time.Millisecond),
			wantErr: device.ErrInvalidRevokedAt,
		},
		{
			name:    "時刻が下限 - 1",
			state:   device.StatePaired,
			now:     time.UnixMilli(0).UTC(),
			wantErr: device.ErrInvalidRevokedAt,
		},
		{name: "外したスマホは外せない", state: device.StateRevoked, now: now, wantErr: device.ErrInvalidTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := device.Reconstruct(device.Record{
				ID: testID, Name: "Pixel", State: tt.state, RelaySynced: true, PairedAt: pairedAt,
			})

			err := d.Unpair(tt.now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			// 誤りのときは変えない
			wantState, wantRevokedAt, wantSynced := device.StateRevoked, tt.now, false
			if tt.wantErr != nil {
				wantState, wantRevokedAt, wantSynced = tt.state, time.Time{}, true
			}

			if d.State() != wantState || !d.RevokedAt().Equal(wantRevokedAt) || d.RelaySynced() != wantSynced {
				t.Errorf("got = %+v", *d)
			}
		})
	}
}

func TestDevice_ConfirmRelayRevoked(t *testing.T) {
	t.Parallel()

	pairedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		state      device.State
		synced     bool
		wantSynced bool
		wantErr    error
	}{
		{name: "外したことが取り次ぎ役へ届いた", state: device.StateRevoked, synced: false, wantSynced: true},
		{name: "届いた後にもう一度届いても同じ", state: device.StateRevoked, synced: true, wantSynced: true},
		{
			name:       "つないでいるスマホは届いたことにできない",
			state:      device.StatePaired,
			synced:     true,
			wantSynced: true,
			wantErr:    device.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := device.Reconstruct(device.Record{
				ID: testID, Name: "Pixel", State: tt.state, RelaySynced: tt.synced, PairedAt: pairedAt,
			})

			err := d.ConfirmRelayRevoked()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if d.State() != tt.state || d.RelaySynced() != tt.wantSynced {
				t.Errorf("got = %+v", *d)
			}
		})
	}
}

func TestDevice_Rename(t *testing.T) {
	t.Parallel()

	pairedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		state    device.State
		input    string
		wantName string
		wantErr  error
	}{
		{name: "名前を変える", state: device.StatePaired, input: "仕事のスマホ", wantName: "仕事のスマホ"},
		{name: "前後の空白を除く", state: device.StatePaired, input: "  iPad  ", wantName: "iPad"},
		{
			name:     "40文字",
			state:    device.StatePaired,
			input:    strings.Repeat("あ", 40),
			wantName: strings.Repeat("あ", 40),
		},
		{
			name:     "41文字",
			state:    device.StatePaired,
			input:    strings.Repeat("あ", 41),
			wantName: "Pixel",
			wantErr:  device.ErrInvalidName,
		},
		{name: "空白だけ", state: device.StatePaired, input: "   ", wantName: "Pixel", wantErr: device.ErrInvalidName},
		{
			name:     "外したスマホは一覧に無いので、無いものとして断る",
			state:    device.StateRevoked,
			input:    "iPad",
			wantName: "Pixel",
			wantErr:  device.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := device.Reconstruct(device.Record{
				ID: testID, Name: "Pixel", State: tt.state, RelaySynced: true, PairedAt: pairedAt,
			})

			err := d.Rename(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if d.Name() != tt.wantName {
				t.Errorf("Name = %q, want %q", d.Name(), tt.wantName)
			}
		})
	}
}

// スマホの操作を受けたときに、最後に操作を受けた時刻（last_seen_at）を書く（人が決めた（2026-12-09、PR #260 の質問で答えた））。
func TestDevice_ReceiveOperation(t *testing.T) {
	t.Parallel()

	pairedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := pairedAt.Add(time.Hour)

	tests := []struct {
		name    string
		state   device.State
		now     time.Time
		wantErr error
	}{
		{name: "つないでいるスマホの操作を受けた", state: device.StatePaired, now: now},
		{name: "時刻が上限ちょうど", state: device.StatePaired, now: maxTime},
		{
			name:    "時刻が上限 + 1",
			state:   device.StatePaired,
			now:     maxTime.Add(time.Millisecond),
			wantErr: device.ErrInvalidLastSeenAt,
		},
		{
			name:    "時刻が下限 - 1",
			state:   device.StatePaired,
			now:     time.UnixMilli(0).UTC(),
			wantErr: device.ErrInvalidLastSeenAt,
		},
		{name: "外したスマホの操作は受けない", state: device.StateRevoked, now: now, wantErr: device.ErrInvalidTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := device.Reconstruct(device.Record{ID: testID, Name: "Pixel", State: tt.state, PairedAt: pairedAt})

			err := d.ReceiveOperation(tt.now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			// 誤りのときは変えない
			want := tt.now
			if tt.wantErr != nil {
				want = time.Time{}
			}

			if !d.LastSeenAt().Equal(want) || d.State() != tt.state {
				t.Errorf("got = %+v", *d)
			}
		})
	}
}
