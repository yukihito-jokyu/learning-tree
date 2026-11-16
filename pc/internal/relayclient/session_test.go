package relayclient

import (
	"bytes"
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"learningtree/pc/internal/cred"
)

// appReq はスマホアプリの窓口（手元では localhost の /api/）へ送り、状態値と JSON の本文を返す。
func appReq(t *testing.T, base, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, strings.TrimRight(base, "/")+path, bytes.NewReader(b))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var m map[string]any
	_ = json.NewDecoder(res.Body).Decode(&m)
	return res.StatusCode, m
}

// fakeFCM は Google の OAuth と FCM の HTTP v1 の代わり。取り次ぎ役の .dev.vars の FCM_SERVICE_ACCOUNT と FCM_BASE が
// 127.0.0.1:8799 を指す。アクセストークンの交換の形と、送られた知らせの中身を確かめる。
type fakeFCM struct{ got chan map[string]any }

func newFakeFCM(t *testing.T) (*fakeFCM, *http.Server) {
	f := &fakeFCM{got: make(chan map[string]any, 4)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		parts := strings.Split(r.PostForm.Get("assertion"), ".")
		if r.PostForm.Get("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" || len(parts) != 3 {
			t.Errorf("OAuth の形: %v", r.PostForm)
			w.WriteHeader(400)
			return
		}
		claims, _ := base64.RawURLEncoding.DecodeString(parts[1])
		var c map[string]any
		_ = json.Unmarshal(claims, &c)
		if c["scope"] != "https://www.googleapis.com/auth/firebase.messaging" || c["iss"] != "fcm-sender@dev-project.iam.gserviceaccount.com" {
			t.Errorf("JWT の中身: %v", c)
		}
		_, _ = w.Write([]byte(`{"access_token":"fake-access","expires_in":3600}`))
	})
	mux.HandleFunc("POST /v1/projects/dev-project/messages:send", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-access" {
			w.WriteHeader(401)
			return
		}
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.got <- b
		_, _ = w.Write([]byte(`{"name":"projects/dev-project/messages/1"}`))
	})
	srv := &http.Server{Addr: "127.0.0.1:8799", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.ListenAndServe() }()
	return f, srv
}

func TestSessionEndToEnd(t *testing.T) {
	u := relayURL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c, err := Dial(ctx, cred.Relay{RelayURL: u, PCID: devPCID, PCKey: "dev-pc-key"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	paired := make(chan string, 1)
	s := NewSession(c, Handler{
		Op: func(_ context.Context, op Op) OpResult {
			if op.Op == "list_projects" {
				return OpResult{Outcome: "success", Result: map[string]any{"projects": []string{"Go"}}}
			}
			return OpResult{Outcome: "success", Result: map[string]any{}}
		},
		Paired: func(id, _ string, _ int64) { paired <- id },
	})
	go func() { _ = s.Run(ctx) }()

	code, err := s.IssueCode(ctx)
	if err != nil || code.Code == "" {
		t.Fatalf("コード: %+v %v", code, err)
	}
	st, m := appReq(t, u, "POST", "/api/pair", "", map[string]any{"code": code.Code, "device_name": "Android（Chrome）"})
	if st != 200 {
		t.Fatalf("つなぐ: %d %v", st, m)
	}
	tok, devID := m["device_token"].(string), m["device_id"].(string)
	if got := <-paired; got != devID {
		t.Fatalf("paired の知らせ: %s", got)
	}

	// 操作の往復の時間（U027）。手元なので回線の遅れは入らない。
	var ds []time.Duration
	for range 20 {
		t0 := time.Now()
		st, m := appReq(t, u, "POST", "/api/op", tok, map[string]any{"op": "list_projects", "payload": map[string]any{}})
		ds = append(ds, time.Since(t0))
		if st != 200 {
			t.Fatalf("操作: %d %v", st, m)
		}
	}
	slices.Sort(ds)
	t.Logf("操作の往復（手元、20 回）: 中央 %v、最大 %v", ds[10], ds[19])

	// 知らせ（IF032・IF034）。送り先は手元の偽の Google（OAuth と FCM）。
	fcm, srv := newFakeFCM(t)
	defer func() { _ = srv.Close() }()
	if st, m := appReq(t, u, "PUT", "/api/push", tok, map[string]any{"fcm_token": "fcm-token-0123456789abcdef", "notify_done": true, "notify_failed": true}); st != 200 {
		t.Fatalf("届け先: %d %v", st, m)
	}
	nid := newID() // 手元の取り次ぎ役の記録は試験をまたいで残るため、毎回新しい id にする
	r, err := s.Notify(ctx, nid, devID, "done", "fmt の動画", "22222222-2222-4222-8222-222222222222")
	if err != nil || r["outcome"] != "sent" {
		t.Fatalf("知らせ: %v %v", r, err)
	}
	select {
	case got := <-fcm.got:
		msg, _ := got["message"].(map[string]any)
		n, _ := msg["notification"].(map[string]any)
		if msg["token"] != "fcm-token-0123456789abcdef" || n["title"] != "作成が終わりました" || n["body"] != "fmt の動画" {
			t.Fatalf("本文: %v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("届かない")
	}
	// 同じ id は 2 回目を送らない。
	if r, _ := s.Notify(ctx, nid, devID, "done", "fmt の動画", "22222222-2222-4222-8222-222222222222"); r["outcome"] != "sent" {
		t.Fatalf("再送の答え: %v", r)
	}
	select {
	case got := <-fcm.got:
		t.Fatalf("2 回送った: %v", got)
	case <-time.After(500 * time.Millisecond):
	}

	// 公開の情報と合言葉の照合の時間（U029。手元の時間で、Workers の CPU の時間ではない）。
	p := &Publisher{BaseURL: u, PCKey: "dev-pc-key"}
	for _, it := range []int{10_000, 100_000} {
		salt := make([]byte, 16)
		_, _ = rand.Read(salt)
		h, _ := pbkdf2.Key(sha256.New, "abcdefghjkmn", salt, it, 32)
		slug := "pass" + strings.Repeat("0", 8-len(itoa(it))) + itoa(it)
		if err := p.PutMap(ctx, slug, 1, "passphrase", &Passphrase{Salt: hex.EncodeToString(salt), Iterations: it, Hash: hex.EncodeToString(h)}, map[string]any{"name": "x", "videos": []any{}}); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(map[string]string{"passphrase": "abcdefghjkmn"})
		res, err := http.Post(u+"/pub/maps/"+slug, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("合言葉 %d: %d", it, res.StatusCode)
		}
		t.Logf("PBKDF2 %d 回: 照合が通った", it)
		_ = p.DeleteMap(ctx, slug)
	}

	if err := s.Revoke(ctx, devID); err != nil {
		t.Fatal(err)
	}
	if st, _ := appReq(t, u, "POST", "/api/op", tok, map[string]any{"op": "ping", "payload": map[string]any{}}); st != 401 {
		t.Fatalf("外した後: %d", st)
	}
}

func itoa(n int) string { return big.NewInt(int64(n)).String() }
