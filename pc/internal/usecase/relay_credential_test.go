package usecase

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

func TestRelayCredentialUsecase_Deploy(t *testing.T) {
	t.Parallel()

	errStore := errors.New("keyring broken")
	errNetwork := errors.New("network down")
	deployFailed := &DeployError{Output: "error: zone has a DNS record"}

	same := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	other := relaycredential.Reconstruct("https://old.yukihi.tokyo", "id-other", "key-other")

	// 新しい pc_id は、配備の前に relay_next と「まだ外していない」印を書く
	allSteps := []string{
		"check_login",
		"has_zone",
		"has_secret",
		"find_relay",
		"find_relay_next",
		"save_relay_next",
		"save_unpair_mark",
		"deploy",
	}
	// pc_id を新しく作らないときは、印を読んで今回外すかを決める
	rekeySteps := []string{
		"check_login",
		"has_zone",
		"has_secret",
		"find_relay",
		"find_relay_next",
		"save_relay_next",
		"find_unpair_mark",
		"deploy",
	}
	// 秘密の値を送らないときは relay_next を書かない
	keepSteps := []string{
		"check_login",
		"has_zone",
		"has_secret",
		"find_relay",
		"find_relay_next",
		"find_unpair_mark",
		"deploy",
	}
	// dry-run は資格情報の保管に書かず、印も読まない
	dryRunSteps := []string{"check_login", "has_zone", "has_secret", "find_relay", "find_relay_next", "deploy"}

	tests := []struct {
		name        string
		relay       *relaycredential.Credential
		next        *relaycredential.Credential
		readErr     error
		saveErr     error
		wrangler    fakeWranglerClient
		input       DeployRelayCredentialInput
		wantPCID    string // 空なら新しく作った値
		wantSecrets []string
		wantCalls   []string
		wantErr     error
	}{
		{
			name:        "初めての配備は新しく作って relay_next に書き、秘密の値と一緒に配備する",
			input:       DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantSecrets: []string{"PC_ID", "PC_KEY_SHA256"},
			wantCalls:   allSteps,
		},
		{
			name:      "同じ住所の relay があれば使い続け、秘密の値を送らず relay_next も書かない",
			relay:     same,
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantPCID:  "id-current",
			wantCalls: keepSteps,
		},
		{
			name:        "relay が別の住所なら初めての配備として新しく作る",
			relay:       other,
			input:       DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantSecrets: []string{"PC_ID", "PC_KEY_SHA256"},
			wantCalls:   allSteps,
		},
		{
			name:        "rekey なら pc_id のまま鍵を作り直し、秘密の値を送る",
			relay:       same,
			input:       DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true},
			wantPCID:    "id-current",
			wantSecrets: []string{"PC_ID", "PC_KEY_SHA256"},
			wantCalls:   rekeySteps,
		},
		{
			name:        "dry-run は資格情報の保管に書かず、版の ID は空",
			input:       DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", DryRun: true},
			wantSecrets: []string{"PC_ID", "PC_KEY_SHA256"},
			wantCalls:   dryRunSteps,
		},
		{
			name:      "住所の形が違えば、何も呼ばずに断る",
			input:     DeployRelayCredentialInput{PublicHost: "https://study.yukihi.tokyo"},
			wantCalls: []string{},
			wantErr:   relaycredential.ErrInvalidPublicHost,
		},
		{
			name:      "ログインしていなければ、ゾーンを調べずに止まる",
			wrangler:  fakeWranglerClient{loginErr: ErrWranglerLogin},
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: []string{"check_login"},
			wantErr:   ErrWranglerLogin,
		},
		{
			name:      "ゾーンが無ければ、資格情報の保管を読まずに止まる",
			wrangler:  fakeWranglerClient{noZone: true},
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: []string{"check_login", "has_zone"},
			wantErr:   ErrDomainNotFound,
		},
		{
			name:      "ゾーンを調べられなければ、その誤りを包んで止まる（DOMAIN_NOT_FOUND にしない）",
			wrangler:  fakeWranglerClient{zoneErr: errNetwork},
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: []string{"check_login", "has_zone"},
			wantErr:   errNetwork,
		},
		{
			// 無いと決めて空の文字列を送ると、Worker にある FCM の鍵を上書きするので、配備しない
			name:      "Worker の秘密の値の名前を確かめられなければ、その誤りを包んで止まり、保管に書かない",
			wrangler:  fakeWranglerClient{secretErr: errNetwork},
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: []string{"check_login", "has_zone", "has_secret"},
			wantErr:   errNetwork,
		},
		{
			name:      "資格情報の保管を読めなければ KEYRING_FAILED で、配備しない",
			readErr:   errStore,
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: []string{"check_login", "has_zone", "has_secret", "find_relay"},
			wantErr:   ErrKeyringFailed,
		},
		{
			name:      "relay_next を書けなければ KEYRING_FAILED で、配備しない",
			saveErr:   errStore,
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: allSteps[:6],
			wantErr:   ErrKeyringFailed,
		},
		{
			name:      "配備が失敗したら DeployError を返し、relay_next は残る",
			wrangler:  fakeWranglerClient{deployErr: deployFailed},
			input:     DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantCalls: allSteps,
			wantErr:   deployFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := []string{}
			store := &fakeRelayCredentialStore{
				calls: &calls, relay: tt.relay, next: tt.next, readErr: tt.readErr, saveErr: tt.saveErr,
			}
			wrangler := tt.wrangler
			wrangler.calls = &calls
			wrangler.versionID = "version-1"

			uc := NewRelayCredentialUsecase(store, &wrangler)
			uc.random = bytes.NewReader(bytes.Repeat([]byte{0x11}, 64))

			got, err := uc.Deploy(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if !slices.Equal(calls, tt.wantCalls) {
				t.Errorf("calls = %v, want %v", calls, tt.wantCalls)
			}

			if tt.wantErr != nil {
				checkDeployFailedKeepsNext(t, tt.wantErr, store)

				return
			}

			checkDeployOutput(t, tt.input, got, tt.wantPCID, tt.wantSecrets)
			checkDeployed(t, tt.input, got, store, wrangler.deployed)
		})
	}
}

