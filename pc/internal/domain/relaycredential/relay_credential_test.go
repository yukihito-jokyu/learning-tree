package relaycredential_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

var (
	uuidV4  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	hexKey  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	errRand = errors.New("random failed")
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errRand }

func TestParseHost(t *testing.T) {
	t.Parallel()

	label63 := strings.Repeat("a", 63)
	// 253文字ちょうどの住所（63+1+63+1+63+1+61）
	host253 := label63 + "." + label63 + "." + label63 + "." + strings.Repeat("b", 61)

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "サブドメインの住所を受ける", input: "study.yukihi.tokyo"},
		{name: "ゾーンの頂点の住所を受ける", input: "yukihi.tokyo"},
		{name: "数字とハイフンを受ける", input: "a-1.example.com"},
		{name: "区切りが63文字ちょうどなら受ける", input: label63 + ".com"},
		{name: "全体が253文字ちょうどなら受ける", input: host253},
		{name: "空なら断る", input: "", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "区切りが1つなら断る", input: "localhost", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "大文字を断る", input: "Study.yukihi.tokyo", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "https を付けたら断る", input: "https://study.yukihi.tokyo", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "ポートを付けたら断る", input: "study.yukihi.tokyo:443", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "空の区切りを断る", input: "study..tokyo", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "末尾のドットを断る", input: "study.yukihi.tokyo.", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "ハイフンで始まる区切りを断る", input: "-a.example.com", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "ハイフンで終わる区切りを断る", input: "a-.example.com", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "区切りが64文字なら断る", input: label63 + "a.com", wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "全体が254文字なら断る", input: "c" + host253, wantErr: relaycredential.ErrInvalidPublicHost},
		{name: "ワイルドカードを断る", input: "*.example.com", wantErr: relaycredential.ErrInvalidPublicHost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := relaycredential.ParseHost(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.String() != tt.input || got.URL() != "https://"+tt.input {
				t.Errorf("got (%q, %q)", got.String(), got.URL())
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	t.Parallel()

	host := mustHost(t, "study.yukihi.tokyo")

	cred, err := relaycredential.Generate(host, bytes.NewReader(bytes.Repeat([]byte{0xff}, 48)))
	if err != nil {
		t.Fatal(err)
	}

	if cred.RelayURL() != "https://study.yukihi.tokyo" {
		t.Errorf("RelayURL = %q", cred.RelayURL())
	}

	if !uuidV4.MatchString(cred.PCID()) {
		t.Errorf("PCID = %q, want UUID v4", cred.PCID())
	}

	if !hexKey.MatchString(cred.PCKey()) {
		t.Errorf("PCKey = %q, want 64 hex", cred.PCKey())
	}

	sum := sha256.Sum256([]byte(cred.PCKey()))

	want := map[string]string{"PC_ID": cred.PCID(), "PC_KEY_SHA256": hex.EncodeToString(sum[:])}
	got := cred.Secrets()

	if len(got) != len(want) || got["PC_ID"] != want["PC_ID"] || got["PC_KEY_SHA256"] != want["PC_KEY_SHA256"] {
		t.Errorf("Secrets = %v, want %v", got, want)
	}

	if _, err := relaycredential.Generate(host, failingReader{}); !errors.Is(err, errRand) {
		t.Errorf("err = %v, want %v", err, errRand)
	}
}

func TestPlan(t *testing.T) {
	t.Parallel()

	host := mustHost(t, "study.yukihi.tokyo")
	same := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-current", "key-current")
	sameNext := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id-next", "key-next")
	other := relaycredential.Reconstruct("http://localhost:8787", "id-other", "key-other")

	tests := []struct {
		name        string
		current     *relaycredential.Credential
		next        *relaycredential.Credential
		rekey       bool
		wantPCID    string // 空なら新しく作った UUID
		wantPCKey   string // 空なら新しく作った鍵
		wantSecrets bool
	}{
		{name: "どちらも無ければ新しく作り、秘密の値を送る", wantSecrets: true},
		{name: "relay だけが同じ住所なら使い続け、秘密の値は送らない", current: same, wantPCID: "id-current", wantPCKey: "key-current"},
		{
			name: "relay_next が同じ住所なら使い続け、秘密の値を送り直す", current: same, next: sameNext,
			wantPCID: "id-next", wantPCKey: "key-next", wantSecrets: true,
		},
		{
			name: "relay_next だけが同じ住所でも使い続け、秘密の値を送り直す", next: sameNext,
			wantPCID: "id-next", wantPCKey: "key-next", wantSecrets: true,
		},
		{
			name: "relay が同じ住所で relay_next が別の住所なら、relay を使い続けて秘密の値を送り直す", current: same, next: other,
			wantPCID: "id-current", wantPCKey: "key-current", wantSecrets: true,
		},
		{name: "relay が別の住所なら初めての配備として新しく作る", current: other, wantSecrets: true},
		{name: "rekey なら pc_id のまま鍵だけを作り直す", current: same, rekey: true, wantPCID: "id-current", wantSecrets: true},
		{name: "rekey で使い続けるものが無ければ新しく作る", current: other, rekey: true, wantSecrets: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, secrets, err := relaycredential.Plan(
				host,
				tt.current,
				tt.next,
				tt.rekey,
				bytes.NewReader(make([]byte, 48)),
			)
			if err != nil {
				t.Fatal(err)
			}

			if secrets != tt.wantSecrets {
				t.Errorf("secrets = %v, want %v", secrets, tt.wantSecrets)
			}

			if !got.Matches(host) {
				t.Errorf("RelayURL = %q", got.RelayURL())
			}

			checkValue(t, "PCID", got.PCID(), tt.wantPCID, uuidV4)
			checkValue(t, "PCKey", got.PCKey(), tt.wantPCKey, hexKey)
		})
	}
}

func TestPlan_RandomFailed(t *testing.T) {
	t.Parallel()

	host := mustHost(t, "study.yukihi.tokyo")
	same := relaycredential.Reconstruct("https://study.yukihi.tokyo", "id", "key")

	for _, current := range []*relaycredential.Credential{nil, same} {
		if _, _, err := relaycredential.Plan(host, current, nil, true, failingReader{}); !errors.Is(err, errRand) {
			t.Errorf("err = %v, want %v", err, errRand)
		}
	}
}

func TestCredential_Equal(t *testing.T) {
	t.Parallel()

	base := relaycredential.Reconstruct("https://a.example.com", "id", "key")

	tests := []struct {
		name  string
		other *relaycredential.Credential
		want  bool
	}{
		{name: "同じ値なら true", other: relaycredential.Reconstruct("https://a.example.com", "id", "key"), want: true},
		{name: "鍵が違えば false", other: relaycredential.Reconstruct("https://a.example.com", "id", "other")},
		{name: "pc_id が違えば false", other: relaycredential.Reconstruct("https://a.example.com", "other", "key")},
		{name: "住所が違えば false", other: relaycredential.Reconstruct("https://b.example.com", "id", "key")},
		{name: "nil なら false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := base.Equal(tt.other); got != tt.want {
				t.Errorf("Equal = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCredential_KeyHash は、PC の鍵の文字列の SHA-256 の16進を確かめる。取り次ぎ役のテスト（relay/vitest.config.ts の
// PC_KEY_SHA256）と同じ値で、両側が同じ形でハッシュにすることを保つ。
func TestCredential_KeyHash(t *testing.T) {
	t.Parallel()

	cred := relaycredential.Reconstruct("https://a.example.com", "id", strings.Repeat("0", 64))

	const want = "60e05bd1b195af2f94112fa7197a5c88289058840ce7c6df9693756bc6250f55"
	if got := cred.KeyHash(); got != want {
		t.Errorf("KeyHash() = %s, want %s", got, want)
	}
}

func checkValue(t *testing.T, name, got, want string, pattern *regexp.Regexp) {
	t.Helper()

	if want != "" {
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}

		return
	}

	if !pattern.MatchString(got) {
		t.Errorf("%s = %q, want new value", name, got)
	}
}

func mustHost(t *testing.T, s string) relaycredential.Host {
	t.Helper()

	h, err := relaycredential.ParseHost(s)
	if err != nil {
		t.Fatal(err)
	}

	return h
}
