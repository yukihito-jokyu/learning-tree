// Package agentconnection は、作成の AI（Claude Code・Codex）とのつながりの状態（設計書の状態
// 「PCアプリから外へのつながりの状態」）を表す。中核のメモリの状態で、保存しない。
package agentconnection

import "slices"

// 作成の AI。値は設定の default_agent と同じ。
const (
	AgentClaudeCode Agent = "claude_code"
	AgentCodex      Agent = "codex"
)

// つながりの状態。
const (
	StateDisconnected State = "disconnected"
	StateConnecting   State = "connecting"
	StateConnected    State = "connected"
)

// つながっていない理由。つながっているとき・つないでいるとき・学習者がつなぎ直したときは ReasonNone。
const (
	ReasonNone Reason = ""
	// ReasonNodeNotFound は、学習者のログインシェルに聞いても node が見つからなかった。
	ReasonNodeNotFound Reason = "node_not_found"
	// ReasonInstallFailed は、接続の部品を npm ci で取り込めなかった。
	ReasonInstallFailed Reason = "install_failed"
	// ReasonStartFailed は、接続の部品を起動できなかったか、初めのやり取りの前に終わった。
	ReasonStartFailed Reason = "start_failed"
	// ReasonHandshakeFailed は、初めのやり取り（initialize）が失敗した。
	ReasonHandshakeFailed Reason = "handshake_failed"
	// ReasonLoginRequired は、_auth/status_update の kind が none で、ログインが要る。
	ReasonLoginRequired Reason = "login_required"
	// ReasonExited は、つながった後に接続の部品のプロセスが終わった。
	ReasonExited Reason = "exited"
)

// transitions は、設計書の遷移の表。状態ごとに、次に移れる状態を持つ。
var transitions = map[State][]State{
	StateDisconnected: {StateConnecting},
	StateConnecting:   {StateConnected, StateDisconnected},
	StateConnected:    {StateDisconnected},
}

// retryable は、自動でつなぎ直す理由。学習者が直すまで同じ結果になる理由（node・取り込み・ログイン）は入れない。
var retryable = map[Reason]bool{
	ReasonNone:            false,
	ReasonNodeNotFound:    false,
	ReasonInstallFailed:   false,
	ReasonStartFailed:     true,
	ReasonHandshakeFailed: true,
	ReasonLoginRequired:   false,
	ReasonExited:          true,
}

// Agent は作成の AI の名前。
type Agent string

// State はつながりの状態。
type State string

// Reason はつながっていない理由。
type Reason string

// AgentConnection は、1つの作成の AI とのつながり。
type AgentConnection struct {
	agent  Agent
	state  State
	reason Reason
	// models は、つないだときに読んだモデルの一覧。connected でないときは空。
	models []Model
}

// Agents は、つなぐ作成の AI を、画面に並べる順で返す。
func Agents() []Agent {
	return []Agent{AgentClaudeCode, AgentCodex}
}

// ParseAgent は、文字列を作成の AI の名前にする。決まった名前でなければ ErrInvalidAgent を返す。
func ParseAgent(s string) (Agent, error) {
	a := Agent(s)
	if a != AgentClaudeCode && a != AgentCodex {
		return "", ErrInvalidAgent
	}

	return a, nil
}

// NewAll は、つなぐ作成の AI ごとに、つながっていない状態のつながりを、Agents の順で作る。
func NewAll() []*AgentConnection {
	agents := Agents()

	conns := make([]*AgentConnection, 0, len(agents))
	for _, a := range agents {
		conns = append(conns, &AgentConnection{agent: a, state: StateDisconnected, reason: ReasonNone})
	}

	return conns
}

// Agent は作成の AI を返す。
func (c *AgentConnection) Agent() Agent { return c.agent }

// State は今の状態を返す。
func (c *AgentConnection) State() State { return c.state }

// Reason は、つながっていない理由を返す。つながっていないとき以外は ReasonNone。
func (c *AgentConnection) Reason() Reason { return c.reason }

// Start は、つなぎ始める（disconnected → connecting）。ほかの状態からは ErrInvalidTransition を返す。
func (c *AgentConnection) Start() error {
	return c.moveTo(StateConnecting, ReasonNone)
}

// Succeed は、初めのやり取りが成功したことにする（connecting → connected）。ほかの状態からは ErrInvalidTransition を返す。
func (c *AgentConnection) Succeed() error {
	return c.moveTo(StateConnected, ReasonNone)
}

// Disconnect は、つながっていないことにする（connecting か connected → disconnected）。
// 初めのやり取りが失敗したときと、つながりが切れたときに使う。学習者がつなぎ直したときは ReasonNone を渡す。
// 決まった理由でなければ ErrInvalidReason、ほかの状態からは ErrInvalidTransition を返す。
func (c *AgentConnection) Disconnect(reason Reason) error {
	if !reason.valid() {
		return ErrInvalidReason
	}

	return c.moveTo(StateDisconnected, reason)
}

// Retryable は、この理由のときに自動でつなぎ直すかを返す。
func (r Reason) Retryable() bool {
	return retryable[r]
}

func (c *AgentConnection) moveTo(next State, reason Reason) error {
	if !slices.Contains(transitions[c.state], next) {
		return ErrInvalidTransition
	}

	c.state = next
	c.reason = reason

	// 一覧はつながっている間だけ持つ。切れたら空にし、つながり直したときに読み直す（設計書の回復 RC004）
	if next != StateConnected {
		c.models = nil
	}

	return nil
}

func (r Reason) valid() bool {
	_, ok := retryable[r]

	return ok
}
