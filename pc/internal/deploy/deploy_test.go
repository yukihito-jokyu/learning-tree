package deploy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/zalando/go-keyring"

	"learningtree/pc/internal/cred"
)

func TestHostShape(t *testing.T) {
	for d, ok := range map[string]bool{"example.com": true, "study.a.b-c.dev": true, "Example.com": false, "-a.com": false, "a": false, "a..com": false} {
		if Host.MatchString(d) != ok {
			t.Errorf("%s: %v", d, !ok)
		}
	}
	for _, o := range []Options{
		{PublicHost: "not a host"},
		{PublicHost: ""},
		{PublicHost: "-study.example.com"},
	} {
		_, err := Run(context.Background(), cred.New("test"), o)
		var e *Error
		if !errors.As(err, &e) || e.Code != ExitUsage {
			t.Fatalf("%+v: %v", o, err)
		}
	}
}

// 手元の wrangler に、ログイン無しで --dry-run を通す。ログインしていなければ WRANGLER_LOGIN で止まることを確かめる。
func TestDryRunNeedsLogin(t *testing.T) {
	if os.Getenv("LT_DEPLOY_DRY") == "" {
		t.Skip("LT_DEPLOY_DRY が無い（pnpm と wrangler が要る）")
	}
	keyring.MockInit()
	root, _ := filepath.Abs("../../..")
	_, err := Run(context.Background(), cred.New("test"), Options{PublicHost: "study.example.com", DryRun: true, RelayDir: filepath.Join(root, "relay"), WebDir: root})
	var e *Error
	if err != nil && (!errors.As(err, &e) || e.Code != ExitWranglerLogin) {
		t.Fatalf("ログインの検査: %v", err)
	}
	if n, _ := cred.New("test").RelayNext(); n != nil {
		t.Fatal("--dry-run で資格情報の保管に書いた")
	}
}
