// Package relay は、取り次ぎ役（Cloudflare Workers と Durable Objects）との常時の接続を、coder/websocket で保つ
// （設計書の「取り次ぎ役との常時の接続（PC）」）。
package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	connectPath = "/pc/connect"
	// protocolVersion は取り決めの版（設計書の hello の protocol_version。1固定）。
	protocolVersion = 1
	// maxMessageBytes は、受ける1通の上限（設計書の最大サイズ。この設計では1通を1MiB以下にする）。
	maxMessageBytes = 1 << 20

	// handshakeTimeout は、つなぐときと hello_ok を待つときの上限（#11 の試しから決めた）。
	handshakeTimeout = 10 * time.Second
	// pingInterval は ping を送る間隔、pongTimeout は ping の後に pong を待つ上限（設計書）。
	pingInterval = 30 * time.Second
	pongTimeout  = 10 * time.Second
	// answerTimeout は、issue_code などの1通を送ってから、同じ id の答えを待つ上限。設計書の「つなぎ込みのコードを作る」に
	// 値が無いので、「スマホの操作を取り次ぐ」の op_result を待つ上限（15秒）にそろえる（人が決めた（2026-12-09、PR #251 の質問で答えた））。
	answerTimeout = 15 * time.Second

	// pingText は取り次ぎ役への ping。取り次ぎ役は文字列がぴったり同じときだけ、Durable Object を起こさずに pong を返すので、
	// 空白なしで送る。
	pingText = `{"type":"ping"}`
)

// 取り次ぎ役からの1通の type（設計書）。
const (
	typeHello    = "hello"
	typeHelloOK  = "hello_ok"
	typeRejected = "rejected"
	typePong     = "pong"
	// typeIssueCodeResult は issue_code への答え（設計書の「取り次ぎ役との常時の接続（PC）」の許可状態と権利と副作用）。
	typeIssueCodeResult = "issue_code_result"
	// typePaired は、取り次ぎ役がスマホをつないだ知らせ（同じ表の paired。device_id・name・paired_at）。
	typePaired = "paired"
)

// rejected の code（設計書）。
const (
	codeUnauthorized    = "UNAUTHORIZED"
	codeVersionMismatch = "VERSION_MISMATCH"
)

var errUnexpectedMessage = errors.New("relay: unexpected message")

var (
	_ usecase.RelayClient       = (*Client)(nil)
	_ usecase.PairingCodeClient = (*Client)(nil)
	_ usecase.DeviceRelayClient = (*Client)(nil)
)

// deviceRecorder は、取り次ぎ役が知らせたスマホを PC の記録に加え、外したことを取り次ぎ役へ送り直す usecase。
// 記録できなかったときは usecase が学習者へ知らせる。
type deviceRecorder interface {
	Pair(ctx context.Context, in usecase.PairDeviceInput)
	Sync(ctx context.Context, in usecase.SyncDevicesInput)
	Resend(ctx context.Context, in usecase.SyncDevicesInput)
}

// Client は、取り次ぎ役との常時の接続。つないでいる間は、その接続（live）で1通を送って答えを待てる。
type Client struct {
	httpClient *http.Client
	devices    deviceRecorder
	// ops は、取り次ぎ役が渡すスマホの操作に答える usecase
	ops Ops
	// 待つ長さ。テストが短くするために差し替える
	handshakeTimeout time.Duration
	pingInterval     time.Duration
	pongTimeout      time.Duration
	answerTimeout    time.Duration

	mu sync.Mutex
	// live は、hello_ok を受けてから終わるまでの今の接続。つないでいなければ nil
	live *session
}

// session は、hello_ok を受けた1つの接続と、答えを待っている1通。
type session struct {
	conn *websocket.Conn

	mu sync.Mutex
	// pending は、答えを待つ1通の id ごとの受け口。接続が終わったら全て閉じ、ended を true にする
	pending map[string]chan message
	ended   bool

	// work は、この接続で動いている外したことの送り直しとスマホの操作（serveOp）。接続が終わったら、その ctx を止めて
	// 全て戻るのを待つ
	work sync.WaitGroup
}

