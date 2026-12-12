package device_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

const (
	validID    = "3f2b8c1e-5d4a-4b6f-9c7e-1a2b3c4d5e6f"
	validToken = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ0123-_6"
)

func TestParseCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    device.Code
		wantErr error
	}{
		{name: "6けたの数字", input: "482913", want: "482913"},
		{name: "0で始まる6けた", input: "048291", want: "048291"},
		{name: "前後の空白を除く", input: "  482913\n", want: "482913"},
		{name: "間の空白を除く（PC の示し方の「482 913」）", input: "482 913", want: "482913"},
		{name: "全角の空白も除く", input: "482　913", want: "482913"},
		{name: "5けたは断る", input: "48291", wantErr: device.ErrInvalidCode},
		{name: "7けたは断る", input: "4829130", wantErr: device.ErrInvalidCode},
		{name: "英字を含むと断る", input: "48291a", wantErr: device.ErrInvalidCode},
		{name: "全角の数字は断る", input: "４８２９１３", wantErr: device.ErrInvalidCode},
		{name: "空は断る", input: "", wantErr: device.ErrInvalidCode},
		{name: "空白だけは断る", input: "   ", wantErr: device.ErrInvalidCode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := device.ParseCode(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("code = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		id      string
		token   string
		wantErr error
	}{
		{name: "UUID と43文字の鍵", id: validID, token: validToken},
		{name: "ID が UUID でないと断る", id: "not-a-uuid", token: validToken, wantErr: device.ErrInvalidDeviceID},
		{name: "ID の大文字を断る", id: strings.ToUpper(validID), token: validToken, wantErr: device.ErrInvalidDeviceID},
		{name: "ID が空なら断る", id: "", token: validToken, wantErr: device.ErrInvalidDeviceID},
		{name: "鍵が42文字なら断る", id: validID, token: validToken[:42], wantErr: device.ErrInvalidDeviceToken},
		{name: "鍵が44文字なら断る", id: validID, token: validToken + "a", wantErr: device.ErrInvalidDeviceToken},
		{
			name:    "鍵に base64url でない文字があると断る",
			id:      validID,
			token:   validToken[:42] + "=",
			wantErr: device.ErrInvalidDeviceToken,
		},
		{name: "鍵が空なら断る", id: validID, token: "", wantErr: device.ErrInvalidDeviceToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := device.New(tt.id, tt.token)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != tt.id || got.Token() != tt.token || got.PushToken() != "" {
				t.Errorf(
					"device = (%q, %q, %q), want (%q, %q, \"\")",
					got.ID(),
					got.Token(),
					got.PushToken(),
					tt.id,
					tt.token,
				)
			}
		})
	}
}

func TestReconstruct(t *testing.T) {
	t.Parallel()

	got := device.Reconstruct(validID, validToken, "fcm-token")
	if got.ID() != validID || got.Token() != validToken || got.PushToken() != "fcm-token" {
		t.Errorf("device = (%q, %q, %q)", got.ID(), got.Token(), got.PushToken())
	}
}

func TestDevice_RegisterPush(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "FCM のトークンの形（英数字と :・.・-・_）", input: "fcm:abc_x-y.z0123456789"},
		{name: "20文字は受ける", input: strings.Repeat("a", 20)},
		{name: "4096文字は受ける", input: strings.Repeat("a", 4096)},
		{name: "19文字は断る", input: strings.Repeat("a", 19), wantErr: device.ErrInvalidPushToken},
		{name: "4097文字は断る", input: strings.Repeat("a", 4097), wantErr: device.ErrInvalidPushToken},
		{name: "空白を含むと断る", input: strings.Repeat("a", 20) + " b", wantErr: device.ErrInvalidPushToken},
		{name: "/ を含むと断る", input: strings.Repeat("a", 20) + "/", wantErr: device.ErrInvalidPushToken},
		{name: "空は断る", input: "", wantErr: device.ErrInvalidPushToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := device.Reconstruct(validID, validToken, "")

			err := d.RegisterPush(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			want := tt.input
			if tt.wantErr != nil {
				want = ""
			}

			if d.PushToken() != want {
				t.Errorf("push token = %q, want %q", d.PushToken(), want)
			}
		})
	}
}

// 届け先を忘れると、置けていないものとして空にする。
func TestDevice_UnregisterPush(t *testing.T) {
	t.Parallel()

	d := device.Reconstruct(validID, validToken, "fcm:abc_x-y.z0123456789")
	d.UnregisterPush()

	if d.PushToken() != "" {
		t.Errorf("push token = %q, want empty", d.PushToken())
	}
}
