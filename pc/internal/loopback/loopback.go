// Package loopback は中核がこの PC の中だけで開く受け口（127.0.0.1 の空いているポート、F021）。
// /tool/ はアプリの道具の呼出し（IF040、一度だけの鍵で守る）、/embed/ は YouTube の埋め込みのページ（D014）を配る。
package loopback

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed embed.html
var embedPage []byte

// ToolFunc は依頼の ID・道具の名前・引数を受けて結果の JSON を返す。
type ToolFunc func(ctx context.Context, requestID, name string, args json.RawMessage) any

// Server は受け口。依頼ごとの鍵を登録し、その鍵の呼出しだけを受ける。
type Server struct {
	URL  string
	srv  *http.Server
	mu   sync.Mutex
	keys map[string]string // 鍵 → 依頼の ID
	call ToolFunc
}

// Start は 127.0.0.1 の空いているポートで受け口を開く。
func Start(call ToolFunc) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{URL: "http://" + ln.Addr().String(), keys: map[string]string{}, call: call}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tool/", s.tool)
	mux.HandleFunc("GET /embed/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(embedPage)
	})
	s.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = s.srv.Serve(ln) }() // Close で ErrServerClosed が返る
	return s, nil
}

// Issue は依頼に一度だけの鍵を出す。依頼が終わったら Revoke で消す。
func (s *Server) Issue(requestID string) string {
	b := make([]byte, 16)
	rand.Read(b)
	k := hex.EncodeToString(b)
	s.mu.Lock()
	s.keys[k] = requestID
	s.mu.Unlock()
	return k
}

func (s *Server) Revoke(key string) {
	s.mu.Lock()
	delete(s.keys, key)
	s.mu.Unlock()
}

func (s *Server) lookup(presented string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, id := range s.keys {
		if subtle.ConstantTimeCompare([]byte(k), []byte(presented)) == 1 {
			return id, true
		}
	}
	return "", false
}

func (s *Server) tool(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, ok := s.lookup(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(toolError("UNAUTHORIZED: 鍵が合わない"))
		return
	}
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	// 引数は 64KiB まで（IF040）。超えたときと形が違うときも、作成の AI が読める isError の結果で答える。
	body, _ := io.ReadAll(io.LimitReader(r.Body, maxCall+1))
	if len(body) > maxCall {
		_ = json.NewEncoder(w).Encode(toolError("INVALID_ARGUMENT: 引数は 64KiB まで"))
		return
	}
	if json.Unmarshal(body, &p) != nil {
		_ = json.NewEncoder(w).Encode(toolError("INVALID_ARGUMENT: 呼出しの形が違う"))
		return
	}
	_ = json.NewEncoder(w).Encode(s.call(r.Context(), id, p.Name, p.Arguments))
}

func (s *Server) Close() error { return s.srv.Close() }

// maxCall は道具の 1 回の呼出し（名前と引数）の上限。引数の 64KiB に名前の分を足した。
const maxCall = 64<<10 + 1024

func toolError(text string) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": true}
}
