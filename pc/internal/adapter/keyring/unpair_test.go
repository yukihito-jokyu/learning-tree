package keyring

import "testing"

// TestCredentialStore_UnpairMark は、スマホをまだ外していない pc_id の印（relay_unpair）を書いて読み、消せることを確かめる。
func TestCredentialStore_UnpairMark(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		stored string // 先に置く値。空なら置かない
		save   string // 書く pc_id。空なら書かない
		want   string
		delete bool
	}{
		{name: "置いていなければ空"},
		{name: "書いた pc_id を読める", save: "id-new", want: "id-new"},
		{name: "設計書の形の JSON を読める", stored: `{"pc_id":"id-old"}`, want: "id-old"},
		{name: "JSON でなければ空", stored: "not json"},
		{name: "消すと空", stored: `{"pc_id":"id-old"}`, delete: true},
		{name: "無くても消せる", delete: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockMu.Lock()
			defer mockMu.Unlock()

			store := newSeededStore(t, "relay-unpair-"+tt.name, accountRelayUnpair, tt.stored)
			if tt.save != "" {
				mustDo(t, store.SaveUnpairMark(t.Context(), tt.save))
			}

			if tt.delete {
				mustDo(t, store.DeleteUnpairMark(t.Context()))
			}

			got, err := store.FindUnpairMark(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf("FindUnpairMark = %q, want %q", got, tt.want)
			}
		})
	}
}
