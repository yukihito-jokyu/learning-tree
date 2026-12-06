//go:build !windows

package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fakeAgentEnv は、このテストの実行ファイルを、台本どおりに答える接続の部品として起こすための環境変数。値は台本の名前。
const (
	fakeAgentEnv = "LT_FAKE_ACP_AGENT"
	// fakeAgentDirEnv は、台本の部品が記録を書くフォルダ。
	fakeAgentDirEnv = "LT_FAKE_ACP_DIR"
)

func TestMain(m *testing.M) {
	if scenario := os.Getenv(fakeAgentEnv); scenario != "" {
		runFakeAgent(scenario, os.Getenv(fakeAgentDirEnv))
		os.Exit(0)
	}

	m.Run()
}

func TestRunSession(t *testing.T) {
	t.Parallel()

	tests := []sessionCase{
		{
			name:       "文のかけらを行にまとめ、道具の呼出しと一緒に渡し、end_turn を返す",
			scenario:   "end",
			wantResult: &usecase.AgentResult{StopReason: "end_turn"},
			wantUpdates: []string{
				"message 台本を書きます", "message 続き", "tool mcp__learning-tree__voice_speak", "message 終わり",
			},
		},
		{
			name:        "end_turn 以外で終わり、最後の行全体が上限の1行なら、上限と戻る時刻を返す",
			scenario:    "limit",
			wantFailure: agentconnection.FailureUsageLimited,
			wantResetAt: time.Unix(limitResetSec, 0).UTC(),
			wantUpdates: []string{"message " + limitLine},
		},
		{
			name:        "end_turn で作り終えたら、最後の行が上限の1行でも上限とみなさない",
			scenario:    "limit_end",
			wantResult:  &usecase.AgentResult{StopReason: "end_turn"},
			wantUpdates: []string{"message " + limitLine},
		},
		{
			name:        "end_turn で作り終えたら、最後の行に rate limit とあっても上限とみなさない",
			scenario:    "rate_end",
			wantResult:  &usecase.AgentResult{StopReason: "end_turn"},
			wantUpdates: []string{"message " + rateLine},
		},
		{
			name:        "end_turn 以外で終わっても、行全体が上限の1行でなければ上限とみなさない",
			scenario:    "rate_max",
			wantResult:  &usecase.AgentResult{StopReason: "max_tokens"},
			wantUpdates: []string{"message " + rateLine},
		},
		{
			name:        "JSON-RPC のエラーの data が上限の1行なら、上限と戻る時刻を返す",
			scenario:    "limit_rpc",
			wantFailure: agentconnection.FailureUsageLimited,
			wantResetAt: time.Unix(limitResetSec, 0).UTC(),
		},
		{
			name:        "JSON-RPC のエラーが rate limit の文でも、上限の1行でなければ JSON-RPC のエラーにする",
			scenario:    "rate_rpc",
			wantFailure: agentconnection.FailureRPCError,
		},
		{
			name:        "-32000 が返るとログインが要るとし、部品を止めて接続をログインが要るとして切る",
			scenario:    "auth",
			wantFailure: agentconnection.FailureLoginRequired,
			wantKilled:  true,
			wantReason:  agentconnection.ReasonLoginRequired,
		},
		{
			name:       "許可の要求は断り、セッションを止め、取り消しの終わり方で返っても断ったことを返す",
			scenario:   "reject",
			wantResult: &usecase.AgentResult{StopReason: string(sdk.StopReasonCancelled), Rejected: "execute rm -rf /"},
			wantUpdates: []string{
				"permission 断った: execute rm -rf /",
			},
			wantKilled: true,
			wantReason: agentconnection.ReasonExited,
		},
		{
			name:        "ctx を止めると session/cancel を送り、返らなければ待ってから、別のグループの命令ごと部品を止める",
			scenario:    "hang",
			cancelAfter: 500 * time.Millisecond,
			wantResult:  &usecase.AgentResult{StopReason: string(sdk.StopReasonCancelled)},
			wantKilled:  true,
			wantReason:  agentconnection.ReasonExited,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			lc, reasons := startFakeAgent(t, tt.scenario, dir)

			got, updates, err := tt.run(t, lc, dir)

			tt.checkOutcome(t, got, err)

			if !slices.Equal(updates, tt.wantUpdates) {
				t.Errorf("onUpdate = %q, want %q", updates, tt.wantUpdates)
			}

			tt.checkRecords(t, dir)
			tt.checkStopped(t, reasons, dir)
		})
	}
}

func TestUsageLimitOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		texts  []string
		want   time.Time
		wantOK bool
	}{
		{
			name:   "行全体が上限の1行なら、UNIX 秒を UTC の時刻にする",
			texts:  []string{limitLine},
			want:   time.Unix(limitResetSec, 0).UTC(),
			wantOK: true,
		},
		{
			name:   "前後の空白は除いて見る",
			texts:  []string{" " + limitLine + "\n"},
			want:   time.Unix(limitResetSec, 0).UTC(),
			wantOK: true,
		},
		{
			name:   "どれか1つが上限の1行なら上限",
			texts:  []string{"Internal error", "", limitLine},
			want:   time.Unix(limitResetSec, 0).UTC(),
			wantOK: true,
		},
		{name: "前に文が付けば上限でない", texts: []string{"結果: " + limitLine}},
		{name: "秒が10けたでなければ上限でない", texts: []string{"Claude AI usage limit reached|176722560"}},
		{name: "広い語は上限でない", texts: []string{"usage limit", "rate limit exceeded", "You've hit your limit"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := usageLimitOf(tt.texts...)
			if ok != tt.wantOK || !got.Equal(tt.want) {
				t.Errorf("usageLimitOf(%q) = %v, %v, want %v, %v", tt.texts, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestClient_Prompt_notConnected(t *testing.T) {
	t.Parallel()

	c := NewClient(t.TempDir(), "/bin/sh", t.TempDir(), nil)

	_, err := c.Prompt(
		t.Context(),
		usecase.AgentPrompt{Agent: agentconnection.AgentCodex},
		func(usecase.AgentUpdate) {},
	)

	se, ok := errors.AsType[*agentconnection.SessionError](err)
	if !ok || se.Failure != agentconnection.FailureDisconnected || c.Connected(agentconnection.AgentCodex) {
		t.Fatalf("Prompt() error = %v, want disconnected", err)
	}
}

// sessionCase は、TestRunSession の1つの台本と、その答え。
type sessionCase struct {
	name     string
	scenario string
	// cancelAfter が 0 でなければ、送ってからその時間で ctx を止める（終了の手順8）
	cancelAfter time.Duration
	wantResult  *usecase.AgentResult
	wantFailure agentconnection.SessionFailure
	wantResetAt time.Time
	// wantUpdates は、onUpdate に渡した「<種類> <文>」
	wantUpdates []string
	// wantKilled なら、部品は止められ、部品が別のグループで起こした命令も止まる
	wantKilled bool
	wantReason agentconnection.Reason
}

// run は、台本の部品に指示文を送り、答えと onUpdate に渡したものを返す。
func (tt sessionCase) run(t *testing.T, lc *liveConn, dir string) (*usecase.AgentResult, []string, error) {
	t.Helper()

	ctx := t.Context()

	if tt.cancelAfter > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, tt.cancelAfter)
		defer cancel()
	}

	var updates []string

	got, err := runSession(ctx, lc, usecase.AgentPrompt{
		Agent: agentconnection.AgentClaudeCode, Cwd: dir, Text: "行列を3分で",
	}, func(u usecase.AgentUpdate) { updates = append(updates, string(u.Kind)+" "+u.Text) })

	return got, updates, err
}

func (tt sessionCase) checkOutcome(t *testing.T, got *usecase.AgentResult, err error) {
	t.Helper()

	if tt.wantFailure != "" {
		se, ok := errors.AsType[*agentconnection.SessionError](err)
		if !ok || se.Failure != tt.wantFailure || !se.ResetAt.Equal(tt.wantResetAt) {
			t.Fatalf("runSession() error = %v, want %s（戻る時刻 %v）", err, tt.wantFailure, tt.wantResetAt)
		}

		return
	}

	if err != nil {
		t.Fatalf("runSession() error = %v", err)
	}

	if *got != *tt.wantResult {
		t.Errorf("runSession() = %+v, want %+v", got, tt.wantResult)
	}
}

// checkRecords は、台本の部品が受け取った指示文と、許可の要求への答えを確かめる。
func (tt sessionCase) checkRecords(t *testing.T, dir string) {
	t.Helper()

	prompt := readRecord(t, dir, "prompt")
	if tt.scenario != "auth" && !strings.Contains(prompt, `"text":"行列を3分で"`) {
		t.Errorf("送った指示文 = %s", prompt)
	}

	permission := readRecord(t, dir, "permission")
	if tt.scenario == "reject" && !strings.Contains(permission, `"optionId":"no"`) {
		t.Errorf("許可の要求への答え = %s, want 断る選択肢（no）", permission)
	}
}

// checkStopped は、部品が止まったことと、部品が別のグループで起こした命令も止まったことを確かめる。
func (tt sessionCase) checkStopped(t *testing.T, reasons <-chan agentconnection.Reason, dir string) {
	t.Helper()

	if !tt.wantKilled {
		return
	}

	select {
	case reason := <-reasons:
		if reason != tt.wantReason {
			t.Errorf("部品が終わった理由 = %q, want %q", reason, tt.wantReason)
		}

	case <-time.After(stopMargin):
		t.Fatal("部品が止まらない")
	}

	if tt.scenario != "hang" {
		return
	}

	pid, err := strconv.Atoi(readRecord(t, dir, "child"))
	if err != nil {
		t.Fatal(err)
	}

	waitGone(t, pid)
}

// startFakeAgent は、台本の部品を起こして初めのやり取りを済ませ、セッションを開ける接続と、終わった理由を返す。
func startFakeAgent(t *testing.T, scenario, dir string) (*liveConn, <-chan agentconnection.Reason) {
	t.Helper()

	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$") //nolint:gosec // G204: このテストの実行ファイルを台本の部品として起こす

	cmd.Env = append(os.Environ(), fakeAgentEnv+"="+scenario, fakeAgentDirEnv+"="+dir)
	cmd.WaitDelay = waitDelay
	stopWithChildren(cmd)

	proc, conv, err := start(cmd)
	if err != nil {
		t.Fatal(err)
	}

	if err := handshake(ctx, conv, proc); err != nil {
		t.Fatalf("handshake() error = %v", err)
	}

	c := NewClient(dir, "/bin/sh", dir, nil)
	reasons := c.keepLive(
		agentconnection.AgentClaudeCode,
		newLiveConn(agentconnection.AgentClaudeCode, cmd, proc, conv, stop),
	)

	return c.liveConn(agentconnection.AgentClaudeCode), reasons
}

func readRecord(t *testing.T, dir, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

func waitGone(t *testing.T, pid int) {
	t.Helper()

	deadline := time.Now().Add(stopMargin)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Errorf("部品が別のグループで起こした命令（pid %d）が残った", pid)
}

// rpcMessage は、台本の部品が読み書きする JSON-RPC の1通。
type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   any             `json:"error,omitempty"`
}

// 上限の答えの台本の文。
const (
	limitResetSec = 1767225600
	limitLine     = "Claude AI usage limit reached|1767225600"
	rateLine      = "API の rate limit（レート制限）を解説する動画を作り終えました。"
)

// promptAnswers は、session/prompt に1行を送ってから答える台本の、送る行と終わり方。JSON-RPC のエラーで答える台本は、行を data に入れる。
var promptAnswers = map[string]struct{ line, stopReason string }{
	"limit":     {line: limitLine, stopReason: "max_tokens"},
	"limit_end": {line: limitLine, stopReason: "end_turn"},
	"rate_end":  {line: rateLine, stopReason: "end_turn"},
	"rate_max":  {line: rateLine, stopReason: "max_tokens"},
	"limit_rpc": {line: limitLine},
	"rate_rpc":  {line: "rate limit exceeded"},
}

// runFakeAgent は、台本どおりに答える接続の部品として、標準入出力で JSON-RPC をやり取りする。
func runFakeAgent(scenario, dir string) {
	out := bufio.NewWriter(os.Stdout)
	send := func(m rpcMessage) {
		m.JSONRPC = "2.0"
		b, err := json.Marshal(m)
		mustFake(err)

		_, err = out.Write(append(b, '\n'))
		mustFake(err)

		_ = out.Flush()
	}
	notify := func(method string, params any) {
		b, err := json.Marshal(params)
		mustFake(err)
		send(rpcMessage{Method: method, Params: b})
	}
	chunk := func(text string) {
		notify("session/update", map[string]any{
			"sessionId": "s1",
			"update": map[string]any{
				"sessionUpdate": "agent_message_chunk",
				"content":       map[string]any{"type": "text", "text": text},
			},
		})
	}
	record := func(name, body string) {
		path := filepath.Join(dir, name)
		// dir はテストが渡した t.TempDir() で、名前は台本の決まった名前
		err := os.WriteFile(path, []byte(body), 0o600) //nolint:gosec // G703: テストの一時フォルダ
		mustFake(err)
	}

	var promptID *int

	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)

	for in.Scan() {
		var m rpcMessage
		if json.Unmarshal(in.Bytes(), &m) != nil {
			continue
		}

		switch m.Method {
		case "initialize":
			send(
				rpcMessage{
					ID:     m.ID,
					Result: map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{}},
				},
			)
			notify("_auth/status_update", map[string]any{"authStatus": map[string]any{"kind": "account"}})

		case "session/new":
			if scenario == "auth" {
				send(rpcMessage{ID: m.ID, Error: map[string]any{"code": -32000, "message": "Authentication required"}})

				continue
			}

			send(rpcMessage{ID: m.ID, Result: map[string]any{"sessionId": "s1"}})

		case "session/set_mode":
			send(rpcMessage{ID: m.ID, Result: map[string]any{}})
		case "session/prompt":
			record("prompt", string(m.Params))

			promptID = m.ID

			switch scenario {
			case "end":
				chunk("台本を")
				chunk("書きます\n続き")
				notify("session/update", map[string]any{
					"sessionId": "s1",
					"update": map[string]any{
						"sessionUpdate": "tool_call", "toolCallId": "t1", "title": "mcp__learning-tree__voice_speak",
					},
				})
				chunk("終わり")
				send(rpcMessage{ID: m.ID, Result: map[string]any{"stopReason": "end_turn"}})

			case "limit", "limit_end", "rate_end", "rate_max":
				a := promptAnswers[scenario]
				chunk(a.line)
				send(rpcMessage{ID: m.ID, Result: map[string]any{"stopReason": a.stopReason}})

			case "limit_rpc", "rate_rpc":
				a := promptAnswers[scenario]
				send(
					rpcMessage{
						ID:    m.ID,
						Error: map[string]any{"code": -32603, "message": "Internal error", "data": a.line},
					},
				)

			case "reject":
				id := 100
				b, err := json.Marshal(map[string]any{
					"sessionId": "s1",
					"options": []map[string]any{
						{"optionId": "yes", "name": "許す", "kind": "allow_once"},
						{"optionId": "no", "name": "断る", "kind": "reject_once"},
					},
					"toolCall": map[string]any{"toolCallId": "t1", "kind": "execute", "title": "rm -rf /"},
				})
				mustFake(err)
				send(rpcMessage{ID: &id, Method: "session/request_permission", Params: b})

			case "hang":
				child := exec.Command("sleep", "30")
				child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
				mustFake(child.Start())
				record("child", strconv.Itoa(child.Process.Pid))
			}

		case "session/cancel":
			if scenario == "reject" && promptID != nil {
				send(rpcMessage{ID: promptID, Result: map[string]any{"stopReason": sdk.StopReasonCancelled}})
			}

		case "":
			// 許可の要求への答え
			record("permission", in.Text())
		}
	}
}

// mustFake は、台本の部品の中で起きた失敗で部品を止める。部品は別のプロセスなので t に知らせられず、
// 部品が止まるとテストの側で接続が切れて失敗になる。
func mustFake(err error) {
	if err != nil {
		panic(err)
	}
}
