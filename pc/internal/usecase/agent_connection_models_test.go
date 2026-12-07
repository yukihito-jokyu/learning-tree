package usecase

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

func TestAgentConnectionUsecase_Models(t *testing.T) {
	t.Parallel()

	claude := agentconnection.AgentClaudeCode

	tests := []modelsCase{
		{
			name:           "つながったら一度だけ一覧を読み、つながりと一緒に返して、connection_changed をもう一度知らせる",
			results:        []fakeConnectResult{{}},
			models:         []agentconnection.Model{mustModel(t, "opus", "Opus"), mustModel(t, "haiku", "")},
			want:           []AgentModelOutput{{Value: "opus", Name: "Opus"}, {Value: "haiku", Name: "haiku"}},
			wantState:      "connected",
			wantStates:     []string{"connecting", "connected", "connected"},
			wantModelCalls: 1,
		},
		{
			name:           "一覧を読めなければ空にして理由を残し、つながりは connected のまま",
			results:        []fakeConnectResult{{}},
			modelsErr:      errFake,
			want:           []AgentModelOutput{},
			wantCause:      errFake,
			wantState:      "connected",
			wantStates:     []string{"connecting", "connected", "connected"},
			wantModelCalls: 1,
		},
		{
			name:           "モデルの項目が無ければ一覧を空にして理由を残し、connected のまま",
			results:        []fakeConnectResult{{}},
			modelsErr:      errNoModelOptionFake,
			want:           []AgentModelOutput{},
			wantCause:      errNoModelOptionFake,
			wantState:      "connected",
			wantStates:     []string{"connecting", "connected", "connected"},
			wantModelCalls: 1,
		},
		{
			name:           "切れたら一覧と理由を空にする",
			results:        []fakeConnectResult{{dropReason: agentconnection.ReasonLoginRequired}},
			models:         []agentconnection.Model{mustModel(t, "opus", "")},
			dropAfter:      true,
			want:           []AgentModelOutput{},
			wantState:      "disconnected",
			wantStates:     []string{"connecting", "connected", "connected", "disconnected"},
			wantModelCalls: 1,
		},
		{
			name:       "つなげなければ一覧を読まない",
			results:    []fakeConnectResult{connectFailed(agentconnection.ReasonNodeNotFound)},
			models:     []agentconnection.Model{mustModel(t, "opus", "")},
			want:       []AgentModelOutput{},
			wantState:  "disconnected",
			wantStates: []string{"connecting", "disconnected"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				run := tt.start(t)
				defer run.stop()

				waitFor(t, "望む状態", func() bool {
					return slices.Equal(run.notifier.connectionStates(claude), tt.wantStates)
				})
				synctest.Wait()

				tt.check(t, run)
			})
		})
	}
}

// modelsCase は、TestAgentConnectionUsecase_Models の1つの場合。
type modelsCase struct {
	name string
	// Claude Code の Connect の結果。Codex はいつもログインが要るとする
	results   []fakeConnectResult
	models    []agentconnection.Model
	modelsErr error
	// 読んだ後に部品を終わらせる（drop を閉じる）か
	dropAfter  bool
	want       []AgentModelOutput
	wantCause  error
	wantState  string
	wantStates []string
	// Claude Code の一覧を読んだ回数
	wantModelCalls int
}

// start は、つながりを保つ処理を起こし、dropAfter なら一覧を読んだ後に部品を終わらせる。
// 泡の外で作ったチャネルの待ちは泡の時刻を止めないので、切るチャネルは泡の中で作る。
func (tt modelsCase) start(t *testing.T) connectionsRun {
	t.Helper()

	claude := agentconnection.AgentClaudeCode
	results := slices.Clone(tt.results)

	var drop chan struct{}
	if tt.dropAfter {
		drop = make(chan struct{})
		results[0].drop = drop
	}

	run := startConnections(t, map[agentconnection.Agent][]fakeConnectResult{
		agentconnection.AgentClaudeCode: results,
		agentconnection.AgentCodex:      {connectFailed(agentconnection.ReasonLoginRequired)},
	}, func(uc *AgentConnectionUsecase) {
		client, ok := uc.agents.(*fakeAgentClient)
		if !ok {
			t.Fatal("fakeAgentClient でない")
		}

		client.models = map[agentconnection.Agent][]agentconnection.Model{
			agentconnection.AgentClaudeCode: tt.models,
			agentconnection.AgentCodex:      nil,
		}
		client.modelsErr = map[agentconnection.Agent]error{
			agentconnection.AgentClaudeCode: tt.modelsErr,
			agentconnection.AgentCodex:      nil,
		}
	})

	if tt.dropAfter {
		waitFor(t, "一覧を読んだ後", func() bool {
			return slices.Equal(run.notifier.connectionStates(claude), []string{"connecting", "connected", "connected"})
		})
		close(drop)
	}

	return run
}

// check は、一覧と理由、Models の答え、一覧を読んだ回数を確かめる。
func (tt modelsCase) check(t *testing.T, run connectionsRun) {
	t.Helper()

	claude := agentconnection.AgentClaudeCode

	got := connectionOf(t, run.uc, claude)
	if got.State != tt.wantState || !slices.Equal(got.Models, tt.want) || !sameCause(got.ModelsCause, tt.wantCause) {
		t.Errorf("List() = %+v, want 状態 %s・一覧 %+v・理由 %v", got, tt.wantState, tt.want, tt.wantCause)
	}

	wantValues := []string{}
	for _, m := range tt.want {
		wantValues = append(wantValues, m.Value)
	}

	if values := modelValues(run.uc.Models(claude)); !slices.Equal(values, wantValues) {
		t.Errorf("Models() = %v, want %v", values, wantValues)
	}

	if calls := run.client.modelCallCount(claude); calls != tt.wantModelCalls {
		t.Errorf("一覧を読んだ回数 = %d, want %d", calls, tt.wantModelCalls)
	}
}

// errNoModelOptionFake は、作成の AI の答えにモデルの項目が無かったことの代わり（acp の errNoModelOption）。
var errNoModelOptionFake = errors.New("fake: no model config option")

// sameCause は、want が nil なら got も nil か、want なら got が want を包んでいるかを返す。
func sameCause(got, want error) bool {
	if want == nil {
		return got == nil
	}

	return errors.Is(got, want)
}

func mustModel(t *testing.T, value, name string) agentconnection.Model {
	t.Helper()

	m, err := agentconnection.NewModel(value, name)
	if err != nil {
		t.Fatal(err)
	}

	return m
}
