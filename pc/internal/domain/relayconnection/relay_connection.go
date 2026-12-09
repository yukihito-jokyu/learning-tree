// Package relayconnection は、取り次ぎ役との常時の接続の状態（設計書の状態「PCアプリから外へのつながりの状態」）を表す。
// 中核のメモリの状態で、保存しない。
package relayconnection

import "slices"

// つながりの状態。
const (
	StateDisconnected State = "disconnected"
	StateConnecting   State = "connecting"
	StateConnected    State = "connected"
)

// つながっていない理由。つながっているとき・つないでいるとき・止めたときは ReasonNone。
const (
	ReasonNone Reason = ""
	// ReasonNotDeployed は、資格情報の保管に relay も relay_next も無い（配備の命令をまだ実行していない）。
	ReasonNotDeployed Reason = "not_deployed"
	// ReasonUnauthorized は、どの鍵も取り次ぎ役に断られた（401 か rejected の UNAUTHORIZED）。
	ReasonUnauthorized Reason = "unauthorized"
	// ReasonVersionMismatch は、取り次ぎ役が取り決めの版の違いで断った（rejected の VERSION_MISMATCH）。
	ReasonVersionMismatch Reason = "version_mismatch"
	// ReasonReplaced は、同じ鍵の別の接続が通り、取り次ぎ役が 1012（replaced）で閉じた。
	ReasonReplaced Reason = "replaced"
	// ReasonFailed は、届かない・答えない・切れたなど、ほかの理由。
	ReasonFailed Reason = "failed"
)

// transitions は、設計書の遷移の表。状態ごとに、次に移れる状態を持つ。
var transitions = map[State][]State{
	StateDisconnected: {StateConnecting},
	StateConnecting:   {StateConnected, StateDisconnected},
	StateConnected:    {StateDisconnected},
}

// waitsLongest は、つなぎ直す前に最も長い間隔を空ける理由。すぐ試しても同じ結果になるもの（鍵・配備・版）と、
// 同じ鍵の2台が取り合い続けないための 1012（#11 の試し）を入れる。
var waitsLongest = map[Reason]bool{
	ReasonNone:            false,
	ReasonNotDeployed:     true,
	ReasonUnauthorized:    true,
	ReasonVersionMismatch: true,
	ReasonReplaced:        true,
	ReasonFailed:          false,
}

// State はつながりの状態。
type State string

// Reason はつながっていない理由。
type Reason string

// RelayConnection は、取り次ぎ役とのつながり。
type RelayConnection struct {
	state  State
	reason Reason
}

// New は、つながっていない状態のつながりを作る。
func New() *RelayConnection {
	return &RelayConnection{state: StateDisconnected, reason: ReasonNone}
}

// State は今の状態を返す。
func (c *RelayConnection) State() State { return c.state }

// Reason は、つながっていない理由を返す。つながっていないとき以外は ReasonNone。
func (c *RelayConnection) Reason() Reason { return c.reason }

// Start は、つなぎ始める（disconnected → connecting）。前の理由は、つながるか失敗するまで残す（画面が理由を示し続けるため）。
// ほかの状態からは ErrInvalidTransition を返す。
func (c *RelayConnection) Start() error {
	return c.moveTo(StateConnecting, c.reason)
}

// Succeed は、hello_ok を受けたことにする（connecting → connected）。ほかの状態からは ErrInvalidTransition を返す。
func (c *RelayConnection) Succeed() error {
	return c.moveTo(StateConnected, ReasonNone)
}

// Disconnect は、つながっていないことにする（connecting か connected → disconnected）。
// 決まった理由でなければ ErrInvalidReason、ほかの状態からは ErrInvalidTransition を返す。
func (c *RelayConnection) Disconnect(reason Reason) error {
	if !reason.valid() {
		return ErrInvalidReason
	}

	return c.moveTo(StateDisconnected, reason)
}

// WaitsLongest は、この理由のときに、つなぎ直す前に最も長い間隔を空けるかを返す。
func (r Reason) WaitsLongest() bool {
	return waitsLongest[r]
}

func (c *RelayConnection) moveTo(next State, reason Reason) error {
	if !slices.Contains(transitions[c.state], next) {
		return ErrInvalidTransition
	}

	c.state = next
	c.reason = reason

	return nil
}

func (r Reason) valid() bool {
	_, ok := waitsLongest[r]

	return ok
}
