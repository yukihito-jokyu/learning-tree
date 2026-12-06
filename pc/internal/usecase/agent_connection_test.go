package usecase

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

// waitTimeout は、非同期に進むつながりが望む形になるまで待つ上限。
const waitTimeout = 2 * time.Second

func TestAgentConnectionUsecase_Run(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// Claude Code の Connect の結果を順に。Codex はいつもログインが要るとする
		results []fakeConnectResult
		// この回数だけ Connect を呼び、この形になるまで待つ
		wantCalls int
		want      AgentConnectionOutput
		// 止めるまでに変わった Claude Code の状態
		wantStates []string
		wantDelays []time.Duration
	}{
		{
			name:       "初めのやり取りとログインが通ると connected になる",
			results:    []fakeConnectResult{{}},
			wantCalls:  1,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{"connecting", "connected"},
		},
		{
			name:       "ログインが要ると理由を付けて disconnected にし、自動ではつなぎ直さない",
			results:    []fakeConnectResult{connectFailed(agentconnection.ReasonLoginRequired)},
			wantCalls:  1,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "disconnected", Reason: "login_required"},
			wantStates: []string{"connecting", "disconnected"},
		},
		{
			name:       "node が見つからないと理由を付けて disconnected にし、自動ではつなぎ直さない",
			results:    []fakeConnectResult{connectFailed(agentconnection.ReasonNodeNotFound)},
			wantCalls:  1,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "disconnected", Reason: "node_not_found"},
			wantStates: []string{"connecting", "disconnected"},
		},
		{
			name: "起動に失敗すると5秒・10秒と間隔を2倍にしてつなぎ直す",
			results: []fakeConnectResult{
				connectFailed(agentconnection.ReasonStartFailed),
				connectFailed(agentconnection.ReasonStartFailed),
				{},
			},
			wantCalls: 3,
			want:      AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{
				"connecting", "disconnected", "connecting", "disconnected", "connecting", "connected",
			},
			wantDelays: []time.Duration{5 * time.Second, 10 * time.Second},
		},
		{
			name: "続けて失敗すると間隔は60秒で止まる",
			results: []fakeConnectResult{
				connectFailed(agentconnection.ReasonHandshakeFailed),
				connectFailed(agentconnection.ReasonHandshakeFailed),
				connectFailed(agentconnection.ReasonHandshakeFailed),
				connectFailed(agentconnection.ReasonHandshakeFailed),
				connectFailed(agentconnection.ReasonHandshakeFailed),
				connectFailed(agentconnection.ReasonHandshakeFailed),
				{},
			},
			wantCalls: 7,
			want:      AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{
				"connecting", "disconnected", "connecting", "disconnected", "connecting", "disconnected",
				"connecting", "disconnected", "connecting", "disconnected", "connecting", "disconnected",
				"connecting", "connected",
			},
			wantDelays: []time.Duration{
				5 * time.Second,
				10 * time.Second,
				20 * time.Second,
				40 * time.Second,
				60 * time.Second,
				60 * time.Second,
			},
		},
		{
			name: "つながった後に部品が終わると disconnected にし、5秒後につなぎ直す。間隔は初めに戻る",
			results: []fakeConnectResult{
				connectFailed(agentconnection.ReasonStartFailed),
				{drop: closedChan()},
				connectFailed(agentconnection.ReasonStartFailed),
				{},
			},
			wantCalls: 4,
			want:      AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{
				"connecting", "disconnected", "connecting", "connected", "disconnected",
				"connecting", "disconnected", "connecting", "connected",
			},
			wantDelays: []time.Duration{5 * time.Second, 5 * time.Second, 10 * time.Second},
		},
		{
			name:       "理由の無いエラーは初めのやり取りの失敗としてつなぎ直す",
			results:    []fakeConnectResult{{err: errFake}, {}},
			wantCalls:  2,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{"connecting", "disconnected", "connecting", "connected"},
			wantDelays: []time.Duration{5 * time.Second},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run := startConnections(t, map[agentconnection.Agent][]fakeConnectResult{
				agentconnection.AgentClaudeCode: tt.results,
				agentconnection.AgentCodex:      {connectFailed(agentconnection.ReasonLoginRequired)},
			})

			claude := agentconnection.AgentClaudeCode

			waitFor(t, "望む形", func() bool {
				return run.client.callCount(claude) == tt.wantCalls &&
					connectionOf(t, run.uc, claude) == tt.want &&
					slices.Equal(run.notifier.connectionStates(claude), tt.wantStates) &&
					connectionOf(t, run.uc, agentconnection.AgentCodex).Reason == "login_required"
			})

			run.stop()

			// 止めると、最後に理由なしの disconnected に1回だけ変わる
			wantStates := tt.wantStates
			if tt.want.State != "disconnected" {
				wantStates = append(slices.Clone(wantStates), "disconnected")
			}

			if got := run.notifier.connectionStates(claude); !slices.Equal(got, wantStates) {
				t.Errorf("止めるまでに変わった状態 = %v, want %v", got, wantStates)
			}

			if got := run.client.callCount(claude); got != tt.wantCalls {
				t.Errorf("Connect の回数 = %d, want %d", got, tt.wantCalls)
			}

			if !slices.Equal(run.after.delays, tt.wantDelays) {
				t.Errorf("待った間隔 = %v, want %v", run.after.delays, tt.wantDelays)
			}

			assertStopped(t, run)
		})
	}
}

