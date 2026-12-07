// Package acp は、作成の AI（Claude Code・Codex）の接続の部品を子のプロセスとして起動し、Agent Client Protocol でつなぐ。
package acp

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// clientName は、初めのやり取りで部品に名乗る名前。
	clientName = "learning-tree"

	// initializeTimeout は、初めのやり取り（initialize）の答えを待つ上限。
	initializeTimeout = 60 * time.Second
	// authStatusWait は、initialize の後に _auth/status_update を待つ上限。Claude Code は
	// claude auth status の確かめを5秒で打ち切るので、それより長くする。届かなければ確かめられないとして、つながったことにする。
	authStatusWait = 15 * time.Second
	// waitDelay は、部品を止めた後に、標準入出力が閉じるのを待つ上限。
	waitDelay = 3 * time.Second

	// authKindNone は、_auth/status_update の kind のうち、ログインしていないことを表す値。
	authKindNone = "none"
)

var (
	_ usecase.AgentClient        = (*Client)(nil)
	_ usecase.AgentSessionClient = (*Client)(nil)
)

// partsDir は、取り込む場所の中の、接続の部品のフォルダ。
var partsDir = filepath.Join("node_modules", "@agentclientprotocol")

// entries は、作成の AI ごとの、取り込んだ部品の中の起動する JavaScript のファイル。
var entries = map[agentconnection.Agent]string{
	agentconnection.AgentClaudeCode: filepath.Join(partsDir, "claude-agent-acp", "dist", "index.js"),
	agentconnection.AgentCodex:      filepath.Join(partsDir, "codex-acp", "dist", "index.js"),
}

var (
	errNotLoggedIn = errors.New("acp: not logged in")
	errAgentExited = errors.New("acp: agent exited")
	// errUsageLimited は、作成の AI が利用の上限に当たったと言って止まったこと。
	errUsageLimited = errors.New("acp: usage limit reached")
)

// ToolServer は、作成の AI に渡すアプリの道具のサーバーの起動の仕方。Command が空なら道具を渡さない。
type ToolServer struct {
	// Command と Args は、道具のサーバーとして起動するアプリの実行ファイルの絶対パスと引数。
	Command string
	Args    []string
	// URL は、中核の道具の受け口の住所（http://127.0.0.1:<ポート>）。
	URL string
	// KeyDir は、一度だけの鍵のファイルを置くフォルダ（アプリのデータの一時の場所）。空なら OS の一時のフォルダに置く。
	KeyDir string
}

// Dirs は、Client が使うフォルダ。
type Dirs struct {
	// Agents は、接続の部品を取り込む場所。
	Agents string
	// Data は、アプリのデータのフォルダ。モデルの一覧を読む使い捨てのセッションの作業の場所にする。
	Data string
}

// Client は、作成の AI の接続の部品を取り込み、起動してつなぐ。
type Client struct {
	dirs    Dirs
	shell   string
	homeDir string
	environ []string
	tools   ToolServer

	// installMu は、2つの作成の AI が同時に取り込まないようにする。
	installMu sync.Mutex

	// liveMu は live を守る。live は、つながっている作成の AI ごとの接続。セッションはこの上で開く。
	liveMu sync.Mutex
	live   map[agentconnection.Agent]*liveConn
}

// NewClient は Client を作る。dirs は部品を取り込む場所とアプリのデータのフォルダ、shell は node を探す学習者のログインシェル、
// homeDir は学習者のホームのフォルダ、environ は部品に渡す環境変数の元、tools はセッションに渡すアプリの道具のサーバー。
func NewClient(dirs Dirs, shell, homeDir string, environ []string, tools ToolServer) *Client {
	return &Client{
		dirs:    dirs,
		shell:   shell,
		homeDir: homeDir,
		environ: environ,
		tools:   tools,
		live:    make(map[agentconnection.Agent]*liveConn, len(entries)),
	}
}

