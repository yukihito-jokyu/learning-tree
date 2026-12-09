package usecase

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pairingcode"
)

func TestPairingCodeUsecase_Create(t *testing.T) {
	t.Parallel()

	code, err := pairingcode.New("482913", 1_800_000_600_000)
	if err != nil {
		t.Fatal(err)
	}

	relay := &fakePairingCodeClient{code: code}

	got, err := NewPairingCodeUsecase(relay).Create(t.Context())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	want := &PairingCodeOutput{Code: "482913", ExpiresAt: time.UnixMilli(1_800_000_600_000).UTC()}
	if got.Code != want.Code || !got.ExpiresAt.Equal(want.ExpiresAt) || relay.calls != 1 {
		t.Errorf("got %+v (calls %d), want %+v (calls 1)", got, relay.calls, want)
	}
}

func TestPairingCodeUsecase_CreateFailed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		wantCode string
	}{
		{name: "つながっていなければ RELAY_OFFLINE", err: ErrRelayOffline, wantCode: "RELAY_OFFLINE"},
		{name: "スマホが5台なら DEVICE_LIMIT", err: ErrDeviceLimit, wantCode: "DEVICE_LIMIT"},
		{name: "答えが届かなければ RESULT_UNKNOWN", err: ErrRelayNoAnswer, wantCode: "RESULT_UNKNOWN"},
		{name: "取り次ぎ役が形を誤りとしたら INVALID_INPUT", err: ErrRelayInvalidInput, wantCode: "INVALID_INPUT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewPairingCodeUsecase(&fakePairingCodeClient{err: tt.err}).Create(t.Context())
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, want %v", err, tt.err)
			}

			if info, _ := DescribeError(err, "INTERNAL"); info.Code != tt.wantCode {
				t.Errorf("code = %s, want %s", info.Code, tt.wantCode)
			}
		})
	}
}
