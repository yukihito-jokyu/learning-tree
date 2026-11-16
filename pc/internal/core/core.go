// Package core は PC アプリの中核を、決まった順番で用意して止める（F021）。
package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"learningtree/pc/internal/agents"
	"learningtree/pc/internal/bundle"
	"learningtree/pc/internal/cred"
	"learningtree/pc/internal/datadir"
	"learningtree/pc/internal/logx"
	"learningtree/pc/internal/loopback"
	"learningtree/pc/internal/prereq"
	"learningtree/pc/internal/relayclient"
	"learningtree/pc/internal/store"
	"learningtree/pc/internal/tools"
	"learningtree/pc/internal/tts"
)

// Status は画面に示す中核の状態。
type Status struct {
	DataDir       string        `json:"dataDir"`
	SchemaVersion int           `json:"schemaVersion"`
	MotionDeck    string        `json:"motionDeck"`
	LoopbackURL   string        `json:"loopbackUrl"`
	AgentsReady   bool          `json:"agentsReady"`
	AgentsError   string        `json:"agentsError"`
	Prereq        []prereq.Item `json:"prereq"`
	Relay         string        `json:"relay"`       // 取り次ぎ役との接続（ST008）：disconnected・connecting・connected
	RelayReason   string        `json:"relayReason"` // disconnected の理由：not_deployed・unauthorized・lost・failed
	RelayError    string        `json:"relayError"`  // 理由の詳しい文（failed のとき）
	LocalTTS      string        `json:"localTts"`
	TTS           TTSStatus     `json:"tts"`
}

// TTSStatus は声の作成に関わる PC の性能と、勧めるエンジン。
type TTSStatus struct {
	Spec        tts.Spec           `json:"spec"`
	Recommended tts.Recommendation `json:"recommended"`
}

// Core は中核。
type Core struct {
	Layout datadir.Layout
	Log    *slog.Logger
	DB     *sql.DB
	Loop   *loopback.Server
	Cred   *cred.Store
	TTS    tts.Runner
	Tools  *tools.Box

	logCloser io.Closer
	mu        sync.Mutex
	status    Status
	relay     *relayclient.Conn
	session   *relayclient.Session
	onChange  func(Status)
	requests  map[string]tools.Request // 実行中の依頼の出力先と声（道具が使う）
}

// Start は F021 の順に用意する。onChange は状態が変わるたびに呼ばれる。
func Start(ctx context.Context, onChange func(Status)) (*Core, error) {
	root, err := datadir.Default()
	if err != nil {
		return nil, err
	}
	l, err := datadir.Ensure(root)
	if err != nil {
		return nil, err
	}
	level := slog.LevelInfo
	if os.Getenv("LT_DEBUG") != "" {
		level = slog.LevelDebug
	}
	log, lc := logx.New(l.AppLog(), level)
	c := &Core{Layout: l, Log: log, logCloser: lc, Cred: cred.New(cred.Service), onChange: onChange}
	c.status.DataDir = root
	log.Info("start", "data_dir", root, "pid", os.Getpid())

	if c.DB, err = store.Open(l.DB()); err != nil {
		return nil, err
	}
	if c.status.SchemaVersion, err = store.Migrate(ctx, c.DB); err != nil {
		// 移行に失敗したら処理役と受付を始めない（T014）。
		log.Error("migrate", "err", err)
		return nil, err
	}
	if c.status.MotionDeck, err = bundle.ExtractMotionDeck(l.Runtime()); err != nil {
		return nil, err
	}
	lt, err := bundle.ExtractLocalTTS(l.Runtime())
	if err != nil {
		return nil, err
	}
	c.status.LocalTTS = lt
	ttsWork := filepath.Join(l.Tmp(), "tts")
	if err := os.MkdirAll(ttsWork, 0o750); err != nil {
		return nil, err
	}
	c.TTS = tts.Runner{Tools: filepath.Join(lt, "tools"), WorkDir: ttsWork}
	c.status.TTS.Spec = tts.DetectSpec(ctx)
	c.status.TTS.Recommended = tts.Recommend(c.status.TTS.Spec)
	c.Tools = &tools.Box{TTS: c.TTS, Lookup: c.lookupRequest, Rec: c.status.TTS.Recommended}
	if c.Loop, err = loopback.Start(func(ctx context.Context, id, name string, args json.RawMessage) any {
		log.Info("tool", "request", id, "name", name)
		return c.Tools.Call(ctx, id, name, args)
	}); err != nil {
		return nil, err
	}
	c.status.LoopbackURL = c.Loop.URL
	sel, err := c.Selection(ctx)
	if err != nil {
		return nil, err
	}
	clonedVoice := ""
	if tts.CloneEngines[sel.Engine] {
		clonedVoice = sel.Voice
	}
	c.status.Prereq = prereq.Check(ctx, clonedVoice)
	c.status.Relay = "disconnected"
	c.status.AgentsReady = agents.Installed(l.Agents())
	go c.ensureAgents(context.WithoutCancel(ctx))
	go c.connectRelay(context.WithoutCancel(ctx))
	return c, nil
}

