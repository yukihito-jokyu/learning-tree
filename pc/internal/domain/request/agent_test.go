package request_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestParseAgent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    request.Agent
		wantErr error
	}{
		{name: "claude_code は Claude Code", input: "claude_code", want: request.AgentClaudeCode},
		{name: "codex は Codex", input: "codex", want: request.AgentCodex},
		{name: "空なら ErrInvalidAgent", input: "", wantErr: request.ErrInvalidAgent},
		{name: "大文字の違いも ErrInvalidAgent", input: "Codex", wantErr: request.ErrInvalidAgent},
		{name: "ほかの AI は ErrInvalidAgent", input: "gemini", wantErr: request.ErrInvalidAgent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ParseAgent(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseAgent() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseAgent() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequest_SwitchAgent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		kind         request.Kind
		agent        request.Agent // 今の作成の AI
		state        request.State
		input        request.Agent
		inputModel   string // 新しい AI の設定の既定のモデル
		wantAgent    request.Agent
		wantModel    string
		wantRevision int64
		wantErr      error
	}{
		{
			name: "待ちなら、Codex に変え、モデルを Codex の既定にして版を1つ上げる",
			kind: request.KindRootCreate, agent: request.AgentClaudeCode, state: request.StateWaiting,
			input: request.AgentCodex, inputModel: "gpt-6.2-sol",
			wantAgent: request.AgentCodex, wantModel: "gpt-6.2-sol", wantRevision: 4,
		},
		{
			name: "待ちなら、Claude Code に戻せ、既定が無ければモデルは指定しない（空）になる",
			kind: request.KindRootCreate, agent: request.AgentCodex, state: request.StateWaiting,
			input: request.AgentClaudeCode, wantAgent: request.AgentClaudeCode, wantRevision: 4,
		},
		{
			name: "今と同じ AI でも版を上げ、モデルは既定に戻す",
			kind: request.KindRootCreate, agent: request.AgentCodex, state: request.StateWaiting,
			input: request.AgentCodex, inputModel: "gpt-6.2-astra",
			wantAgent: request.AgentCodex, wantModel: "gpt-6.2-astra", wantRevision: 4,
		},
		{
			name: "派生の待ちの依頼も変えられる",
			kind: request.KindDeriveCreate, agent: request.AgentClaudeCode, state: request.StateWaiting,
			input: request.AgentCodex, inputModel: "gpt-6.2-sol",
			wantAgent: request.AgentCodex, wantModel: "gpt-6.2-sol", wantRevision: 4,
		},
		{
			name: "作成中なら ErrInvalidTransition で変えない",
			kind: request.KindRootCreate, agent: request.AgentClaudeCode, state: request.StateRunning,
			input: request.AgentCodex, wantAgent: request.AgentClaudeCode, wantModel: "opus", wantRevision: 3,
			wantErr: request.ErrInvalidTransition,
		},
		{
			name: "失敗なら ErrInvalidTransition で変えない",
			kind: request.KindRootCreate, agent: request.AgentClaudeCode, state: request.StateFailed,
			input: request.AgentCodex, wantAgent: request.AgentClaudeCode, wantModel: "opus", wantRevision: 3,
			wantErr: request.ErrInvalidTransition,
		},
		{
			name:         "作成の AI が要らない種類なら、待ちでも ErrInvalidAgent で変えない",
			kind:         request.Kind("export"),
			agent:        "",
			state:        request.StateWaiting,
			input:        request.AgentCodex,
			wantAgent:    "",
			wantModel:    "opus",
			wantRevision: 3,
			wantErr:      request.ErrInvalidAgent,
		},
		{
			name:         "種類の検査は状態の検査より先",
			kind:         request.Kind("export"),
			agent:        "",
			state:        request.StateRunning,
			input:        request.AgentCodex,
			wantAgent:    "",
			wantModel:    "opus",
			wantRevision: 3,
			wantErr:      request.ErrInvalidAgent,
		},
		{
			name: "正しくない AI なら ErrInvalidAgent で変えない",
			kind: request.KindRootCreate, agent: request.AgentClaudeCode, state: request.StateWaiting,
			input: request.Agent("gemini"), wantAgent: request.AgentClaudeCode, wantModel: "opus", wantRevision: 3,
			wantErr: request.ErrInvalidAgent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{
				ID:            request.NewID(),
				ProjectID:     project.NewID(),
				Kind:          tt.kind,
				Origin:        request.OriginPC,
				Agent:         tt.agent,
				Model:         "opus",
				Instruction:   "指示文",
				State:         tt.state,
				QueuePosition: 2,
				Revision:      3,
				CreatedAt:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			})

			err := r.SwitchAgent(tt.input, tt.inputModel)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("SwitchAgent() error = %v, want %v", err, tt.wantErr)
			}

			if r.Agent() != tt.wantAgent || r.Model() != tt.wantModel || r.Revision() != tt.wantRevision ||
				r.QueuePosition() != 2 || r.Instruction() != "指示文" {
				t.Errorf("SwitchAgent() 後 = %q モデル %q 版 %d 並び %d 指示文 %q, want %q モデル %q 版 %d 並び 2 指示文 \"指示文\"",
					r.Agent(), r.Model(), r.Revision(), r.QueuePosition(), r.Instruction(),
					tt.wantAgent, tt.wantModel, tt.wantRevision)
			}
		})
	}
}
