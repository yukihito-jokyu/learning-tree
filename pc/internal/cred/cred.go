// Package cred は OS の資格情報の保管（T024）を扱う。
package cred

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// Service は資格情報の保管のサービスの名前。検証のコードは本番と混ざらないよう別の名前にする。
const Service = "learning-tree-foundation"

const (
	accountRelay     = "relay"
	accountRelayNext = "relay_next"
)

// Relay は取り次ぎ役への接続に使う値（T024 の relay・relay_next）。
type Relay struct {
	RelayURL string `json:"relay_url"`
	PCID     string `json:"pc_id"`
	PCKey    string `json:"pc_key"`
}

// Store は資格情報の保管の 1 つのサービスを読み書きする。
type Store struct{ service string }

func New(service string) *Store { return &Store{service: service} }

func (s *Store) get(account string) (*Relay, error) {
	v, err := keyring.Get(s.service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("資格情報の保管を読めない: %w", err)
	}
	var r Relay
	if err := json.Unmarshal([]byte(v), &r); err != nil {
		return nil, fmt.Errorf("%s の形が違う: %w", account, err)
	}
	return &r, nil
}

func (s *Store) set(account string, r Relay) error {
	b, _ := json.Marshal(r)
	return keyring.Set(s.service, account, string(b))
}

func (s *Store) Relay() (*Relay, error)     { return s.get(accountRelay) }
func (s *Store) RelayNext() (*Relay, error) { return s.get(accountRelayNext) }
func (s *Store) SetRelayNext(r Relay) error { return s.set(accountRelayNext, r) }
func (s *Store) SetRelay(r Relay) error     { return s.set(accountRelay, r) }

// PromoteNext は relay_next を relay へ移して消す（配備の後と RC014）。
func (s *Store) PromoteNext() error {
	n, err := s.RelayNext()
	if err != nil || n == nil {
		return err
	}
	if err := s.set(accountRelay, *n); err != nil {
		return err
	}
	if err := keyring.Delete(s.service, accountRelayNext); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