// hello は、つないだ後に最初に送る1通（設計書の要求の項目）。
type hello struct {
	Type            string `json:"type"`
	PCID            string `json:"pc_id"`
	ProtocolVersion int    `json:"protocol_version"`
}

// message は、取り次ぎ役からの1通のうち、ここで読む項目。ID は答えの対応付けの UUID、ExpiresAt は issue_code_result の期限
// （台数の上限のときは無い）。Outcome は notify_result の答え（sent・skipped・failed）。Devices は hello_ok の、
// 取り次ぎ役が知っているスマホの一覧。DeviceID と Name は paired の
// つないだスマホ（paired_at は取り次ぎ役の時計なので読まず、PC は中核の時計でつないだ時刻を取る。設計書の devices.paired_at）。
type message struct {
	Type      string        `json:"type"`
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	ExpiresAt *int64        `json:"expires_at"`
	Devices   []knownDevice `json:"devices"`
	DeviceID  string        `json:"device_id"`
	Name      string        `json:"name"`
	Outcome   string        `json:"outcome"`
}

// knownDevice は、hello_ok の devices の1台（設計書の {device_id, name, state}）。
type knownDevice struct {
	DeviceID string `json:"device_id"`
	Name     string `json:"name"`
	State    string `json:"state"`
}

// NewClient は Client を作る。httpClient は WebSocket にするまでの HTTP に使う。devices は、hello_ok の一覧と paired で
// 届いたスマホを PC の記録に加える。ops は、取り次ぎ役が渡すスマホの操作に答える。
func NewClient(httpClient *http.Client, devices deviceRecorder, ops Ops) *Client {
	return &Client{
		httpClient:       httpClient,
		devices:          devices,
		ops:              ops,
		handshakeTimeout: handshakeTimeout,
		pingInterval:     pingInterval,
		pongTimeout:      pongTimeout,
		answerTimeout:    answerTimeout,
	}
}

// Connect は、cred の住所の /pc/connect に cred の鍵でつなぎ、hello を送って hello_ok を待つ。
// つなぐのと hello_ok を待つのは合わせて handshakeTimeout まで。つながったら、ping を送り続けて接続を保ち、
// 終わったら理由を1つ送るチャネルを返す。
func (c *Client) Connect(
	ctx context.Context,
	cred *relaycredential.Credential,
) (<-chan relayconnection.Reason, error) {
	conn, known, err := c.handshake(ctx, cred)
	if err != nil {
		return nil, err
	}

	// 外したことの送り直しとスマホの操作は、この接続の間だけ動かす（workCtx と s.work）。接続が終わったら workCtx を止め、
	// 全て戻るのを待ってから理由を送る。次の接続やアプリの終わりの後に、前の接続の処理が残らないため
	workCtx, stopWork := context.WithCancel(ctx)
	s := &session{conn: conn, pending: map[string]chan message{}}

	c.mu.Lock()
	c.live = s
	c.mu.Unlock()

	ended := make(chan relayconnection.Reason, 1)

	go func() {
		// 一覧を記録し終えてから読み始めるので、後から来た paired と同じスマホを取り合わない
		in := usecase.SyncDevicesInput{Devices: syncInputs(known)}
		c.devices.Sync(ctx, in)

		// 外したことの送り直しは device_revoked を待つので、読みを止めないように並べて走らせる
		s.work.Go(func() { c.devices.Resend(workCtx, in) })

		reason := c.keep(ctx, workCtx, s)
		c.end(s)
		stopWork()
		s.work.Wait()

		ended <- reason
	}()

	return ended, nil
}

