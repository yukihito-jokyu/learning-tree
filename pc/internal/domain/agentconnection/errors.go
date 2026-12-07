package agentconnection

import (
	"errors"
	"time"
)

// 作成の AI とのつながりの集約のエラー。
var (
	ErrInvalidAgent      = errors.New("agentconnection: invalid agent")
	ErrInvalidModel      = errors.New("agentconnection: invalid model")
	ErrInvalidReason     = errors.New("agentconnection: invalid reason")
	ErrInvalidTransition = errors.New("agentconnection: invalid transition")
	ErrInvalidTool       = errors.New("agentconnection: invalid tool")
	ErrInvalidSection    = errors.New("agentconnection: invalid section")
	ErrInvalidDeck       = errors.New("agentconnection: invalid deck")
	ErrInvalidTitle      = errors.New("agentconnection: invalid title")
	ErrInvalidScenes     = errors.New("agentconnection: invalid scenes")
	ErrInvalidPage       = errors.New("agentconnection: invalid page")
	ErrInvalidSSML       = errors.New("agentconnection: invalid ssml")
	ErrInvalidText       = errors.New("agentconnection: invalid text")
	ErrInvalidOut        = errors.New("agentconnection: invalid out")
)

// ConnectError は、つなげなかったことと、その理由。作成の AI とのつなぎ（adapter/acp）が返し、usecase が理由を読む。
type ConnectError struct {
	Reason Reason
	Err    error
}

func (e *ConnectError) Error() string {
	if e.Err == nil {
		return "agentconnection: connect failed: " + string(e.Reason)
	}

	return "agentconnection: connect failed: " + string(e.Reason) + ": " + e.Err.Error()
}

func (e *ConnectError) Unwrap() error { return e.Err }

// SessionFailure は、作成の AI のセッションが答えを返せなかった理由（設計書の「作成のAIのセッションで指示文を送る」の failed の reason と usage_limited）。
type SessionFailure string

// セッションが答えを返せなかった理由。
const (
	// FailureDisconnected は、接続の部品が終わったか、つながっていなかった。
	FailureDisconnected SessionFailure = "disconnected"
	// FailureRPCError は、JSON-RPC のエラーが返った。
	FailureRPCError SessionFailure = "rpc_error"
	// FailureLoginRequired は、-32000（Authentication required）が返った。そのAIの接続はログインが要るとして切る。
	FailureLoginRequired SessionFailure = "login_required"
	// FailureUsageLimited は、作成の AI が利用の上限に当たった。依頼は失敗にせず待ちに戻す。
	FailureUsageLimited SessionFailure = "usage_limited"
	// FailureModelUnavailable は、依頼のモデルに変えられなかった（モデルの項目が無い、session/set_config_option がエラーを返した、
	// 答えの今の値が依頼のモデルと違う）。指示文は送っていない。
	FailureModelUnavailable SessionFailure = "model_unavailable"
)

// SessionError は、セッションが答えを返せなかったことと、その理由。作成の AI とのつなぎ（adapter/acp）が返し、処理役が理由を読む。
// ResetAt は FailureUsageLimited のときの上限が戻る時刻で、答えから読めなければゼロの値。
type SessionError struct {
	Failure SessionFailure
	ResetAt time.Time
	Err     error
}

func (e *SessionError) Error() string {
	if e.Err == nil {
		return "agentconnection: session failed: " + string(e.Failure)
	}

	return "agentconnection: session failed: " + string(e.Failure) + ": " + e.Err.Error()
}

func (e *SessionError) Unwrap() error { return e.Err }
