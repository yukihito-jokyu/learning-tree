package usecase

import (
	"errors"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

const (
	testDeviceID    = "3f2b8c1e-5d4a-4b6f-9c7e-1a2b3c4d5e6f"
	testDeviceToken = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ0123-_6"
	testDeviceName  = "Android（アプリ）"
	// sentPair は、コード 482913 を取り次ぎ役へ送ったときの fakeRelayClient.sent の1件。
	sentPair = "482913 " + testDeviceName
)

var errBroken = errors.New("broken")

func TestDeviceUsecase_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		store   *fakeDeviceStore
		want    DeviceOutput
		wantErr error
	}{
		{
			name:  "鍵があればつないである",
			store: &fakeDeviceStore{device: device.Reconstruct(testDeviceID, testDeviceToken, "")},
			want:  DeviceOutput{Paired: true},
		},
		{name: "鍵が無ければつないでいない", store: &fakeDeviceStore{}, want: DeviceOutput{Paired: false}},
		{name: "保管のエラーは包んで返す", store: &fakeDeviceStore{err: errBroken}, wantErr: errBroken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewDeviceUsecase(tt.store, &fakeRelayClient{}, &fakePCClient{}, testDeviceName)

			got, err := uc.Get(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != tt.want {
				t.Errorf("output = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestDeviceUsecase_Pair(t *testing.T) {
	t.Parallel()

	paired := device.Reconstruct(testDeviceID, testDeviceToken, "")

	tests := []struct {
		name     string
		store    *fakeDeviceStore
		relayErr error
		input    PairDeviceInput
		wantSent []string // 取り次ぎ役へ送ったもの。C026 では送らない
		wantErr  error
	}{
		{
			name:     "つないで鍵を保管に置く",
			store:    &fakeDeviceStore{},
			input:    PairDeviceInput{Code: "482913"},
			wantSent: []string{sentPair},
		},
		{
			name:     "前後と間の空白を除いて送る",
			store:    &fakeDeviceStore{},
			input:    PairDeviceInput{Code: " 482 913 "},
			wantSent: []string{sentPair},
		},
		{
			name:    "5けたは取り次ぎ役へ送らない",
			store:   &fakeDeviceStore{},
			input:   PairDeviceInput{Code: "48291"},
			wantErr: device.ErrInvalidCode,
		},
		{
			name:    "7けたは取り次ぎ役へ送らない",
			store:   &fakeDeviceStore{},
			input:   PairDeviceInput{Code: "4829130"},
			wantErr: device.ErrInvalidCode,
		},
		{
			name:    "英字を含む値は取り次ぎ役へ送らない",
			store:   &fakeDeviceStore{},
			input:   PairDeviceInput{Code: "48a913"},
			wantErr: device.ErrInvalidCode,
		},
		{
			name:     "コードが違うか期限切れなら保管しない",
			store:    &fakeDeviceStore{},
			relayErr: device.ErrCodeInvalid,
			input:    PairDeviceInput{Code: "482913"},
			wantSent: []string{sentPair},
			wantErr:  device.ErrCodeInvalid,
		},
		{
			name:     "5台つないであれば保管しない",
			store:    &fakeDeviceStore{},
			relayErr: device.ErrDeviceLimit,
			input:    PairDeviceInput{Code: "482913"},
			wantSent: []string{sentPair},
			wantErr:  device.ErrDeviceLimit,
		},
		{
			name:     "取り次ぎ役が答えなければ保管しない",
			store:    &fakeDeviceStore{},
			relayErr: ErrRelayUnavailable,
			input:    PairDeviceInput{Code: "482913"},
			wantSent: []string{sentPair},
			wantErr:  ErrRelayUnavailable,
		},
		{
			name:     "保管のエラーは包んで返す",
			store:    &fakeDeviceStore{err: errBroken},
			input:    PairDeviceInput{Code: "482913"},
			wantSent: []string{sentPair},
			wantErr:  errBroken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			relay := &fakeRelayClient{device: paired, err: tt.relayErr}
			uc := NewDeviceUsecase(tt.store, relay, &fakePCClient{}, testDeviceName)

			got, err := uc.Pair(t.Context(), tt.input)
			if !slices.Equal(relay.sent, tt.wantSent) {
				t.Errorf("sent = %q, want %q", relay.sent, tt.wantSent)
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			checkPaired(t, got, tt.store, paired, tt.wantErr == nil)
		})
	}
}

// checkPaired は、つなげたときだけつないだ答えを返し、つなぎ込みを1回保管に置いたことを確かめる。
func checkPaired(t *testing.T, got *DeviceOutput, store *fakeDeviceStore, paired *device.Device, ok bool) {
	t.Helper()

	if !ok {
		if len(store.saved) != 0 {
			t.Errorf("saved = %v, want none", store.saved)
		}

		return
	}

	if *got != (DeviceOutput{Paired: true}) || !slices.Equal(store.saved, []*device.Device{paired}) {
		t.Errorf("output = %+v, saved = %v, want paired and saved once", *got, store.saved)
	}
}
