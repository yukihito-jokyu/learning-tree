package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// relayConnectionUsecase は RelayConnectionService が使う、取り次ぎ役とのつながりの操作。
type relayConnectionUsecase interface {
	Get(ctx context.Context) (*usecase.RelayConnectionOutput, error)
}

// RelayConnectionService は、画面から呼ぶ取り次ぎ役とのつながりの操作。
type RelayConnectionService struct {
	uc relayConnectionUsecase
}

// NewRelayConnectionService は RelayConnectionService を作る。
func NewRelayConnectionService(uc relayConnectionUsecase) *RelayConnectionService {
	return &RelayConnectionService{uc: uc}
}

// Get は、取り次ぎ役との今のつながりを返す（設定の「スマホから頼む」の接続の表示）。
func (s *RelayConnectionService) Get(ctx context.Context) (*RelayConnectionResponse, error) {
	out, err := s.uc.Get(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return &RelayConnectionResponse{State: out.State, Reason: out.Reason}, nil
}
