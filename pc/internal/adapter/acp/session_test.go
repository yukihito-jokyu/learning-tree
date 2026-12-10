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

	os.Exit(runWithLaunchers(m))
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
			name:       "出力先のフォルダの中の書き込みとアプリの道具の呼出しは、一度だけ許して作成を続ける",
			scenario:   "allow",
			wantResult: &usecase.AgentResult{StopReason: "end_turn"},
			wantUpdates: []string{
				"tool mcp.learning-tree.voice_speak",
				"permission 許した: edit Write deck/a.md",
				"permission 許した: other mcp__learning-tree__deck_run {\"step\":\"check\"}",
				"permission 許した: execute mcp.learning-tree.voice_speak",
			},
			wantAnswers: []string{`"optionId":"yes"`, `"optionId":"yes"`, `"optionId":"yes"`},
		},
		{
			name:     "命令の実行は断り、セッションを止め、取り消しの終わり方で返っても断った操作と理由を返す",
			scenario: "reject",
			wantResult: &usecase.AgentResult{
				StopReason: string(sdk.StopReasonCancelled),
				Rejected:   `execute motion-deck render {"command":"motion-deck render"}（命令の実行は許さない）`,
			},
			wantUpdates: []string{
				`permission 断った: execute motion-deck render {"command":"motion-deck render"}（命令の実行は許さない）`,
			},
			wantAnswers: []string{`"optionId":"no"`},
			wantKilled:  true,
			wantReason:  agentconnection.ReasonExited,
		},
		{
			name:     "出力先のフォルダの中のシンボリックリンクを通して外へ書く要求は、リンクを解いて断る",
			scenario: "outside_link",
			wantResult: &usecase.AgentResult{
				StopReason: string(sdk.StopReasonCancelled),
				Rejected:   "edit Write link/a.md（出力先のフォルダの外: " + "<outside>/a.md）",
			},
			wantUpdates: []string{"permission 断った: edit Write link/a.md（出力先のフォルダの外: <outside>/a.md）"},
			wantAnswers: []string{`"optionId":"no"`},
			wantKilled:  true,
			wantReason:  agentconnection.ReasonExited,
		},
		{
			name:           "取り消し中に届いた許可の要求には、許す範囲でも取り消しで答える",
			scenario:       "cancel_permission",
			cancelOnPrompt: true,
			wantResult:     &usecase.AgentResult{StopReason: string(sdk.StopReasonCancelled)},
			wantAnswers:    []string{cancelledAnswer()},
			wantKilled:     true,
			wantReason:     agentconnection.ReasonExited,
		},
		{
			name:           "ctx を止めると session/cancel を送り、返らなければ待ってから、別のグループの命令ごと部品を止める",
			scenario:       "hang",
			cancelOnPrompt: true,
			wantResult:     &usecase.AgentResult{StopReason: string(sdk.StopReasonCancelled)},
			wantKilled:     true,
			wantReason:     agentconnection.ReasonExited,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			lc, reasons := startFakeAgent(t, tt.scenario, dir)

			got, updates, err := tt.run(t, lc, dir)

			tt.checkOutcome(t, got, err, dir)

			if want := tt.updatesIn(dir); !slices.Equal(updates, want) {
				t.Errorf("onUpdate = %q, want %q", updates, want)
			}

			tt.checkRecords(t, dir)
			tt.checkStopped(t, reasons, dir)
		})
	}
}

