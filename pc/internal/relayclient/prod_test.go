package relayclient

import (
	"bytes"
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"learningtree/pc/internal/cred"
)

// TestProdMeasure は配備した本物の取り次ぎ役に、資格情報の保管の鍵でつなぎ、待ち時間と合言葉の照合を測る（U027・U029）。
// 試しのスマホを 1 台つなぎ、最後に外す。試しの公開の情報も消す。LT_PROD=1 のときだけ動く。
func TestProdMeasure(t *testing.T) {
	if os.Getenv("LT_PROD") == "" {
		t.Skip("LT_PROD が無い（本物の取り次ぎ役に送る）")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	store := cred.New(cred.Service)
	c, err := Connect(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := store.Relay()
	t.Logf("つないだ: %s（pc_id %s）", r.RelayURL, r.PCID)

	s := NewSession(c, Handler{Op: func(_ context.Context, op Op) OpResult {
		return OpResult{Outcome: "success", Result: map[string]any{"projects": []string{}}}
	}})
	go func() { _ = s.Run(ctx) }()
	// 前の試しで外し損ねた試しのスマホを外す。
	for _, d := range c.Devices {
		if d.Name == "試し（測る）" && d.State == "paired" {
			t.Logf("前の試しのスマホを外す: %s", d.ID)
			if err := s.Revoke(ctx, d.ID); err != nil {
				t.Fatal(err)
			}
		}
	}

	code, err := s.IssueCode(ctx)
	if err != nil || code.Code == "" {
		t.Fatalf("コード: %+v %v", code, err)
	}
	post := func(url, token string, body any) (int, http.Header, map[string]any) {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		var m map[string]any
		_ = json.NewDecoder(res.Body).Decode(&m)
		return res.StatusCode, res.Header, m
	}
	st, _, m := post(r.RelayURL+"/api/pair", "", map[string]any{"code": code.Code, "device_name": "試し（測る）"})
	if st != 200 {
		t.Fatalf("つなぐ: %d %v", st, m)
	}
	devID, tok := m["device_id"].(string), m["device_token"].(string)
	defer func() {
		if err := s.Revoke(context.Background(), devID); err != nil {
			t.Errorf("外す: %v", err)
		}
	}()

	// スマホ→取り次ぎ役→PC→取り次ぎ役→スマホの往復。この Mac から app の住所へ送る。
	var total, pc []float64
	for range 30 {
		t0 := time.Now()
		st, hd, m := post(r.RelayURL+"/api/op", tok, map[string]any{"op": "list_projects", "payload": map[string]any{}})
		if st != 200 {
			t.Fatalf("操作: %d %v", st, m)
		}
		total = append(total, float64(time.Since(t0).Microseconds())/1000)
		var d float64
		if _, err := fmtSscan(hd.Get("Server-Timing"), &d); err == nil {
			pc = append(pc, d)
		}
	}
	// FCM：形だけのトークンで送り、Google の OAuth が通って FCM が「トークンが違う」（400）と答えることを確かめる。
	// OAuth が通らなければ状態値は 0 になる。
	b, _ := json.Marshal(map[string]any{"fcm_token": "fake-token-for-auth-check-0000000000", "notify_done": true, "notify_failed": true})
	req, _ := http.NewRequestWithContext(ctx, "PUT", r.RelayURL+"/api/push", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != 200 {
		t.Fatalf("FCM のトークンを置く: %v %v", res, err)
	} else {
		_ = res.Body.Close()
	}
	nr, err := s.Notify(ctx, newID(), devID, "done", "試しの知らせ", "33333333-3333-4333-8333-333333333333")
	t.Logf("FCM へ送った答え: %v %v", nr, err)

	t.Logf("往復 30 回: 中央値 %.0fms 最大 %.0fms（うち取り次ぎ役と PC の間: 中央値 %.0fms 最大 %.0fms）", med(total), slices.Max(total), med(pc), maxOr0(pc))

	// 合言葉の照合。CPU の時間は wrangler tail の記録で見る。
	p := &Publisher{BaseURL: r.RelayURL, PCKey: r.PCKey}
	for _, it := range []int{10_000, 100_000} {
		salt := make([]byte, 16)
		_, _ = rand.Read(salt)
		h, _ := pbkdf2.Key(sha256.New, "abcdefghjkmn", salt, it, 32)
		slug := hex.EncodeToString(salt[:6]) // 12 けたの英数字（SLUG）
		if err := p.PutMap(ctx, slug, 1, "passphrase", &Passphrase{Salt: hex.EncodeToString(salt), Iterations: it, Hash: hex.EncodeToString(h)}, map[string]any{"name": "x", "videos": []any{}}); err != nil {
			t.Fatal(err)
		}
		t0 := time.Now()
		st, hd, _ := post(r.RelayURL+"/pub/maps/"+slug, "", map[string]string{"passphrase": "abcdefghjkmn"})
		t.Logf("PBKDF2 %d 回: 状態 %d、往復 %dms、%s", it, st, time.Since(t0).Milliseconds(), hd.Get("Server-Timing"))
		_ = p.DeleteMap(ctx, slug)
	}
}

func med(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	w := slices.Clone(v)
	slices.Sort(w)
	return w[len(w)/2]
}

func maxOr0(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	return slices.Max(v)
}

// fmtSscan は Server-Timing の「pc;dur=1.2」から数を読む。
func fmtSscan(h string, d *float64) (int, error) {
	i := bytes.Index([]byte(h), []byte("dur="))
	if i < 0 {
		return 0, os.ErrNotExist
	}
	return 1, json.Unmarshal([]byte(trimNum(h[i+4:])), d)
}

func trimNum(s string) string {
	for i, ch := range s {
		if (ch < '0' || ch > '9') && ch != '.' {
			return s[:i]
		}
	}
	return s
}
