package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// cancelWait は、session/cancel を送ってから session/prompt が返るのを待つ上限（終了の手順8の5秒）。
	// 過ぎても返らなければ部品を止める。
	cancelWait = 5 * time.Second
	// requestCancelWait は、学習者が依頼を取り消したときに待つ上限（設計書の「作成のAIに取り消しを送る」の10秒）。
	requestCancelWait = 10 * time.Second
	// setupTimeout は、session/new と session/set_mode の答えを待つ上限。
	setupTimeout = 60 * time.Second
	// keyFileMode は、一度だけの鍵のファイルの権限。学習者だけが読める。
	keyFileMode = 0o600

	// codeAuthRequired は、ログインしていないときに部品が返す JSON-RPC のエラーの番号（Authentication required）。
	codeAuthRequired = -32000
)

// sessionModes は、セッションを開いた直後に切り替えるモード（設計書の判断「作成のAIの許可の要求には…」）。
// Claude Code は default、Codex は workspace-write にし、始まりのモード（auto と agent）のまま指示文を送らない。
var sessionModes = map[agentconnection.Agent]sdk.SessionModeId{
	agentconnection.AgentClaudeCode: "default",
	agentconnection.AgentCodex:      "workspace-write",
}

// usageLimitLine は、作成の AI が利用の上限に当たったと読む1行。設計書 IF020 の「U033 が決まるまでの暫定の見分け方」で、
// 行全体が Claude Code の「Claude AI usage limit reached|<戻る時刻の UNIX 秒（10けた）>」のときだけ上限とみなす。
// 見るのは JSON-RPC のエラーと end_turn 以外の答えだけで、end_turn で作り終えた答えは上限とみなさない。
var usageLimitLine = regexp.MustCompile(`^Claude AI usage limit reached\|(\d{10})$`)

var errNotConnected = errors.New("acp: not connected")

// liveConn は、つながっている1つの作成の AI の接続。部品が終わるまでセッションを1つずつ開ける。
type liveConn struct {
	agent agentconnection.Agent
	cmd   *exec.Cmd
	proc  *process
	conv  *conversation
	stop  func()
	// tools は、セッションに渡すアプリの道具のサーバー。
	tools ToolServer

	// sessionMu は、セッションを1つずつ開く。
	sessionMu sync.Mutex
	// loginRequired は、セッションでログインが要ると分かったか。部品が終わったときの理由にする。
	loginRequired atomic.Bool
}

func newLiveConn(agent agentconnection.Agent, cmd *exec.Cmd, proc *process, conv *conversation, stop func()) *liveConn {
	return &liveConn{agent: agent, cmd: cmd, proc: proc, conv: conv, stop: stop}
}

// exitReason は、部品が終わったときの、つながらなくなった理由を返す。
func (lc *liveConn) exitReason() agentconnection.Reason {
	if lc.loginRequired.Load() {
		return agentconnection.ReasonLoginRequired
	}

	return agentconnection.ReasonExited
}

// kill は、部品の子孫が別のプロセスグループで動かす命令まで止めてから、部品をプロセスグループごと止める（#8 の試し）。
// 部品が終わると、つながりの見張りがつなぎ直す。
func (lc *liveConn) kill() {
	if lc.cmd.Process != nil {
		killDescendantGroups(lc.cmd.Process.Pid)
	}

	lc.stop()
}

// Connected は、agent の接続がつながっていて、セッションを開けるかを返す。
func (c *Client) Connected(agent agentconnection.Agent) bool {
	return c.liveConn(agent) != nil
}

// Prompt は、依頼ごとの新しいセッションを開いてモードを決め、指示文を送り、答えが返るまで待つ（設計書の「作成のAIのセッションで指示文を送る」）。
// ctx が止まったら session/cancel を送り、cancelWait まで待つ。許可の要求を断ったときもセッションを止める。
// どちらも、止めた後は部品の子孫まで止めてつなぎ直す（#8 の試しで、取り消しの後も命令のプロセスが残ったため）。
func (c *Client) Prompt(
	ctx context.Context,
	in usecase.AgentPrompt,
	onUpdate func(usecase.AgentUpdate),
) (*usecase.AgentResult, error) {
	lc := c.liveConn(in.Agent)
	if lc == nil {
		return nil, &agentconnection.SessionError{Failure: agentconnection.FailureDisconnected, Err: errNotConnected}
	}

	lc.sessionMu.Lock()
	defer lc.sessionMu.Unlock()

	return runSession(ctx, lc, in, onUpdate)
}