func TestRunSession_mcpServers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		tools ToolServer
		// want は session/new に含まれる文。<keyfile> は鍵のファイルのパスに置き換える
		want        string
		wantKeyFile string
	}{
		{
			name: "アプリの道具のサーバーを、受け口の住所・鍵のファイルのパス・依頼の ID を環境変数に載せて渡し、鍵そのものは載せない",
			tools: ToolServer{
				Command: "/Applications/学習ツリー.app/Contents/MacOS/learning-tree",
				Args:    []string{"mcp"},
				URL:     "http://127.0.0.1:5000",
			},
			want: `"mcpServers":[{"args":["mcp"],"command":"/Applications/学習ツリー.app/Contents/MacOS/learning-tree",` +
				`"env":[{"name":"LEARNING_TREE_TOOLS_URL","value":"http://127.0.0.1:5000"},` +
				`{"name":"LEARNING_TREE_TOOLS_KEY_FILE","value":"<keyfile>"},` +
				`{"name":"LEARNING_TREE_REQUEST_ID","value":"req-1"}],` +
				`"name":"learning-tree"}]`,
			wantKeyFile: "drwx------ -rw------- one-time-secret",
		},
		{name: "道具のサーバーが決まっていなければ空で渡す", want: `"mcpServers":[]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			keyDir := t.TempDir()
			lc, _ := startFakeAgent(t, "end", dir)
			lc.tools = tt.tools
			lc.tools.KeyDir = keyDir

			_, err := runSession(t.Context(), lc, usecase.AgentPrompt{
				Agent: agentconnection.AgentClaudeCode, Cwd: dir, OutputFolder: outputFolder(dir), Text: "行列を3分で",
				RequestID: "req-1", ToolKey: "one-time-secret",
			}, func(usecase.AgentUpdate) {})
			if err != nil {
				t.Fatalf("runSession() error = %v", err)
			}

			checkToolKey(t, dir, keyDir, tt.want, tt.wantKeyFile)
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

	c := NewClient(Dirs{Agents: t.TempDir(), Data: t.TempDir()}, "/bin/sh", t.TempDir(), nil, ToolServer{})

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
	// cancelOnPrompt なら、台本の部品が指示文を受けたら ctx を止める（終了の手順8）
	cancelOnPrompt bool
	wantResult     *usecase.AgentResult
	wantFailure    agentconnection.SessionFailure
	wantResetAt    time.Time
	// wantUpdates は、onUpdate に渡した「<種類> <文>」。<outside> は、出力先の外のフォルダの実体に置き換える
	wantUpdates []string
	// wantAnswers は、台本の部品が受けた許可の要求への答えに、順に含まれる文
	wantAnswers []string
	// wantKilled なら、部品は止められ、部品が別のグループで起こした命令も止まる
	wantKilled bool
	wantReason agentconnection.Reason
}

// run は、台本の部品に指示文を送り、答えと onUpdate に渡したものを返す。
func (tt sessionCase) run(t *testing.T, lc *liveConn, dir string) (*usecase.AgentResult, []string, error) {
	t.Helper()

	ctx := t.Context()

	var canceled <-chan time.Time

	if tt.cancelOnPrompt {
		var cancel context.CancelFunc

		ctx, cancel = context.WithCancel(ctx)
		defer cancel()

		canceled = cancelOnPrompt(ctx, dir, cancel)
	}

	var updates []string

	got, err := runSession(ctx, lc, usecase.AgentPrompt{
		Agent: agentconnection.AgentClaudeCode, Cwd: dir, OutputFolder: outputFolder(dir), Text: "行列を3分で",
	}, func(u usecase.AgentUpdate) { updates = append(updates, string(u.Kind)+" "+u.Text) })

	if tt.cancelOnPrompt {
		canceledAfterPrompt(t, dir, canceled)
	}

	return got, updates, err
}

// updatesIn は、wantUpdates の <outside> を、dir の出力先の外のフォルダの実体に置き換える。
func (tt sessionCase) updatesIn(dir string) []string {
	want := make([]string, 0, len(tt.wantUpdates))
	for _, u := range tt.wantUpdates {
		want = append(want, strings.ReplaceAll(u, "<outside>", realOutside(dir)))
	}

	return want
}

func (tt sessionCase) checkOutcome(t *testing.T, got *usecase.AgentResult, err error, dir string) {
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

	want := *tt.wantResult
	want.Rejected = strings.ReplaceAll(want.Rejected, "<outside>", realOutside(dir))

	if *got != want {
		t.Errorf("runSession() = %+v, want %+v", got, want)
	}
}

// checkRecords は、台本の部品が受け取った指示文と、許可の要求への答えを確かめる。
func (tt sessionCase) checkRecords(t *testing.T, dir string) {
	t.Helper()

	prompt := readRecord(t, dir, "prompt")
	if tt.scenario != "auth" && !strings.Contains(prompt, `"text":"行列を3分で"`) {
		t.Errorf("送った指示文 = %s", prompt)
	}

	answers := strings.Split(readRecord(t, dir, "permission"), "\n")
	if len(answers) == 1 && answers[0] == "" {
		answers = nil
	}

	if len(answers) != len(tt.wantAnswers) {
		t.Fatalf("許可の要求への答え = %q, want %q", answers, tt.wantAnswers)
	}

	for i, want := range tt.wantAnswers {
		if !strings.Contains(answers[i], want) {
			t.Errorf("許可の要求への答え[%d] = %s, want %s を含む", i, answers[i], want)
		}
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

// promptedRecord は、台本の部品が session/prompt を受けたときに書く記録の名前。
const promptedRecord = "prompted"

// promptWait は、台本の部品が指示文を受けるのを待つ上限。越えたら止め、テストは指示文が届かなかったことで落ちる。
const promptWait = 30 * time.Second

// cancelOnPrompt は、台本の部品が session/prompt を受けたら（dir に promptedRecord ができたら）cancel を呼び、呼んだ時刻を返す。
// 送ってからの時間で止めると、混んでいるときに指示文を送り終える前に止めてしまうため（#275）。
// promptWait を越えても受けなければ、そこで cancel を呼ぶ（指示文が届かないときに、テストが go test の上限まで止まらないように）。
// ctx が先に止まったら待つのをやめる。受けたかと時刻は、runSession が返った後に canceledAfterPrompt で確かめる。
func cancelOnPrompt(ctx context.Context, dir string, cancel func()) <-chan time.Time {
	canceled := make(chan time.Time, 1)

	go func() {
		deadline := time.Now().Add(promptWait)

		for ctx.Err() == nil {
			_, err := os.Stat(filepath.Join(dir, promptedRecord))
			if err == nil || time.Now().After(deadline) {
				canceled <- time.Now()

				cancel()

				return
			}

			time.Sleep(10 * time.Millisecond)
		}
	}()

	return canceled
}

// canceledAfterPrompt は、runSession が返った後に、台本の部品が指示文を受けてから取り消したかを確かめ、取り消した時刻を返す。
func canceledAfterPrompt(t *testing.T, dir string, canceled <-chan time.Time) time.Time {
	t.Helper()

	if _, err := os.Stat(filepath.Join(dir, promptedRecord)); err != nil {
		t.Fatalf("指示文が台本の部品に届かないまま、%v の上限で止めた", promptWait)
	}

	select {
	case at := <-canceled:
		return at
	default:
		t.Fatal("台本の部品が指示文を受けたのに、取り消す前に runSession が返った")

		return time.Time{}
	}
}

// startFakeAgent は、台本の部品を起こして初めのやり取りを済ませ、セッションを開ける接続と、終わった理由を返す。
func startFakeAgent(t *testing.T, scenario, dir string) (*liveConn, <-chan agentconnection.Reason) {
	t.Helper()

	c, reasons := startFakeClient(t, scenario, dir)

	return c.liveConn(agentconnection.AgentClaudeCode), reasons
}

// startFakeClient は、台本の部品を Claude Code としてつないだ Client と、部品が終わった理由を返す。
func startFakeClient(t *testing.T, scenario, dir string) (*Client, <-chan agentconnection.Reason) {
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

	c := NewClient(Dirs{Agents: dir, Data: dataDir(dir)}, "/bin/sh", dir, nil, ToolServer{})
	reasons := c.keepLive(
		agentconnection.AgentClaudeCode,
		newLiveConn(agentconnection.AgentClaudeCode, cmd, proc, conv, stop),
	)

	return c, reasons
}

// dataDir は、台本の部品を使う Client のアプリのデータのフォルダ（モデルの一覧を読むセッションの作業の場所）。
func dataDir(dir string) string {
	return filepath.Join(dir, "data")
}

// cancelledAnswer は、取り消しで答えた許可の要求の答えの JSON の中身。
func cancelledAnswer() string {
	b, err := json.Marshal(sdk.NewRequestPermissionOutcomeCancelled())
	mustFake(err)

	return string(b)
}

// outputFolder は、台本の出力先のフォルダ（作業の場所の videos/v1）。
func outputFolder(dir string) string {
	return filepath.Join(dir, "videos", "v1")
}

// outsideFolder は、作業の場所の中で出力先のフォルダの外にあるフォルダ。台本の部品がリンクの先にする。
func outsideFolder(dir string) string {
	return filepath.Join(dir, "outside")
}

// realOutside は、outsideFolder のシンボリックリンクを解いた実体（macOS の一時フォルダは /private の下に解ける）。
func realOutside(dir string) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return outsideFolder(dir)
	}

	return outsideFolder(resolved)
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
	a := &fakeAgent{scenario: scenario, dir: dir, out: bufio.NewWriter(os.Stdout), reqID: 100}

	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)

	for in.Scan() {
		var m rpcMessage
		if json.Unmarshal(in.Bytes(), &m) != nil {
			continue
		}

		switch m.Method {
		case "initialize":
			a.send(rpcMessage{
				ID:     m.ID,
				Result: map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{}},
			})
			a.notify("_auth/status_update", map[string]any{"authStatus": map[string]any{"kind": "account"}})

		case "session/new":
			a.record("session", string(m.Params))
			a.recordKeyFile(m.Params)

			if scenario == "auth" {
				a.send(
					rpcMessage{ID: m.ID, Error: map[string]any{"code": -32000, "message": "Authentication required"}},
				)

				continue
			}

			a.send(rpcMessage{ID: m.ID, Result: a.newSessionResult()})

		case "session/set_mode":
			a.send(rpcMessage{ID: m.ID, Result: map[string]any{}})
		case "session/set_config_option":
			a.record("config", string(m.Params))
			a.onSetConfig(m)
		case "session/prompt":
			a.record("prompt", string(m.Params))

			a.promptID = m.ID
			a.onPrompt()

		case "session/cancel":
			a.onCancel()
		case "":
			a.onAnswer(in.Text())
		}
	}
}

// fakeAgent は、台本の部品の状態。
type fakeAgent struct {
	scenario string
	dir      string
	out      *bufio.Writer
	reqID    int
	promptID *int
	// answers は、受けた許可の要求への答え。pending は、答えを受けてから順に送る許可の要求。
	answers []string
	pending []map[string]any
}

func (a *fakeAgent) send(m rpcMessage) {
	m.JSONRPC = "2.0"
	b, err := json.Marshal(m)
	mustFake(err)

	_, err = a.out.Write(append(b, '\n'))
	mustFake(err)

	_ = a.out.Flush()
}

func (a *fakeAgent) notify(method string, params any) {
	b, err := json.Marshal(params)
	mustFake(err)
	a.send(rpcMessage{Method: method, Params: b})
}

func (a *fakeAgent) update(update map[string]any) {
	a.notify("session/update", map[string]any{"sessionId": "s1", "update": update})
}

func (a *fakeAgent) chunk(text string) {
	a.update(map[string]any{
		"sessionUpdate": "agent_message_chunk",
		"content":       map[string]any{"type": "text", "text": text},
	})
}

func (a *fakeAgent) record(name, body string) {
	// dir はテストが渡した t.TempDir() で、名前は台本の決まった名前
	mustFake(os.WriteFile(filepath.Join(a.dir, name), []byte(body), 0o600))
}

// recordKeyFile は、session/new の mcpServers の env が指す鍵のファイルの、フォルダと自分の権限と中身を「drwx------ -rw------- 鍵」の形で残す。
func (a *fakeAgent) recordKeyFile(params json.RawMessage) {
	var p sessionNewParams

	mustFake(json.Unmarshal(params, &p))

	for _, srv := range p.McpServers {
		for _, e := range srv.Env {
			if e.Name == envToolKeyFile {
				a.record("keyfile", describeKeyFile(e.Value))
			}
		}
	}
}

func (a *fakeAgent) answerPrompt(stopReason sdk.StopReason) {
	a.send(rpcMessage{ID: a.promptID, Result: map[string]any{"stopReason": stopReason}})
}

// askPermission は、許可の要求を送る。選択肢は、一度だけ許す・いつも許す・一度だけ断るの3つ。
func (a *fakeAgent) askPermission(toolCall map[string]any) {
	b, err := json.Marshal(map[string]any{
		"sessionId": "s1",
		"options": []map[string]any{
			{"optionId": "yes", "name": "許す", "kind": "allow_once"},
			{"optionId": "always", "name": "いつも許す", "kind": "allow_always"},
			{"optionId": "no", "name": "断る", "kind": "reject_once"},
		},
		"toolCall": toolCall,
	})
	mustFake(err)

	id := a.reqID
	a.reqID++
	a.send(rpcMessage{ID: &id, Method: "session/request_permission", Params: b})
}

// editIn は、出力先のフォルダの中の rel へ書く Claude Code の許可の要求の toolCall を返す。
func (a *fakeAgent) editIn(rel string) map[string]any {
	return map[string]any{
		"toolCallId": "e-" + rel, "kind": "edit", "title": "Write " + rel,
		"locations": []map[string]any{{"path": filepath.Join(outputFolder(a.dir), rel)}},
	}
}

// askNext は、答えを待つ許可の要求の次の1つを送る。無ければ false を返す。
func (a *fakeAgent) askNext() bool {
	if len(a.pending) == 0 {
		return false
	}

	a.askPermission(a.pending[0])

	a.pending = a.pending[1:]

	return true
}

// onPrompt は、session/prompt に台本どおりに答える。受けたことを prompted に残す（cancelOnPrompt が待つ）。
func (a *fakeAgent) onPrompt() {
	a.record(promptedRecord, "")

	switch a.scenario {
	case "end":
		a.chunk("台本を")
		a.chunk("書きます\n続き")
		a.update(map[string]any{
			"sessionUpdate": "tool_call", "toolCallId": "t1", "title": "mcp__learning-tree__voice_speak",
		})
		a.chunk("終わり")
		a.answerPrompt(sdk.StopReasonEndTurn)

	case "model", "model_grouped", "model_mismatch", "model_error", "model_none":
		a.answerPrompt(sdk.StopReasonEndTurn)

	case "limit", "limit_end", "rate_end", "rate_max":
		p := promptAnswers[a.scenario]
		a.chunk(p.line)
		a.answerPrompt(sdk.StopReason(p.stopReason))

	case "limit_rpc", "rate_rpc":
		p := promptAnswers[a.scenario]
		a.send(rpcMessage{
			ID:    a.promptID,
			Error: map[string]any{"code": -32603, "message": "Internal error", "data": p.line},
		})

	case "allow":
		a.update(map[string]any{
			"sessionUpdate": "tool_call",
			"toolCallId":    "t2",
			"title":         "mcp.learning-tree.voice_speak",
			"kind":          "execute",
		})
		// 答えを受けてから次を送り、答えの順を決める
		a.pending = []map[string]any{
			a.editIn("deck/a.md"),
			{
				"toolCallId": "t1", "kind": "other", "name": "mcp__learning-tree__deck_run",
				"title": "mcp__learning-tree__deck_run", "rawInput": map[string]any{"step": "check"},
			},
			{"toolCallId": "t2", "kind": "execute"},
		}
		a.askNext()

	case "reject":
		a.askPermission(map[string]any{
			"toolCallId": "t1", "kind": "execute", "title": "motion-deck render",
			"rawInput": map[string]any{"command": "motion-deck render"},
		})

	case "outside_link":
		mustFake(os.MkdirAll(outputFolder(a.dir), 0o750))
		mustFake(os.MkdirAll(outsideFolder(a.dir), 0o750))
		mustFake(os.Symlink(outsideFolder(a.dir), filepath.Join(outputFolder(a.dir), "link")))
		a.askPermission(a.editIn("link/a.md"))

	case "hang":
		child := exec.Command("sleep", "30")
		child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		mustFake(child.Start())
		a.record("child", strconv.Itoa(child.Process.Pid))
	}
}

// modelChoices は、モデルの台本の選択肢。
var modelChoices = []map[string]any{{"value": "opus", "name": "Opus"}, {"value": "haiku", "name": "Haiku"}}

// newSessionResult は、session/new の答え。モデルの台本では configOptions にモデルの項目を入れる。
// model_grouped は category の無い id=model の項目で、選択肢を group に分ける。model_none はモデルの項目を入れない。
func (a *fakeAgent) newSessionResult() map[string]any {
	mode := map[string]any{
		"type": "select", "id": "mode", "name": "Mode", "category": "mode", "currentValue": "default",
		"options": []map[string]any{{"value": "default", "name": "Default"}},
	}

	switch a.scenario {
	case "model", "model_mismatch", "model_error":
		return map[string]any{"sessionId": "s1", "configOptions": []map[string]any{mode, fakeModelOption("opus")}}
	case "model_grouped":
		return map[string]any{"sessionId": "s1", "configOptions": []map[string]any{mode, {
			"type": "select", "id": "model", "name": "Model", "currentValue": "opus",
			"options": []map[string]any{
				{"group": "g1", "name": "大きい", "options": modelChoices[:1]},
				{"group": "g2", "name": "小さい", "options": modelChoices[1:]},
			},
		}}}

	case "model_none":
		return map[string]any{"sessionId": "s1", "configOptions": []map[string]any{mode}}
	default:
		return map[string]any{"sessionId": "s1"}
	}
}

// fakeModelOption は、台本の部品が返す、今の値が current の、category が model のモデルの項目（id は model-picker）。
func fakeModelOption(current string) map[string]any {
	return map[string]any{
		"type": "select", "id": "model-picker", "name": "Model", "category": "model", "currentValue": current,
		"options": modelChoices,
	}
}

// onSetConfig は、session/set_config_option に台本どおりに答える。model は送られた値を今の値にし、
// model_mismatch は今の値を変えずに返し、model_error は JSON-RPC のエラーを返す。
func (a *fakeAgent) onSetConfig(m rpcMessage) {
	var p struct {
		Value string `json:"value"`
	}

	mustFake(json.Unmarshal(m.Params, &p))

	switch a.scenario {
	case "model_error":
		a.send(rpcMessage{ID: m.ID, Error: map[string]any{"code": -32602, "message": "Invalid params"}})
	case "model_mismatch":
		a.send(rpcMessage{ID: m.ID, Result: map[string]any{"configOptions": []map[string]any{fakeModelOption("opus")}}})
	default:
		option := fakeModelOption(p.Value)
		if a.scenario == "model_grouped" {
			option["id"] = "model"
			delete(option, "category")
		}

		a.send(rpcMessage{ID: m.ID, Result: map[string]any{"configOptions": []map[string]any{option}}})
	}
}

// onCancel は、session/cancel に台本どおりに答える。
func (a *fakeAgent) onCancel() {
	switch a.scenario {
	case "reject", "outside_link":
		a.answerPrompt(sdk.StopReasonCancelled)
	case "cancel_permission":
		// 取り消しの後に、許す範囲の許可の要求が届く
		a.askPermission(a.editIn("deck/a.md"))
	}
}

// onAnswer は、許可の要求への答えを記録し、次の要求か session/prompt の答えを送る。
func (a *fakeAgent) onAnswer(line string) {
	a.answers = append(a.answers, line)
	a.record("permission", strings.Join(a.answers, "\n"))

	if a.askNext() {
		return
	}

	switch a.scenario {
	case "allow":
		a.answerPrompt(sdk.StopReasonEndTurn)
	case "cancel_permission":
		a.answerPrompt(sdk.StopReasonCancelled)
	}
}

// mustFake は、台本の部品の中で起きた失敗で部品を止める。部品は別のプロセスなので t に知らせられず、
// 部品が止まるとテストの側で接続が切れて失敗になる。
func mustFake(err error) {
	if err != nil {
		panic(err)
	}
}

// sessionNewParams は、偽の部品が読む session/new の mcpServers の env。
type sessionNewParams struct {
	McpServers []sessionNewServer `json:"mcpServers"`
}

type sessionNewServer struct {
	Env []sdk.EnvVariable `json:"env"`
}

// describeKeyFile は、鍵のファイルのフォルダと自分の権限と中身を「drwx------ -rw------- 鍵」の形で返す。
func describeKeyFile(path string) string {
	dirInfo, err := os.Stat(filepath.Dir(path))
	mustFake(err)

	info, err := os.Stat(path)
	mustFake(err)

	key, err := os.ReadFile(path)
	mustFake(err)

	return dirInfo.Mode().String() + " " + info.Mode().String() + " " + string(key)
}

// checkToolKey は、session/new に鍵そのものが載らず、鍵のファイルのパスが keyDir の下にあり、
// セッション中のファイルが wantKeyFile の形で、セッションの後に keyDir が空になったことを確かめる。
// want の <keyfile> は鍵のファイルのパスに置き換える。
func checkToolKey(t *testing.T, dir, keyDir, want, wantKeyFile string) {
	t.Helper()

	got := readRecord(t, dir, "session")
	if strings.Contains(got, "one-time-secret") {
		t.Errorf("session/new = %s, 鍵そのものを含む", got)
	}

	keyFile := keyFileIn(got)
	if !strings.Contains(got, strings.ReplaceAll(want, "<keyfile>", keyFile)) ||
		(wantKeyFile != "" && !strings.HasPrefix(keyFile, keyDir)) {
		t.Errorf("session/new = %s, want %s を含む", got, want)
	}

	if got := readRecord(t, dir, "keyfile"); got != wantKeyFile {
		t.Errorf("セッション中の鍵のファイル = %q, want %q", got, wantKeyFile)
	}

	entries, err := os.ReadDir(keyDir)
	if err != nil || len(entries) != 0 {
		t.Errorf("セッションの後の鍵のフォルダ = %v, %v, want 空", entries, err)
	}
}

// keyFileIn は、session/new の本文から、鍵のファイルのパスを取り出す。無ければ空。
func keyFileIn(session string) string {
	_, after, ok := strings.Cut(session, `"name":"`+envToolKeyFile+`","value":"`)
	if !ok {
		return ""
	}

	path, _, _ := strings.Cut(after, `"`)

	return path
}
