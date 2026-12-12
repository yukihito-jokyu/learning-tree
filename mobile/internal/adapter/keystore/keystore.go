package keystore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// keyDevice は、端末の暗号化した保管に置く名前（設計書の phone_storage）。
const keyDevice = "learning-tree.device"

var _ usecase.DeviceStore = (*Store)(nil)

// secureStorage は、端末の暗号化した保管。main.go から Wails の application.Mobile を渡す。
type secureStorage interface {
	SecureSet(key, value string) error
	SecureGet(key string) (value string, found bool, err error)
	SecureDelete(key string) error
}

// Store は、このスマホのつなぎ込みを端末の暗号化した保管に1つの JSON で置く。
type Store struct {
	storage secureStorage
}

// storedDevice は、保管に置く JSON（設計書の phone_storage の列）。notify_enabled は、つなぐ前からあり、外しても残る
// （人が決めた（2026-12-12、#293 の質問で答えた））。無ければ既定のオン。
type storedDevice struct {
	DeviceID      string `json:"device_id"`
	DeviceToken   string `json:"device_token"`
	PushToken     string `json:"push_token"`
	NotifyEnabled *bool  `json:"notify_enabled,omitempty"`
}

// New は Store を作る。
func New(storage secureStorage) *Store {
	return &Store{storage: storage}
}

// Load は、保管からつなぎ込みを読む。無いか、スマホの ID か鍵が空なら device.ErrNotPaired を返す。
func (s *Store) Load(_ context.Context) (*device.Device, error) {
	stored, found, err := s.read()
	if err != nil {
		return nil, err
	}

	if !found || stored.DeviceID == "" || stored.DeviceToken == "" {
		return nil, device.ErrNotPaired
	}

	return device.Reconstruct(stored.DeviceID, stored.DeviceToken, stored.PushToken), nil
}

// Save は、つなぎ込みを保管に置く。前に置いたつなぎ込みは置き換え、notify_enabled は残す。
func (s *Store) Save(_ context.Context, d *device.Device) error {
	stored, _, err := s.read()
	if err != nil {
		return err
	}

	stored.DeviceID, stored.DeviceToken, stored.PushToken = d.ID(), d.Token(), d.PushToken()

	return s.write(stored)
}

// Delete は、つなぎ込みを保管から消す（設計書の phone_storage の削除の単位）。無くても成功にする。
// notify_enabled をオフにしてあれば、それだけを残す。
func (s *Store) Delete(_ context.Context) error {
	stored, _, err := s.read()
	if err != nil {
		return err
	}

	if stored.NotifyEnabled != nil && !*stored.NotifyEnabled {
		return s.write(storedDevice{NotifyEnabled: stored.NotifyEnabled})
	}

	if err := s.storage.SecureDelete(keyDevice); err != nil {
		return fmt.Errorf("secure delete: %w", err)
	}

	return nil
}

// LoadNotify は、スイッチ「できたら知らせる」の値を読む。置いていなければ既定のオン。
func (s *Store) LoadNotify(_ context.Context) (bool, error) {
	stored, _, err := s.read()
	if err != nil {
		return false, err
	}

	return stored.NotifyEnabled == nil || *stored.NotifyEnabled, nil
}

// SaveNotify は、スイッチ「できたら知らせる」の値を置く。つなぎ込みは変えない。
func (s *Store) SaveNotify(_ context.Context, enabled bool) error {
	stored, _, err := s.read()
	if err != nil {
		return err
	}

	stored.NotifyEnabled = &enabled

	return s.write(stored)
}

// read は、保管の JSON を読む。無ければ空の値と false を返す。
func (s *Store) read() (storedDevice, bool, error) {
	value, found, err := s.storage.SecureGet(keyDevice)
	if err != nil {
		return storedDevice{}, false, fmt.Errorf("secure get: %w", err)
	}

	if !found {
		return storedDevice{}, false, nil
	}

	var stored storedDevice
	if err := json.Unmarshal([]byte(value), &stored); err != nil {
		return storedDevice{}, false, fmt.Errorf("decode stored device: %w", err)
	}

	return stored, true, nil
}

func (s *Store) write(stored storedDevice) error {
	value, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("encode stored device: %w", err)
	}

	if err := s.storage.SecureSet(keyDevice, string(value)); err != nil {
		return fmt.Errorf("secure set: %w", err)
	}

	return nil
}