// TestRelayCredentialUsecase_Deploy_Repeat は、同じ住所へ3回続けて配備したとき、秘密の値を送るのは初めての1回だけで、
// 2回目と3回目は送らず relay_next も書かないことを確かめる（設計書の「2回目からは空」）。
// 1回目と2回目の間に、PC アプリが新しい鍵でつながって relay_next を relay へ移す。
func TestRelayCredentialUsecase_Deploy_Repeat(t *testing.T) {
	t.Parallel()

	calls := []string{}
	store := &fakeRelayCredentialStore{calls: &calls}
	wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1"}
	uc := NewRelayCredentialUsecase(store, wrangler)
	uc.random = bytes.NewReader(bytes.Repeat([]byte{0x22}, 64))

	in := DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"}

	var pcIDs []string

	for run := 1; run <= 3; run++ {
		out, err := uc.Deploy(t.Context(), in)
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}

		pcIDs = append(pcIDs, out.PCID)

		if run == 1 {
			// PC アプリが relay_next でつながり、relay へ移して消す
			store.relay, store.next = store.next, nil
		}
	}

	for run, d := range wrangler.deployed {
		if wantSecrets := run == 0; (len(d.Secrets) > 0) != wantSecrets {
			t.Errorf("run %d: secrets = %v, want sent=%v", run+1, d.Secrets, wantSecrets)
		}
	}

	if len(store.saved) != 1 {
		t.Errorf("relay_next written %d times, want only the first run", len(store.saved))
	}

	if store.next != nil {
		t.Errorf("relay_next = %+v, want none after the PC moved it", store.next)
	}

	if pcIDs[0] != pcIDs[1] || pcIDs[1] != pcIDs[2] {
		t.Errorf("pc_id changed: %v", pcIDs)
	}
}

// TestRelayCredentialUsecase_Deploy_StaleNext は、前の別の住所への配備が失敗して relay_next が残った状態から
// 同じ住所へ配備すると、1回目は秘密の値を送って成功の後に relay_next を消し、2回目は送らず書かないことを確かめる
// （人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた））。
func TestRelayCredentialUsecase_Deploy_StaleNext(t *testing.T) {
	t.Parallel()

	current := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	other := relaycredential.Reconstruct("https://other.yukihi.tokyo", "id-other", "key-other")

	calls := []string{}
	store := &fakeRelayCredentialStore{calls: &calls, relay: current, next: other}
	wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1"}
	uc := NewRelayCredentialUsecase(store, wrangler)

	in := DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"}

	for run := 1; run <= 2; run++ {
		out, err := uc.Deploy(t.Context(), in)
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}

		if out.PCID != "id-current" {
			t.Errorf("run %d: pc_id = %q, want id-current", run, out.PCID)
		}

		if wantSent := run == 1; (len(wrangler.deployed[run-1].Secrets) > 0) != wantSent {
			t.Errorf("run %d: secrets = %v, want sent=%v", run, wrangler.deployed[run-1].Secrets, wantSent)
		}
	}

	if store.next != nil {
		t.Errorf("relay_next = %+v, want deleted after the first deploy", store.next)
	}

	if store.deleted != 1 || len(store.saved) != 1 {
		t.Errorf("deleted = %d, saved = %d, want 1 and 1", store.deleted, len(store.saved))
	}

	wantCalls := []string{
		"check_login",
		"has_zone",
		"has_secret",
		"find_relay",
		"find_relay_next",
		"save_relay_next",
		"find_unpair_mark",
		"deploy",
		"delete_relay_next",
		"check_login",
		"has_zone",
		"has_secret",
		"find_relay",
		"find_relay_next",
		"find_unpair_mark",
		"deploy",
	}
	if !slices.Equal(calls, wantCalls) {
		t.Errorf("calls = %v, want %v", calls, wantCalls)
	}
}

