package keystore

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

const (
	testDeviceID    = "3f2b8c1e-5d4a-4b6f-9c7e-1a2b3c4d5e6f"
	testDeviceToken = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ0123-_6"
)

var errBroken = errors.New("broken")

// fakeStorage は端末の暗号化した保管の差し替え。名前ごとの値を持つ。
type fakeStorage struct {
	values map[string]string
	err    error // 設定すると全メソッドがこのエラーを返す
}

func (s *fakeStorage) SecureSet(key, value string) error {
	if s.err != nil {
		return s.err
	}

	s.values[key] = value

	return nil
}

func (s *fakeStorage) SecureGet(key string) (string, bool, error) {
	if s.err != nil {
		return "", false, s.err
	}

	value, found := s.values[key]

	return value, found, nil
}

func TestStore_Load(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		storage *fakeStorage
		want    *device.Device
		wantErr error
	}{
		{
			name:    "置いた JSON を読む",
			storage: &fakeStorage{values: map[string]string{keyDevice: storedJSON("fcm")}},
			want:    device.Reconstruct(testDeviceID, testDeviceToken, "fcm"),
		},
		{name: "無ければつないでいない", storage: &fakeStorage{values: map[string]string{}}, wantErr: device.ErrNotPaired},
		{
			name: "鍵が空ならつないでいない",
			storage: &fakeStorage{
				values: map[string]string{keyDevice: `{"device_id":"` + testDeviceID + `","device_token":""}`},
			},
			wantErr: device.ErrNotPaired,
		},
		{name: "保管のエラーは包んで返す", storage: &fakeStorage{err: errBroken}, wantErr: errBroken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := New(tt.storage).Load(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != *tt.want {
				t.Errorf("device = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestStore_Load_brokenJSON(t *testing.T) {
	t.Parallel()

	_, err := New(&fakeStorage{values: map[string]string{keyDevice: "{"}}).Load(t.Context())
	if err == nil || errors.Is(err, device.ErrNotPaired) {
		t.Fatalf("err = %v, want a decode error", err)
	}
}

func (s *fakeStorage) SecureDelete(key string) error {
	if s.err != nil {
		return s.err
	}

	delete(s.values, key)

	return nil
}

func TestStore_Delete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		storage *fakeStorage
		wantErr error
	}{
		{name: "置いてあるつなぎ込みを消す", storage: &fakeStorage{values: map[string]string{keyDevice: storedJSON("")}}},
		{name: "無くても成功にする", storage: &fakeStorage{values: map[string]string{}}},
		{name: "保管のエラーは包んで返す", storage: &fakeStorage{err: errBroken}, wantErr: errBroken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := New(tt.storage).Delete(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if _, found := tt.storage.values[keyDevice]; found {
				t.Errorf("%s がまだある", keyDevice)
			}
		})
	}
}

func TestStore_Save(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		storage *fakeStorage
		want    string
		wantErr error
	}{
		{
			name:    "learning-tree.device に snake_case の JSON で置く",
			storage: &fakeStorage{values: map[string]string{}},
			want:    storedJSON(""),
		},
		{name: "保管のエラーは包んで返す", storage: &fakeStorage{err: errBroken}, wantErr: errBroken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := New(tt.storage).Save(t.Context(), device.Reconstruct(testDeviceID, testDeviceToken, ""))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got := tt.storage.values[keyDevice]; got != tt.want {
				t.Errorf("stored = %s, want %s", got, tt.want)
			}
		})
	}
}

// storedJSON は、保管に置く JSON（設計書の phone_storage の列の snake_case）。
func storedJSON(pushToken string) string {
	return `{"device_id":"` + testDeviceID + `","device_token":"` + testDeviceToken +
		`","push_token":"` + pushToken + `"}`
}