func (c *Client) liveConn(agent agentconnection.Agent) *liveConn {
	c.liveMu.Lock()
	defer c.liveMu.Unlock()

	return c.live[agent]
}

// runSession は、1つのセッションを開いて指示文を送り、答えを読む。
func runSession(
	ctx context.Context,
	lc *liveConn,
	in usecase.AgentPrompt,
	onUpdate func(usecase.AgentUpdate),
) (*usecase.AgentResult, error) {
	keyFile, removeKey, err := writeToolKey(lc.tools, in.ToolKey)
	if err != nil {
		return nil, err
	}

	defer removeKey()

	id, err := openSession(ctx, lc, in, keyFile)
	if err != nil {
		return nil, err
	}

	s := newActiveSession(id, in.OutputFolder, ctx.Done(), onUpdate)
	lc.conv.handler.session.Store(s)

	defer lc.conv.handler.session.Store(nil)

	type answer struct {
		resp sdk.PromptResponse
		err  error
	}

	answers := make(chan answer, 1)

	go func() {
		// 取り消しは session/cancel で伝えるので、答えを待つ間は ctx で止めない
		resp, err := lc.conv.conn.Prompt(context.WithoutCancel(ctx), sdk.PromptRequest{
			SessionId: id,
			Prompt:    []sdk.ContentBlock{sdk.TextBlock(in.Text)},
		})
		answers <- answer{resp: resp, err: err}
	}()

	select {
	case a := <-answers:
		s.flush()

		if s.rejected() != "" {
			// 断った後のターンの終わり方（Codex は取り消しの終わり方、Claude Code は end_turn）にかかわらず失敗にする
			lc.kill()

			return &usecase.AgentResult{StopReason: string(a.resp.StopReason), Rejected: s.rejected()}, nil
		}

		return answerOf(lc, s, a.resp, a.err)

	case <-lc.proc.exited:
		return nil, disconnected(lc)
	case <-s.rejectedCh:
	case <-ctx.Done():
	}

	// 許可の要求を断ったか、ctx が止まった。セッションを止め、返るのを待ってから部品を止める
	//nolint:errcheck // 送れなくても、この後に待ってから部品を止めるので結果は同じ
	_ = lc.conv.conn.Cancel(context.WithoutCancel(ctx), sdk.CancelNotification{SessionId: id})

	waitStopped(answers, lc.proc.exited, cancelWaitOf(ctx), in.Shutdown)

	s.flush()
	lc.kill()

	return &usecase.AgentResult{StopReason: string(sdk.StopReasonCancelled), Rejected: s.rejected()}, nil
}

// waitStopped は、session/cancel を送った後、答え（answers）か部品の終わり（exited）を、上限 first まで待つ。
// 待っている間に PC アプリの終了（shutdown）が来たら、上限を待ち始めた時から終了の手順8の5秒（cancelWait）に縮める。
// 依頼の取り消しの10秒を待っている間に閉じても、終了の5秒を守るため。
func waitStopped[T any](answers <-chan T, exited <-chan struct{}, first time.Duration, shutdown <-chan struct{}) {
	start := time.Now()

	wait := time.NewTimer(first)
	defer wait.Stop()

	for {
		select {
		case <-answers:
			return
		case <-exited:
			return
		case <-wait.C:
			return
		case <-shutdown:
			// 2度目は見ない（閉じた通り道は何度でも受け取れるため）
			shutdown = nil

			if left := cancelWait - time.Since(start); left < first-time.Since(start) {
				wait.Reset(max(left, 0))
			}
		}
	}
}

// cancelWaitOf は、セッションを止めてから返るのを待つ上限を返す。ctx を止めた理由が依頼の取り消しなら10秒、
// ほか（PC アプリの終了・許可の要求を断った）は5秒にする。
func cancelWaitOf(ctx context.Context) time.Duration {
	if errors.Is(context.Cause(ctx), usecase.ErrRequestCanceled) {
		return requestCancelWait
	}

	return cancelWait
}

