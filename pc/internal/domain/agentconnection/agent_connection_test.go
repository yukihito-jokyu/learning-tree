package agentconnection_test

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestNewAll(t *testing.T) {
	t.Parallel()

	got := agentconnection.NewAll()
	want := []agentconnection.Agent{agentconnection.AgentClaudeCode, agentconnection.AgentCodex}

	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}

	for i, c := range got {
		if c.Agent() != want[i] || c.State() != agentconnection.StateDisconnected ||
			c.Reason() != agentconnection.ReasonNone {
			t.Errorf(
				"got[%d] = (%s, %s, %q), want (%s, disconnected, \"\")",
				i,
				c.Agent(),
				c.State(),
				c.Reason(),
				want[i],
			)
		}
	}
}

func TestParseAgent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    agentconnection.Agent
		wantErr error
	}{
		{name: "claude_code を読める", input: "claude_code", want: agentconnection.AgentClaudeCode},
		{name: "codex を読める", input: "codex", want: agentconnection.AgentCodex},
		{name: "大文字の Codex は ErrInvalidAgent", input: "Codex", wantErr: agentconnection.ErrInvalidAgent},
		{name: "決まった名前にない gemini は ErrInvalidAgent", input: "gemini", wantErr: agentconnection.ErrInvalidAgent},
		{name: "空の名前は ErrInvalidAgent", input: "", wantErr: agentconnection.ErrInvalidAgent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := agentconnection.ParseAgent(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("got = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestAgentConnection_transitions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		before     []operation
		op         operation
		wantState  agentconnection.State
		wantReason agentconnection.Reason
		wantErr    error
	}{
		{
			name:      "disconnected から Start で connecting になる",
			op:        start,
			wantState: agentconnection.StateConnecting,
		},
		{
			name:      "ログインが要ると言われた後でも Start で connecting になり、理由は消える",
			before:    []operation{start, disconnect(agentconnection.ReasonLoginRequired)},
			op:        start,
			wantState: agentconnection.StateConnecting,
		},
		{
			name:      "connecting から Succeed で connected になる",
			before:    []operation{start},
			op:        succeed,
			wantState: agentconnection.StateConnected,
		},
		{
			name:       "connecting から理由付きの Disconnect で disconnected になる",
			before:     []operation{start},
			op:         disconnect(agentconnection.ReasonNodeNotFound),
			wantState:  agentconnection.StateDisconnected,
			wantReason: agentconnection.ReasonNodeNotFound,
		},
		{
			name:       "connected から Disconnect で disconnected になる",
			before:     []operation{start, succeed},
			op:         disconnect(agentconnection.ReasonExited),
			wantState:  agentconnection.StateDisconnected,
			wantReason: agentconnection.ReasonExited,
		},
		{
			name:      "つなぎ直すときは理由なしで disconnected になる",
			before:    []operation{start, succeed},
			op:        disconnect(agentconnection.ReasonNone),
			wantState: agentconnection.StateDisconnected,
		},
		{
			name:      "connecting から Start は ErrInvalidTransition で、状態は変わらない",
			before:    []operation{start},
			op:        start,
			wantState: agentconnection.StateConnecting,
			wantErr:   agentconnection.ErrInvalidTransition,
		},
		{
			name:      "connected から Start は ErrInvalidTransition で、状態は変わらない",
			before:    []operation{start, succeed},
			op:        start,
			wantState: agentconnection.StateConnected,
			wantErr:   agentconnection.ErrInvalidTransition,
		},
		{
			name:      "disconnected から Succeed は ErrInvalidTransition で、状態は変わらない",
			op:        succeed,
			wantState: agentconnection.StateDisconnected,
			wantErr:   agentconnection.ErrInvalidTransition,
		},
		{
			name:       "disconnected から Disconnect は ErrInvalidTransition で、理由も変わらない",
			before:     []operation{start, disconnect(agentconnection.ReasonLoginRequired)},
			op:         disconnect(agentconnection.ReasonExited),
			wantState:  agentconnection.StateDisconnected,
			wantReason: agentconnection.ReasonLoginRequired,
			wantErr:    agentconnection.ErrInvalidTransition,
		},
		{
			name:      "決まっていない理由の Disconnect は ErrInvalidReason で、状態は変わらない",
			before:    []operation{start},
			op:        disconnect("unknown"),
			wantState: agentconnection.StateConnecting,
			wantErr:   agentconnection.ErrInvalidReason,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := agentconnection.NewAll()[0]
			for _, op := range tt.before {
				if beforeErr := op(c); beforeErr != nil {
					t.Fatalf("before: %v", beforeErr)
				}
			}

			if err := tt.op(c); !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			// 失敗した操作では、状態も理由も前のまま
			if c.State() != tt.wantState || c.Reason() != tt.wantReason {
				t.Errorf("got = (%s, %q), want (%s, %q)", c.State(), c.Reason(), tt.wantState, tt.wantReason)
			}
		})
	}
}

func TestReason_Retryable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		reason agentconnection.Reason
		want   bool
	}{
		{name: "起動できなかったときはつなぎ直す", reason: agentconnection.ReasonStartFailed, want: true},
		{name: "初めのやり取りが失敗したときはつなぎ直す", reason: agentconnection.ReasonHandshakeFailed, want: true},
		{name: "プロセスが終わったときはつなぎ直す", reason: agentconnection.ReasonExited, want: true},
		{name: "node が無いときは学習者が直すまで待つ", reason: agentconnection.ReasonNodeNotFound},
		{name: "取り込めなかったときは学習者が直すまで待つ", reason: agentconnection.ReasonInstallFailed},
		{name: "ログインが要るときは学習者が直すまで待つ", reason: agentconnection.ReasonLoginRequired},
		{name: "理由なしはつなぎ直さない", reason: agentconnection.ReasonNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.reason.Retryable(); got != tt.want {
				t.Errorf("Retryable() = %v, want %v", got, tt.want)
			}
		})
	}
}

// operation は、つながりに対する1つの操作。
type operation func(c *agentconnection.AgentConnection) error

func start(c *agentconnection.AgentConnection) error   { return c.Start() }
func succeed(c *agentconnection.AgentConnection) error { return c.Succeed() }

func disconnect(reason agentconnection.Reason) operation {
	return func(c *agentconnection.AgentConnection) error { return c.Disconnect(reason) }
}
