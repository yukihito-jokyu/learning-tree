package relayclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// 生存確認に答えない取り次ぎ役（半開きの接続に当たる）なら、KeepAlive が接続を閉じて Run が戻る。
func TestKeepAliveClosesWithoutPong(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		for { // 読むだけで pong を返さない
			if _, _, err := c.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil {
		_ = res.Body.Close()
	}
	s := NewSession(&Conn{WS: ws}, Handler{})
	go s.KeepAlive(ctx, 50*time.Millisecond, 100*time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("pong が来なくても接続を閉じない")
	}
}