// handshake は、WebSocket にして hello を送り、hello_ok を受けるまでを行う。接続と hello_ok の devices を返す。
func (c *Client) handshake(
	ctx context.Context,
	cred *relaycredential.Credential,
) (*websocket.Conn, []knownDevice, error) {
	ctx, cancel := context.WithTimeout(ctx, c.handshakeTimeout)
	defer cancel()

	header := http.Header{}
	header.Set("Authorization", "Bearer "+cred.PCKey())

	//nolint:bodyclose // 答えの本文は Dial が閉じる（coder/websocket の資料）
	conn, resp, err := websocket.Dial(ctx, cred.RelayURL()+connectPath, &websocket.DialOptions{
		HTTPClient: c.httpClient,
		HTTPHeader: header,
	})
	if err != nil {
		// 鍵の誤りは、WebSocket にする前に 401 で断られる（設計書）
		if resp != nil && resp.StatusCode == http.StatusUnauthorized {
			return nil, nil, &relayconnection.ConnectError{Reason: relayconnection.ReasonUnauthorized, Err: err}
		}

		return nil, nil, &relayconnection.ConnectError{
			Reason: relayconnection.ReasonFailed,
			Err:    fmt.Errorf("dial: %w", err),
		}
	}

	conn.SetReadLimit(maxMessageBytes)

	known, reason, err := sendHello(ctx, conn, cred.PCID())
	if err != nil {
		return nil, nil, &relayconnection.ConnectError{Reason: reason, Err: errors.Join(err, conn.CloseNow())}
	}

	return conn, known, nil
}

// sendHello は、hello を送って最初の答えを読む。hello_ok なら、その devices を返す。hello_ok でなければ、理由とエラーを返す。
func sendHello(ctx context.Context, conn *websocket.Conn, pcID string) ([]knownDevice, relayconnection.Reason, error) {
	data, err := json.Marshal(hello{Type: typeHello, PCID: pcID, ProtocolVersion: protocolVersion})
	if err != nil {
		return nil, relayconnection.ReasonFailed, fmt.Errorf("encode hello: %w", err)
	}

	if writeErr := conn.Write(ctx, websocket.MessageText, data); writeErr != nil {
		return nil, relayconnection.ReasonFailed, fmt.Errorf("write hello: %w", writeErr)
	}

	_, raw, err := conn.Read(ctx)
	if err != nil {
		return nil, relayconnection.ReasonFailed, fmt.Errorf("read hello answer: %w", err)
	}

	var m message
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, relayconnection.ReasonFailed, fmt.Errorf("decode hello answer: %w", err)
	}

	switch {
	case m.Type == typeHelloOK:
		return m.Devices, relayconnection.ReasonNone, nil
	case m.Type == typeRejected && m.Code == codeUnauthorized:
		return nil, relayconnection.ReasonUnauthorized, fmt.Errorf("rejected %s: %w", m.Code, errUnexpectedMessage)
	case m.Type == typeRejected && m.Code == codeVersionMismatch:
		return nil, relayconnection.ReasonVersionMismatch, fmt.Errorf("rejected %s: %w", m.Code, errUnexpectedMessage)
	default:
		return nil, relayconnection.ReasonFailed, fmt.Errorf("type %q: %w", m.Type, errUnexpectedMessage)
	}
}

// keep は、接続を読み続け、pingInterval ごとに ping を送る。pong が pongTimeout のうちに来なければ、相手を待たずに閉じる
// （#11 の試しで、Close が相手を最大5秒待ち、切れたと分かるまで延びたため）。終わった理由を返す。workCtx は read へ渡す。
// 戻る前に、読みの goroutine が戻るのを待つ。
func (c *Client) keep(ctx, workCtx context.Context, s *session) relayconnection.Reason {
	conn := s.conn
	pongs := make(chan struct{}, 1)
	readErr := make(chan error, 1)
	readDone := make(chan struct{})

	go func() {
		defer close(readDone)

		readErr <- c.read(ctx, workCtx, s, pongs)
	}()

	// 閉じてから、読みの goroutine が戻るのを待つ。ctx の止まりや pong の時間切れで戻ったときも、読みが後から op を受けて
	// s.work.Go を呼び、Connect の s.work.Wait と並ばないようにするため
	defer func() {
		//nolint:errcheck // 終わった理由はもう決まっていて、閉じられなくても返す理由は変わらない
		conn.CloseNow()
		<-readDone
	}()

	ticker := time.NewTicker(c.pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return relayconnection.ReasonNone
		case err := <-readErr:
			return endReason(ctx, closeReason(err))
		case <-ticker.C:
			if !c.ping(ctx, conn, pongs, readErr) {
				return endReason(ctx, relayconnection.ReasonFailed)
			}
		}
	}
}

