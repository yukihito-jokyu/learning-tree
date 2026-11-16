package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	acp "github.com/coder/acp-go-sdk"

	"learningtree/pc/internal/agents"
)

// codexConfig は Codex の部品に渡す設定（D007）。学習者の設定の道具やプラグインを読み込ませない。
const codexConfig = `{"features":{"plugins":false,"apps":false,"browser_use":false,"browser_use_external":false,"computer_use":false,"in_app_browser":false,"hooks":false,"image_generation":false,"remote_plugin":false,"skill_mcp_dependency_install":false,"goals":false}}`

// Config は 1 つの依頼のセッションを開くのに要る値。
type Config struct {
	Kind      agents.Kind
	AgentsDir string // 取り込んだ部品の場所
	CodexHome string // アプリ用の CODEX_HOME（auth.json だけを学習者のものへのリンクにする）
	AgentHome string // Codex に渡す空の HOME
	OutDir    string // 出力先のフォルダ（作業の場所）
	Self      string // アプリの実行ファイル（道具のサーバーとして起動させる）
	CoreURL   string // 127.0.0.1 の受け口
	ToolKey   string // 依頼ごとの一度だけの鍵
}

// Event は画面やログに渡す進み具合。
type Event struct {
	Type  string // tool_call・permission・message
	Title string
	Kind  string
	Allow bool
	Why   string
	Text  string
}

// Session は開いたセッション。
type Session struct {
	cmd  *exec.Cmd
	conn *acp.ClientSideConnection
	id   acp.SessionId
	cl   *client
}

// Start は部品を起動し、initialize・session/new・session/set_mode まで行う。
func Start(ctx context.Context, cfg Config, onEvent func(Event)) (*Session, error) {
	out, err := filepath.EvalSymlinks(cfg.OutDir)
	if err != nil {
		return nil, fmt.Errorf("出力先のフォルダ: %w", err)
	}
	cfg.OutDir = out
	cmd := exec.Command(agents.Bin(cfg.AgentsDir, cfg.Kind))
	cmd.Dir = cfg.OutDir
	cmd.Env = os.Environ()
	mode := "default"
	var meta map[string]any
	switch cfg.Kind {
	case agents.Claude:
		// 学習者の設定（フック・CLAUDE.md・プラグイン）と claude.ai のコネクターを読み込ませない（D007）。
		cmd.Env = append(cmd.Env, "ENABLE_CLAUDEAI_MCP_SERVERS=false")
		meta = map[string]any{"claudeCode": map[string]any{"options": map[string]any{"settingSources": []string{}}}}
	case agents.Codex:
		mode = "workspace-write"
		if err := linkCodexAuth(cfg.CodexHome); err != nil {
			return nil, err
		}
		cmd.Env = append(cmd.Env, "CODEX_HOME="+cfg.CodexHome, "HOME="+cfg.AgentHome, "CODEX_CONFIG="+codexConfig)
	default:
		return nil, fmt.Errorf("知らない AI: %s", cfg.Kind)
	}
	setProcessGroup(cmd)
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("部品を起動できない: %w", err)
	}
	cl := &client{kind: cfg.Kind, out: cfg.OutDir, titles: map[string]string{}, onEvent: onEvent}
	conn := acp.NewClientSideConnection(cl, stdin, stdout)
	s := &Session{cmd: cmd, conn: conn, cl: cl}
	if _, err := conn.Initialize(ctx, acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber, ClientCapabilities: acp.ClientCapabilities{}}); err != nil {
		s.Close()
		return nil, fmt.Errorf("initialize: %w", err)
	}
	ns, err := conn.NewSession(ctx, acp.NewSessionRequest{Meta: meta, Cwd: cfg.OutDir, McpServers: []acp.McpServer{{Stdio: &acp.McpServerStdio{
		Name: "learning-tree", Command: cfg.Self, Args: []string{"mcp"},
		Env: []acp.EnvVariable{{Name: "LT_CORE", Value: cfg.CoreURL}, {Name: "LT_KEY", Value: cfg.ToolKey}},
	}}}})
	if err != nil {
		s.Close()
		return nil, fmt.Errorf("session/new: %w", err)
	}
	s.id = ns.SessionId
	// 始まりのモードのまま指示文を送らない（D003）。
	if _, err := conn.SetSessionMode(ctx, acp.SetSessionModeRequest{SessionId: ns.SessionId, ModeId: acp.SessionModeId(mode)}); err != nil {
		s.Close()
		return nil, fmt.Errorf("session/set_mode: %w", err)
	}
	return s, nil
}

// Prompt は指示文を送り、終わるまで待って stopReason を返す。
func (s *Session) Prompt(ctx context.Context, text string) (string, error) {
	r, err := s.conn.Prompt(ctx, acp.PromptRequest{SessionId: s.id, Prompt: []acp.ContentBlock{acp.TextBlock(text)}})
	return string(r.StopReason), err
}

