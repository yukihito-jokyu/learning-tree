package cred

import (
	"testing"

	"github.com/zalando/go-keyring"
)

func TestPromoteNext(t *testing.T) {
	keyring.MockInit()
	s := New("test")
	if r, err := s.Relay(); r != nil || err != nil {
		t.Fatalf("最初は無い: %v %v", r, err)
	}
	if err := s.SetRelay(Relay{PCKey: "old"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRelayNext(Relay{PCKey: "new"}); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteNext(); err != nil {
		t.Fatal(err)
	}
	r, _ := s.Relay()
	n, _ := s.RelayNext()
	if r == nil || r.PCKey != "new" || n != nil {
		t.Fatalf("relay=%v next=%v", r, n)
	}
}
