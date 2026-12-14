package usecase

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

const (
	testDeviceID1 = "11111111-1111-4111-8111-111111111111"
	testDeviceID2 = "22222222-2222-4222-8222-222222222222"
	testDeviceID3 = "33333333-3333-4333-8333-333333333333"
)

var devicePairedAt = time.Date(2025, time.December, 1, 0, 0, 0, 0, time.UTC)

func TestDeviceUsecase_Pair(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		existing    []*device.Device
		addErr      error
		input       PairDeviceInput
		wantPaired  []string
		wantNotices []string
		// 終わった後の行（id → paired_at）
		wantStored map[device.ID]time.Time
	}{
		{
			name:       "新しいスマホを加えて知らせる",
			input:      PairDeviceInput{DeviceID: testDeviceID1, Name: "Pixel 8"},
			wantPaired: []string{testDeviceID1 + " Pixel 8"},
			wantStored: map[device.ID]time.Time{testDeviceID1: now},
		},
		{
			name:       "同じスマホを2回受けても1行で、知らせない",
			existing:   []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			input:      PairDeviceInput{DeviceID: testDeviceID1, Name: "Pixel 8"},
			wantStored: map[device.ID]time.Time{testDeviceID1: devicePairedAt},
		},
		{
			name:        "名前が正しくなければ加えず、文で知らせる",
			input:       PairDeviceInput{DeviceID: testDeviceID1, Name: strings.Repeat("あ", 41)},
			wantNotices: []string{noticeDeviceInvalid},
		},
		{
			name:        "ID が正しくなければ加えず、文で知らせる",
			input:       PairDeviceInput{DeviceID: "abc", Name: "Pixel"},
			wantNotices: []string{noticeDeviceInvalid},
		},
		{
			name:        "記録できなければ、名前を入れた文で知らせる",
			addErr:      errFake,
			input:       PairDeviceInput{DeviceID: testDeviceID1, Name: "Pixel 8"},
			wantNotices: []string{fmt.Sprintf(noticeDeviceSaveFailed, "Pixel 8")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.addErr = tt.addErr
			notifier := &fakeDeviceNotifier{}
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, notifier, nil)
			uc.now = func() time.Time { return now }

			uc.Pair(t.Context(), tt.input)

			if !slices.Equal(notifier.paired, tt.wantPaired) || !slices.Equal(notifier.notices, tt.wantNotices) {
				t.Errorf("知らせ = %v %v, want %v %v", notifier.paired, notifier.notices, tt.wantPaired, tt.wantNotices)
			}

			got := map[device.ID]time.Time{}
			for id, d := range repo.devices {
				got[id] = d.PairedAt()
			}

			if !maps.Equal(got, tt.wantStored) {
				t.Errorf("行 = %v, want %v", got, tt.wantStored)
			}
		})
	}
}

func TestDeviceUsecase_Sync(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		existing    []*device.Device
		input       SyncDevicesInput
		wantPaired  []string
		wantNotices []string
		wantStates  map[device.ID]device.State
	}{
		{
			name: "PC に無い paired だけを加えて知らせ、revoked は加えない",
			existing: []*device.Device{
				reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired),
			},
			input: SyncDevicesInput{Devices: []RelayDeviceInput{
				{DeviceID: testDeviceID1, Name: "Pixel 8", State: "paired"},
				{DeviceID: testDeviceID2, Name: "iPhone", State: "paired"},
				{DeviceID: testDeviceID3, Name: "iPad", State: "revoked"},
			}},
			wantPaired: []string{testDeviceID2 + " iPhone"},
			wantStates: map[device.ID]device.State{
				testDeviceID1: device.StatePaired,
				testDeviceID2: device.StatePaired,
			},
		},
		{
			name:     "PC で外したスマホは、一覧で paired でも戻さない",
			existing: []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StateRevoked)},
			input: SyncDevicesInput{Devices: []RelayDeviceInput{
				{DeviceID: testDeviceID1, Name: "Pixel 8", State: "paired"},
			}},
			wantStates: map[device.ID]device.State{testDeviceID1: device.StateRevoked},
		},
		{
			name: "正しくない1台は文で知らせ、残りを加える",
			input: SyncDevicesInput{Devices: []RelayDeviceInput{
				{DeviceID: "abc", Name: "Pixel", State: "paired"},
				{DeviceID: testDeviceID2, Name: "iPhone", State: "paired"},
			}},
			wantPaired:  []string{testDeviceID2 + " iPhone"},
			wantNotices: []string{noticeDeviceInvalid},
			wantStates:  map[device.ID]device.State{testDeviceID2: device.StatePaired},
		},
		{name: "空の一覧では何もしない", wantStates: map[device.ID]device.State{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			notifier := &fakeDeviceNotifier{}
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, notifier, nil)

			uc.Sync(t.Context(), tt.input)

			if !slices.Equal(notifier.paired, tt.wantPaired) || !slices.Equal(notifier.notices, tt.wantNotices) {
				t.Errorf("知らせ = %v %v, want %v %v", notifier.paired, notifier.notices, tt.wantPaired, tt.wantNotices)
			}

			got := map[device.ID]device.State{}
			for id, d := range repo.devices {
				got[id] = d.State()
			}

			if fmt.Sprint(got) != fmt.Sprint(tt.wantStates) {
				t.Errorf("状態 = %v, want %v", got, tt.wantStates)
			}
		})
	}
}

