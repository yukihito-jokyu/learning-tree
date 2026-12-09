package pairingcode_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pairingcode"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		code        string
		expiresAtMs int64
		wantErr     error
	}{
		{name: "6けたの数字", code: "482913", expiresAtMs: 1_800_000_000_000},
		{name: "0で始まる6けた", code: "000000", expiresAtMs: 1_800_000_000_000},
		{name: "999999", code: "999999", expiresAtMs: 1_800_000_000_000},
		{name: "5けた", code: "48291", expiresAtMs: 1_800_000_000_000, wantErr: pairingcode.ErrInvalidCode},
		{name: "7けた", code: "4829130", expiresAtMs: 1_800_000_000_000, wantErr: pairingcode.ErrInvalidCode},
		{name: "英字を含む", code: "48291a", expiresAtMs: 1_800_000_000_000, wantErr: pairingcode.ErrInvalidCode},
		{name: "全角の数字", code: "４８２９１３", expiresAtMs: 1_800_000_000_000, wantErr: pairingcode.ErrInvalidCode},
		{
			name:        "DEVICE_LIMIT は数字でない",
			code:        "DEVICE_LIMIT",
			expiresAtMs: 1_800_000_000_000,
			wantErr:     pairingcode.ErrInvalidCode,
		},
		{name: "期限が下限ちょうど", code: "482913", expiresAtMs: 1},
		{name: "期限が下限 - 1", code: "482913", expiresAtMs: 0, wantErr: pairingcode.ErrInvalidExpiresAt},
		{name: "期限が上限ちょうど", code: "482913", expiresAtMs: 253402300799999},
		{name: "期限が上限 + 1", code: "482913", expiresAtMs: 253402300800000, wantErr: pairingcode.ErrInvalidExpiresAt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := pairingcode.New(tt.code, tt.expiresAtMs)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Code() != tt.code {
				t.Errorf("Code() = %q, want %q", got.Code(), tt.code)
			}

			want := time.UnixMilli(tt.expiresAtMs).UTC()
			if !got.ExpiresAt().Equal(want) || got.ExpiresAt().Location() != time.UTC {
				t.Errorf("ExpiresAt() = %v, want %v", got.ExpiresAt(), want)
			}
		})
	}
}
