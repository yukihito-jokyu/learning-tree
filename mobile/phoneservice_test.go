package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// 偽の取り次ぎ役で、つなぐ・確かめる・FCM のトークンを置く・鍵を消すの流れを確かめる。
func TestPhoneFlow(t *testing.T) {
	var mu sync.Mutex
	got := map[string]map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		mu.Lock()
		got[r.Method+" "+r.URL.Path] = b
		mu.Unlock()
		switch r.URL.Path {
		case "/api/pair":
			if b["code"] != "123456" {
				w.WriteHeader(409)
				_, _ = w.Write([]byte(`{"code":"CODE_INVALID"}`))
				return
			}
			_, _ = w.Write([]byte(`{"device_id":"d1","device_token":"tok"}`))
		case "/api/op":
			if r.Header.Get("Authorization") != "Bearer tok" {
				w.WriteHeader(401)
				_, _ = w.Write([]byte(`{"code":"UNAUTHORIZED"}`))
				return
			}
			_, _ = w.Write([]byte(`{"result":{"projects":[]}}`))
		case "/api/push":
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	relayBase = srv.URL

	s := NewPhoneService()
	if st := s.Status(); st.Paired {
		t.Fatal("初めからつながっている")
	}
	if r := s.Check(); r.Code != "UNAUTHORIZED" {
		t.Fatalf("つなぐ前の確かめ: %+v", r)
	}
	if r := s.Pair("12345"); r.Code != "INVALID_INPUT" {
		t.Fatalf("5 けた: %+v", r)
	}
	if r := s.Pair("000000"); r.Code != "CODE_INVALID" {
		t.Fatalf("違うコード: %+v", r)
	}
	// つなぐ前に届いたトークンは、つないだときに置く。
	s.setPushToken("fcm-token-0123456789abcdef")
	if r := s.Pair("123456"); !r.OK {
		t.Fatalf("つなぐ: %+v", r)
	}
	if b := got["PUT /api/push"]; b == nil || b["fcm_token"] != "fcm-token-0123456789abcdef" {
		t.Fatalf("トークンを置いていない: %v", got)
	}
	if st := s.Status(); !st.Paired || st.Push != "registered" {
		t.Fatalf("つないだ後の状態: %+v", st)
	}
	if r := s.Check(); !r.OK {
		t.Fatalf("確かめ: %+v", r)
	}
	if r := s.Forget(); !r.OK || s.Status().Paired {
		t.Fatalf("外す: %+v", r)
	}
	if b := got["POST /api/op"]; b == nil || b["op"] != "unpair_self" {
		t.Fatalf("unpair_self を送っていない: %v", got)
	}
}

// 取り次ぎ役が鍵を断ったら（PC の一覧で外された）、端末の鍵を消す（T026）。
func TestUnauthorizedDropsKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/pair" {
			_, _ = w.Write([]byte(`{"device_id":"d1","device_token":"tok"}`))
			return
		}
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"code":"UNAUTHORIZED"}`))
	}))
	defer srv.Close()
	relayBase = srv.URL
	s := NewPhoneService()
	if r := s.Pair("123456"); !r.OK {
		t.Fatalf("つなぐ: %+v", r)
	}
	if r := s.Check(); r.Code != "UNAUTHORIZED" || s.Status().Paired {
		t.Fatalf("外された鍵を持ち続けた: %+v %+v", r, s.Status())
	}
}