// Cancel は session/cancel を送る（IF022）。
func (s *Session) Cancel(ctx context.Context) error {
	return s.conn.Cancel(ctx, acp.CancelNotification{SessionId: s.id})
}

// Answer は作成の AI の文の答えをつないで返す。
func (s *Session) Answer() string {
	s.cl.mu.Lock()
	defer s.cl.mu.Unlock()
	return s.cl.answer.String()
}

// Close は部品をプロセスグループごと止める（F021）。
func (s *Session) Close() {
	killProcessGroup(s.cmd)
	_ = s.cmd.Wait() // 止めた後の終了値は使わない
}

func linkCodexAuth(codexHome string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	link := filepath.Join(codexHome, "auth.json")
	if _, err := os.Lstat(link); err == nil {
		return nil
	}
	return os.Symlink(filepath.Join(home, ".codex", "auth.json"), link)
}

type client struct {
	kind    agents.Kind
	out     string
	mu      sync.Mutex
	titles  map[string]string
	answer  strings.Builder
	onEvent func(Event)
}

func (c *client) emit(e Event) {
	if c.onEvent != nil {
		c.onEvent(e)
	}
}

func (c *client) RequestPermission(_ context.Context, p acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	r := Request{}
	if p.ToolCall.Kind != nil {
		r.Kind = string(*p.ToolCall.Kind)
	}
	if p.ToolCall.Title != nil {
		r.Title = *p.ToolCall.Title
	}
	for _, l := range p.ToolCall.Locations {
		r.Locations = append(r.Locations, l.Path)
	}
	c.mu.Lock()
	r.PrevTitle = c.titles[string(p.ToolCall.ToolCallId)]
	c.mu.Unlock()
	allow, why := Decide(c.kind, c.out, r)
	c.emit(Event{Type: "permission", Title: r.Title + r.PrevTitle, Kind: r.Kind, Allow: allow, Why: why})
	want := acp.PermissionOptionKindRejectOnce
	if allow {
		want = acp.PermissionOptionKindAllowOnce
	}
	for _, o := range p.Options {
		if o.Kind == want {
			return acp.RequestPermissionResponse{Outcome: acp.RequestPermissionOutcome{Selected: &acp.RequestPermissionOutcomeSelected{OptionId: o.OptionId}}}, nil
		}
	}
	return acp.RequestPermissionResponse{Outcome: acp.RequestPermissionOutcome{Cancelled: &acp.RequestPermissionOutcomeCancelled{}}}, nil
}

func (c *client) SessionUpdate(_ context.Context, n acp.SessionNotification) error {
	u := n.Update
	switch {
	case u.AgentMessageChunk != nil && u.AgentMessageChunk.Content.Text != nil:
		c.mu.Lock()
		c.answer.WriteString(u.AgentMessageChunk.Content.Text.Text)
		c.mu.Unlock()
	case u.ToolCall != nil:
		c.mu.Lock()
		c.titles[string(u.ToolCall.ToolCallId)] = u.ToolCall.Title
		c.mu.Unlock()
		raw, _ := json.Marshal(u.ToolCall.RawInput)
		c.emit(Event{Type: "tool_call", Title: u.ToolCall.Title, Kind: string(u.ToolCall.Kind), Text: string(raw)})
	case u.ToolCallUpdate != nil && u.ToolCallUpdate.Title != nil && *u.ToolCallUpdate.Title != "":
		c.mu.Lock()
		c.titles[string(u.ToolCallUpdate.ToolCallId)] = *u.ToolCallUpdate.Title
		c.mu.Unlock()
	}
	return nil
}

// 作成の AI にはファイルと端末をクライアント側で渡さない（clientCapabilities で無効にしてある）。
func (c *client) WriteTextFile(context.Context, acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error) {
	return acp.WriteTextFileResponse{}, fmt.Errorf("not supported")
}
func (c *client) ReadTextFile(context.Context, acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error) {
	return acp.ReadTextFileResponse{}, fmt.Errorf("not supported")
}
func (c *client) CreateTerminal(context.Context, acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	return acp.CreateTerminalResponse{}, fmt.Errorf("not supported")
}
func (c *client) KillTerminal(context.Context, acp.KillTerminalRequest) (acp.KillTerminalResponse, error) {
	return acp.KillTerminalResponse{}, fmt.Errorf("not supported")
}
func (c *client) ReleaseTerminal(context.Context, acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	return acp.ReleaseTerminalResponse{}, fmt.Errorf("not supported")
}
func (c *client) TerminalOutput(context.Context, acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error) {
	return acp.TerminalOutputResponse{}, fmt.Errorf("not supported")
}
func (c *client) WaitForTerminalExit(context.Context, acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error) {
	return acp.WaitForTerminalExitResponse{}, fmt.Errorf("not supported")
}
