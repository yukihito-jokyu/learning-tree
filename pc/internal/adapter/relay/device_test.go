package relay

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// recordDevices は、スマホの記録への呼出しを「sync <device_id>:<name>:<state> …」と「pair <device_id>:<name>」の形で、
// 呼ばれた順に calls へ送る。送り直し（Resend）は読みと並んで走るので、順の決まる calls に混ぜず、resend が nil でなければ
// resend を呼ぶ。
type recordDevices struct {
	calls  chan string
	resend func(ctx context.Context, in usecase.SyncDevicesInput)
}

func (r *recordDevices) Resend(ctx context.Context, in usecase.SyncDevicesInput) {
	if r.resend != nil {
		r.resend(ctx, in)
	}
}

func (r *recordDevices) Pair(_ context.Context, in usecase.PairDeviceInput) {
	r.calls <- fmt.Sprintf("pair %s:%s", in.DeviceID, in.Name)
}

func (r *recordDevices) Sync(_ context.Context, in usecase.SyncDevicesInput) {
	var call strings.Builder
	call.WriteString("sync")

	for _, d := range in.Devices {
		fmt.Fprintf(&call, " %s:%s:%s", d.DeviceID, d.Name, d.State)
	}

	r.calls <- call.String()
}

// hello_ok の devices を記録に渡してから、後から来た paired を記録に渡すことを確かめる。
func TestClient_Devices(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		helloOK string
		after   []string
		want    []string
	}{
		{
			name: "hello_ok の一覧をそのまま渡し、paired を受けたらつないだスマホを渡す",
			helloOK: `{"type":"hello_ok","devices":[` +
				`{"device_id":"d1","name":"Pixel 8","state":"paired"},` +
				`{"device_id":"d2","name":"iPad","state":"revoked"}]}`,
			after: []string{`{"type":"paired","device_id":"d3","name":"iPhone","paired_at":1800000000000}`},
			want:  []string{"sync d1:Pixel 8:paired d2:iPad:revoked", "pair d3:iPhone"},
		},
		{
			name:    "空の一覧も渡す",
			helloOK: `{"type":"hello_ok","devices":[]}`,
			want:    []string{"sync"},
		},
		{
			name:    "devices の無い hello_ok は空の一覧として渡す",
			helloOK: `{"type":"hello_ok"}`,
			want:    []string{"sync"},
		},
		{
			name:    "形の違う1通は捨て、続く paired は渡す",
			helloOK: `{"type":"hello_ok","devices":[]}`,
			after:   []string{`{"type":"paired"`, `{"type":"paired","device_id":"d1","name":"Pixel"}`},
			want:    []string{"sync", "pair d1:Pixel"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
			defer cancel()

			received := make(chan string, 16)
			cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
				send(ctx, conn, tt.helloOK)

				for _, text := range tt.after {
					send(ctx, conn, text)
				}

				answerPings(ctx, conn)
			}, received)

			devices := &recordDevices{calls: make(chan string, 16)}
			c := newTestClientWith(devices)

			if _, err := c.Connect(ctx, cred); err != nil {
				t.Fatalf("Connect: %v", err)
			}

			checkCalls(t, devices.calls, tt.want)
		})
	}
}

// checkCalls は、calls に want の呼出しが順に来て、その後に余分な呼出しが来ないことを確かめる。
func checkCalls(t *testing.T, calls <-chan string, want []string) {
	t.Helper()

	for i, w := range want {
		select {
		case got := <-calls:
			if got != w {
				t.Errorf("%d 番目の呼出し = %q, want %q", i+1, got, w)
			}

		case <-time.After(testDeadline):
			t.Fatalf("%d 番目の呼出しが来ない（want %q）", i+1, w)
		}
	}

	select {
	case got := <-calls:
		t.Errorf("余分な呼出し %q", got)
	case <-time.After(testWait):
	}
}

// answerPings は、接続が終わるまで読み、ping に pong を返す。
func answerPings(ctx context.Context, conn *websocket.Conn) {
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			return
		}

		send(ctx, conn, `{"type":"pong"}`)
	}
}
