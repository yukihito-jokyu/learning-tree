package loopback

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestToolNeedsIssuedKey(t *testing.T) {
	s, err := Start(func(_ context.Context, id, name string, _ json.RawMessage) any {
		return map[string]string{"id": id, "name": name}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !strings.HasPrefix(s.URL, "http://127.0.0.1:") {
		t.Fatalf("127.0.0.1 以外で開いた: %s", s.URL)
	}
	post := func(key string) (*http.Response, map[string]any) {
		req, _ := http.NewRequest("POST", s.URL+"/tool/", strings.NewReader(`{"name":"guide","arguments":{}}`))
		req.Header.Set("Authorization", "Bearer "+key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(res.Body).Decode(&m)
		return res, m
	}
	if res, _ := post("wrong"); res.StatusCode != 401 { //nolint:bodyclose // post の中で閉じている
		t.Fatalf("鍵なしが通った: %d", res.StatusCode)
	}
	k := s.Issue("req-1")
	if _, m := post(k); m["id"] != "req-1" || m["name"] != "guide" { //nolint:bodyclose // post の中で閉じている
		t.Fatalf("%v", m)
	}
	s.Revoke(k)
	if res, _ := post(k); res.StatusCode != 401 { //nolint:bodyclose // post の中で閉じている
		t.Fatal("消した鍵が通った")
	}
}

func TestToolTooLargeAnswersError(t *testing.T) {
	s, err := Start(func(context.Context, string, string, json.RawMessage) any { return map[string]any{} })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	k := s.Issue("req-1")
	for _, body := range []string{`{"name":"voice_plan","arguments":{"ssml":"` + strings.Repeat("a", 70<<10) + `"}}`, `{"name":`} {
		req, _ := http.NewRequest("POST", s.URL+"/tool/", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+k)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		}
		_ = json.NewDecoder(res.Body).Decode(&m)
		_ = res.Body.Close()
		if !m.IsError || len(m.Content) == 0 || !strings.HasPrefix(m.Content[0].Text, "INVALID_ARGUMENT") {
			t.Fatalf("大きすぎる・壊れた呼出しに INVALID_ARGUMENT の結果が返らない: %+v", m)
		}
	}
}
