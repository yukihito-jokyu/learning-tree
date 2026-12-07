package usecase

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

// waitTimeout は、非同期に進むつながりが望む形になるまで待つ上限。
// テストは synctest の泡の中で動く。泡の中の時刻は偽物で、どの goroutine も止まったときにだけ進むので、
// 待ちと間隔が負荷に左右されない。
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
		// 止めるまでに知らせた Claude Code の状態
		wantStates []string
		wantDelays []time.Duration
		// 処理役を起こした回数（connected になった回数）
		wantWoken int
	}{
		{
			name:       "初めのやり取りとログインが通ると connected になる",
			results:    []fakeConnectResult{{}},
			wantCalls:  1,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{"connecting", "connected", "connected"},
			wantWoken:  1,
		},
		{
			name:       "つながった後のセッションでログインが要ると分かると、理由を付けて disconnected にし、自動ではつなぎ直さない",
			results:    []fakeConnectResult{{drop: closedChan(), dropReason: agentconnection.ReasonLoginRequired}, {}},
			wantCalls:  1,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "disconnected", Reason: "login_required"},
			wantStates: []string{"connecting", "connected", "connected", "disconnected"},
			wantWoken:  1,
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
				"connecting", "disconnected", "connecting", "disconnected", "connecting", "connected", "connected",
			},
			wantDelays: []time.Duration{5 * time.Second, 10 * time.Second},
			wantWoken:  1,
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
				"connecting", "connected", "connected",
			},
			wantDelays: []time.Duration{
				5 * time.Second,
				10 * time.Second,
				20 * time.Second,
				40 * time.Second,
				60 * time.Second,
				60 * time.Second,
			},
			wantWoken: 1,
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
				"connecting", "disconnected", "connecting", "connected", "connected", "disconnected",
				"connecting", "disconnected", "connecting", "connected", "connected",
			},
			wantDelays: []time.Duration{5 * time.Second, 5 * time.Second, 10 * time.Second},
			wantWoken:  2,
		},
		{
			name:       "理由の無いエラーは初めのやり取りの失敗としてつなぎ直す",
			results:    []fakeConnectResult{{err: errFake}, {}},
			wantCalls:  2,
			want:       AgentConnectionOutput{Agent: "claude_code", State: "connected"},
			wantStates: []string{"connecting", "disconnected", "connecting", "connected", "connected"},
			wantDelays: []time.Duration{5 * time.Second},
			wantWoken:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				run := startConnections(t, map[agentconnection.Agent][]fakeConnectResult{
					agentconnection.AgentClaudeCode: tt.results,
					agentconnection.AgentCodex:      {connectFailed(agentconnection.ReasonLoginRequired)},
				})

				claude := agentconnection.AgentClaudeCode

				waitFor(t, "望む形", func() bool {
					return run.client.callCount(claude) == tt.wantCalls &&
						sameConnection(connectionOf(t, run.uc, claude), tt.want) &&
						slices.Equal(run.notifier.connectionStates(claude), tt.wantStates) &&
						connectionOf(t, run.uc, agentconnection.AgentCodex).Reason == "login_required" &&
						run.waker.count() == tt.wantWoken
				})

				run.stop()

				// 止めると、最後に理由なしの disconnected に1回だけ変わる
				wantStates := tt.wantStates
				if tt.want.State != "disconnected" {
					wantStates = append(slices.Clone(wantStates), "disconnected")
				}

				assertStoppedClaude(t, run, wantStates, tt.wantCalls, tt.wantDelays)
			})
		})
	}
}