// openSession は、session/new で作業の場所を渡してセッションを開き、session/set_mode でモードを決め、
// 依頼のモデルがあれば session/set_config_option で変える（selectModel）。
// mcpServers には、アプリの道具のサーバーを、依頼の ID と一度だけの鍵のファイルのパスを環境変数に載せて渡す。
func openSession(ctx context.Context, lc *liveConn, in usecase.AgentPrompt, keyFile string) (sdk.SessionId, error) {
	setupCtx, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()

	sess, err := lc.conv.conn.NewSession(
		setupCtx,
		newSessionRequest(lc.agent, in.Cwd, mcpServers(lc.tools, in.RequestID, keyFile)),
	)
	if err != nil {
		return "", sessionErrorOf(lc, fmt.Errorf("session/new: %w", err), "")
	}

	_, err = lc.conv.conn.SetSessionMode(setupCtx, sdk.SetSessionModeRequest{
		SessionId: sess.SessionId,
		ModeId:    sessionModes[lc.agent],
	})
	if err != nil {
		return "", sessionErrorOf(lc, fmt.Errorf("session/set_mode: %w", err), "")
	}

	if err := selectModel(setupCtx, lc, sess.SessionId, sess.ConfigOptions, in.Model); err != nil {
		return "", err
	}

	return sess.SessionId, nil
}

// newSessionRequest は、session/new の要求を作る。Claude Code には、学習者の設定（フック・CLAUDE.md・プラグイン）を
// 読ませないよう settingSources を空にして渡す。
func newSessionRequest(agent agentconnection.Agent, cwd string, servers []sdk.McpServer) sdk.NewSessionRequest {
	req := sdk.NewSessionRequest{Cwd: cwd, McpServers: servers}
	if agent == agentconnection.AgentClaudeCode {
		req.Meta = sdk.Meta{"claudeCode": json.RawMessage(`{"options":{"settingSources":[]}}`)}
	}

	return req
}

// writeToolKey は、一度だけの鍵を、自分だけが読める 0700 のフォルダの 0600 のファイルに書き、そのパスと消す関数を返す。
// 鍵そのものを mcpServers の env に載せない。Claude Code の SDK は mcpServers を命令の引数 --mcp-config に載せ、
// macOS の ps はほかの利用者にもプロセスの引数を見せるため。道具のサーバーが決まっていなければ何も書かない。
func writeToolKey(tools ToolServer, key string) (string, func(), error) {
	if tools.Command == "" {
		return "", func() {}, nil
	}

	dir, err := os.MkdirTemp(tools.KeyDir, "tool-key-")
	if err != nil {
		return "", nil, fmt.Errorf("make tool key folder: %w", err)
	}

	remove := func() { _ = os.RemoveAll(dir) }

	path := filepath.Join(dir, "key")
	if err := os.WriteFile(path, []byte(key), keyFileMode); err != nil {
		remove()

		return "", nil, fmt.Errorf("write tool key: %w", err)
	}

	return path, remove, nil
}

// mcpServers は、session/new で渡す道具のサーバーを返す。道具のサーバーが決まっていなければ空にする。
func mcpServers(tools ToolServer, requestID, keyFile string) []sdk.McpServer {
	if tools.Command == "" {
		return []sdk.McpServer{}
	}

	return []sdk.McpServer{{Stdio: &sdk.McpServerStdio{
		Name:    toolServerName,
		Command: tools.Command,
		Args:    append([]string{}, tools.Args...),
		Env: []sdk.EnvVariable{
			{Name: envToolURL, Value: tools.URL},
			{Name: envToolKeyFile, Value: keyFile},
			{Name: envToolRequestID, Value: requestID},
		},
	}}}
}

