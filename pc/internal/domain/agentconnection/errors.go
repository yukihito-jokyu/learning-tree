package agentconnection

import "errors"

// 作成の AI とのつながりの集約のエラー。
var (
	ErrInvalidAgent      = errors.New("agentconnection: invalid agent")
	ErrInvalidReason     = errors.New("agentconnection: invalid reason")
	ErrInvalidTransition = errors.New("agentconnection: invalid transition")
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
