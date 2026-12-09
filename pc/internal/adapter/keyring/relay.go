package keyring

import (
	"context"
	"errors"
	"fmt"

	gokeyring "github.com/zalando/go-keyring"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 取り次ぎ役への接続の資格情報のアカウントの名前（表 os_credentials の列）。
const (
	accountRelay     = "relay"
	accountRelayNext = "relay_next"
)

// relay と relay_next の JSON の項目の名前（表 os_credentials の {relay_url, pc_id, pc_key}）。
const (
	keyRelayURL = "relay_url"
	keyPCID     = "pc_id"
	keyPCKey    = "pc_key"
)

var (
	_ usecase.RelayCredentialStore       = (*CredentialStore)(nil)
	_ usecase.RelayConnectionCredentials = (*CredentialStore)(nil)
)

// FindRelay は relay を読む。無いか、形が違うか、項目が空なら relaycredential.ErrNotFound を返す。
func (s *CredentialStore) FindRelay(_ context.Context) (*relaycredential.Credential, error) {
	return s.readRelay(accountRelay)
}

// FindRelayNext は relay_next を読む。無いか、形が違うか、項目が空なら relaycredential.ErrNotFound を返す。
func (s *CredentialStore) FindRelayNext(_ context.Context) (*relaycredential.Credential, error) {
	return s.readRelay(accountRelayNext)
}

// SaveRelayNext は relay_next を置き換える。
func (s *CredentialStore) SaveRelayNext(_ context.Context, cred *relaycredential.Credential) error {
	return s.write(accountRelayNext, map[string]string{
		keyRelayURL: cred.RelayURL(),
		keyPCID:     cred.PCID(),
		keyPCKey:    cred.PCKey(),
	})
}

// PromoteRelayNext は、cred（relay_next から読んでつながったもの）を relay に書き、relay_next が cred と同じときだけ消す。
// 読んでからつながるまでの間に配備の命令（--rekey）が relay_next を書き換えていたら、新しい鍵を残す（配備が終われば、
// 取り次ぎ役はその鍵になるため）。保管には比べて消す操作が無いので、読み直してから消すまでの短い間の書き換えは防げない。
// relay_next が無くても成功とする。
func (s *CredentialStore) PromoteRelayNext(ctx context.Context, cred *relaycredential.Credential) error {
	err := s.write(accountRelay, map[string]string{
		keyRelayURL: cred.RelayURL(),
		keyPCID:     cred.PCID(),
		keyPCKey:    cred.PCKey(),
	})
	if err != nil {
		return err
	}

	next, err := s.FindRelayNext(ctx)
	if errors.Is(err, relaycredential.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if !cred.Equal(next) {
		return nil
	}

	return s.DeleteRelayNext(ctx)
}

// DeleteRelayNext は relay_next を消す。無くても成功とする。
func (s *CredentialStore) DeleteRelayNext(_ context.Context) error {
	err := gokeyring.Delete(s.service, accountRelayNext)
	if err != nil && !errors.Is(err, gokeyring.ErrNotFound) {
		return fmt.Errorf("delete %s: %w", accountRelayNext, err)
	}

	return nil
}

func (s *CredentialStore) readRelay(account string) (*relaycredential.Credential, error) {
	values, err := s.read(account)
	if errors.Is(err, gokeyring.ErrNotFound) || errors.Is(err, errMalformed) {
		return nil, relaycredential.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	if values[keyRelayURL] == "" || values[keyPCID] == "" || values[keyPCKey] == "" {
		return nil, relaycredential.ErrNotFound
	}

	return relaycredential.Reconstruct(values[keyRelayURL], values[keyPCID], values[keyPCKey]), nil
}
