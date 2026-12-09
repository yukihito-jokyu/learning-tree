// Package keyring は、OS の資格情報の保管（macOS はキーチェーン、Windows は資格情報マネージャー）に go-keyring で読み書きする。
package keyring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	gokeyring "github.com/zalando/go-keyring"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 資格情報の保管のアカウントの名前（表 os_credentials の列）。
const (
	accountYouTubeClient = "youtube_client"
	accountYouTube       = "youtube"
)

// 1つの値の JSON の項目の名前。設計書の os_credentials のとおり snake_case にする。
// adapter/wails の JSON の決まり（camelCase）に当たらないよう、struct のタグにせず map で読み書きする。
const (
	keyClientID     = "client_id"
	keyClientSecret = "client_secret"
	keyRefreshToken = "refresh_token"
	keyChannelID    = "channel_id"
	keyChannelTitle = "channel_title"
)

// errMalformed は、保管の値が JSON の文字列の表として読めないことを表す。手で書き換えられたときなどで、無いものとして扱う。
var errMalformed = errors.New("keyring: malformed value")

var _ usecase.CredentialStore = (*CredentialStore)(nil)

// CredentialStore は、OS の資格情報の保管の、1つのサービスの名前の項目を読み書きする。
type CredentialStore struct {
	service string
}

// NewCredentialStore は CredentialStore を作る。service は資格情報の保管のサービスの名前（アプリでは learning-tree）。
func NewCredentialStore(service string) *CredentialStore {
	return &CredentialStore{service: service}
}

// FindYouTubeClient は youtube_client を読む。無いか形が違うか、ID か秘密の値が空なら youtubeaccount.ErrClientMissing を返す。
// 置いた値は NewClient で確かめたものなので、検査し直さずに復元する。
func (s *CredentialStore) FindYouTubeClient(_ context.Context) (*youtubeaccount.Client, error) {
	values, err := s.read(accountYouTubeClient)
	if errors.Is(err, gokeyring.ErrNotFound) || errors.Is(err, errMalformed) {
		return nil, youtubeaccount.ErrClientMissing
	}

	if err != nil {
		return nil, err
	}

	if values[keyClientID] == "" || values[keyClientSecret] == "" {
		return nil, fmt.Errorf("read %s: %w", accountYouTubeClient, youtubeaccount.ErrClientMissing)
	}

	return youtubeaccount.ReconstructClient(values[keyClientID], values[keyClientSecret]), nil
}

// SaveYouTubeClient は youtube_client を置き換える。
func (s *CredentialStore) SaveYouTubeClient(_ context.Context, client *youtubeaccount.Client) error {
	return s.write(accountYouTubeClient, map[string]string{keyClientID: client.ID(), keyClientSecret: client.Secret()})
}

// FindYouTubeAccount は youtube を読む。無いか、形が違うか、更新用の鍵が空なら youtubeaccount.ErrNotFound を返す。
func (s *CredentialStore) FindYouTubeAccount(_ context.Context) (*youtubeaccount.Account, error) {
	values, err := s.read(accountYouTube)
	if errors.Is(err, gokeyring.ErrNotFound) || errors.Is(err, errMalformed) ||
		(err == nil && values[keyRefreshToken] == "") {
		return nil, youtubeaccount.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return youtubeaccount.Reconstruct(values[keyRefreshToken], values[keyChannelID], values[keyChannelTitle]), nil
}

// SaveYouTubeAccount は youtube を置き換える。
func (s *CredentialStore) SaveYouTubeAccount(_ context.Context, account *youtubeaccount.Account) error {
	return s.write(accountYouTube, map[string]string{
		keyRefreshToken: account.RefreshToken(),
		keyChannelID:    account.ChannelID(),
		keyChannelTitle: account.ChannelTitle(),
	})
}

// DeleteYouTubeAccount は youtube を消す。無くても成功とする。
func (s *CredentialStore) DeleteYouTubeAccount(_ context.Context) error {
	err := gokeyring.Delete(s.service, accountYouTube)
	if err != nil && !errors.Is(err, gokeyring.ErrNotFound) {
		return fmt.Errorf("delete %s: %w", accountYouTube, err)
	}

	return nil
}

// read は1つの項目を読み、JSON の文字列の値の表にする。無ければ gokeyring.ErrNotFound を、読めなければ errMalformed を包んで返す。
func (s *CredentialStore) read(account string) (map[string]string, error) {
	raw, err := gokeyring.Get(s.service, account)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", account, err)
	}

	var values map[string]string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil, fmt.Errorf("decode %s: %w: %w", account, errMalformed, err)
	}

	return values, nil
}

func (s *CredentialStore) write(account string, values map[string]string) error {
	raw, err := json.Marshal(values)
	if err != nil {
		return fmt.Errorf("encode %s: %w", account, err)
	}

	if err := gokeyring.Set(s.service, account, string(raw)); err != nil {
		return fmt.Errorf("set %s: %w", account, err)
	}

	return nil
}
