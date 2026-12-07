package agentconnection_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestNewModel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		value     string
		modelName string
		wantName  string
		wantErr   error
	}{
		{name: "値と表示名を持つ", value: "haiku", modelName: "Haiku", wantName: "Haiku"},
		{name: "表示名が空なら値を表示名にする", value: "gpt-6.2-sol", wantName: "gpt-6.2-sol"},
		{name: "値が空なら ErrInvalidModel", modelName: "Haiku", wantErr: agentconnection.ErrInvalidModel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := agentconnection.NewModel(tt.value, tt.modelName)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Value() != tt.value || got.Name() != tt.wantName {
				t.Errorf("got = (%s, %s), want (%s, %s)", got.Value(), got.Name(), tt.value, tt.wantName)
			}
		})
	}
}

func TestAgentConnection_LoadModels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// before は一覧を読む前の操作、after は読んだ後の操作
		before     []operation
		after      []operation
		wantValues []string
		wantErr    error
	}{
		{
			name:       "つながっていれば一覧を持つ",
			before:     []operation{start, succeed},
			wantValues: []string{"opus", "haiku"},
		},
		{
			name:    "つないでいる間は ErrInvalidTransition で、持たない",
			before:  []operation{start},
			wantErr: agentconnection.ErrInvalidTransition,
		},
		{
			name:    "つながっていなければ ErrInvalidTransition で、持たない",
			wantErr: agentconnection.ErrInvalidTransition,
		},
		{
			name:   "切れたら一覧を空にする",
			before: []operation{start, succeed},
			after:  []operation{disconnect(agentconnection.ReasonExited)},
		},
		{
			name:   "つながり直しても、読み直すまでは空",
			before: []operation{start, succeed},
			after:  []operation{disconnect(agentconnection.ReasonNone), start, succeed},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := agentconnection.NewAll()[0]
			apply(t, c, tt.before)

			err := c.LoadModels(models(t, "opus", "haiku"))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("LoadModels() error = %v, want %v", err, tt.wantErr)
			}

			apply(t, c, tt.after)

			got := []string{}
			for _, m := range c.Models() {
				got = append(got, m.Value())
			}

			if want := append([]string{}, tt.wantValues...); !slices.Equal(got, want) {
				t.Errorf("Models() = %v, want %v", got, want)
			}
		})
	}
}

func apply(t *testing.T, c *agentconnection.AgentConnection, ops []operation) {
	t.Helper()

	for _, op := range ops {
		if err := op(c); err != nil {
			t.Fatalf("前の操作 error = %v", err)
		}
	}
}

func models(t *testing.T, values ...string) []agentconnection.Model {
	t.Helper()

	out := make([]agentconnection.Model, 0, len(values))
	for _, v := range values {
		m, err := agentconnection.NewModel(v, "")
		if err != nil {
			t.Fatal(err)
		}

		out = append(out, m)
	}

	return out
}
