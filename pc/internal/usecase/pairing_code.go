package usecase

import (
	"context"
	"fmt"
	"time"
)

// PairingCodeOutput は、取り次ぎ役が作ったつなぎ込みのコードと期限。
type PairingCodeOutput struct {
	Code      string
	ExpiresAt time.Time
}

// PairingCodeUsecase は、つなぎ込みのコードの操作（設計書の「スマホとPCをつなぐ・外す」の1）。
// コードと期限は取り次ぎ役が決めて持ち、PC は保存しない。
type PairingCodeUsecase struct {
	relay PairingCodeClient
}

// NewPairingCodeUsecase は PairingCodeUsecase を作る。
func NewPairingCodeUsecase(relay PairingCodeClient) *PairingCodeUsecase {
	return &PairingCodeUsecase{relay: relay}
}

// Create は、取り次ぎ役に新しいコードを作らせる。前の有効なコードは取り次ぎ役が無効にする（設計書の再送・重複）。
// つながっていなければ ErrRelayOffline、paired のスマホが5台なら ErrDeviceLimit、答えが届かなければ ErrRelayNoAnswer を包んで返す。
func (uc *PairingCodeUsecase) Create(ctx context.Context) (*PairingCodeOutput, error) {
	code, err := uc.relay.IssueCode(ctx)
	if err != nil {
		return nil, fmt.Errorf("issue pairing code: %w", err)
	}

	return &PairingCodeOutput{Code: code.Code(), ExpiresAt: code.ExpiresAt()}, nil
}
