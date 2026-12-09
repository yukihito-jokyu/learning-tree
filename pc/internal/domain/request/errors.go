package request

import "errors"

// 作成の依頼の集約のエラー。
var (
	ErrInvalidKind          = errors.New("request: invalid kind")
	ErrInvalidTemplateID    = errors.New("request: invalid template id")
	ErrInvalidDescription   = errors.New("request: invalid description")
	ErrInvalidAgent         = errors.New("request: invalid agent")
	ErrInvalidModel         = errors.New("request: invalid model")
	ErrInvalidErrorSummary  = errors.New("request: invalid error summary")
	ErrInvalidRequestID     = errors.New("request: invalid request id")
	ErrInvalidDirection     = errors.New("request: invalid direction")
	ErrInvalidInstruction   = errors.New("request: invalid instruction")
	ErrInvalidFormats       = errors.New("request: invalid formats")
	ErrInvalidUploadFile    = errors.New("request: invalid upload file")
	ErrInvalidYouTubeChange = errors.New("request: invalid youtube change")
	// ErrInvalidClientRequestID は、スマホが作った依頼の UUID（client_request_id）が UUID でないことを表す。
	ErrInvalidClientRequestID = errors.New("request: invalid client request id")
	ErrNotFound               = errors.New("request: not found")
	ErrInvalidTransition      = errors.New("request: invalid transition")
)
