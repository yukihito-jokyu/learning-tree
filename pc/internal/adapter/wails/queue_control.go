package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// queueControlUsecase は QueueControlService が使う作成キューの運転の操作。
type queueControlUsecase interface {
	Get(ctx context.Context) (*usecase.QueueControlOutput, error)
	Pause(ctx context.Context) (*usecase.QueueControlOutput, error)
	Resume(ctx context.Context) (*usecase.QueueControlOutput, error)
}

// QueueControlService は画面から呼ぶ作成キューの運転の操作。
type QueueControlService struct {
	uc queueControlUsecase
}

// NewQueueControlService は QueueControlService を作る。
func NewQueueControlService(uc queueControlUsecase) *QueueControlService {
	return &QueueControlService{uc: uc}
}

// Get は、今の運転の状態を返す（画面の「キューを止める」「キューを再開する」の出し分け）。
func (s *QueueControlService) Get(ctx context.Context) (*QueueControlResponse, error) {
	out, err := s.uc.Get(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := QueueControlResponse(*out)

	return &res, nil
}

// Pause は、キューを止める（設計書の「作成キューを止める・再開する」の action=stop）。作成中があれば stopping、無ければ stopped を返す。
func (s *QueueControlService) Pause(ctx context.Context) (*QueueControlResponse, error) {
	out, err := s.uc.Pause(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := QueueControlResponse(*out)

	return &res, nil
}

// Resume は、キューを再開する（action=resume）。active を返す。
func (s *QueueControlService) Resume(ctx context.Context) (*QueueControlResponse, error) {
	out, err := s.uc.Resume(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := QueueControlResponse(*out)

	return &res, nil
}
