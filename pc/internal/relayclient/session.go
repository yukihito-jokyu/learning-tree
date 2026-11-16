package relayclient

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Op はスマホから取り次がれた操作（IF031）。
type Op struct {
	ID              string          `json:"id"`
	DeviceID        string          `json:"device_id"`
	Op              string          `json:"op"`
	Payload         json.RawMessage `json:"payload"`
	ClientRequestID *string         `json:"client_request_id"`
}

// OpResult は操作の答え。Outcome は success・rejected・unpaired_self のどれか。
type OpResult struct {
	Outcome string `json:"outcome"`
	Result  any    `json:"result,omitempty"`
	Code    string `json:"code,omitempty"`
	Detail  any    `json:"detail,omitempty"`
}

// Handler は取り次ぎ役から届く知らせを受ける。
type Handler struct {
	Op     func(ctx context.Context, op Op) OpResult
	Paired func(deviceID, name string, pairedAt int64)
}

// Session は hello_ok の後の接続で、届く 1 通ずつを振り分け、PC から送る 1 通の答えを id で待つ。
type Session struct {
	c       *Conn
	h       Handler
	wmu     sync.Mutex
	mu      sync.Mutex
	waiting map[string]chan map[string]any
	pong    chan struct{}
}

// NewSession は接続の上に Session を作る。Run を別の goroutine で回す。
func NewSession(c *Conn, h Handler) *Session {
	return &Session{c: c, h: h, waiting: map[string]chan map[string]any{}, pong: make(chan struct{}, 1)}
}

func (s *Session) write(ctx context.Context, m any) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	return s.c.WS.Write(ctx, websocket.MessageText, b)
}

// Run は接続が切れるまで 1 通ずつ読み、操作は Handler に渡して答えを返す。
func (s *Session) Run(ctx context.Context) error {
	for {
		_, b, err := s.c.WS.Read(ctx)
		if err != nil {
			s.failAll()
			return err
		}
		var m map[string]any
		if json.Unmarshal(b, &m) != nil {
			continue
		}
		switch m["type"] {
		case "op":
			var op Op
			if json.Unmarshal(b, &op) != nil {
				continue
			}
			go func() {
				r := OpResult{Outcome: "rejected", Code: "FAILED"}
				if s.h.Op != nil {
					r = s.h.Op(ctx, op)
				}
				_ = s.write(ctx, map[string]any{"type": "op_result", "id": op.ID, "outcome": r.Outcome, "result": r.Result, "code": r.Code, "detail": r.Detail})
			}()
		case "paired":
			if s.h.Paired != nil {
				at, _ := m["paired_at"].(float64)
				id, _ := m["device_id"].(string)
				name, _ := m["name"].(string)
				s.h.Paired(id, name, int64(at))
			}
		case "pong":
			select {
			case s.pong <- struct{}{}:
			default:
			}
		default:
			id, _ := m["id"].(string)
			s.mu.Lock()
			ch := s.waiting[id]
			delete(s.waiting, id)
			s.mu.Unlock()
			if ch != nil {
				ch <- m
			}
		}
	}
}

func (s *Session) failAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, ch := range s.waiting {
		close(ch)
		delete(s.waiting, id)
	}
}

// ErrClosed は答えを待つ間に接続が切れたことを表す。
var ErrClosed = errors.New("取り次ぎ役との接続が切れた")

// call は 1 通送り、同じ id の答えを待つ。id が無ければ付ける（知らせは知らせの id をそのまま使い、取り次ぎ役が重複を防ぐ）。
func (s *Session) call(ctx context.Context, m map[string]any) (map[string]any, error) {
	id, _ := m["id"].(string)
	if id == "" {
		id = newID()
		m["id"] = id
	}
	ch := make(chan map[string]any, 1)
	s.mu.Lock()
	s.waiting[id] = ch
	s.mu.Unlock()
	if err := s.write(ctx, m); err != nil {
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
		return nil, err
	}
	select {
	case r, ok := <-ch:
		if !ok {
			return nil, ErrClosed
		}
		return r, nil
	case <-ctx.Done():
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
		return nil, ctx.Err()
	}
}

// Ping は生存確認を送る。答え（pong）は Run が受ける。
func (s *Session) Ping(ctx context.Context) error {
	return s.write(ctx, map[string]string{"type": "ping"})
}

