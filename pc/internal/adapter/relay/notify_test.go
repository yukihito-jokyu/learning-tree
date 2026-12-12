package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_Notify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// answer は notify の id から返す1通。空なら閉じる
		answer  func(id string) string
		want    pendingnotification.Outcome
		wantErr error
	}{
		{
			name: "同じ id の notify_result の sent を返す",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"notify_result","id":%q,"outcome":"sent"}`, id)
			},
			want: pendingnotification.OutcomeSent,
		},
		{
			name: "skipped は理由を読まずに返す",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"notify_result","id":%q,"outcome":"skipped","reason":"revoked"}`, id)
			},
			want: pendingnotification.OutcomeSkipped,
		},
		{
			name: "failed は状態値を読まずに返す",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"notify_result","id":%q,"outcome":"failed","status":null}`, id)
			},
			want: pendingnotification.OutcomeFailed,
		},
		{
			name: "知らない outcome は ErrInvalidOutcome",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"notify_result","id":%q,"outcome":"queued"}`, id)
			},
			wantErr: pendingnotification.ErrInvalidOutcome,
		},
		{
			name:    "答えない（notify を知らない前の版の取り次ぎ役）なら、待つ上限で ErrRelayNoAnswer",
			answer:  func(string) string { return `{"type":"pong"}` },
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name: "違う id の答えは捨て、待つ上限で ErrRelayNoAnswer",
			answer: func(string) string {
				return fmt.Sprintf(`{"type":"notify_result","id":%q,"outcome":"sent"}`, otherID)
			},
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name:    "待つ間に接続が終わったら ErrRelayNoAnswer",
			answer:  func(string) string { return "" },
			wantErr: usecase.ErrRelayNoAnswer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
			defer cancel()

			received := make(chan string, 16)
			cred := fakeRelay(t, answerNotify(tt.answer, received), received)

			c := newTestClient()
			c.pingInterval = testDeadline
			c.answerTimeout = testWait

			if _, err := c.Connect(ctx, cred); err != nil {
				t.Fatalf("Connect: %v", err)
			}

			checkHello(t, <-received)

			n := testNotification(t)

			got, err := c.Notify(ctx, n)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("Notify() = %q, want %q", got, tt.want)
			}

			checkNotify(t, <-received, n)
		})
	}
}

func TestClient_NotifyOffline(t *testing.T) {
	t.Parallel()

	_, err := newTestClient().Notify(t.Context(), testNotification(t))
	if !errors.Is(err, usecase.ErrRelayOffline) {
		t.Errorf("err = %v, want ErrRelayOffline", err)
	}
}

// testNotification は、スマホから頼んだ依頼が完了した知らせを作る。
func testNotification(t *testing.T) *pendingnotification.PendingNotification {
	t.Helper()

	n, err := pendingnotification.New(
		request.NewID(), device.ID(revokeDeviceID), request.StateDone, "行列の固有値", time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

// answerNotify は hello_ok を返し、notify を受けたら answer(id) を返す差し替えの取り次ぎ役。answer が空なら閉じる。
// 受けた notify を received に送る。ほかの1通には pong を返す。
func answerNotify(answer func(id string) string, received chan<- string) relayBehavior {
	return func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)

		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}

			var m notify
			if json.Unmarshal(raw, &m) != nil || m.Type != typeNotify {
				send(ctx, conn, `{"type":"pong"}`)

				continue
			}

			received <- string(raw)

			text := answer(m.ID)
			if text == "" {
				_ = conn.Close(websocket.StatusNormalClosure, "closed")

				return
			}

			send(ctx, conn, text)
		}
	}
}

// checkNotify は、送った1通が設計書の notify の形（type・id・device_id・kind・title・request_id だけ）で、id が知らせの ID かを
// 確かめる。
func checkNotify(t *testing.T, raw string, n *pendingnotification.PendingNotification) {
	t.Helper()

	var got map[string]string
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("notify: %v", err)
	}

	want := map[string]string{
		"type": "notify", "id": n.ID().String(), "device_id": n.DeviceID().String(), "kind": "done",
		"title": "行列の固有値", "request_id": n.RequestID().String(),
	}
	if !maps.Equal(got, want) {
		t.Errorf("notify = %v, want %v", got, want)
	}
}
