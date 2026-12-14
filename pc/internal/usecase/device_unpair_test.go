package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

func TestDeviceUsecase_List(t *testing.T) {
	t.Parallel()

	// iPhone は 20:12 に頼み、20:18 にキューを読み直しただけ（#341）。一覧には読んだ時刻ではなく頼んだ時刻を出す
	requested := devicePairedAt.Add(time.Hour)
	seen := requested.Add(6 * time.Minute)
	withSeen := device.Reconstruct(device.Record{
		ID: testDeviceID2, Name: "iPhone", State: device.StatePaired, RelaySynced: true,
		PairedAt: devicePairedAt.Add(-time.Hour), LastSeenAt: seen,
	})
	existing := []*device.Device{
		reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired),
		withSeen,
		reconstructDevice(testDeviceID3, "iPad", device.StateRevoked),
	}

	tests := []struct {
		name          string
		existing      []*device.Device
		lastRequested map[string]time.Time
		listErr       error
		requestErr    error
		want          []DeviceOutput
		wantErr       error
	}{
		{
			name:     "つないでいるスマホだけを、つないだ順に、作った最後の依頼の時刻と返す",
			existing: existing,
			// 外したスマホの依頼の時刻は、一覧に出さないので使わない
			lastRequested: map[string]time.Time{testDeviceID2: requested, testDeviceID3: seen},
			want: []DeviceOutput{
				{
					ID:              testDeviceID2,
					Name:            "iPhone",
					PairedAt:        devicePairedAt.Add(-time.Hour),
					LastRequestedAt: requested,
				},
				{ID: testDeviceID1, Name: "Pixel 8", PairedAt: devicePairedAt},
			},
		},
		{
			name:     "依頼が1つも無ければ、操作を受けていても最後の依頼はゼロの値",
			existing: existing[1:2],
			want: []DeviceOutput{
				{ID: testDeviceID2, Name: "iPhone", PairedAt: devicePairedAt.Add(-time.Hour)},
			},
		},
		{name: "無ければ空", want: []DeviceOutput{}},
		{name: "スマホを読めなければ誤りを包んで返す", listErr: errFake, wantErr: errFake},
		{name: "依頼の時刻を読めなければ誤りを包んで返す", existing: existing, requestErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.listErr = tt.listErr
			requests := newFakeDeviceRequestReader(t, tt.lastRequested)
			requests.err = tt.requestErr
			uc := NewDeviceUsecase(repo, requests, fakeTxManager{}, nil, nil)

			got, err := uc.List(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !slices.Equal(got.Items, tt.want) {
				t.Errorf("got = %+v, want %+v", got.Items, tt.want)
			}
		})
	}
}

