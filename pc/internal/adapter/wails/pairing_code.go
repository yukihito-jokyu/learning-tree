package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// pairingCodeUsecase は PairingCodeService が使う、つなぎ込みのコードの操作。
type pairingCodeUsecase interface {
	Create(ctx context.Context) (*usecase.PairingCodeOutput, error)
}

// PairingCodeService は、画面から呼ぶつなぎ込みのコードの操作（設定の「端末を追加する」）。
type PairingCodeService struct {
	uc pairingCodeUsecase
}

// NewPairingCodeService は PairingCodeService を作る。
func NewPairingCodeService(uc pairingCodeUsecase) *PairingCodeService {
	return &PairingCodeService{uc: uc}
}

// Create は、取り次ぎ役に新しいつなぎ込みのコードを作らせる（設計書の「つなぎ込みのコードを作る」）。
// 作れなければ RELAY_OFFLINE・DEVICE_LIMIT・RESULT_UNKNOWN を返す。
func (s *PairingCodeService) Create(ctx context.Context) (*PairingCodeResponse, error) {
	out, err := s.uc.Create(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return &PairingCodeResponse{Code: out.Code, ExpiresAt: out.ExpiresAt.UnixMilli()}, nil
}
