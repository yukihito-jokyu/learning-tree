package relay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

const (
	testPCID = "11111111-2222-4333-8444-555555555555"
	testKey  = "key"
	// testWait は、短くした待ちの長さ。テストが終わるまでの上限は testDeadline
	testWait     = 50 * time.Millisecond
	testDeadline = 5 * time.Second
)

// relayBehavior は、差し替えの取り次ぎ役が hello を受けた後にすること。
type relayBehavior func(ctx context.Context, conn *websocket.Conn)

func TestClient_ConnectRejected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		key    string
		answer string
		want   relayconnection.Reason
	}{
		{name: "鍵が違えば 401 で unauthorized", key: "wrong", want: relayconnection.ReasonUnauthorized},
		{
			name:   "rejected の UNAUTHORIZED は unauthorized",
			key:    testKey,
			answer: `{"type":"rejected","code":"UNAUTHORIZED"}`,
			want:   relayconnection.ReasonUnauthorized,
		},
		{
			name:   "rejected の VERSION_MISMATCH は version_mismatch",
			key:    testKey,
			answer: `{"type":"rejected","code":"VERSION_MISMATCH"}`,
			want:   relayconnection.ReasonVersionMismatch,
		},
		{name: "知らない答えは failed", key: testKey, answer: `{"type":"op"}`, want: relayconnection.ReasonFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			received := make(chan string, 1)
			cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
				send(ctx, conn, tt.answer)
			}, received)

			wrongKey := relaycredential.Reconstruct(cred.RelayURL(), testPCID, tt.key)

			_, err := newTestClient().Connect(t.Context(), wrongKey)

			ce, ok := errors.AsType[*relayconnection.ConnectError](err)
			if !ok || ce.Reason != tt.want {
				t.Errorf("err = %v, want ConnectError %s", err, tt.want)
			}
		})
	}
}

func TestClient_ConnectUnreachable(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	_, err := newTestClient().Connect(t.Context(), relaycredential.Reconstruct(srv.URL, testPCID, testKey))

	ce, ok := errors.AsType[*relayconnection.ConnectError](err)
	if !ok || ce.Reason != relayconnection.ReasonFailed {
		t.Errorf("err = %v, want ConnectError failed", err)
	}
}

func TestClient_Connected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// 差し替えの取り次ぎ役が hello の後にすること
		behave func(received chan<- string) relayBehavior
		// 止めるまで待つか（true なら ctx を止める）
		cancel bool
		want   relayconnection.Reason
	}{
		{
			name: "1012 で閉じられたら replaced",
			behave: func(chan<- string) relayBehavior {
				return func(ctx context.Context, conn *websocket.Conn) {
					send(ctx, conn, `{"type":"hello_ok","devices":[]}`)

					_ = conn.Close(websocket.StatusServiceRestart, "replaced")
				}
			},
			want: relayconnection.ReasonReplaced,
		},
		{
			name:   "pong が来なければ、相手を待たずに閉じて failed",
			behave: func(received chan<- string) relayBehavior { return helloOK(false, received) },
			want:   relayconnection.ReasonFailed,
		},
		{
			name:   "pong が来る間は保ち、止めたら理由なしで終わる",
			behave: func(received chan<- string) relayBehavior { return helloOK(true, received) },
			cancel: true,
			want:   relayconnection.ReasonNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
			defer cancel()

			received := make(chan string, 16)
			cred := fakeRelay(t, tt.behave(received), received)

			ended, err := newTestClient().Connect(ctx, cred)
			if err != nil {
				t.Fatalf("Connect: %v", err)
			}

			checkHello(t, <-received)

			if tt.cancel {
				// ping を2回送って pong を受けてから止める
				checkPing(t, <-received)
				checkPing(t, <-received)
				cancel()
			}

			select {
			case got := <-ended:
				if got != tt.want {
					t.Errorf("ended = %q, want %q", got, tt.want)
				}

			case <-time.After(testDeadline):
				t.Fatal("接続が終わらない")
			}
		})
	}
}

// checkHello は、最初の1通が設計書の hello の形かを確かめる。
func checkHello(t *testing.T, raw string) {
	t.Helper()

	var got hello
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("hello: %v", err)
	}

	if got != (hello{Type: "hello", PCID: testPCID, ProtocolVersion: 1}) {
		t.Errorf("hello = %+v", got)
	}
}

// checkPing は、ping が空白のない文字列かを確かめる（取り次ぎ役の自動の応答は、ぴったり同じ文字列にだけ答える）。
func checkPing(t *testing.T, raw string) {
	t.Helper()

	if raw != `{"type":"ping"}` {
		t.Errorf("ping = %q", raw)
	}
}

// fakeRelay は、/pc/connect で鍵を確かめ、hello を読んでから behave を行う差し替えの取り次ぎ役を立てる。
// 受けた hello と、受けた1通を received に送る。
func fakeRelay(t *testing.T, behave relayBehavior, received chan<- string) *relaycredential.Credential {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != connectPath || r.Header.Get("Authorization") != "Bearer "+testKey {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}

		//nolint:errcheck // 差し替えの片付け。閉じられなくてもテストの結果は変わらない
		defer conn.CloseNow()

		_, raw, err := conn.Read(r.Context())
		if err != nil {
			return
		}

		received <- string(raw)

		behave(r.Context(), conn)
	}))
	t.Cleanup(srv.Close)

	return relaycredential.Reconstruct(srv.URL, testPCID, testKey)
}

func send(ctx context.Context, conn *websocket.Conn, text string) {
	//nolint:errcheck // 差し替えの送信。届かなければ、テストの側が待ちきれずに落ちる
	conn.Write(ctx, websocket.MessageText, []byte(text))
}

// helloOK は hello_ok を返し、受けた1通を received に送り続ける。answerPing なら ping に pong を返す。
func helloOK(answerPing bool, received chan<- string) relayBehavior {
	return func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)

		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}

			received <- string(raw)

			if answerPing {
				send(ctx, conn, `{"type":"pong"}`)
			}
		}
	}
}

func newTestClient() *Client {
	return newTestClientWith(&recordDevices{calls: make(chan string, 16)})
}

// newTestClientWith は、スマホの記録を devices に差し替えた Client を作る。
func newTestClientWith(devices deviceRecorder) *Client {
	c := NewClient(&http.Client{}, devices, Ops{})
	c.handshakeTimeout = testDeadline
	c.pingInterval = testWait
	c.pongTimeout = testWait

	return c
}
