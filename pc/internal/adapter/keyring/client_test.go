package keyring

import (
	"errors"
	"sync"
	"testing"

	gokeyring "github.com/zalando/go-keyring"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

// mockMu は、go-keyring のメモリの保管を順に使わせる。go-keyring の MockInit の保管は同時の読み書きに備えていないため。
var mockMu sync.Mutex

// TestMain は、本物の OS の資格情報の保管に書かないよう、go-keyring をメモリの保管に差し替えてからテストを流す。
func TestMain(m *testing.M) {
	gokeyring.MockInit()
	m.Run()
}

func TestCredentialStore_YouTubeClient(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		stored     string // 保管に先に置く値。空なら置かない
		save       *youtubeaccount.Client
		wantID     string
		wantSecret string
		wantErr    error
	}{
		{name: "置いていなければ ErrClientMissing", wantErr: youtubeaccount.ErrClientMissing},
		{
			name:       "置いたクライアントを読める",
			save:       youtubeaccount.ReconstructClient("id", "secret"),
			wantID:     "id",
			wantSecret: "secret",
		},
		{
			name:       "設計書の形の JSON を読める",
			stored:     `{"client_id":"id","client_secret":"secret"}`,
			wantID:     "id",
			wantSecret: "secret",
		},
		{name: "JSON でなければ ErrClientMissing", stored: "not json", wantErr: youtubeaccount.ErrClientMissing},
		{
			name:    "秘密の値が無ければ ErrClientMissing",
			stored:  `{"client_id":"id"}`,
			wantErr: youtubeaccount.ErrClientMissing,
		},
		{
			name:       "置いた値は検査し直さずに復元する",
			stored:     `{"client_id":" id ","client_secret":"secret"}`,
			wantID:     " id ",
			wantSecret: "secret",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockMu.Lock()
			defer mockMu.Unlock()

			store := newSeededStore(t, tt.name, accountYouTubeClient, tt.stored)
			if tt.save != nil {
				mustDo(t, store.SaveYouTubeClient(t.Context(), tt.save))
			}

			got, err := store.FindYouTubeClient(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != tt.wantID || got.Secret() != tt.wantSecret {
				t.Errorf("got (%q, %q), want (%q, %q)", got.ID(), got.Secret(), tt.wantID, tt.wantSecret)
			}
		})
	}
}

func TestCredentialStore_YouTubeAccount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		stored    string
		save      *youtubeaccount.Account
		delete    bool
		wantToken string
		wantID    string
		wantTitle string
		wantErr   error
	}{
		{name: "置いていなければ ErrNotFound", wantErr: youtubeaccount.ErrNotFound},
		{
			name:      "置いた鍵とチャンネルの ID と名前を読める",
			save:      youtubeaccount.Reconstruct("refresh", "UC1", "学習チャンネル"),
			wantToken: "refresh",
			wantID:    "UC1",
			wantTitle: "学習チャンネル",
		},
		{
			name:      "設計書の形の JSON を読める",
			stored:    `{"refresh_token":"refresh","channel_id":"UC1","channel_title":"学習"}`,
			wantToken: "refresh",
			wantID:    "UC1",
			wantTitle: "学習",
		},
		{name: "更新用の鍵が無ければ ErrNotFound", stored: `{"channel_title":"学習"}`, wantErr: youtubeaccount.ErrNotFound},
		{name: "JSON でなければ ErrNotFound", stored: "not json", wantErr: youtubeaccount.ErrNotFound},
		{
			name:    "消したら ErrNotFound",
			save:    youtubeaccount.Reconstruct("refresh", "UC1", "学習"),
			delete:  true,
			wantErr: youtubeaccount.ErrNotFound,
		},
		{name: "無いものを消しても成功し、ErrNotFound", delete: true, wantErr: youtubeaccount.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockMu.Lock()
			defer mockMu.Unlock()

			store := newSeededStore(t, tt.name, accountYouTube, tt.stored)
			saveThenDelete(t, store, tt.save, tt.delete)

			got, err := store.FindYouTubeAccount(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.RefreshToken() != tt.wantToken || got.ChannelID() != tt.wantID ||
				got.ChannelTitle() != tt.wantTitle {
				t.Errorf(
					"got (%q, %q, %q), want (%q, %q, %q)",
					got.RefreshToken(),
					got.ChannelID(),
					got.ChannelTitle(),
					tt.wantToken,
					tt.wantID,
					tt.wantTitle,
				)
			}
		})
	}
}

// newSeededStore は、ケースごとに別のサービスの名前で CredentialStore を作り、stored が空でなければ account に先に置く。
func newSeededStore(t *testing.T, name, account, stored string) *CredentialStore {
	t.Helper()

	store := NewCredentialStore("learning-tree-test-" + name)
	if stored != "" {
		mustDo(t, gokeyring.Set(store.service, account, stored))
	}

	return store
}

func mustDo(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

// saveThenDelete は、save が nil でなければ置き、delete なら消す。
func saveThenDelete(t *testing.T, store *CredentialStore, save *youtubeaccount.Account, del bool) {
	t.Helper()

	if save != nil {
		mustDo(t, store.SaveYouTubeAccount(t.Context(), save))
	}

	if del {
		mustDo(t, store.DeleteYouTubeAccount(t.Context()))
	}
}