// endReason は、止められて読みや ping が失敗したときに理由なしを返す。止めると読みも ctx で失敗し、
// select がどちらを先に選ぶかで理由が変わらないようにする。
func endReason(ctx context.Context, reason relayconnection.Reason) relayconnection.Reason {
	if ctx.Err() != nil {
		return relayconnection.ReasonNone
	}

	return reason
}

// ping は ping を送り、pong を待つ。pong が来たら true を返す。読みが先に終わったら、その誤りを readErr に戻して false を返す。
func (c *Client) ping(ctx context.Context, conn *websocket.Conn, pongs <-chan struct{}, readErr chan error) bool {
	// 前の ping への遅れた pong は捨てる
	select {
	case <-pongs:
	default:
	}

	if err := conn.Write(ctx, websocket.MessageText, []byte(pingText)); err != nil {
		return false
	}

	timer := time.NewTimer(c.pongTimeout)
	defer timer.Stop()

	select {
	case <-pongs:
		return true
	case err := <-readErr:
		readErr <- err

		return true

	case <-timer.C:
		return false
	case <-ctx.Done():
		return true
	}
}

// read は、接続が終わるまで1通ずつ読み、pong が来たら pongs に知らせ、issue_code_result・device_revoked・notify_result は同じ id で
// 待つ受け口に渡し、paired はつないだスマホを PC の記録に加え、op（スマホの操作）には別の goroutine で、接続の間だけ動く
// workCtx で答える。ほかの type は捨てる。
func (c *Client) read(ctx, workCtx context.Context, s *session, pongs chan<- struct{}) error {
	for {
		_, raw, err := s.conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}

		var m message
		if json.Unmarshal(raw, &m) != nil {
			continue
		}

		switch m.Type {
		case typePong:
			select {
			case pongs <- struct{}{}:
			default:
			}

		case typeIssueCodeResult, typeDeviceRevoked, typeNotifyResult:
			s.deliver(m)

		case typePaired:
			c.devices.Pair(ctx, usecase.PairDeviceInput{DeviceID: m.DeviceID, Name: m.Name})

		case typeOp:
			s.work.Go(func() { c.serveOp(workCtx, s, raw) })
		}
	}
}

// end は、終わった接続 s を今の接続から外し、答えを待っている1通を全て終える（待つ側は ErrRelayNoAnswer を返す）。
func (c *Client) end(s *session) {
	c.mu.Lock()
	if c.live == s {
		c.live = nil
	}
	c.mu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.ended = true
	for id, ch := range s.pending {
		close(ch)
		delete(s.pending, id)
	}
}

// current は今の接続を返す。つないでいなければ nil。
func (c *Client) current() *session {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.live
}

// deliver は、答え m を同じ id で待つ受け口に渡す。待つ上限を過ぎた答えと知らない id は捨てる。
func (s *session) deliver(m message) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch, ok := s.pending[m.ID]
	if !ok {
		return
	}

	delete(s.pending, m.ID)

	ch <- m
}

// closeReason は、読みの誤りから終わった理由を返す。取り次ぎ役が 1012（replaced）で閉じたら ReasonReplaced にする。
func closeReason(err error) relayconnection.Reason {
	if websocket.CloseStatus(err) == websocket.StatusServiceRestart {
		return relayconnection.ReasonReplaced
	}

	return relayconnection.ReasonFailed
}

// syncInputs は、hello_ok の devices を usecase の入力に詰め替える。
func syncInputs(known []knownDevice) []usecase.RelayDeviceInput {
	out := make([]usecase.RelayDeviceInput, 0, len(known))
	for _, d := range known {
		out = append(out, usecase.RelayDeviceInput{DeviceID: d.DeviceID, Name: d.Name, State: d.State})
	}

	return out
}