func TestAgentConnectionUsecase_Reconnect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input ReconnectAgentConnectionInput
		// つなぎ直しを頼む回数（100ms ずつあける）。0 は1回
		times int
		// ctx が止まってから部品が終わるまでの時間
		stopDelay time.Duration
		// つなぎ直した後に Connect を呼んだ回数と、知らせた状態
		wantCalls  map[agentconnection.Agent]int
		wantStates map[agentconnection.Agent][]string
		wantErr    error
	}{
		{
			name:      "Claude Code をつなぎ直すと、今の部品を止めてから初めからつなぐ",
			input:     ReconnectAgentConnectionInput{Agent: "claude_code"},
			wantCalls: map[agentconnection.Agent]int{agentconnection.AgentClaudeCode: 2, agentconnection.AgentCodex: 1},
			wantStates: map[agentconnection.Agent][]string{
				agentconnection.AgentClaudeCode: {
					"connecting",
					"connected",
					"connected",
					"disconnected",
					"connecting",
					"connected",
					"connected",
				},
				agentconnection.AgentCodex: {"connecting", "connected", "connected"},
			},
		},
		{
			name:      "Codex をつなぎ直しても Claude Code はそのまま",
			input:     ReconnectAgentConnectionInput{Agent: "codex"},
			wantCalls: map[agentconnection.Agent]int{agentconnection.AgentClaudeCode: 1, agentconnection.AgentCodex: 2},
			wantStates: map[agentconnection.Agent][]string{
				agentconnection.AgentClaudeCode: {"connecting", "connected", "connected"},
				agentconnection.AgentCodex: {
					"connecting",
					"connected",
					"connected",
					"disconnected",
					"connecting",
					"connected",
					"connected",
				},
			},
		},
		{
			name:      "前の部品を止めている間に続けて頼んでも、つなぎ直すのは1回",
			input:     ReconnectAgentConnectionInput{Agent: "claude_code"},
			times:     2,
			stopDelay: 300 * time.Millisecond,
			wantCalls: map[agentconnection.Agent]int{agentconnection.AgentClaudeCode: 2, agentconnection.AgentCodex: 1},
			wantStates: map[agentconnection.Agent][]string{
				agentconnection.AgentClaudeCode: {
					"connecting",
					"connected",
					"connected",
					"disconnected",
					"connecting",
					"connected",
					"connected",
				},
				agentconnection.AgentCodex: {"connecting", "connected", "connected"},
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

			synctest.Test(t, func(t *testing.T) {
				connected := fakeConnectResult{stopDelay: tt.stopDelay}

				// 新しいつなぎが決まってから頼みを読ませる。前の部品を止めている間に来た頼みが残っていれば、
				// connecting の間に読んで捨てることができず、もう一度つなぎ直してしまう順にする
				run := startConnections(t, map[agentconnection.Agent][]fakeConnectResult{
					agentconnection.AgentClaudeCode: {connected, connected, connected},
					agentconnection.AgentCodex:      {connected, connected, connected},
				}, func(uc *AgentConnectionUsecase) {
					uc.beforeWait = func(_ agentconnection.Agent, settled <-chan struct{}) { <-settled }
				})
				defer run.stop()

				waitFor(t, "どちらも connected", func() bool {
					return connectionOf(t, run.uc, agentconnection.AgentClaudeCode).State == "connected" &&
						connectionOf(t, run.uc, agentconnection.AgentCodex).State == "connected"
				})

				if err := reconnectTimes(t, run.uc, tt.input, max(tt.times, 1)); !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}

				if tt.wantErr != nil {
					return
				}

				waitFor(t, "つなぎ直した形", func() bool { return reached(run, tt.wantCalls, tt.wantStates) })

				// 重ねた頼みで、遅れてもう一度つなぎ直さない（部品を止める時間が過ぎ、どの goroutine も止まるまで待つ）
				time.Sleep(2 * tt.stopDelay)
				synctest.Wait()

				assertReconnectedOnce(t, run, agentconnection.Agent(tt.input.Agent), tt.wantCalls, tt.wantStates)
			})
		})
	}
}

func TestAgentConnectionUsecase_Reconnect_afterReconnect(t *testing.T) {
	t.Parallel()

	connected := fakeConnectResult{}

	tests := []struct {
		name string
		// Claude Code の Connect の結果。尽きたら ctx が止まるまで戻らない（取り込み中と同じ）
		results []fakeConnectResult
		// 2回目に頼む前に待つ、つなぎ直しの状態
		stateBefore string
		// 2回目に頼んだ後の Connect の回数と、知らせた状態
		wantCalls  int
		wantStates []string
	}{
		{
			name:        "つなぎ直しで始めた connecting（取り込み中）の間に頼んでも捨て、取り込みをやり直さない",
			results:     []fakeConnectResult{connected},
			stateBefore: "connecting",
			wantCalls:   2,
			wantStates:  []string{"connecting", "connected", "connected", "disconnected", "connecting"},
		},
		{
			name:        "つなぎ直しが connected になった後に頼むと、もう一度つなぎ直す",
			results:     []fakeConnectResult{connected, connected, connected},
			stateBefore: "connected",
			wantCalls:   3,
			wantStates: []string{
				"connecting",
				"connected", "connected",
				"disconnected",
				"connecting",
				"connected", "connected",
				"disconnected",
				"connecting",
				"connected", "connected",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				run := startConnections(t, map[agentconnection.Agent][]fakeConnectResult{
					agentconnection.AgentClaudeCode: tt.results,
					agentconnection.AgentCodex:      {connected},
				})
				defer run.stop()

				in := ReconnectAgentConnectionInput{Agent: "claude_code"}

				waitFor(t, "connected", func() bool {
					return connectionOf(t, run.uc, agentconnection.AgentClaudeCode).State == "connected"
				})

				if err := run.uc.Reconnect(t.Context(), in); err != nil {
					t.Fatal(err)
				}

				waitFor(t, "つなぎ直しが "+tt.stateBefore, func() bool {
					return run.client.callCount(agentconnection.AgentClaudeCode) == 2 &&
						connectionOf(t, run.uc, agentconnection.AgentClaudeCode).State == tt.stateBefore
				})

				if err := run.uc.Reconnect(t.Context(), in); err != nil {
					t.Fatal(err)
				}

				want := map[agentconnection.Agent]int{
					agentconnection.AgentClaudeCode: tt.wantCalls,
					agentconnection.AgentCodex:      1,
				}
				wantStates := map[agentconnection.Agent][]string{
					agentconnection.AgentClaudeCode: tt.wantStates,
					agentconnection.AgentCodex:      {"connecting", "connected", "connected"},
				}

				waitFor(t, "頼んだ後の形", func() bool { return reached(run, want, wantStates) })

				// 捨てた頼みで、遅れてつなぎ直さない（どの goroutine も止まるまで待つ）
				synctest.Wait()

				if !reached(run, want, wantStates) {
					t.Errorf("Connect の回数 = %d, want %d; 知らせた状態 = %v, want %v",
						run.client.callCount(agentconnection.AgentClaudeCode), tt.wantCalls,
						run.notifier.connectionStates(agentconnection.AgentClaudeCode), tt.wantStates)
				}
			})
		})
	}
}

