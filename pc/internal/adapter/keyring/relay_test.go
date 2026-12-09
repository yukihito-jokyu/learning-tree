package keyring

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

func TestCredentialStore_Relay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		account  string // 先に置くアカウント
		stored   string // 先に置く値。空なら置かない
		save     *relaycredential.Credential
		wantNext *relaycredential.Credential
		wantErr  error
	}{
		{name: "置いていなければ ErrNotFound", wantErr: relaycredential.ErrNotFound},
		{
			name:     "書いた relay_next を読める",
			save:     relaycredential.Reconstruct("https://study.yukihi.tokyo", "id", "key"),
			wantNext: relaycredential.Reconstruct("https://study.yukihi.tokyo", "id", "key"),
		},
		{
			name:     "設計書の形の JSON を読める",
			account:  accountRelayNext,
			stored:   `{"relay_url":"https://a.example.com","pc_id":"id","pc_key":"key"}`,
			wantNext: relaycredential.Reconstruct("https://a.example.com", "id", "key"),
		},
		{
			name:    "前の版の app_url だけの値は ErrNotFound",
			account: accountRelayNext,
			stored:  `{"app_url":"https://app.example.com","pc_id":"id","pc_key":"key"}`,
			wantErr: relaycredential.ErrNotFound,
		},
		{
			name:    "JSON でなければ ErrNotFound",
			account: accountRelayNext,
			stored:  "not json",
			wantErr: relaycredential.ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockMu.Lock()
			defer mockMu.Unlock()

			store := newSeededStore(t, "relay-"+tt.name, tt.account, tt.stored)
			saveRelayNext(t, store, tt.save)

			got, err := store.FindRelayNext(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if *got != *tt.wantNext {
				t.Errorf("got %+v, want %+v", *got, *tt.wantNext)
			}
		})
	}
}

// TestCredentialStore_DeleteRelayNext は、relay_next を消せて、無いときに消しても成功することを確かめる。
func TestCredentialStore_DeleteRelayNext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		stored string // 先に置く relay_next。空なら置かない
	}{
		{name: "置いてあれば消す", stored: `{"relay_url":"https://a.example.com","pc_id":"id","pc_key":"key"}`},
		{name: "無くても成功とする"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockMu.Lock()
			defer mockMu.Unlock()

			store := newSeededStore(t, "relay-delete-"+tt.name, accountRelayNext, tt.stored)
			mustDo(t, store.DeleteRelayNext(t.Context()))

			if _, err := store.FindRelayNext(t.Context()); !errors.Is(err, relaycredential.ErrNotFound) {
				t.Errorf("FindRelayNext err = %v, want ErrNotFound", err)
			}
		})
	}
}

// TestCredentialStore_PromoteRelayNext は、つないだ資格情報を relay に移し、relay_next が同じときだけ消すことを確かめる。
// 読んでからつながるまでの間に配備の命令（--rekey）が relay_next を書き換えたら、新しい鍵を消さずに残す。
func TestCredentialStore_PromoteRelayNext(t *testing.T) {
	t.Parallel()

	connected := relaycredential.Reconstruct("https://a.example.com", "id", "k1")
	rekeyed := relaycredential.Reconstruct("https://a.example.com", "id", "k2")

	tests := []struct {
		name     string
		next     *relaycredential.Credential // 移す前の relay_next。nil なら置かない
		wantNext *relaycredential.Credential // 移した後の relay_next。nil なら消えている
	}{
		{name: "同じ relay_next なら消す", next: connected},
		{name: "relay_next が書き換わっていたら残す", next: rekeyed, wantNext: rekeyed},
		{name: "relay_next が無くても成功する"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockMu.Lock()
			defer mockMu.Unlock()

			store := newSeededStore(
				t,
				"promote-"+tt.name,
				accountRelay,
				`{"relay_url":"https://a.example.com","pc_id":"id","pc_key":"old"}`,
			)
			if tt.next != nil {
				mustDo(t, store.SaveRelayNext(t.Context(), tt.next))
			}

			mustDo(t, store.PromoteRelayNext(t.Context(), connected))

			got, err := store.FindRelay(t.Context())
			if err != nil || !got.Equal(connected) {
				t.Errorf("FindRelay = %+v, %v, want %+v", got, err, *connected)
			}

			checkRelayNext(t, store, tt.wantNext)
		})
	}
}

// checkRelayNext は、relay_next が want と同じか、want が nil なら無いことを確かめる。
func checkRelayNext(t *testing.T, store *CredentialStore, want *relaycredential.Credential) {
	t.Helper()

	got, err := store.FindRelayNext(t.Context())
	if want == nil {
		if !errors.Is(err, relaycredential.ErrNotFound) {
			t.Errorf("FindRelayNext = %+v, %v, want ErrNotFound", got, err)
		}

		return
	}

	if err != nil || !got.Equal(want) {
		t.Errorf("FindRelayNext = %+v, %v, want %+v", got, err, *want)
	}
}

// saveRelayNext は、cred が nil でなければ relay_next に書き、relay_next に書いても relay は変わらないことを確かめる。
func saveRelayNext(t *testing.T, store *CredentialStore, cred *relaycredential.Credential) {
	t.Helper()

	if cred != nil {
		mustDo(t, store.SaveRelayNext(t.Context(), cred))
	}

	if _, err := store.FindRelay(t.Context()); !errors.Is(err, relaycredential.ErrNotFound) {
		t.Errorf("FindRelay err = %v, want ErrNotFound", err)
	}
}