func (c *Core) update(f func(*Status)) {
	c.mu.Lock()
	f(&c.status)
	s := c.status
	c.mu.Unlock()
	if c.onChange != nil {
		c.onChange(s)
	}
}

// Status は今の状態を返す。
func (c *Core) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status
}

func (c *Core) ensureAgents(ctx context.Context) {
	err := agents.Ensure(ctx, c.Layout.Agents(), func(s string) { c.Log.Info("npm ci", "out", s) })
	c.update(func(s *Status) {
		s.AgentsReady = err == nil
		if err != nil {
			s.AgentsError = err.Error()
		}
	})
}

// connectRelay は取り次ぎ役につなぎ、切れたら 1 秒から 2 倍ずつ最大 60 秒の間隔でつなぎ直す（IF029・RC013）。
// 配備していないとき、鍵が合わないときはつなぎ直さない。
// 取り次ぎ役との接続の間隔（IF029）。生存確認の答えを待つ上限を過ぎたら切れたとみなす。
const (
	relayPingEvery   = 30 * time.Second
	relayPongTimeout = 10 * time.Second
	relayMaxWait     = 60 * time.Second
)

func (c *Core) connectRelay(ctx context.Context) {
	wait := time.Second
	for {
		c.update(func(s *Status) { s.Relay, s.RelayReason, s.RelayError = "connecting", "", "" })
		// 毎回、資格情報の保管を読み直す。配備の命令（--rekey を含む）がアプリの外で鍵を変えても、次の試しで移れる。
		conn, err := relayclient.Connect(ctx, c.Cred)
		if err == nil {
			wait = time.Second
			c.update(func(s *Status) { s.Relay = "connected" })
			sess := relayclient.NewSession(conn, relayclient.Handler{Op: c.phoneOp, Paired: func(id, name string, _ int64) {
				c.Log.Info("phone paired", "device_id", id, "name", name)
			}})
			c.mu.Lock()
			c.relay, c.session = conn, sess
			c.mu.Unlock()
			c.Log.Info("relay connected")
			// 生存確認は取り次ぎ役が Durable Object を起こさずに答える。
			pctx, stop := context.WithCancel(ctx)
			go sess.KeepAlive(pctx, relayPingEvery, relayPongTimeout)
			err = sess.Run(ctx)
			stop()
			c.mu.Lock()
			c.relay, c.session = nil, nil
			c.mu.Unlock()
			c.Log.Info("relay disconnected", "err", err)
			c.update(func(s *Status) { s.Relay, s.RelayReason, s.RelayError = "disconnected", "lost", "" })
		} else {
			reason := "failed"
			switch {
			case errors.Is(err, relayclient.ErrUnauthorized):
				reason = "unauthorized"
			case errors.Is(err, relayclient.ErrNotDeployed):
				reason = "not_deployed"
			}
			c.update(func(s *Status) { s.Relay, s.RelayReason, s.RelayError = "disconnected", reason, err.Error() })
			// 鍵が合わない・配備していないときは、すぐには直らないので最も長い間隔で試し直す。
			if reason != "failed" {
				wait = relayMaxWait
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, relayMaxWait)
	}
}

// phoneOp はスマホから取り次がれた操作に答える（IF031）。基盤では ping と list_projects だけを答える。
func (c *Core) phoneOp(ctx context.Context, op relayclient.Op) relayclient.OpResult {
	switch op.Op {
	case "ping":
		return relayclient.OpResult{Outcome: "success", Result: map[string]any{"pc_time": time.Now().UnixMilli()}}
	case "list_projects":
		return relayclient.OpResult{Outcome: "success", Result: map[string]any{"projects": []any{}, "pc_time": time.Now().UnixMilli()}}
	}
	_ = ctx
	return relayclient.OpResult{Outcome: "rejected", Code: "NOT_IMPLEMENTED"}
}

// IssuePairingCode はスマホをつなぐコードを取り次ぎ役に作らせる（IF027）。
func (c *Core) IssuePairingCode(ctx context.Context) (relayclient.Code, error) {
	c.mu.Lock()
	sess := c.session
	c.mu.Unlock()
	if sess == nil {
		return relayclient.Code{}, errors.New("RELAY_OFFLINE")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return sess.IssueCode(ctx)
}

// Close は F021 の終了の順に止める。
func (c *Core) Close() {
	c.mu.Lock()
	r := c.relay
	c.mu.Unlock()
	if r != nil {
		_ = r.Close()
	}
	if c.Loop != nil {
		_ = c.Loop.Close()
	}
	if c.DB != nil {
		_ = c.DB.Close()
	}
	c.Log.Info("stop")
	_ = c.logCloser.Close()
}
