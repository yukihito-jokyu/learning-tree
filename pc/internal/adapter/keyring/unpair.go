package keyring

import (
	"context"
	"errors"
	"fmt"

	gokeyring "github.com/zalando/go-keyring"
)

// accountRelayUnpair は、スマホをまだ外していない pc_id の印のアカウントの名前（表 os_credentials の列 relay_unpair）。
const accountRelayUnpair = "relay_unpair"

// FindUnpairMark は relay_unpair の pc_id を読む。無いか、形が違うか、pc_id が空なら空の文字列を返す。
func (s *CredentialStore) FindUnpairMark(_ context.Context) (string, error) {
	values, err := s.read(accountRelayUnpair)
	if errors.Is(err, gokeyring.ErrNotFound) || errors.Is(err, errMalformed) {
		return "", nil
	}

	if err != nil {
		return "", err
	}

	return values[keyPCID], nil
}

// SaveUnpairMark は relay_unpair を pcID に置き換える。
func (s *CredentialStore) SaveUnpairMark(_ context.Context, pcID string) error {
	return s.write(accountRelayUnpair, map[string]string{keyPCID: pcID})
}

// DeleteUnpairMark は relay_unpair を消す。無くても成功とする。
func (s *CredentialStore) DeleteUnpairMark(_ context.Context) error {
	err := gokeyring.Delete(s.service, accountRelayUnpair)
	if err != nil && !errors.Is(err, gokeyring.ErrNotFound) {
		return fmt.Errorf("delete %s: %w", accountRelayUnpair, err)
	}

	return nil
}
