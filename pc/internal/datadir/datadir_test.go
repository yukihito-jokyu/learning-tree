package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureCreatesLayoutAndEmptiesTmp(t *testing.T) {
	root := t.TempDir()
	l, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(l.Tmp(), "left-over")
	if err := os.WriteFile(old, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Ensure(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("tmp の中身が残っている: %v", err)
	}
	for _, d := range []string{l.Runtime(), l.Agents(), l.CodexHome(), l.AgentHome(), filepath.Dir(l.RequestLog("x"))} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			t.Fatalf("%s が無い", d)
		}
	}
}

func TestDefaultHonoursEnv(t *testing.T) {
	t.Setenv("LT_DATA_DIR", "/tmp/lt-x")
	if d, _ := Default(); d != "/tmp/lt-x" {
		t.Fatalf("got %s", d)
	}
}
