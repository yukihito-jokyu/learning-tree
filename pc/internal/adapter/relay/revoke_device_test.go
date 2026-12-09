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

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const revokeDeviceID = "11111111-1111-4111-8111-111111111111"

func TestClient_RevokeDevice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// answer は revoke_device の id と device_id から返す1通。空なら閉じる
		answer  func(id, deviceID string) string
		wantErr error
	}{
		{
			name: "同じ id の device_revoked を受けたら外せた",
			answer: func(id, deviceID string) string {
				return fmt.Sprintf(`{"type":"device_revoked","id":%q,"device_id":%q}`, id, deviceID)
			},
		},
		{
			name:    "答えが来なければ、待つ上限で ErrRelayNoAnswer",
			answer:  func(string, string) string { return `{"type":"pong"}` },
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name: "違う id の答えは捨て、待つ上限で ErrRelayNoAnswer",
			answer: func(_, deviceID string) string {
				return fmt.Sprintf(`{"type":"device_revoked","id":%q,"device_id":%q}`, otherID, deviceID)
			},
			wantErr: usecase.ErrRelayNoAnswer,
		},
		{
			name:    "待つ間に接続が終わったら ErrRelayNoAnswer",
			answer:  func(string, string) string { return "" },
			wantErr: usecase.ErrRelayNoAnswer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
			defer cancel()

			received := make(chan string, 16)
			cred := fakeRelay(t, answerRevokeDevice(`{"type":"hello_ok","devices":[]}`, tt.answer, received), received)

			c := newTestClient()
			c.pingInterval = testDeadline
			c.answerTimeout = testWait

			if _, err := c.Connect(ctx, cred); err != nil {
				t.Fatalf("Connect: %v", err)
			}

			checkHello(t, <-received)

			err := c.RevokeDevice(ctx, revokeDeviceID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}

			checkRevokeDevice(t, <-received, revokeDeviceID)
		})
	}
}

func TestClient_RevokeDeviceOffline(t *testing.T) {
	t.Parallel()

	if err := newTestClient().RevokeDevice(t.Context(), revokeDeviceID); !errors.Is(err, usecase.ErrRelayOffline) {
		t.Errorf("err = %v, want ErrRelayOffline", err)
	}
}

// hello_ok の一覧を記録した後に、読みを止めずに送り直しを呼ぶことを確かめる。送り直しの中で revoke_device を送り、
// その答えを受けられれば、読みと並んで走っている。
func TestClient_Resend(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	helloOK := fmt.Sprintf(
		`{"type":"hello_ok","devices":[{"device_id":%q,"name":"Pixel","state":"paired"}]}`,
		revokeDeviceID,
	)
	received := make(chan string, 16)
	cred := fakeRelay(t, answerRevokeDevice(helloOK, func(id, deviceID string) string {
		return fmt.Sprintf(`{"type":"device_revoked","id":%q,"device_id":%q}`, id, deviceID)
	}, received), received)

	resent := make(chan error, 1)
	devices := &recordDevices{calls: make(chan string, 16)}
	c := newTestClientWith(devices)
	c.pingInterval = testDeadline
	devices.resend = func(ctx context.Context, in usecase.SyncDevicesInput) {
		if len(in.Devices) != 1 || in.Devices[0].DeviceID != revokeDeviceID {
			resent <- fmt.Errorf("devices = %+v", in.Devices)

			return
		}

		resent <- c.RevokeDevice(ctx, revokeDeviceID)
	}

	if _, err := c.Connect(ctx, cred); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	checkCalls(t, devices.calls, []string{"sync " + revokeDeviceID + ":Pixel:paired"})

	select {
	case err := <-resent:
		if err != nil {
			t.Errorf("送り直し: %v", err)
		}

	case <-time.After(testDeadline):
		t.Fatal("送り直しが呼ばれない")
	}
}

// 接続が終わったら送り直しの ctx を止め、送り直しが戻るのを待ってから終わりの理由を送ることを確かめる。
// 取り次ぎ役は revoke_device を受けると接続を閉じる。送り直しはその後 ctx が止まるまで戻らないので、ctx を止めずに
// 理由を送ると、送り直しが戻る前に理由が届く。Connect に渡した ctx は止めない。
func TestClient_ResendStopsWithConnection(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	received := make(chan string, 16)
	cred := fakeRelay(t, answerRevokeDevice(`{"type":"hello_ok","devices":[]}`, func(string, string) string {
		return ""
	}, received), received)

	started := make(chan struct{})
	returned := make(chan struct{})
	devices := &recordDevices{calls: make(chan string, 16)}
	c := newTestClientWith(devices)
	c.pingInterval = testDeadline
	devices.resend = func(ctx context.Context, _ usecase.SyncDevicesInput) {
		close(started)

		if err := c.RevokeDevice(ctx, revokeDeviceID); err == nil {
			t.Error("閉じた接続で RevokeDevice が成功した")
		}

		<-ctx.Done()
		time.Sleep(50 * time.Millisecond)
		close(returned)
	}

	ended, err := c.Connect(ctx, cred)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}

	<-started

	select {
	case <-ended:
		select {
		case <-returned:
		default:
			t.Error("送り直しが戻る前に終わりの理由が届いた")
		}

	case <-time.After(testDeadline):
		t.Fatal("接続が終わらない（送り直しの ctx が止まらない）")
	}
}

// answerRevokeDevice は helloOK を返し、revoke_device を受けたら answer(id, device_id) を返す差し替えの取り次ぎ役。
// answer が空なら閉じる。受けた revoke_device を received に送る。ほかの1通には pong を返す。
func answerRevokeDevice(
	helloOK string,
	answer func(id, deviceID string) string,
	received chan<- string,
) relayBehavior {
	return func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, helloOK)

		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}

			var m revokeDevice
			if json.Unmarshal(raw, &m) != nil || m.Type != typeRevokeDevice {
				send(ctx, conn, `{"type":"pong"}`)

				continue
			}

			received <- string(raw)

			text := answer(m.ID, m.DeviceID)
			if text == "" {
				_ = conn.Close(websocket.StatusNormalClosure, "closed")

				return
			}

			send(ctx, conn, text)
		}
	}
}

// checkRevokeDevice は、送った1通が設計書の revoke_device の形（type・UUID の id・device_id だけ）かを確かめる。
func checkRevokeDevice(t *testing.T, raw, deviceID string) {
	t.Helper()

	var got map[string]any
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("revoke_device: %v", err)
	}

	id, _ := got["id"].(string)
	if _, err := uuid.Parse(id); err != nil || got["type"] != typeRevokeDevice || got["device_id"] != deviceID ||
		len(got) != 3 {
		t.Errorf("revoke_device = %s", raw)
	}
}
