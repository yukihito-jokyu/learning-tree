package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	sdk "github.com/coder/acp-go-sdk"
)

// authStatusUpdateMethod は、Claude Code と Codex の部品が、自分のログインを知らせる拡張の知らせ。
const authStatusUpdateMethod = "_auth/status_update"

// errNotSupported は、つながりを保つだけの今は受けない要求に返す。部品には、能力を何も持たないと名乗っている。
var errNotSupported = errors.New("acp: not supported")

var (
	_ sdk.Client                         = (*handler)(nil)
	_ sdk.ExtensionMethodHandler         = (*handler)(nil)
	_ sdk.ClientUnstableAuthStatusUpdate = (*handler)(nil)
)

// handler は、部品からの要求と知らせを受ける。つながりを保つだけの今は、ログインの知らせだけを読む。
// セッション・許可の要求・ファイルと端末の要求は、作成の処理役（#31）と許可の要求（#32）で受ける。
type handler struct {
	authKinds chan string
}

// authStatusUpdate は、_auth/status_update の中身のうち、読む項目。
type authStatusUpdate struct {
	AuthStatus authStatus `json:"authStatus"`
}

// authStatus は、部品のログイン。Kind は account・api_key・gateway・external・none のどれか。
type authStatus struct {
	Kind string `json:"kind"`
}

func newHandler() *handler {
	return &handler{authKinds: make(chan string, 1)}
}

// HandleExtensionMethod は、_auth/status_update の kind を、まだ読まれていなければ渡す。
func (h *handler) HandleExtensionMethod(_ context.Context, method string, params json.RawMessage) (any, error) {
	if method != authStatusUpdateMethod {
		return nil, errNotSupported
	}

	var update authStatusUpdate
	if err := json.Unmarshal(params, &update); err != nil {
		return nil, fmt.Errorf("decode auth status: %w", err)
	}

	select {
	case h.authKinds <- update.AuthStatus.Kind:
	default:
		// 初めの1つだけを確かめに使う
	}

	// 知らせなので、答えは捨てられる
	return struct{}{}, nil
}

// UnstableAuthStatusUpdate は、ACP の auth/status_update を受けて捨てる。ログインは _auth/status_update の kind で見る。
func (*handler) UnstableAuthStatusUpdate(context.Context, sdk.UnstableAuthStatusUpdateNotification) error {
	return nil
}

// CompleteElicitation は、入力の求めの終わりを受けない。
func (*handler) CompleteElicitation(context.Context, sdk.CompleteElicitationNotification) error {
	return errNotSupported
}

// CreateElicitation は、入力の求めを受けない。
func (*handler) CreateElicitation(
	context.Context,
	sdk.CreateElicitationRequest,
) (sdk.CreateElicitationResponse, error) {
	return sdk.CreateElicitationResponse{}, errNotSupported
}

// ReadTextFile は、ファイルの読み取りの要求を受けない。
func (*handler) ReadTextFile(context.Context, sdk.ReadTextFileRequest) (sdk.ReadTextFileResponse, error) {
	return sdk.ReadTextFileResponse{}, errNotSupported
}

// WriteTextFile は、ファイルの書き込みの要求を受けない。
func (*handler) WriteTextFile(context.Context, sdk.WriteTextFileRequest) (sdk.WriteTextFileResponse, error) {
	return sdk.WriteTextFileResponse{}, errNotSupported
}

// RequestPermission は、許可の要求を受けない（#32 で答える）。
func (*handler) RequestPermission(
	context.Context,
	sdk.RequestPermissionRequest,
) (sdk.RequestPermissionResponse, error) {
	return sdk.RequestPermissionResponse{}, errNotSupported
}

// SessionUpdate は、セッションの進み具合の知らせを捨てる（#31 で読む）。
func (*handler) SessionUpdate(context.Context, sdk.SessionNotification) error {
	return nil
}

// CreateTerminal は、端末の要求を受けない。
func (*handler) CreateTerminal(context.Context, sdk.CreateTerminalRequest) (sdk.CreateTerminalResponse, error) {
	return sdk.CreateTerminalResponse{}, errNotSupported
}

// KillTerminal は、端末の要求を受けない。
func (*handler) KillTerminal(context.Context, sdk.KillTerminalRequest) (sdk.KillTerminalResponse, error) {
	return sdk.KillTerminalResponse{}, errNotSupported
}

// TerminalOutput は、端末の要求を受けない。
func (*handler) TerminalOutput(context.Context, sdk.TerminalOutputRequest) (sdk.TerminalOutputResponse, error) {
	return sdk.TerminalOutputResponse{}, errNotSupported
}

// ReleaseTerminal は、端末の要求を受けない。
func (*handler) ReleaseTerminal(context.Context, sdk.ReleaseTerminalRequest) (sdk.ReleaseTerminalResponse, error) {
	return sdk.ReleaseTerminalResponse{}, errNotSupported
}

// WaitForTerminalExit は、端末の要求を受けない。
func (*handler) WaitForTerminalExit(
	context.Context,
	sdk.WaitForTerminalExitRequest,
) (sdk.WaitForTerminalExitResponse, error) {
	return sdk.WaitForTerminalExitResponse{}, errNotSupported
}
