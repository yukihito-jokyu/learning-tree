package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pairingcode"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// otherID は、送った issue_code と違う id。
	otherID = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	// stalledMessageBytes は、読まない相手に送ると送り終わらない大きさ（OS の受け口の大きさを超える 64MiB）。
	stalledMessageBytes = 64 << 20
)

func TestClient_IssueCode(t *testing.T) {
	t.Parallel()

	got, err := issueCodeOnce(t, func(id string) string {
		return fmt.Sprintf(`{"type":"issue_code_result","id":%q,"code":"048291","expires_at":1800000600000}`, id)
	})
	if err != nil {
		t.Fatalf("IssueCode: %v", err)
	}

	if got.Code() != "048291" || got.ExpiresAt().UnixMilli() != 1_800_000_600_000 {
		t.Errorf("got (%s, %d), want (048291, 1800000600000)", got.Code(), got.ExpiresAt().UnixMilli())
	}
}

func TestClient_IssueCodeFailed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		answer func(id string) string
		// wantErr が nil なら、決まったエラーでなく、知らない答えとして失敗すること
		wantErr error
	}{
		{
			name: "code が DEVICE_LIMIT なら ErrDeviceLimit",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"issue_code_result","id":%q,"code":"DEVICE_LIMIT"}`, id)
			},
			wantErr: usecase.ErrDeviceLimit,
		},
		{
			name: "code が INVALID_INPUT なら、待たずに ErrRelayInvalidInput",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"issue_code_result","id":%q,"code":"INVALID_INPUT"}`, id)
			},
			wantErr: usecase.ErrRelayInvalidInput,
		},
		{
			name:    "答えが来なければ、待つ上限で ErrRelayNoAnswer",
			answer:  func(string) string { return `{"type":"pong"}` },
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name: "違う id の答えは捨て、待つ上限で ErrRelayNoAnswer",
			answer: func(string) string {
				return fmt.Sprintf(`{"type":"issue_code_result","id":%q,"code":"048291","expires_at":1}`, otherID)
			},
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name:    "待つ間に接続が終わったら ErrRelayNoAnswer",
			answer:  func(string) string { return "" },
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name: "コードが6けたの数字でなければ失敗する",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"issue_code_result","id":%q,"code":"12345","expires_at":1800000600000}`, id)
			},
		},
		{
			name: "期限が無ければ失敗する",
			answer: func(id string) string {
				return fmt.Sprintf(`{"type":"issue_code_result","id":%q,"code":"048291"}`, id)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := issueCodeOnce(t, tt.answer)

			known := errors.Is(err, usecase.ErrRelayNoAnswer) || errors.Is(err, usecase.ErrDeviceLimit) ||
				errors.Is(err, usecase.ErrRelayInvalidInput)
			if tt.wantErr == nil && (err == nil || known) {
				t.Errorf("err = %v, want an unexpected answer error", err)
			}

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestClient_IssueCodeOffline(t *testing.T) {
	t.Parallel()

	t.Run("つないでいなければ、送らずに ErrRelayOffline", func(t *testing.T) {
		t.Parallel()

		if _, err := newTestClient().IssueCode(t.Context()); !errors.Is(err, usecase.ErrRelayOffline) {
			t.Errorf("err = %v, want ErrRelayOffline", err)
		}
	})

	t.Run("接続が終わった後は ErrRelayOffline", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
		defer cancel()

		received := make(chan string, 16)
		cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
			send(ctx, conn, `{"type":"hello_ok","devices":[]}`)

			_ = conn.Close(websocket.StatusServiceRestart, "replaced")
		}, received)

		c := newTestClient()

		ended, err := c.Connect(ctx, cred)
		if err != nil {
			t.Fatalf("Connect: %v", err)
		}

		select {
		case <-ended:
		case <-time.After(testDeadline):
			t.Fatal("接続が終わらない")
		}

		if _, err := c.IssueCode(ctx); !errors.Is(err, usecase.ErrRelayOffline) {
			t.Errorf("err = %v, want ErrRelayOffline", err)
		}
	})
}

func TestClient_IssueCodeWriteStalled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	// 取り次ぎ役は hello_ok の後に何も読まないので、大きな1通を送り始めると、その送りが終わらず、次の送りも待たされる
	cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)
		<-ctx.Done()
	}, make(chan string, 16))

	c := newTestClient()
	c.pingInterval = testDeadline
	c.answerTimeout = testWait

	if _, err := c.Connect(ctx, cred); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	s := c.current()
	if s == nil {
		t.Fatal("つながっていない")
	}

	// 大きな1通の送りは、テストの終わりに ctx が終わって失敗する。その結果は見ない
	stalled := make(chan error, 1)

	go func() { stalled <- s.conn.Write(ctx, websocket.MessageBinary, make([]byte, stalledMessageBytes)) }()

	waitWriteLocked(ctx, t, s.conn)

	start := time.Now()

	_, err := c.IssueCode(ctx)
	if !errors.Is(err, usecase.ErrRelayNoAnswer) {
		t.Errorf("err = %v, want ErrRelayNoAnswer", err)
	}

	// 送る間も待つ上限に入るので、送れないまま待つ上限を大きく超えない
	if elapsed := time.Since(start); elapsed > testDeadline/2 {
		t.Errorf("elapsed = %v, want about %v", elapsed, testWait)
	}
}

// waitWriteLocked は、大きな1通の送りが書き込みの錠を握り、ほかの送りが待たされるようになるまで待つ。
// 短い期限で小さな1通を送り、錠が取れずに期限が切れるまで繰り返す。錠を待つ間の期限切れでは接続は閉じない。
func waitWriteLocked(ctx context.Context, t *testing.T, conn *websocket.Conn) {
	t.Helper()

	for ctx.Err() == nil {
		probe, cancel := context.WithTimeout(ctx, testWait)
		err := conn.Write(probe, websocket.MessageText, []byte(`{"type":"probe"}`))

		cancel()

		if errors.Is(err, context.DeadlineExceeded) {
			return
		}

		if err != nil {
			t.Fatalf("probe write: %v", err)
		}
	}

	t.Fatal("大きな1通の送りが錠を握らない")
}

// issueCodeOnce は、issue_code に answer(id) を返す差し替えの取り次ぎ役につなぎ、IssueCode を1回呼んだ結果を返す。
// 送った issue_code が設計書の形かも確かめる。
func issueCodeOnce(t *testing.T, answer func(id string) string) (*pairingcode.PairingCode, error) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	received := make(chan string, 16)
	cred := fakeRelay(t, answerIssueCode(answer, received), received)

	c := newTestClient()
	// ping は待つ上限より遅くし、待つ間に ping の失敗で切れないようにする
	c.pingInterval = testDeadline
	c.answerTimeout = testWait

	if _, err := c.Connect(ctx, cred); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	checkHello(t, <-received)

	got, err := c.IssueCode(ctx)

	checkIssueCode(t, <-received)

	if err != nil {
		return nil, err
	}

	return got, nil
}

// answerIssueCode は hello_ok を返し、issue_code を受けたら answer(id) を返す差し替えの取り次ぎ役。answer が空なら閉じる。
// 受けた issue_code を received に送る。ほかの1通には pong を返す。
func answerIssueCode(answer func(id string) string, received chan<- string) relayBehavior {
	return func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)

		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}

			var m issueCode
			if json.Unmarshal(raw, &m) != nil || m.Type != typeIssueCode {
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

// checkIssueCode は、送った1通が設計書の issue_code の形（type と UUID の id だけ）かを確かめる。
func checkIssueCode(t *testing.T, raw string) {
	t.Helper()

	var got map[string]any
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("issue_code: %v", err)
	}

	id, _ := got["id"].(string)
	if _, err := uuid.Parse(id); err != nil || got["type"] != typeIssueCode || len(got) != 2 {
		t.Errorf("issue_code = %s", raw)
	}
}
