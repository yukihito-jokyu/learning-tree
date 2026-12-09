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

// storedDevice は、保管に置く JSON（設計書の phone_storage の列）。
type storedDevice struct {
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
	PushToken   string `json:"push_token"`
}

// New は Store を作る。
func New(storage secureStorage) *Store {
	return &Store{storage: storage}
}

// Load は、保管からつなぎ込みを読む。無いか、スマホの ID か鍵が空なら device.ErrNotPaired を返す。
func (s *Store) Load(_ context.Context) (*device.Device, error) {
	value, found, err := s.storage.SecureGet(keyDevice)
	if err != nil {
		return nil, fmt.Errorf("secure get: %w", err)
	}

	if !found {
		return nil, device.ErrNotPaired
	}

	var stored storedDevice
	if err := json.Unmarshal([]byte(value), &stored); err != nil {
		return nil, fmt.Errorf("decode stored device: %w", err)
	}

	if stored.DeviceID == "" || stored.DeviceToken == "" {
		return nil, device.ErrNotPaired
	}

	return device.Reconstruct(stored.DeviceID, stored.DeviceToken, stored.PushToken), nil
}

// Save は、つなぎ込みを保管に置く。前に置いたものは置き換える。
func (s *Store) Save(_ context.Context, d *device.Device) error {
	value, err := json.Marshal(storedDevice{DeviceID: d.ID(), DeviceToken: d.Token(), PushToken: d.PushToken()})
	if err != nil {
		return fmt.Errorf("encode stored device: %w", err)
	}

	if err := s.storage.SecureSet(keyDevice, string(value)); err != nil {
		return fmt.Errorf("secure set: %w", err)
	}

	return nil
}

// Delete は、つなぎ込みを保管から消す（設計書の phone_storage の削除の単位）。無くても成功にする。
func (s *Store) Delete(_ context.Context) error {
	if err := s.storage.SecureDelete(keyDevice); err != nil {
		return fmt.Errorf("secure delete: %w", err)
	}

	return nil
}