// answerOf は、session/prompt の答えを、処理役に返す結果にする。end_turn 以外で終わり、最後の行が上限の1行なら上限とする。
// end_turn で作り終えた答えは、最後の行にかかわらず上限とみなさない。
func answerOf(lc *liveConn, s *activeSession, resp sdk.PromptResponse, err error) (*usecase.AgentResult, error) {
	if err != nil {
		return nil, sessionErrorOf(lc, fmt.Errorf("session/prompt: %w", err), s.last())
	}

	if resp.StopReason == sdk.StopReasonEndTurn {
		return &usecase.AgentResult{StopReason: string(resp.StopReason)}, nil
	}

	if reset, ok := usageLimitOf(s.last()); ok {
		return nil, &agentconnection.SessionError{
			Failure: agentconnection.FailureUsageLimited,
			ResetAt: reset,
			Err:     fmt.Errorf("%w: stop reason %s", errUsageLimited, resp.StopReason),
		}
	}

	return &usecase.AgentResult{StopReason: string(resp.StopReason)}, nil
}

// sessionErrorOf は、セッションのエラーを理由付きのエラーにする。ログインが要るときは、部品を止めて接続を
// ログインが要るとして切る（設計書の「作成のAIのセッションで指示文を送る」のエラーと終了値）。
func sessionErrorOf(lc *liveConn, err error, lastLine string) error {
	if lc.proc.exitError() != nil {
		return disconnected(lc)
	}

	reqErr, ok := errors.AsType[*sdk.RequestError](err)
	if !ok {
		return &agentconnection.SessionError{Failure: agentconnection.FailureDisconnected, Err: err}
	}

	if reqErr.Code == codeAuthRequired {
		lc.loginRequired.Store(true)
		lc.kill()

		return &agentconnection.SessionError{Failure: agentconnection.FailureLoginRequired, Err: err}
	}

	if reset, ok := usageLimitOf(reqErr.Message, dataText(reqErr.Data), lastLine); ok {
		return &agentconnection.SessionError{
			Failure: agentconnection.FailureUsageLimited,
			ResetAt: reset,
			Err:     err,
		}
	}

	return &agentconnection.SessionError{Failure: agentconnection.FailureRPCError, Err: err}
}

func disconnected(lc *liveConn) error {
	return &agentconnection.SessionError{Failure: agentconnection.FailureDisconnected, Err: lc.proc.exitError()}
}

// usageLimitOf は、texts のどれかの行全体が上限の1行（usageLimitLine）なら、そこに載った UNIX 秒を戻る時刻にして返す。
func usageLimitOf(texts ...string) (time.Time, bool) {
	for _, text := range texts {
		m := usageLimitLine.FindStringSubmatch(strings.TrimSpace(text))
		if m == nil {
			continue
		}

		sec, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			continue
		}

		return time.Unix(sec, 0).UTC(), true
	}

	return time.Time{}, false
}

// dataText は、JSON-RPC のエラーの data を文にする。JSON の文字列なら中身を、ほかはそのままの文を返す。
func dataText(data json.RawMessage) string {
	var text string
	if json.Unmarshal(data, &text) == nil {
		return text
	}

	return string(data)
}

// activeSession は、開いているセッション。作成の AI の文のかけらを行にまとめ、道具の呼出しの名前と、
// 許可の要求を断ったことを覚える。
type activeSession struct {
	id sdk.SessionId
	// folder は、許可の要求で読み書きを許す出力先のフォルダ。
	folder string
	// done は、取り消しか終了でセッションを止めると閉じる。
	done     <-chan struct{}
	onUpdate func(usecase.AgentUpdate)

	mu         sync.Mutex
	buf        strings.Builder
	lastLine   string
	toolNames  map[sdk.ToolCallId]string
	rejection  string
	rejectedCh chan struct{}
}

func newActiveSession(
	id sdk.SessionId,
	folder string,
	done <-chan struct{},
	onUpdate func(usecase.AgentUpdate),
) *activeSession {
	return &activeSession{
		id:         id,
		folder:     folder,
		done:       done,
		onUpdate:   onUpdate,
		toolNames:  map[sdk.ToolCallId]string{},
		rejectedCh: make(chan struct{}),
	}
}

