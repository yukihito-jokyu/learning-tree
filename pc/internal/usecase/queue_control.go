package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
)

// QueueControlOutput は、作成キューの運転の状態（active・stopping・stopped のどれか）。
type QueueControlOutput struct {
	RunState string
}

// QueueControlUsecase は、作成キューの運転の操作（設計書の「作成キューを止める・再開する」）。
type QueueControlUsecase struct {
	queueControl QueueControlRepository
	tx           TxManager
	notifier     Notifier
	waker        QueueWaker
	now          func() time.Time
}

// NewQueueControlUsecase は QueueControlUsecase を作る。waker は、止まっていたキューを再開したときに処理役を起こす。
func NewQueueControlUsecase(
	queueControl QueueControlRepository,
	tx TxManager,
	notifier Notifier,
	waker QueueWaker,
) *QueueControlUsecase {
	return &QueueControlUsecase{queueControl: queueControl, tx: tx, notifier: notifier, waker: waker, now: time.Now}
}

// Get は、今の運転の状態を返す（画面の「止める」「再開する」の出し分けに使う）。
func (uc *QueueControlUsecase) Get(ctx context.Context) (*QueueControlOutput, error) {
	qc, err := uc.queueControl.Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("find queue control: %w", err)
	}

	return &QueueControlOutput{RunState: string(qc.RunState())}, nil
}

// Pause はキューを止める（action=stop）。作成中があれば止める予約（stopping）に、無ければすぐ止める（stopped）。
// 処理役の取り出しと同じ1行を1つのトランザクションで読んで書くので、取り出しと同時でも、先に確定した方に合わせた答えになる。
// 既に止める予約か止まっていれば、記録を変えずに今の状態を返す。
func (uc *QueueControlUsecase) Pause(ctx context.Context) (*QueueControlOutput, error) {
	state, _, err := uc.change(ctx, (*queuecontrol.QueueControl).Pause)
	if err != nil {
		return nil, err
	}

	return &QueueControlOutput{RunState: string(state)}, nil
}

// Resume はキューを再開する（action=resume）。止まっていたなら処理役を起こす。止める予約のときは、処理役が作成中の1本を
// 終えた後に続けて取り出すので起こさない。既に動いていれば、記録を変えずに今の状態を返す。
func (uc *QueueControlUsecase) Resume(ctx context.Context) (*QueueControlOutput, error) {
	state, from, err := uc.change(ctx, (*queuecontrol.QueueControl).Resume)
	if err != nil {
		return nil, err
	}

	if from == queuecontrol.RunStateStopped && state == queuecontrol.RunStateActive {
		uc.waker.Wake()
	}

	return &QueueControlOutput{RunState: string(state)}, nil
}

// change は、1つのトランザクションで運転の状態を読み、op で変わったときだけ書く。変えたらコミットの後に queue_changed を送る。
// 変えた後の状態と、変える前の状態を返す。
func (uc *QueueControlUsecase) change(
	ctx context.Context,
	op func(q *queuecontrol.QueueControl, now time.Time) bool,
) (queuecontrol.RunState, queuecontrol.RunState, error) {
	var (
		state   queuecontrol.RunState
		from    queuecontrol.RunState
		changed bool
	)

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		qc, err := uc.queueControl.Find(ctx)
		if err != nil {
			return fmt.Errorf("find queue control: %w", err)
		}

		from = qc.RunState()
		changed = op(qc, uc.now())
		state = qc.RunState()

		if !changed {
			return nil
		}

		if err = uc.queueControl.UpdateRunState(ctx, qc, from); err != nil {
			return fmt.Errorf("update queue run state: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", "", err
	}

	if changed {
		// 運転の状態は依頼ごとのものではないので、依頼の ID を渡さない（画面への知らせの data に request_id を入れない）
		uc.notifier.QueueChanged(ctx, "")
	}

	return state, from, nil
}