func TestDeviceUsecase_UnpairAll(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		existing  []*device.Device
		listErr   error
		updateErr error
		want      DeviceUnpairOutput
		wantErr   error
	}{
		{
			name: "つないでいるスマホを全て外し、外した台数を返す",
			existing: []*device.Device{
				reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired),
				reconstructDevice(testDeviceID2, "iPhone", device.StatePaired),
				reconstructDevice(testDeviceID3, "iPad", device.StateRevoked),
			},
			want: DeviceUnpairOutput{Count: 2},
		},
		{
			name: "新しい取り次ぎ役は知らないので、届いていない外した記録も届いたことにする",
			existing: []*device.Device{
				reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired),
				device.Reconstruct(device.Record{
					ID: testDeviceID3, Name: "iPad", State: device.StateRevoked, RelaySynced: false,
					PairedAt: devicePairedAt, RevokedAt: devicePairedAt.Add(time.Hour),
				}),
			},
			want: DeviceUnpairOutput{Count: 1},
		},
		{name: "スマホが無ければ0台", want: DeviceUnpairOutput{Count: 0}},
		{name: "一覧を読めなければ誤りを包んで返す", listErr: errFake, wantErr: errFake},
		{
			name:      "書き換えられなければ誤りを包んで返す",
			existing:  []*device.Device{reconstructDevice(testDeviceID1, "Pixel 8", device.StatePaired)},
			updateErr: errFake,
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeDeviceRepository(tt.existing...)
			repo.listErr = tt.listErr
			repo.updateErr = tt.updateErr
			uc := NewDeviceUsecase(repo, nil, fakeTxManager{}, nil, nil)
			uc.now = func() time.Time { return now }

			got, err := uc.UnpairAll(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != tt.want {
				t.Errorf("got = %+v, want %+v", *got, tt.want)
			}

			checkAllUnpaired(t, repo, now)
		})
	}
}

func reconstructDevice(id device.ID, name string, state device.State) *device.Device {
	r := device.Record{ID: id, Name: name, State: state, RelaySynced: true, PairedAt: devicePairedAt}
	if state == device.StateRevoked {
		r.RevokedAt = devicePairedAt.Add(time.Hour)
	}

	return device.Reconstruct(r)
}

// checkAllUnpaired は、記録のスマホが全て外してあり、今回外したものは外した時刻が now であることを確かめる。
func checkAllUnpaired(t *testing.T, repo *fakeDeviceRepository, now time.Time) {
	t.Helper()

	for id, d := range repo.devices {
		if d.State() != device.StateRevoked || (id != testDeviceID3 && !d.RevokedAt().Equal(now)) || !d.RelaySynced() {
			t.Errorf("%s = %s %v synced %v, want revoked %v synced", id, d.State(), d.RevokedAt(), d.RelaySynced(), now)
		}
	}
}
