package usecase

import (
	"maps"
	"slices"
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

// TestRelayCredentialUsecase_Deploy_KeepsFCMSecret は、Worker に FCM_SERVICE_ACCOUNT があるとき、配備の命令が
// --secrets-file で送る名前に FCM_SERVICE_ACCOUNT を入れないことを確かめる。送らなければ、Worker にある FCM の鍵は --rekey の後も残る（本体の表 relay_secrets の
// 「入れない値は変わらない」、運用の設計書の「秘密の値を作り直す」の1と2）。
func TestRelayCredentialUsecase_Deploy_KeepsFCMSecret(t *testing.T) {
	t.Parallel()

	const fcm = "FCM_SERVICE_ACCOUNT"

	same := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	sameNext := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-next")
	other := relaycredential.Reconstruct("https://old.yukihi.tokyo", "id-other", "key-other")
	pcSecrets := []string{relaycredential.NamePCID, relaycredential.NamePCKeySHA256}

	tests := []struct {
		name  string
		relay *relaycredential.Credential
		next  *relaycredential.Credential
		input DeployRelayCredentialInput
		want  []string // --secrets-file で送る名前。空なら --secrets-file を付けない
	}{
		{
			name:  "初めての配備は PC の2つだけを送る",
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			want:  pcSecrets,
		},
		{
			name:  "別の住所への初めての配備も PC の2つだけを送る",
			relay: other,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			want:  pcSecrets,
		},
		{
			name:  "rekey は PC の2つだけを送る",
			relay: same,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true},
			want:  pcSecrets,
		},
		{
			name:  "rekey の dry-run も PC の2つだけを送る",
			relay: same,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true, DryRun: true},
			want:  pcSecrets,
		},
		{
			name:  "rekey の失敗の後に relay_next を送り直す回も PC の2つだけを送る",
			relay: same,
			next:  sameNext,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			want:  pcSecrets,
		},
		{name: "2回目からの配備は何も送らない", relay: same, input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := []string{}
			store := &fakeRelayCredentialStore{calls: &calls, relay: tt.relay, next: tt.next}
			wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1"}
			uc := NewRelayCredentialUsecase(store, wrangler)

			if _, err := uc.Deploy(t.Context(), tt.input); err != nil {
				t.Fatal(err)
			}

			sent := wrangler.deployed[0].Secrets
			if _, ok := sent[fcm]; ok {
				t.Errorf(
					"secrets = %v, want no %s (it would overwrite the key in the Worker)",
					slices.Sorted(maps.Keys(sent)),
					fcm,
				)
			}

			if got := slices.Sorted(maps.Keys(sent)); !slices.Equal(got, tt.want) {
				t.Errorf("secrets = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestRelayCredentialUsecase_Deploy_FCMSecretMissing は、Worker に FCM_SERVICE_ACCOUNT が無いときだけ、配備の命令が
// 空の文字列を送ることを確かめる。秘密の値を送らない回（2回目からの配備）でも送る。送らないと、required にある値が
// Worker に無いので、wrangler が引き継げずに配備が止まる（本体の表 relay_wrangler_config の secrets）。
func TestRelayCredentialUsecase_Deploy_FCMSecretMissing(t *testing.T) {
	t.Parallel()

	same := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	fcmOnly := []string{relaycredential.NameFCMServiceAccount}
	all := []string{relaycredential.NameFCMServiceAccount, relaycredential.NamePCID, relaycredential.NamePCKeySHA256}

	tests := []struct {
		name  string
		relay *relaycredential.Credential
		input DeployRelayCredentialInput
		want  []string // --secrets-file で送る名前
	}{
		{
			name:  "初めての配備は PC の2つと空の FCM を送る",
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			want:  all,
		},
		{
			name:  "rekey は PC の2つと空の FCM を送る",
			relay: same,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true},
			want:  all,
		},
		{
			name:  "2回目からの配備も空の FCM だけを送る",
			relay: same,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			want:  fcmOnly,
		},
		{
			name:  "dry-run も空の FCM を送る",
			relay: same,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", DryRun: true},
			want:  fcmOnly,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := []string{}
			store := &fakeRelayCredentialStore{calls: &calls, relay: tt.relay}
			wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1", noFCM: true}
			uc := NewRelayCredentialUsecase(store, wrangler)

			out, err := uc.Deploy(t.Context(), tt.input)
			if err != nil {
				t.Fatal(err)
			}

			sent := wrangler.deployed[0].Secrets

			got := slices.Sorted(maps.Keys(sent))
			if !slices.Equal(got, tt.want) || !slices.Equal(out.Secrets, tt.want) {
				t.Errorf("secrets = %v, output = %v, want %v", got, out.Secrets, tt.want)
			}

			if v := sent[relaycredential.NameFCMServiceAccount]; v != "" {
				t.Errorf("%s = %q, want empty", relaycredential.NameFCMServiceAccount, v)
			}
		})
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
