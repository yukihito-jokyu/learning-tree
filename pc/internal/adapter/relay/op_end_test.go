package relay

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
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
	cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)
		send(ctx, conn, opMessageText("list_projects", `{}`))

		select {
		case <-auth.started:
		case <-ctx.Done():
			return
		}

		// 操作が止まっている間に、取り次ぎ役が接続を閉じる
		// 閉じられなくても、PC の側は読みの誤りで接続の終わりを知る
		_ = conn.Close(websocket.StatusGoingAway, "bye")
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
}

// holdingDevices は、paired を記録する途中で止まる、スマホの記録の差し替え。Pair を始めたら started を閉じ、ctx が止まってから
// opHoldDelay の後に returned を立てて戻る（読みの goroutine が記録の途中にいる間に接続が終わる形を作る）。
type holdingDevices struct {
	started  chan struct{}
	returned *atomic.Bool
}

func (d holdingDevices) Pair(ctx context.Context, _ usecase.PairDeviceInput) {
	close(d.started)
	<-ctx.Done()
	time.Sleep(opHoldDelay)
	d.returned.Store(true)
}

func (holdingDevices) Sync(context.Context, usecase.SyncDevicesInput)   {}
func (holdingDevices) Resend(context.Context, usecase.SyncDevicesInput) {}

// keep が読みの終わり以外（ctx が止まった）で戻っても、読みの goroutine が戻るのを待ってから ended を送ることを確かめる。
// 待たないと、ended の後に読みが op を受けて s.work.Go を呼び、s.work.Wait と並びうる。
func TestClient_ReadEndsBeforeEnded(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	devices := holdingDevices{started: make(chan struct{}), returned: &atomic.Bool{}}
	cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)
		send(ctx, conn, `{"type":"paired","device_id":"`+testOpDeviceID+`","name":"Pixel"}`)
		<-ctx.Done()
	}, make(chan string, 16))

	c := NewClient(nil, devices, Ops{})
	c.handshakeTimeout = testDeadline
	c.pingInterval = testDeadline
	c.pongTimeout = testDeadline

	connCtx, stop := context.WithCancel(ctx)
	defer stop()

	ended, err := c.Connect(connCtx, cred)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}

	select {
	case <-devices.started:
	case <-ctx.Done():
		t.Fatal("paired を記録し始めない")
	}

	// 読みが記録の途中にいる間に止める。keep は ctx.Done で戻る
	stop()

	select {
	case <-ended:
	case <-ctx.Done():
		t.Fatal("ended が来ない")
	}

	if !devices.returned.Load() {
		t.Error("読みが戻る前に ended が来た")
	}
}

// stoppedCtx は、Err だけが止まったことを返し、Done は閉じない ctx。止まった ctx を serveOp が見て答えを送らないことを、
// 書き込みが ctx で失敗するかどうかに頼らずに確かめるために使う。
type stoppedCtx struct {
	context.Context //nolint:containedctx // 試験の差し替えで、Err だけを変えた ctx を作るため
}

func (stoppedCtx) Err() error { return context.Canceled }

// ctx が止まった操作は op_result を送らず、止まっていなければ送ることを確かめる（同じ接続で、送ったものが届くことも見る）。
func TestClient_ServeOpStopped(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	answers := make(chan string, 4)
	cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)

		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}

			if string(raw) != pingText {
				answers <- string(raw)
			}
		}
	}, make(chan string, 16))

	c := NewClient(
		nil,
		&recordDevices{calls: make(chan string, 16)},
		Ops{Devices: fakeDeviceAuthorizer{err: device.ErrRevoked}},
	)
	c.handshakeTimeout = testDeadline
	c.pingInterval = testDeadline
	c.pongTimeout = testDeadline

	if _, err := c.Connect(ctx, cred); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	s := c.current()
	if s == nil {
		t.Fatal("つながっていない")
	}

	raw := []byte(opMessageText("list_projects", `{}`))
	c.serveOp(stoppedCtx{ctx}, s, raw)
	c.serveOp(ctx, s, raw)

	select {
	case got := <-answers:
		checkJSON(t, got, `{"type":"op_result","id":"`+testOpID+`","outcome":"unauthorized"}`)
	case <-ctx.Done():
		t.Fatal("止まっていない操作の答えが来ない")
	}

	select {
	case got := <-answers:
		t.Errorf("止めた操作の答えを送った: %s", got)
	case <-time.After(opHoldDelay):
	}
}