func TestAgentConnectionUsecase_Reconnect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input ReconnectAgentConnectionInput
		// つなぎ直した後に Connect を呼んだ回数と、変わった状態
		wantCalls  map[agentconnection.Agent]int
		wantStates map[agentconnection.Agent][]string
		wantErr    error
	}{
		{
			name:      "Claude Code をつなぎ直すと、今の部品を止めてから初めからつなぐ",
			input:     ReconnectAgentConnectionInput{Agent: "claude_code"},
			wantCalls: map[agentconnection.Agent]int{agentconnection.AgentClaudeCode: 2, agentconnection.AgentCodex: 1},
			wantStates: map[agentconnection.Agent][]string{
				agentconnection.AgentClaudeCode: {"connecting", "connected", "disconnected", "connecting", "connected"},
				agentconnection.AgentCodex:      {"connecting", "connected"},
			},
		},
		{
			name:      "Codex をつなぎ直しても Claude Code はそのまま",
			input:     ReconnectAgentConnectionInput{Agent: "codex"},
			wantCalls: map[agentconnection.Agent]int{agentconnection.AgentClaudeCode: 1, agentconnection.AgentCodex: 2},
			wantStates: map[agentconnection.Agent][]string{
				agentconnection.AgentClaudeCode: {"connecting", "connected"},
				agentconnection.AgentCodex:      {"connecting", "connected", "disconnected", "connecting", "connected"},
			},
		},
		{
			name:    "決まった名前にない作成の AI は ErrInvalidAgent",
			input:   ReconnectAgentConnectionInput{Agent: "gemini"},
			wantErr: agentconnection.ErrInvalidAgent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run := startConnections(t, map[agentconnection.Agent][]fakeConnectResult{
				agentconnection.AgentClaudeCode: {{}, {}},
				agentconnection.AgentCodex:      {{}, {}},
			})
			defer run.stop()

			waitFor(t, "どちらも connected", func() bool {
				return connectionOf(t, run.uc, agentconnection.AgentClaudeCode).State == "connected" &&
					connectionOf(t, run.uc, agentconnection.AgentCodex).State == "connected"
			})

			if err := run.uc.Reconnect(t.Context(), tt.input); !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			waitFor(t, "つなぎ直した形", func() bool { return reached(run, tt.wantCalls, tt.wantStates) })

			// つなぎ直した作成の AI の、前の部品は終わっている
			select {
			case <-run.client.exited[agentconnection.Agent(tt.input.Agent)][0]:
			default:
				t.Error("つなぎ直した後も前の部品が終わっていない")
			}
		})
	}
}

func connectFailed(reason agentconnection.Reason) fakeConnectResult {
	return fakeConnectResult{err: &agentconnection.ConnectError{Reason: reason, Err: errFake}}
}

func closedChan() chan struct{} {
	ch := make(chan struct{})
	close(ch)

	return ch
}

// connectionsRun は、動かしているつながりの処理と、その fake。stop は止めて戻るのを待つ。
type connectionsRun struct {
	uc       *AgentConnectionUsecase
	client   *fakeAgentClient
	notifier *stateRecorder
	after    *fakeAfter
	stop     func()
}

// startConnections は、つながりを保つ処理を起こす。
func startConnections(t *testing.T, results map[agentconnection.Agent][]fakeConnectResult) connectionsRun {
	t.Helper()

	client := newFakeAgentClient(results)
	notifier := &stateRecorder{}
	after := &fakeAfter{}
	uc := NewAgentConnectionUsecase(client)
	uc.after = after.after
	uc.changed = notifier.record

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})

	go func() {
		defer close(done)

		if err := uc.Run(ctx); err != nil {
			t.Errorf("Run: %v", err)
		}
	}()

	stop := func() {
		cancel()

		select {
		case <-done:
		case <-time.After(waitTimeout):
			t.Fatal("ctx を止めても Run が戻らない")
		}
	}

	return connectionsRun{uc: uc, client: client, notifier: notifier, after: after, stop: stop}
}

// assertStopped は、止めた後に、どの作成の AI も disconnected で、つながった部品が全部終わっていることを確かめる。
func assertStopped(t *testing.T, run connectionsRun) {
	t.Helper()

	for _, a := range agentconnection.Agents() {
		if got := connectionOf(t, run.uc, a); got.State != "disconnected" {
			t.Errorf("止めた後の %s = %+v, want disconnected", a, got)
		}
	}

	for _, exited := range slices.Concat(slices.Collect(maps.Values(run.client.exited))...) {
		select {
		case <-exited:
		default:
			t.Error("止めた後も部品が終わっていない")
		}
	}
}

// waitFor は、cond が true になるまで待つ。
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(waitTimeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("%s にならない", what)
		}

		time.Sleep(time.Millisecond)
	}
}

func connectionOf(t *testing.T, uc *AgentConnectionUsecase, agent agentconnection.Agent) AgentConnectionOutput {
	t.Helper()

	out, err := uc.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	for _, item := range out.Items {
		if item.Agent == string(agent) {
			return item
		}
	}

	t.Fatalf("%s が一覧にない", agent)

	return AgentConnectionOutput{}
}

// reached は、作成の AI ごとに、Connect を呼んだ回数と変わった状態が望む形になったかを返す。
func reached(
	run connectionsRun,
	wantCalls map[agentconnection.Agent]int,
	wantStates map[agentconnection.Agent][]string,
) bool {
	for _, a := range agentconnection.Agents() {
		if !slices.Equal(run.notifier.connectionStates(a), wantStates[a]) || run.client.callCount(a) != wantCalls[a] {
			return false
		}
	}

	return true
}
