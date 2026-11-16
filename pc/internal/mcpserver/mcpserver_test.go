package mcpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForwardsToolsCallWithKey(t *testing.T) {
	var gotAuth, gotBody string
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		b := new(bytes.Buffer)
		b.ReadFrom(r.Body)
		gotBody = b.String()
		w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer core.Close()
	in := strings.NewReader(strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"guide","arguments":{"section":"style"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"nope"}`,
	}, "\n"))
	var out bytes.Buffer
	if err := Serve(in, &out, Config{CoreURL: core.URL, Key: "k1", Tools: []map[string]any{{"name": "guide"}}}); err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		json.Unmarshal([]byte(l), &m)
		got[string(rune('0'+int(m["id"].(float64))))] = m
	}
	if got["1"]["result"].(map[string]any)["protocolVersion"] != "2025-06-18" {
		t.Fatalf("initialize: %v", got["1"])
	}
	if gotAuth != "Bearer k1" || !strings.Contains(gotBody, `"guide"`) {
		t.Fatalf("auth=%q body=%q", gotAuth, gotBody)
	}
	if got["4"]["error"] == nil {
		t.Fatal("知らない method に error を返していない")
	}
}

func TestEmptyCoreAnswerBecomesToolError(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest) // 本文なし
	}))
	defer core.Close()
	in := strings.NewReader(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"guide","arguments":{}}}`)
	var out bytes.Buffer
	if err := Serve(in, &out, Config{CoreURL: core.URL, Key: "k1"}); err != nil {
		t.Fatal(err)
	}
	var m struct {
		ID     int `json:"id"`
		Result struct {
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &m); err != nil || m.ID != 7 || !m.Result.IsError {
		t.Fatalf("空の答えで id 7 の isError が返らない: %q %v", out.String(), err)
	}
}