// update は、進み具合の知らせを読む。文のかけらは改行までためて1行ずつ渡し、道具の呼出しはその前にためた文を渡してから渡す。
func (s *activeSession) update(u sdk.SessionUpdate) {
	switch {
	case u.AgentMessageChunk != nil && u.AgentMessageChunk.Content.Text != nil:
		s.write(u.AgentMessageChunk.Content.Text.Text)
	case u.ToolCall != nil:
		s.flush()

		name := u.ToolCall.Title
		if u.ToolCall.Name != nil && *u.ToolCall.Name != "" {
			name = *u.ToolCall.Name
		}

		s.mu.Lock()
		s.toolNames[u.ToolCall.ToolCallId] = name
		s.mu.Unlock()

		s.onUpdate(usecase.AgentUpdate{Kind: usecase.AgentUpdateTool, Text: name})
	}
}

func (s *activeSession) write(text string) {
	s.mu.Lock()
	s.buf.WriteString(text)

	all := s.buf.String()

	lines := strings.Split(all, "\n")

	s.buf.Reset()
	s.buf.WriteString(lines[len(lines)-1])

	complete := lines[:len(lines)-1]
	s.mu.Unlock()

	for _, line := range complete {
		s.emit(line)
	}
}

// flush は、改行を待たずに、ためた文を1行として渡す。
func (s *activeSession) flush() {
	s.mu.Lock()
	rest := s.buf.String()
	s.buf.Reset()
	s.mu.Unlock()

	s.emit(rest)
}

func (s *activeSession) emit(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	s.mu.Lock()
	s.lastLine = line
	s.mu.Unlock()

	s.onUpdate(usecase.AgentUpdate{Kind: usecase.AgentUpdateMessage, Text: line})
}

// allow は、許可の要求を許したことを渡す。
func (s *activeSession) allow(what string) {
	s.onUpdate(usecase.AgentUpdate{Kind: usecase.AgentUpdatePermission, Text: "許した: " + what})
}

// reject は、許可の要求を断ったことを覚えて渡す。最初の1回だけ、セッションを止める合図を送る。
func (s *activeSession) reject(what string) {
	s.mu.Lock()
	first := s.rejection == ""

	if first {
		s.rejection = what
	}
	s.mu.Unlock()

	s.onUpdate(usecase.AgentUpdate{Kind: usecase.AgentUpdatePermission, Text: "断った: " + what})

	if first {
		close(s.rejectedCh)
	}
}

// canceling は、取り消しか終了か、許可の要求を断ったことでセッションを止めているかを返す。
func (s *activeSession) canceling() bool {
	select {
	case <-s.done:
		return true
	case <-s.rejectedCh:
		return true
	default:
		return false
	}
}

// toolName は、tool_call の知らせで受けた道具の名前を返す。受けていなければ空を返す。
func (s *activeSession) toolName(id sdk.ToolCallId) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.toolNames[id]
}

func (s *activeSession) rejected() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.rejection
}

func (s *activeSession) last() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.lastLine
}

// describeToolCall は、許可を求められた操作を、ログに残す1行にする（種類・題・命令かパス）。
// 題が無ければ、道具の名前（toolName）を題にする。
func describeToolCall(tc sdk.ToolCallUpdate, toolName string) string {
	parts := []string{}

	if kind, ok := tc.Kind.Value(); ok {
		parts = append(parts, string(kind))
	}

	if title, ok := tc.Title.Value(); ok && title != "" {
		parts = append(parts, title)
	} else if toolName != "" {
		parts = append(parts, toolName)
	}

	if raw, ok := tc.RawInput.Value(); ok && len(raw) > 0 {
		parts = append(parts, string(raw))
	}

	if len(parts) == 0 {
		return string(tc.ToolCallId)
	}

	return strings.Join(parts, " ")
}

// rejectOutcome は、一度だけ断る選択肢を選んだ答えを返す。無ければ、いつも断る選択肢、それも無ければ取り消しで答える。
func rejectOutcome(options []sdk.PermissionOption) sdk.RequestPermissionOutcome {
	kinds := []sdk.PermissionOptionKind{sdk.PermissionOptionKindRejectOnce, sdk.PermissionOptionKindRejectAlways}
	for _, kind := range kinds {
		for _, o := range options {
			if o.Kind == kind {
				return sdk.NewRequestPermissionOutcomeSelected(o.OptionId)
			}
		}
	}

	return sdk.NewRequestPermissionOutcomeCancelled()
}