// KeepAlive は interval ごとに生存確認を送り、timeout の間に pong が来なければ接続を閉じる。
// 閉じると Run が誤りで戻り、呼び手がつなぎ直す（TR033 の「応答の途絶」）。半開きの TCP でも切れたと分かる。
func (s *Session) KeepAlive(ctx context.Context, interval, timeout time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		select { // 前の pong の残りを捨てる
		case <-s.pong:
		default:
		}
		if s.Ping(ctx) != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-s.pong:
		case <-time.After(timeout):
			_ = s.c.WS.CloseNow()
			return
		}
	}
}

// Code はつなぎ込みのコード（IF027）。Code が空なら Limit が理由を持つ。
type Code struct {
	Code      string
	ExpiresAt int64
	Limit     string
}

// IssueCode はつなぎ込みのコードを作らせる。
func (s *Session) IssueCode(ctx context.Context) (Code, error) {
	r, err := s.call(ctx, map[string]any{"type": "issue_code"})
	if err != nil {
		return Code{}, err
	}
	if c, _ := r["code"].(string); len(c) == 6 {
		at, _ := r["expires_at"].(float64)
		return Code{Code: c, ExpiresAt: int64(at)}, nil
	}
	lim, _ := r["code"].(string)
	return Code{Limit: lim}, nil
}

// Notify は知らせを送らせる（IF032）。答えの outcome（sent・skipped・failed）と全体を返す。
func (s *Session) Notify(ctx context.Context, id, deviceID, kind, title, requestID string) (map[string]any, error) {
	return s.call(ctx, map[string]any{"type": "notify", "id": id, "device_id": deviceID, "kind": kind, "title": title, "request_id": requestID})
}

// Revoke はスマホを外したことを取り次ぎ役へ送る（IF028）。
func (s *Session) Revoke(ctx context.Context, deviceID string) error {
	_, err := s.call(ctx, map[string]any{"type": "revoke_device", "device_id": deviceID})
	return err
}

// newID は対応付けと知らせの ID を UUID（版 4）で作る（D010）。
func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// ---- 公開の情報（IF030）。HTTPS で PC の鍵を付けて置く。 ----

// Publisher は公開の情報を取り次ぎ役に置く。
type Publisher struct {
	BaseURL string // https://<独自のドメイン>
	PCKey   string
	Client  *http.Client
}

// PublishError は取り次ぎ役が断った理由。
type PublishError struct {
	Status int
	Code   string
}

func (e *PublishError) Error() string {
	return fmt.Sprintf("公開の情報を置けない（%d %s）", e.Status, e.Code)
}

func (p *Publisher) do(ctx context.Context, method, path, ctype string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(p.BaseURL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.PCKey)
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	cl := p.Client
	if cl == nil {
		cl = http.DefaultClient
	}
	res, err := cl.Do(req)
	if err != nil {
		return err // 届いたか分からない（RESULT_UNKNOWN）。同じ revision で送り直せる。
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	var m struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(b, &m)
	return &PublishError{Status: res.StatusCode, Code: m.Code}
}

// Passphrase は合言葉の塩付きのハッシュ（D012）。
type Passphrase struct {
	Salt       string `json:"salt"`
	Iterations int    `json:"iterations"`
	Hash       string `json:"hash"`
}

// PutMap は公開の情報の全体を置き換える。
func (p *Publisher) PutMap(ctx context.Context, slug string, revision int64, viewer string, pass *Passphrase, m any) error {
	b, err := json.Marshal(map[string]any{"revision": revision, "viewer": viewer, "passphrase": pass, "map": m})
	if err != nil {
		return err
	}
	return p.do(ctx, http.MethodPut, "/pc/maps/"+slug, "application/json", b)
}

// DeleteMap は公開の情報を消す。
func (p *Publisher) DeleteMap(ctx context.Context, slug string) error {
	return p.do(ctx, http.MethodDelete, "/pc/maps/"+slug, "", nil)
}

// PutImage は画像を 1 枚置く。ハッシュは本体の SHA-256 の 16 進。
func (p *Publisher) PutImage(ctx context.Context, slug, hash string, jpeg []byte) error {
	return p.do(ctx, http.MethodPut, "/pc/images/"+slug+"/"+hash, "image/jpeg", jpeg)
}
