package relayclient

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"learningtree/pc/internal/cred"
)

// 手元の取り次ぎ役（wrangler dev）が要る。LT_RELAY_URL が無ければ飛ばす。
func relayURL(t *testing.T) string {
	u := os.Getenv("LT_RELAY_URL")
	if u == "" {
		t.Skip("LT_RELAY_URL が無い（task test:relay で wrangler dev と一緒に回す）")
	}
	return u
}

const devPCID = "00000000-0000-4000-8000-000000000001"

func TestDialAndPing(t *testing.T) {
	u := relayURL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := Dial(ctx, cred.Relay{RelayURL: u, PCID: devPCID, PCKey: "dev-pc-key"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestWrongKeyAndWrongPC(t *testing.T) {
	u := relayURL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := Dial(ctx, cred.Relay{RelayURL: u, PCID: devPCID, PCKey: "wrong"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("違う鍵: %v", err)
	}
	if _, err := Dial(ctx, cred.Relay{RelayURL: u, PCID: "other", PCKey: "dev-pc-key"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("違う pc_id: %v", err)
	}
}

// RC014：relay の鍵が古く relay_next が正しいとき、relay_next でつなぎ、relay へ移す（C051）。
func TestConnectPromotesNext(t *testing.T) {
	u := relayURL(t)
	keyring.MockInit()
	s := cred.New("test")
	s.SetRelay(cred.Relay{RelayURL: u, PCID: devPCID, PCKey: "old-key"})
	s.SetRelayNext(cred.Relay{RelayURL: u, PCID: devPCID, PCKey: "dev-pc-key"})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := Connect(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	r, _ := s.Relay()
	n, _ := s.RelayNext()
	if r.PCKey != "dev-pc-key" || n != nil {
		t.Fatalf("relay=%v next=%v", r, n)
	}
}
