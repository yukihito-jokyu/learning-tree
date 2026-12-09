package relay

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// opHoldDelay は、止められた操作が戻るまでにかける時間。待たずに ended を送ると、この間に ended が届く。
const opHoldDelay = 100 * time.Millisecond

// holdingAuthorizer は、ctx が止まるまで操作を止めておく、スマホの鍵（PC）の確かめの差し替え。
// 始めたら started を閉じ、ctx が止まってから opHoldDelay の後に returned を立てて戻る。
type holdingAuthorizer struct {
	started  chan struct{}
	returned *atomic.Bool
}

func (a holdingAuthorizer) Authorize(ctx context.Context, _ usecase.AuthorizeDeviceInput) error {
	close(a.started)
	<-ctx.Done()
	time.Sleep(opHoldDelay)
	a.returned.Store(true)

	return fmt.Errorf("authorize: %w", ctx.Err())
}

// 接続が終わったら、その接続で受けた操作の ctx を止め、操作が戻るのを待ってから理由を送ることを確かめる。
// 次の接続やアプリの終わりの後に、前の接続の操作が残らないため。
func TestClient_OpEndsBeforeEnded(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	auth := holdingAuthorizer{started: make(chan struct{}), returned: &atomic.Bool{}}
	answers := make(chan string, 4)
	cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)
		send(ctx, conn, opMessageText("list_projects", `{}`))

		select {
		case <-auth.started:
		case <-ctx.Done():
			return
		}

		// 操作が止まっている間に、取り次ぎ役が接続を閉じる
		if err := conn.Close(websocket.StatusGoingAway, "bye"); err != nil {
			answers <- "close: " + err.Error()
		}
	}, make(chan string, 16))

	c := NewClient(nil, &recordDevices{calls: make(chan string, 16)}, Ops{Devices: auth})
	c.handshakeTimeout = testDeadline
	c.pingInterval = testDeadline
	c.pongTimeout = testDeadline

	ended, err := c.Connect(ctx, cred)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}

	select {
	case <-ended:
	case <-ctx.Done():
		t.Fatal("ended が来ない")
	}

	if !auth.returned.Load() {
		t.Error("操作が戻る前に ended が来た")
	}

	select {
	case got := <-answers:
		t.Errorf("止めた操作の答えを送った: %s", got)
	default:
	}
}