// TestRelayCredentialUsecase_Deploy_DeleteNextFails は、配備の後に relay_next を消せなくても配備は成功として返し、
// 残ったことを出力で知らせることを確かめる（次の配備は秘密の値を送り直すので、つながりは切れない）。
func TestRelayCredentialUsecase_Deploy_DeleteNextFails(t *testing.T) {
	t.Parallel()

	current := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")

	calls := []string{}
	store := &fakeRelayCredentialStore{calls: &calls, relay: current, next: current, deleteErr: errors.New("locked")}
	uc := NewRelayCredentialUsecase(store, &fakeWranglerClient{calls: &calls, versionID: "version-1"})

	out, err := uc.Deploy(t.Context(), DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"})
	if err != nil {
		t.Fatal(err)
	}

	if !out.RelayNextKept {
		t.Error("RelayNextKept = false, want true")
	}
}

// TestRelayCredentialUsecase_Deploy_PCIDChanged は、dry-run でなく、配備した pc_id がスマホをまだ外していない pc_id の印と
// 同じときだけ PCIDChanged になることを、1回の Deploy で確かめる（続けて配備する場合は TestRelayCredentialUsecase_Deploy_UnpairOnce）。
func TestRelayCredentialUsecase_Deploy_PCIDChanged(t *testing.T) {
	t.Parallel()

	same := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	other := relaycredential.Reconstruct("https://old.yukihi.tokyo", "id-other", "key-other")
	// 1回目の配備が失敗して残った relay_next（relay はまだ無い）
	failedFirst := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-first", "key-first")

	tests := []struct {
		name     string
		relay    *relaycredential.Credential
		next     *relaycredential.Credential
		input    DeployRelayCredentialInput
		want     bool
		wantPCID string // 空なら新しく作った値
	}{
		{name: "初めての配備", input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"}, want: true},
		{
			name:     "外す印の無い relay_next の pc_id を使う配備は外さない",
			next:     failedFirst,
			input:    DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantPCID: "id-first",
		},
		{
			name:     "外した後、relay_next へ移す前に配備し直しても外さない",
			relay:    same,
			next:     relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-next", "key-next"),
			input:    DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantPCID: "id-next",
		},
		{
			name:  "relay が別の住所なら新しい取り次ぎ役",
			relay: other,
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			want:  true,
		},
		{
			name:     "同じ住所の relay への配備は、新しい取り次ぎ役でない",
			relay:    same,
			input:    DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"},
			wantPCID: "id-current",
		},
		{
			name:     "rekey は pc_id が変わらないので、新しい取り次ぎ役でない",
			relay:    same,
			input:    DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", Rekey: true},
			wantPCID: "id-current",
		},
		{
			name:  "dry-run は上げないので、新しい取り次ぎ役でない",
			input: DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo", DryRun: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := []string{}
			store := &fakeRelayCredentialStore{calls: &calls, relay: tt.relay, next: tt.next}
			uc := NewRelayCredentialUsecase(store, &fakeWranglerClient{calls: &calls, versionID: "version-1"})

			out, err := uc.Deploy(t.Context(), tt.input)
			if err != nil {
				t.Fatal(err)
			}

			if out.PCIDChanged != tt.want {
				t.Errorf("PCIDChanged = %v, want %v", out.PCIDChanged, tt.want)
			}

			if tt.wantPCID != "" && out.PCID != tt.wantPCID {
				t.Errorf("pc_id = %q, want %q", out.PCID, tt.wantPCID)
			}
		})
	}
}

// TestRelayCredentialUsecase_Deploy_RetryAfterFailure は、初めての配備が失敗して relay_next が残った後のやり直しが、
// relay_next の同じ pc_id を使い、まだ外していない印が残るので PCIDChanged になることを、2回の Deploy で確かめる。
func TestRelayCredentialUsecase_Deploy_RetryAfterFailure(t *testing.T) {
	t.Parallel()

	calls := []string{}
	store := &fakeRelayCredentialStore{calls: &calls}
	wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1", deployErr: &DeployError{Output: "boom"}}
	uc := NewRelayCredentialUsecase(store, wrangler)
	uc.random = bytes.NewReader(bytes.Repeat([]byte{0x33}, 128))

	in := DeployRelayCredentialInput{PublicHost: "study.yukihi.tokyo"}

	if _, err := uc.Deploy(t.Context(), in); err == nil {
		t.Fatal("1回目の Deploy の err = nil, want DeployError")
	}

	if store.next == nil {
		t.Fatal("1回目の失敗の後に relay_next が残っていない")
	}

	firstPCID := store.next.PCID()
	wrangler.deployErr = nil

	out, err := uc.Deploy(t.Context(), in)
	if err != nil {
		t.Fatalf("2回目の Deploy: %v", err)
	}

	if out.PCID != firstPCID || out.FreshPCID || !out.PCIDChanged {
		t.Errorf("2回目 = pc_id %q FreshPCID %v PCIDChanged %v, want pc_id %q FreshPCID false PCIDChanged true",
			out.PCID, out.FreshPCID, out.PCIDChanged, firstPCID)
	}
}

// TestRelayCredentialUsecase_Deploy_UnpairOnce は、新しい pc_id の配備で「まだ外していない」印を置き、配備が成功したときに
// 1回だけ PCIDChanged になることを、続けて配備して確かめる。印は FinishUnpair（スマホを外せた後）で消える。
// 人が決めた（2026-12-09、PR #254 の質問で答えた）
func TestRelayCredentialUsecase_Deploy_UnpairOnce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		steps []unpairStep
	}{
		{name: "初めての配備で外し、外した後の配備し直しでは外さない", steps: []unpairStep{
			{want: true, finish: true},
			{want: false},
		}},
		{name: "1回目の配備が失敗した後のやり直しで外す", steps: []unpairStep{
			{deployErr: &DeployError{Output: "boom"}},
			{want: true, finish: true},
			{want: false},
		}},
		{name: "Cloudflare に届く前に失敗した後のやり直しで外す", steps: []unpairStep{
			{deployErr: errors.New("dial tcp: connection refused")},
			{want: true, finish: true},
		}},
		{name: "外せなかったときは、relay_next へ移す前の配備し直しで外す", steps: []unpairStep{
			{want: true},
			{want: true, finish: true},
			{want: false},
		}},
		{name: "外した後に relay_next を relay へ移してからの配備では外さない", steps: []unpairStep{
			{want: true, finish: true},
			{promote: true, want: false},
		}},
		{name: "外した後の --rekey では外さない", steps: []unpairStep{
			{want: true, finish: true},
			{promote: true, rekey: true, want: false},
		}},
		{name: "1回目の配備が失敗した後の --rekey は、まだ外していないので外す", steps: []unpairStep{
			{deployErr: &DeployError{Output: "boom"}},
			{rekey: true, want: true, finish: true},
			{want: false},
		}},
		{name: "dry-run は印を置かず、外さない", steps: []unpairStep{
			{dryRun: true, want: false},
			{want: true, finish: true},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := []string{}
			store := &fakeRelayCredentialStore{calls: &calls}
			wrangler := &fakeWranglerClient{calls: &calls, versionID: "version-1"}
			uc := NewRelayCredentialUsecase(store, wrangler)

			for i, st := range tt.steps {
				runUnpairStep(t, i, unpairEnv{uc: uc, store: store, wrangler: wrangler}, st)
			}
		})
	}
}