// Connect は、agent の接続の部品を起動し、初めのやり取りとログインの確かめをする。
// 部品は、学習者のログインシェルで見つけた node で、取り込んだ場所から起動する。初めて使うときは npm ci で取り込む。
// つながったら、部品が終わるまでセッションを開ける接続として持つ。
func (c *Client) Connect(ctx context.Context, agent agentconnection.Agent) (<-chan agentconnection.Reason, error) {
	node, path, err := c.findNode(ctx)
	if err != nil {
		return nil, &agentconnection.ConnectError{Reason: agentconnection.ReasonNodeNotFound, Err: err}
	}

	if installErr := c.install(ctx, node, path); installErr != nil {
		return nil, &agentconnection.ConnectError{Reason: agentconnection.ReasonInstallFailed, Err: installErr}
	}

	procCtx, stop := context.WithCancel(ctx)

	cmd, err := c.command(procCtx, agent, node, path)
	if err != nil {
		stop()

		return nil, &agentconnection.ConnectError{Reason: agentconnection.ReasonStartFailed, Err: err}
	}

	proc, conn, err := start(cmd)
	if err != nil {
		stop()

		return nil, &agentconnection.ConnectError{Reason: agentconnection.ReasonStartFailed, Err: err}
	}

	if err = handshake(procCtx, conn, proc); err != nil {
		stop()
		<-proc.exited

		return nil, err
	}

	lc := newLiveConn(agent, cmd, proc, conn, stop)
	lc.tools = c.tools

	return c.keepLive(agent, lc), nil
}

// keepLive は、つながった接続を持ち、部品が終わったら外して、つながらなくなった理由を送る。
func (c *Client) keepLive(agent agentconnection.Agent, lc *liveConn) <-chan agentconnection.Reason {
	c.liveMu.Lock()
	c.live[agent] = lc
	c.liveMu.Unlock()

	reasons := make(chan agentconnection.Reason, 1)

	go func() {
		<-lc.proc.exited

		c.liveMu.Lock()
		if c.live[agent] == lc {
			delete(c.live, agent)
		}
		c.liveMu.Unlock()

		// 部品が終わったら、もう止めるものは無い
		lc.stop()

		reasons <- lc.exitReason()

		close(reasons)
	}()

	return reasons
}

// process は、起動した部品のプロセス。exited は終わると閉じ、閉じた後は err に終わり方が入る。
type process struct {
	exited chan struct{}
	err    error
}

// exitError は、部品が終わっていれば、その終わり方を返す。
func (p *process) exitError() error {
	select {
	case <-p.exited:
		return fmt.Errorf("%w: %w", errAgentExited, p.err)
	default:
		return nil
	}
}

// start は、部品を起動し、標準入出力で Agent Client Protocol の接続を作る。
func start(cmd *exec.Cmd) (*process, *conversation, error) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("open stdin: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("open stdout: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("start agent: %w", err)
	}

	proc := &process{exited: make(chan struct{})}

	go func() {
		proc.err = cmd.Wait()
		close(proc.exited)
	}()

	h := newHandler()

	return proc, &conversation{conn: sdk.NewClientSideConnection(h, stdin, stdout), handler: h}, nil
}

// conversation は、部品との接続と、部品からの知らせの受け手。
type conversation struct {
	conn    *sdk.ClientSideConnection
	handler *handler
}

// handshake は、初めのやり取りをして、_auth/status_update の kind でログインを確かめる。
func handshake(ctx context.Context, c *conversation, proc *process) error {
	initCtx, cancel := context.WithTimeout(ctx, initializeTimeout)
	defer cancel()

	_, err := c.conn.Initialize(initCtx, sdk.InitializeRequest{
		ProtocolVersion: sdk.ProtocolVersionNumber,
		ClientInfo:      &sdk.Implementation{Name: clientName, Version: "1"},
	})
	if err != nil {
		if exitErr := proc.exitError(); exitErr != nil {
			return &agentconnection.ConnectError{Reason: agentconnection.ReasonStartFailed, Err: exitErr}
		}

		return &agentconnection.ConnectError{
			Reason: agentconnection.ReasonHandshakeFailed,
			Err:    fmt.Errorf("initialize: %w", err),
		}
	}

	wait := time.NewTimer(authStatusWait)
	defer wait.Stop()

	select {
	case kind := <-c.handler.authKinds:
		if kind == authKindNone {
			return &agentconnection.ConnectError{Reason: agentconnection.ReasonLoginRequired, Err: errNotLoggedIn}
		}

	case <-wait.C:
		// 確かめられないときは何も届かない。ログインしていないとは言えないので、つながったことにする
	case <-proc.exited:
		return &agentconnection.ConnectError{Reason: agentconnection.ReasonStartFailed, Err: proc.exitError()}
	case <-ctx.Done():
		return fmt.Errorf("wait auth status: %w", ctx.Err())
	}

	return nil
}
