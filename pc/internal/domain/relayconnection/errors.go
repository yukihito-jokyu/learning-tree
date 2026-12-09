package relayconnection

import "errors"

// 取り次ぎ役とのつながりの集約のエラー。
var (
	ErrInvalidReason     = errors.New("relayconnection: invalid reason")
	ErrInvalidTransition = errors.New("relayconnection: invalid transition")
)

// ConnectError は、つなげなかったことと、その理由。取り次ぎ役とのつなぎ（adapter/relay）が返し、usecase が理由を読む。
type ConnectError struct {
	Reason Reason
	Err    error
}

func (e *ConnectError) Error() string {
	if e.Err == nil {
		return "relayconnection: connect failed: " + string(e.Reason)
	}

	return "relayconnection: connect failed: " + string(e.Reason) + ": " + e.Err.Error()
}

func (e *ConnectError) Unwrap() error { return e.Err }
