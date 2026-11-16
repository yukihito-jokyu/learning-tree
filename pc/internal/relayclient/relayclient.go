// Package relayclient は PC から取り次ぎ役への常時の接続（IF029）を開く。
package relayclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/coder/websocket"

	"learningtree/pc/internal/cred"
)

// ProtocolVersion は PC と取り次ぎ役の間の取り決めの版。
const ProtocolVersion = 1

// ErrUnauthorized は鍵か pc_id が合わないことを表す。
var ErrUnauthorized = errors.New("UNAUTHORIZED")

// ErrNotDeployed は、資格情報の保管に取り次ぎ役の接続先が無い（配備の命令をまだ実行していない）ことを表す。
var ErrNotDeployed = errors.New("取り次ぎ役を配備していない")

// Rejected は取り次ぎ役が hello を断ったことを表す。
type Rejected struct{ Code string }

func (r *Rejected) Error() string { return "rejected: " + r.Code }

// Conn は hello_ok まで済んだ接続。
// Conn は hello_ok まで済んだ接続。Devices は hello_ok で取り次ぎ役が返した、この PC につないだスマホの一覧。
type Conn struct {
	WS      *websocket.Conn
	Devices []Device
}

// Device は取り次ぎ役が覚えているスマホ（IF028）。State は paired か revoked。
type Device struct {
	ID    string `json:"device_id"`
	Name  string `json:"name"`
	State string `json:"state"`
}

func wsURL(base string) string {
	base = strings.TrimRight(base, "/")
	if strings.HasPrefix(base, "https://") {
		return "wss://" + strings.TrimPrefix(base, "https://") + "/pc/connect"
	}
	return "ws://" + strings.TrimPrefix(base, "http://") + "/pc/connect"
}

// Dial は 1 つの資格情報でつなぎ、hello を送って hello_ok を待つ。
func Dial(ctx context.Context, r cred.Relay) (*Conn, error) {
	// coder/websocket は答えの本文を自分で閉じる（呼ぶ側で閉じなくてよい）。
	ws, res, err := websocket.Dial(ctx, wsURL(r.RelayURL), &websocket.DialOptions{ //nolint:bodyclose
		HTTPHeader: http.Header{"Authorization": {"Bearer " + r.PCKey}},
	})
	if err != nil {
		if res != nil && res.StatusCode == http.StatusUnauthorized {
			return nil, ErrUnauthorized
		}
		return nil, fmt.Errorf("取り次ぎ役につながらない: %w", err)
	}
	hello, _ := json.Marshal(map[string]any{"type": "hello", "pc_id": r.PCID, "protocol_version": ProtocolVersion})
	if err := ws.Write(ctx, websocket.MessageText, hello); err != nil {
		_ = ws.CloseNow()
		return nil, err
	}
	_, b, err := ws.Read(ctx)
	if err != nil {
		_ = ws.CloseNow()
		return nil, fmt.Errorf("hello の答えが無い: %w", err)
	}
	var m struct {
		Type    string   `json:"type"`
		Code    string   `json:"code"`
		Devices []Device `json:"devices"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		_ = ws.CloseNow()
		return nil, fmt.Errorf("hello の答えの形が違う: %w", err)
	}
	switch {
	case m.Type == "hello_ok":
		return &Conn{WS: ws, Devices: m.Devices}, nil
	case m.Type == "rejected" && m.Code == "UNAUTHORIZED":
		_ = ws.CloseNow()
		return nil, ErrUnauthorized
	default:
		_ = ws.CloseNow()
		return nil, &Rejected{Code: m.Code}
	}
}

// Connect は relay の資格情報でつなぎ、鍵が合わず relay_next があればそれで試し、
// 通れば relay_next を relay へ移す（RC014）。
func Connect(ctx context.Context, s *cred.Store) (*Conn, error) {
	cur, err := s.Relay()
	if err != nil {
		return nil, err
	}
	next, err := s.RelayNext()
	if err != nil {
		return nil, err
	}
	if cur == nil && next == nil {
		return nil, ErrNotDeployed
	}
	// relay_next が別の住所なら、新しく配備した取り次ぎ役を先に使う（古い住所はもう動いていないことがあり、
	// つながらないままだと新しい鍵に移れないため）。同じ住所なら鍵の作り直しで、今の鍵を先に試す（RC014）。
	moved := next != nil && (cur == nil || cur.RelayURL != next.RelayURL)
	if cur != nil && !moved {
		c, err := Dial(ctx, *cur)
		if err == nil || !errors.Is(err, ErrUnauthorized) || next == nil {
			return c, err
		}
	}
	c, err := Dial(ctx, *next)
	if err != nil {
		return nil, err
	}
	if err := s.PromoteNext(); err != nil {
		_ = c.WS.CloseNow()
		return nil, err
	}
	return c, nil
}

// Ping は生存確認を送り、pong を待つ。取り次ぎ役は Durable Object を起こさずに答える。
func (c *Conn) Ping(ctx context.Context) error {
	if err := c.WS.Write(ctx, websocket.MessageText, []byte(`{"type":"ping"}`)); err != nil {
		return err
	}
	_, b, err := c.WS.Read(ctx)
	if err != nil {
		return err
	}
	if string(b) != `{"type":"pong"}` {
		return fmt.Errorf("pong ではない: %s", b)
	}
	return nil
}

func (c *Conn) Close() error { return c.WS.Close(websocket.StatusNormalClosure, "bye") }