// unpairStep は、TestRelayCredentialUsecase_Deploy_UnpairOnce の1回の配備。
type unpairStep struct {
	deployErr error // 設定すると、この配備が失敗する
	rekey     bool
	dryRun    bool
	promote   bool // 配備の前に、PC アプリが relay_next を relay へ移す
	want      bool // 成功した配備の PCIDChanged
	finish    bool // 配備の後に FinishUnpair を呼ぶ（スマホを外せた）
}

// unpairEnv は、TestRelayCredentialUsecase_Deploy_UnpairOnce で続けて配備する usecase とフェイク。
type unpairEnv struct {
	uc       *RelayCredentialUsecase
	store    *fakeRelayCredentialStore
	wrangler *fakeWranglerClient
}

// runUnpairStep は、TestRelayCredentialUsecase_Deploy_UnpairOnce の1回の配備を流して確かめる。
func runUnpairStep(t *testing.T, i int, env unpairEnv, st unpairStep) {
	t.Helper()

	uc, store, wrangler := env.uc, env.store, env.wrangler

	deployErr, rekey, dryRun, promote, want, finish := st.deployErr, st.rekey, st.dryRun, st.promote, st.want, st.finish

	if promote && store.next != nil {
		store.relay, store.next = store.next, nil
	}

	wrangler.deployErr = deployErr
	out, err := uc.Deploy(t.Context(), DeployRelayCredentialInput{
		PublicHost: "study.yukihi.tokyo",
		Rekey:      rekey,
		DryRun:     dryRun,
	})

	if deployErr != nil {
		if err == nil {
			t.Fatalf("%d回目の err = nil, want error", i+1)
		}

		return
	}

	if err != nil {
		t.Fatalf("%d回目: %v", i+1, err)
	}

	if out.PCIDChanged != want {
		t.Errorf("%d回目の PCIDChanged = %v, want %v", i+1, out.PCIDChanged, want)
	}

	if !finish {
		return
	}

	if err := uc.FinishUnpair(t.Context(), out.PCID); err != nil {
		t.Fatalf("%d回目の FinishUnpair: %v", i+1, err)
	}
}