func TestDeviceUsecase_Unpair(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	unsynced := device.Reconstruct(device.Record{
		ID: testDeviceID1, Name: "Pixel 8", State: device.StateRevoked, RelaySynced: false,
		PairedAt: devicePairedAt, RevokedAt: devicePairedAt.Add(time.Hour),
	})

	tests := []struct {
		name      string
		existing  []*device.Device
		findErr   error
		updateErr error
		relayErr  error
		input     UnpairDeviceInput
		want      UnpairDeviceOutput
		wantSent  []string
		// 終わった後の行の状態と relay_synced。nil なら行を確かめない
		wantState  device.State
		wantSynced bool
		wantErr    error
	}{
		{
			name:       "PC で外し、取り次ぎ役へ届いたら relay_synced を1にする",
			existing:   []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			input:      UnpairDeviceInput{DeviceID: testDeviceID1},
			want:       UnpairDeviceOutput{RelaySynced: true},
			wantSent:   []string{testDeviceID1},
			wantState:  device.StateRevoked,
			wantSynced: true,
		},
		{
			name:      "取り次ぎ役とつながっていなくても PC では外し、relay_synced を0のまま返す",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			relayErr:  ErrRelayOffline,
			input:     UnpairDeviceInput{DeviceID: testDeviceID1},
			want:      UnpairDeviceOutput{RelaySynced: false},
			wantSent:  []string{testDeviceID1},
			wantState: device.StateRevoked,
		},
		{
			name:      "取り次ぎ役の答えが来なくても PC では外す",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			relayErr:  ErrRelayNoAnswer,
			input:     UnpairDeviceInput{DeviceID: testDeviceID1},
			want:      UnpairDeviceOutput{RelaySynced: false},
			wantSent:  []string{testDeviceID1},
			wantState: device.StateRevoked,
		},
		{
			name:      "既に外したスマホは already で、送らない",
			existing:  []*device.Device{unsynced},
			input:     UnpairDeviceInput{DeviceID: testDeviceID1},
			want:      UnpairDeviceOutput{Already: true, RelaySynced: false},
			wantState: device.StateRevoked,
		},
		{name: "無いスマホは NOT_FOUND", input: UnpairDeviceInput{DeviceID: testDeviceID2}, wantErr: device.ErrNotFound},
		{name: "ID が UUID でない", input: UnpairDeviceInput{DeviceID: "abc"}, wantErr: device.ErrInvalidDeviceID},
		{
			name:      "保存できなければ記録を変えず、取り次ぎ役へ送らない",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			updateErr: errFake,
			input:     UnpairDeviceInput{DeviceID: testDeviceID1},
			wantState: device.StatePaired,
			wantErr:   errFake,
		},
		{
			name:     "読めなければ誤りを包んで返す",
			findErr:  errFake,
			input:    UnpairDeviceInput{DeviceID: testDeviceID1},
			wantErr:  errFake,
			existing: []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			// 行は変わらない
			wantState: device.StatePaired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.findErr = tt.findErr
			repo.updateErr = tt.updateErr
			relay := &fakeDeviceRelay{err: tt.relayErr}
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, nil, relay)
			uc.now = func() time.Time { return now }

			got, err := uc.Unpair(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(relay.sent, tt.wantSent) {
				t.Errorf("送った = %v, want %v", relay.sent, tt.wantSent)
			}

			checkStoredState(t, repo.stored(device.ID(tt.input.DeviceID)), tt.wantState, tt.wantSynced)

			if tt.wantErr == nil && *got != tt.want {
				t.Errorf("got = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestDeviceUsecase_Rename(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		existing  []*device.Device
		updateErr error
		input     RenameDeviceInput
		want      DeviceOutput
		wantName  string
		wantErr   error
	}{
		{
			name:     "PC の名前だけを変える",
			existing: []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			input:    RenameDeviceInput{DeviceID: testDeviceID1, Name: " 仕事のスマホ "},
			want:     DeviceOutput{ID: testDeviceID1, Name: "仕事のスマホ", PairedAt: devicePairedAt},
			wantName: "仕事のスマホ",
		},
		{
			name:     "名前が正しくなければ変えない",
			existing: []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			input:    RenameDeviceInput{DeviceID: testDeviceID1, Name: ""},
			wantName: "Pixel 8",
			wantErr:  device.ErrInvalidName,
		},
		{
			name:     "外したスマホは NOT_FOUND",
			existing: []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StateRevoked)},
			input:    RenameDeviceInput{DeviceID: testDeviceID1, Name: "iPad"},
			wantName: "Pixel 8",
			wantErr:  device.ErrNotFound,
		},
		{
			name:    "無いスマホは NOT_FOUND",
			input:   RenameDeviceInput{DeviceID: testDeviceID2, Name: "iPad"},
			wantErr: device.ErrNotFound,
		},
		{
			name:      "保存できなければ誤りを包んで返す",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			updateErr: errFake,
			input:     RenameDeviceInput{DeviceID: testDeviceID1, Name: "iPad"},
			wantName:  "Pixel 8",
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.updateErr = tt.updateErr
			relay := &fakeDeviceRelay{}
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, nil, relay)

			got, err := uc.Rename(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			checkStoredName(t, repo.stored(device.ID(tt.input.DeviceID)), tt.wantName)

			// 名前は取り次ぎ役へ送らない
			if len(relay.sent) != 0 {
				t.Errorf("送った = %v, want なし", relay.sent)
			}

			if tt.wantErr == nil && *got != tt.want {
				t.Errorf("got = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestDeviceUsecase_Resend(t *testing.T) {
	t.Parallel()

	revoked := func(id device.ID, synced bool) *device.Device {
		return device.Reconstruct(device.Record{
			ID: id, Name: "スマホ", State: device.StateRevoked, RelaySynced: synced,
			PairedAt: devicePairedAt, RevokedAt: devicePairedAt.Add(time.Hour),
		})
	}

	tests := []struct {
		name        string
		existing    []*device.Device
		listErr     error
		canceled    bool
		relayErr    error
		input       SyncDevicesInput
		wantSent    []string
		wantSynced  map[device.ID]bool
		wantNotices []string
	}{
		{
			name: "届いていない外した記録と、PC で外したのに取り次ぎ役で paired のスマホを送り直す",
			existing: []*device.Device{
				revoked(testDeviceID1, false),
				revoked(testDeviceID2, true),
				revoked(testDeviceID3, true),
			},
			input: SyncDevicesInput{Devices: []RelayDeviceInput{
				{DeviceID: testDeviceID2, Name: "スマホ", State: "paired"},
				{DeviceID: testDeviceID3, Name: "スマホ", State: "revoked"},
			}},
			wantSent:   []string{testDeviceID1, testDeviceID2},
			wantSynced: map[device.ID]bool{testDeviceID1: true, testDeviceID2: true, testDeviceID3: true},
		},
		{
			name:       "届かなければ relay_synced を0のまま残し、次につないだときにまた送る",
			existing:   []*device.Device{revoked(testDeviceID1, false)},
			relayErr:   ErrRelayNoAnswer,
			wantSent:   []string{testDeviceID1},
			wantSynced: map[device.ID]bool{testDeviceID1: false},
		},
		{
			name: "つないでいるスマホと、届いた外した記録は送らない",
			existing: []*device.Device{
				reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired),
				revoked(testDeviceID2, true),
			},
			input: SyncDevicesInput{Devices: []RelayDeviceInput{
				{DeviceID: testDeviceID1, Name: "Pixel 8", State: "paired"},
			}},
			wantSynced: map[device.ID]bool{testDeviceID1: true, testDeviceID2: true},
		},
		{
			name:        "外した記録を読めなければ、送らずに学習者へ知らせる",
			existing:    []*device.Device{revoked(testDeviceID1, false)},
			listErr:     errFake,
			wantSynced:  map[device.ID]bool{testDeviceID1: false},
			wantNotices: []string{noticeDeviceResendFailed},
		},
		{
			name:       "接続が終わって止まった後に読めなくても、知らせない",
			existing:   []*device.Device{revoked(testDeviceID1, false)},
			listErr:    context.Canceled,
			canceled:   true,
			wantSynced: map[device.ID]bool{testDeviceID1: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.listErr = tt.listErr
			relay := &fakeDeviceRelay{err: tt.relayErr}
			notifier := &fakeDeviceNotifier{}
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, notifier, relay)

			uc.Resend(resendContext(t, tt.canceled), tt.input)

			if !slices.Equal(notifier.notices, tt.wantNotices) {
				t.Errorf("知らせ = %v, want %v", notifier.notices, tt.wantNotices)
			}

			if !slices.Equal(relay.sent, tt.wantSent) {
				t.Errorf("送った = %v, want %v", relay.sent, tt.wantSent)
			}

			checkStoredSynced(t, repo, tt.wantSynced)
		})
	}
}

// resendContext は、送り直しに渡す ctx を返す。canceled なら、接続が終わった後のように止めてから返す。
func resendContext(t *testing.T, canceled bool) context.Context {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	if canceled {
		cancel()

		return ctx
	}

	t.Cleanup(cancel)

	return ctx
}

// checkStoredSynced は、id ごとの行の relay_synced が want かを確かめる。
func checkStoredSynced(t *testing.T, repo *fakeDeviceRepository, want map[device.ID]bool) {
	t.Helper()

	for id, w := range want {
		if got := repo.stored(id).RelaySynced(); got != w {
			t.Errorf("%s の relay_synced = %v, want %v", id, got, w)
		}
	}
}

// checkStoredState は、行 d（無ければ確かめない）の状態が wantState で、外した行なら relay_synced が wantSynced かを確かめる。
func checkStoredState(t *testing.T, d *device.Device, wantState device.State, wantSynced bool) {
	t.Helper()

	if d == nil {
		return
	}

	if d.State() != wantState || (d.State() == device.StateRevoked && d.RelaySynced() != wantSynced) {
		t.Errorf("行 = %s synced %v, want %s synced %v", d.State(), d.RelaySynced(), wantState, wantSynced)
	}
}

// checkStoredName は、行 d（無ければ確かめない）の名前が wantName かを確かめる。
func checkStoredName(t *testing.T, d *device.Device, wantName string) {
	t.Helper()

	if d != nil && d.Name() != wantName {
		t.Errorf("名前 = %q, want %q", d.Name(), wantName)
	}
}
