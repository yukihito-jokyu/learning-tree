package wails

import (
	"context"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// agentConnectionUsecase は AgentConnectionService が使う、作成の AI とのつながりの操作。
type agentConnectionUsecase interface {
	List(ctx context.Context) (*usecase.AgentConnectionListOutput, error)
	Reconnect(ctx context.Context, in usecase.ReconnectAgentConnectionInput) error
}

// AgentConnectionService は、画面から呼ぶ作成の AI とのつながりの操作。
type AgentConnectionService struct {
	uc agentConnectionUsecase
}

// NewAgentConnectionService は AgentConnectionService を作る。
func NewAgentConnectionService(uc agentConnectionUsecase) *AgentConnectionService {
	return &AgentConnectionService{uc: uc}
}

// List は、作成の AI ごとの今のつながりと、つないだときに読んだモデルの一覧を返す
// （左のメニューの下と設定の接続の表示、設計書の「記録を読み取る」の op=agent_models）。
// 一覧を読めなかったときは、その理由をログに残す。
func (s *AgentConnectionService) List(ctx context.Context) (*AgentConnectionListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	items := make([]AgentConnectionResponse, len(out.Items))
	for i, item := range out.Items {
		if item.ModelsCause != nil {
			slog.WarnContext(ctx, "agent models", "agent", item.Agent, "error", item.ModelsCause)
		}

		models := make([]AgentModelResponse, len(item.Models))
		for j, m := range item.Models {
			models[j] = AgentModelResponse(m)
		}

		items[i] = AgentConnectionResponse{Agent: item.Agent, State: item.State, Reason: item.Reason, Models: models}
	}

	return &AgentConnectionListResponse{Items: items}, nil
}

// Reconnect は、作成の AI の接続の部品を止めて、つなぎ直す（設定の「接続し直す」）。つながったかは List で読む。
func (s *AgentConnectionService) Reconnect(ctx context.Context, req ReconnectAgentConnectionRequest) error {
	if err := s.uc.Reconnect(ctx, usecase.ReconnectAgentConnectionInput{Agent: req.Agent}); err != nil {
		return toAppError(ctx, err, fallbackInternal)
	}

	return nil
}