// checkDeployFailedKeepsNext は、配備が失敗したときに relay_next が書かれたまま残ることを確かめる。
func checkDeployFailedKeepsNext(t *testing.T, wantErr error, store *fakeRelayCredentialStore) {
	t.Helper()

	if _, ok := errors.AsType[*DeployError](wantErr); ok && len(store.saved) != 1 {
		t.Errorf("saved = %d, want relay_next to remain", len(store.saved))
	}
}

func checkDeployOutput(
	t *testing.T,
	in DeployRelayCredentialInput,
	got *RelayCredentialOutput,
	wantPCID string,
	wantSecrets []string,
) {
	t.Helper()

	wantVersion := "version-1"
	if in.DryRun {
		wantVersion = ""
	}

	if got.VersionID != wantVersion || got.PublicURL != "https://study.yukihi.tokyo" || got.DryRun != in.DryRun {
		t.Errorf("got %+v", *got)
	}

	if got.FreshPCID != (wantPCID == "") {
		t.Errorf("FreshPCID = %v, want %v", got.FreshPCID, wantPCID == "")
	}

	if wantPCID != "" && got.PCID != wantPCID {
		t.Errorf("PCID = %q, want %q", got.PCID, wantPCID)
	}

	if wantPCID == "" && (got.PCID == "id-current" || got.PCID == "id-other") {
		t.Errorf("PCID = %q, want new one", got.PCID)
	}

	if !slices.Equal(got.Secrets, wantSecrets) && len(got.Secrets)+len(wantSecrets) > 0 {
		t.Errorf("Secrets = %v, want %v", got.Secrets, wantSecrets)
	}
}

// checkDeployed は、relay_next に書いたものと配備に渡した秘密の値が、返した pc_id と同じ資格情報のものかを確かめる。
func checkDeployed(
	t *testing.T, in DeployRelayCredentialInput, got *RelayCredentialOutput,
	store *fakeRelayCredentialStore, deployed []WranglerDeployment,
) {
	t.Helper()

	if len(deployed) != 1 || deployed[0].Host.String() != "study.yukihi.tokyo" || deployed[0].DryRun != in.DryRun {
		t.Fatalf("deployed = %+v", deployed)
	}

	if len(got.Secrets) > 0 && deployed[0].Secrets["PC_ID"] != got.PCID {
		t.Errorf("secret PC_ID = %q, want %q", deployed[0].Secrets["PC_ID"], got.PCID)
	}

	if len(got.Secrets) == 0 && len(deployed[0].Secrets) != 0 {
		t.Errorf("secrets = %v, want none", deployed[0].Secrets)
	}

	if in.DryRun || len(got.Secrets) == 0 {
		if len(store.saved) != 0 {
			t.Errorf("saved = %d, want 0 on dry-run or when no secret is sent", len(store.saved))
		}

		return
	}

	if len(store.saved) != 1 || store.saved[0].PCID() != got.PCID {
		t.Fatalf("saved = %v", store.saved)
	}

	if len(got.Secrets) > 0 && deployed[0].Secrets["PC_KEY_SHA256"] != store.saved[0].KeyHash() {
		t.Errorf("secret PC_KEY_SHA256 does not match relay_next")
	}
}
