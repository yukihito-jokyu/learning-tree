package usecase

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

// TestRelayCredentialUsecase_Deploy_Rekey は、PC がつないでいる（relay がある）状態から --rekey で配備したとき、
// pc_id のまま新しい鍵のハッシュだけを送り、古い鍵と前の回の鍵のハッシュを送らないことを確かめる
// （運用の設計書の「秘密の値を作り直す」の1）。relay は PC アプリが新しい鍵でつないで移すまで変えない。
func TestRelayCredentialUsecase_Deploy_Rekey(t *testing.T) {
	t.Parallel()

	rekey := DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true}
	rekeyDryRun := DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true, DryRun: true}

	tests := []struct {
		name     string
		runs     []DeployRelayCredentialInput
		wantNext bool // 最後の回の新しい鍵が relay_next に残るか
	}{
		{
			name:     "rekey は pc_id のまま新しい鍵のハッシュを送り、relay_next に新しい鍵を置く",
			runs:     []DeployRelayCredentialInput{rekey},
			wantNext: true,
		},
		{
			name:     "PC が移す前に2回 rekey すると、2回目は1回目の鍵とも違う鍵にする",
			runs:     []DeployRelayCredentialInput{rekey, rekey},
			wantNext: true,
		},
		{name: "rekey の dry-run は新しい鍵で確かめるだけで、保管に書かない", runs: []DeployRelayCredentialInput{rekeyDryRun}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			current := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
			calls := []string{}
			store := &fakeRelayCredentialStore{calls: &calls, relay: current}
			wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1"}
			uc := NewRelayCredentialUsecase(store, wrangler)

			sent := map[string]bool{current.KeyHash(): true}

			for run, in := range tt.runs {
				out, err := uc.Deploy(t.Context(), in)
				if err != nil {
					t.Fatalf("run %d: %v", run+1, err)
				}

				checkRekeyed(t, out, wrangler.deployed[run], store, sent)
			}

			if store.relay != current {
				t.Errorf("relay = %+v, want unchanged until the PC moves relay_next", store.relay)
			}

			if (store.next != nil) != tt.wantNext || store.deleted != 0 {
				t.Errorf("relay_next = %+v, deleted = %d, want kept = %v", store.next, store.deleted, tt.wantNext)
			}
		})
	}
}

// TestRelayCredentialUsecase_Deploy_RekeyRetry は、--rekey の配備が失敗した後に --rekey を付けずに実行し直すと、
// relay_next に残った新しい鍵を使い続けて送り直し、作り直しを終えられることを確かめる（本体の回復の「再試行の条件」）。
// 確かめるのは配備（wrangler deploy）で失敗した場合だけ。ログイン・ゾーン・保管の誤りで止まったときは relay_next を書く前なので、
// --rekey を付けて実行し直す（運用の設計書の「秘密の値を作り直す」の1）。
func TestRelayCredentialUsecase_Deploy_RekeyRetry(t *testing.T) {
	t.Parallel()

	current := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	calls := []string{}
	store := &fakeRelayCredentialStore{calls: &calls, relay: current}
	wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1", deployErr: &DeployError{Output: "network"}}
	uc := NewRelayCredentialUsecase(store, wrangler)

	rekey := DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true}
	if _, err := uc.Deploy(t.Context(), rekey); err == nil {
		t.Fatal("first deploy succeeded, want DeployError")
	}

	rekeyed := store.next
	if rekeyed == nil || rekeyed.PCID() != "id-current" || rekeyed.Equal(current) {
		t.Fatalf("relay_next = %+v, want a new key for id-current", rekeyed)
	}

	wrangler.deployErr = nil

	out, err := uc.Deploy(t.Context(), DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"})
	if err != nil {
		t.Fatal(err)
	}

	if got := wrangler.deployed[1].Secrets[relaycredential.NamePCKeySHA256]; got != rekeyed.KeyHash() {
		t.Errorf("PC_KEY_SHA256 = %q, want the hash of the key left in relay_next", got)
	}

	if out.PCID != "id-current" || !store.next.Equal(rekeyed) || store.relay != current {
		t.Errorf("pc_id = %q, relay_next = %+v, relay = %+v", out.PCID, store.next, store.relay)
	}
}

// checkRekeyed は、--rekey の1回の配備が pc_id を変えず、前に送ったどれとも違う鍵のハッシュを送り、dry-run でなければ
// その鍵を relay_next に置いたことを確かめる。sent は前に送ったハッシュと古い鍵のハッシュ。
func checkRekeyed(
	t *testing.T,
	out *RelayCredentialOutput,
	deployed WranglerDeployment,
	store *fakeRelayCredentialStore,
	sent map[string]bool,
) {
	t.Helper()

	if out.PCID != "id-current" || out.FreshPCID {
		t.Errorf("pc_id = %q, fresh = %v, want id-current kept", out.PCID, out.FreshPCID)
	}

	hash := deployed.Secrets[relaycredential.NamePCKeySHA256]
	if hash == "" || sent[hash] {
		t.Errorf("PC_KEY_SHA256 = %q, want a new key's hash", hash)
	}

	sent[hash] = true

	if !deployed.DryRun && (store.next == nil || store.next.KeyHash() != hash) {
		t.Error("relay_next does not hold the key whose hash was sent")
	}
}