// reconnectTimes は、つなぎ直しを times 回、100ms ずつあけて頼む。失敗したら、その err を返す。
func reconnectTimes(t *testing.T, uc *AgentConnectionUsecase, in ReconnectAgentConnectionInput, times int) error {
	t.Helper()

	for i := range times {
		if i > 0 {
			time.Sleep(100 * time.Millisecond)
		}

		if err := uc.Reconnect(t.Context(), in); err != nil {
			return err
		}
	}

	return nil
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
	notifier *fakeNotifier
	after    *fakeAfter
	waker    *fakeQueueWaker
	stop     func()
}

// startConnections は、つながりを保つ処理を起こす。setups は、起こす前に uc を変える。
func startConnections(
	t *testing.T,
	results map[agentconnection.Agent][]fakeConnectResult,
	setups ...func(uc *AgentConnectionUsecase),
) connectionsRun {
	t.Helper()

	client := newFakeAgentClient(results)
	notifier := &fakeNotifier{}
	after := &fakeAfter{}
	waker := &fakeQueueWaker{}
	uc := NewAgentConnectionUsecase(client, notifier, waker)
	uc.after = after.after

	for _, setup := range setups {
		setup(uc)
	}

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

	return connectionsRun{uc: uc, client: client, notifier: notifier, after: after, waker: waker, stop: stop}
}

// assertStoppedClaude は、止めた後の Claude Code の、知らせた状態・Connect の回数・待った間隔を確かめ、
// assertStopped で全部が止まったことを確かめる。
func assertStoppedClaude(
	t *testing.T,
	run connectionsRun,
	wantStates []string,
	wantCalls int,
	wantDelays []time.Duration,
) {
	t.Helper()

	claude := agentconnection.AgentClaudeCode

	if got := run.notifier.connectionStates(claude); !slices.Equal(got, wantStates) {
		t.Errorf("止めるまでに変わった状態 = %v, want %v", got, wantStates)
	}

	if got := run.client.callCount(claude); got != wantCalls {
		t.Errorf("Connect の回数 = %d, want %d", got, wantCalls)
	}

	if !slices.Equal(run.after.delays, wantDelays) {
		t.Errorf("待った間隔 = %v, want %v", run.after.delays, wantDelays)
	}

	assertStopped(t, run)
}

// assertReconnectedOnce は、つなぎ直した後に、もう一度つなぎ直していないことと、agent の前の部品が終わったことを確かめる。
func assertReconnectedOnce(
	t *testing.T,
	run connectionsRun,
	agent agentconnection.Agent,
	wantCalls map[agentconnection.Agent]int,
	wantStates map[agentconnection.Agent][]string,
) {
	t.Helper()

	if !reached(run, wantCalls, wantStates) {
		t.Errorf("あとからもう一度つなぎ直した: Connect の回数 = %d, 知らせた状態 = %v",
			run.client.callCount(agentconnection.AgentClaudeCode),
			run.notifier.connectionStates(agentconnection.AgentClaudeCode))
	}

	select {
	case <-run.client.exited[agent][0]:
	default:
		t.Error("つなぎ直した後も前の部品が終わっていない")
	}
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

// sameConnection は、つながりの AI・状態・理由が同じかを返す。モデルの一覧は TestAgentConnectionUsecase_Models で確かめる。
func sameConnection(got, want AgentConnectionOutput) bool {
	return got.Agent == want.Agent && got.State == want.State && got.Reason == want.Reason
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
