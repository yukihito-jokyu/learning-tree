package relayconnection_test

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
)

func TestNew(t *testing.T) {
	t.Parallel()

	c := relayconnection.New()
	if c.State() != relayconnection.StateDisconnected || c.Reason() != relayconnection.ReasonNone {
		t.Errorf("got (%s, %q), want (disconnected, \"\")", c.State(), c.Reason())
	}
}

func TestRelayConnection_Transitions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		before     []op
		do         op
		wantErr    error
		wantState  relayconnection.State
		wantReason relayconnection.Reason
	}{
		{
			name:      "disconnected からつなぎ始めると connecting",
			do:        start,
			wantState: relayconnection.StateConnecting,
		},
		{
			name:      "connecting で hello_ok を受けると connected",
			before:    []op{start},
			do:        succeed,
			wantState: relayconnection.StateConnected,
		},
		{
			name:       "connecting で断られると、理由を持って disconnected",
			before:     []op{start},
			do:         disconnect(relayconnection.ReasonUnauthorized),
			wantState:  relayconnection.StateDisconnected,
			wantReason: relayconnection.ReasonUnauthorized,
		},
		{
			name:       "connected で切れると disconnected",
			before:     []op{start, succeed},
			do:         disconnect(relayconnection.ReasonReplaced),
			wantState:  relayconnection.StateDisconnected,
			wantReason: relayconnection.ReasonReplaced,
		},
		{
			name:       "つなぎ直し始めても、つながるか失敗するまで前の理由を残す",
			before:     []op{start, disconnect(relayconnection.ReasonNotDeployed)},
			do:         start,
			wantState:  relayconnection.StateConnecting,
			wantReason: relayconnection.ReasonNotDeployed,
		},
		{
			name:      "つながったら理由を消す",
			before:    []op{start, disconnect(relayconnection.ReasonFailed), start},
			do:        succeed,
			wantState: relayconnection.StateConnected,
		},
		{
			name:      "disconnected から connected へは移れない",
			do:        succeed,
			wantErr:   relayconnection.ErrInvalidTransition,
			wantState: relayconnection.StateDisconnected,
		},
		{
			name:      "disconnected のまま disconnected へは移れない",
			do:        disconnect(relayconnection.ReasonFailed),
			wantErr:   relayconnection.ErrInvalidTransition,
			wantState: relayconnection.StateDisconnected,
		},
		{
			name:      "connected から connecting へは移れない",
			before:    []op{start, succeed},
			do:        start,
			wantErr:   relayconnection.ErrInvalidTransition,
			wantState: relayconnection.StateConnected,
		},
		{
			name:      "決まっていない理由は ErrInvalidReason",
			before:    []op{start},
			do:        disconnect("exited"),
			wantErr:   relayconnection.ErrInvalidReason,
			wantState: relayconnection.StateConnecting,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := relayconnection.New()
			for _, b := range tt.before {
				if err := b(c); err != nil {
					t.Fatalf("before: %v", err)
				}
			}

			if err := tt.do(c); !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if c.State() != tt.wantState || c.Reason() != tt.wantReason {
				t.Errorf("got (%s, %q), want (%s, %q)", c.State(), c.Reason(), tt.wantState, tt.wantReason)
			}
		})
	}
}

func TestReason_WaitsLongest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		reason relayconnection.Reason
		want   bool
	}{
		{reason: relayconnection.ReasonNotDeployed, want: true},
		{reason: relayconnection.ReasonUnauthorized, want: true},
		{reason: relayconnection.ReasonVersionMismatch, want: true},
		{reason: relayconnection.ReasonReplaced, want: true},
		{reason: relayconnection.ReasonFailed, want: false},
		{reason: relayconnection.ReasonNone, want: false},
	}

	for _, tt := range tests {
		t.Run(string(tt.reason), func(t *testing.T) {
			t.Parallel()

			if got := tt.reason.WaitsLongest(); got != tt.want {
				t.Errorf("WaitsLongest() = %v, want %v", got, tt.want)
			}
		})
	}
}

// op は、つながりに対する1つの操作。
type op func(c *relayconnection.RelayConnection) error

func start(c *relayconnection.RelayConnection) error   { return c.Start() }
func succeed(c *relayconnection.RelayConnection) error { return c.Succeed() }

func disconnect(reason relayconnection.Reason) op {
	return func(c *relayconnection.RelayConnection) error { return c.Disconnect(reason) }
}
