package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// queueWorkerUsecase は QueueWorkerService が使う、作成の処理役の様子の読み取り。
type queueWorkerUsecase interface {
	Get(ctx context.Context) (*usecase.QueueWorkerOutput, error)
}

// QueueWorkerService は、画面から呼ぶ作成の処理役の様子の読み取り。
type QueueWorkerService struct {
	uc queueWorkerUsecase
}

// NewQueueWorkerService は QueueWorkerService を作る。
func NewQueueWorkerService(uc queueWorkerUsecase) *QueueWorkerService {
	return &QueueWorkerService{uc: uc}
}

// Get は、作成中の依頼の段階・始めた時刻・作成の AI の最後の1行と、利用の上限に当たっている作成の AI を返す
// （設計書の「作成キュー」の表示状態）。処理役のメモリにだけある値なので、依頼の一覧とは別に読む。
func (s *QueueWorkerService) Get(ctx context.Context) (*QueueWorkerResponse, error) {
	out, err := s.uc.Get(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newQueueWorkerResponse(out)

	return &res, nil
}
