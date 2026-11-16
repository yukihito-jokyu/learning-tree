package relayclient

import (
	"context"
	"os"
	"testing"
	"time"

	"learningtree/pc/internal/cred"
)

// TestProdNotify は、配備した取り次ぎ役から、つないだスマホ（LT_DEVICE_ID）へ試しの知らせを 1 通送る（IF032）。
// LT_DEVICE_ID=auto なら、取り次ぎ役が知っている paired のスマホが 1 台のとき、そのスマホへ送る。
// PC アプリと同じ鍵でつなぐため、PC アプリを止めてから使う。
func TestProdNotify(t *testing.T) {
	dev := os.Getenv("LT_DEVICE_ID")
	if dev == "" {
		t.Skip("LT_DEVICE_ID が無い（本物の取り次ぎ役からスマホへ送る）")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, err := Connect(ctx, cred.New(cred.Service))
	if err != nil {
		t.Fatal(err)
	}
	if dev == "auto" {
		var paired []string
		for _, d := range c.Devices {
			if d.State == "paired" {
				paired = append(paired, d.ID)
			}
		}
		if len(paired) != 1 {
			t.Fatalf("paired のスマホが 1 台ではない: %+v", c.Devices)
		}
		dev = paired[0]
	}
	s := NewSession(c, Handler{})
	go func() { _ = s.Run(ctx) }()
	kind := os.Getenv("LT_KIND")
	if kind == "" {
		kind = "done"
	}
	r, err := s.Notify(ctx, newID(), dev, kind, "試しの知らせ（Go の標準パッケージ fmt）", "44444444-4444-4444-8444-444444444444")
	t.Logf("答え: %v %v", r, err)
	if err != nil || r["outcome"] != "sent" {
		t.Fatalf("送れない: %v %v", r, err)
	}
}
