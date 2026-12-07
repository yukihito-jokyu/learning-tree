package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.QueueControlRepository = (*QueueControlRepository)(nil)

// QueueControlRepository は作成キューの運転の状態と実行枠の記録の SQLite での実装。
type QueueControlRepository struct {
	db *sql.DB
}

// NewQueueControlRepository は QueueControlRepository を作る。
func NewQueueControlRepository(db *sql.DB) *QueueControlRepository {
	return &QueueControlRepository{db: db}
}

// Find は main の1行を取る。行は移行で作ってあり、消さない。
func (r *QueueControlRepository) Find(ctx context.Context) (*queuecontrol.QueueControl, error) {
	const q = `
		SELECT
			run_state,
			running_request_id,
			updated_at
		FROM queue_control
		WHERE slot_id = 'main'
	`

	var (
		runState  string
		running   sql.Null[string]
		updatedAt int64
	)

	if err := conn(ctx, r.db).QueryRowContext(ctx, q).Scan(&runState, &running, &updatedAt); err != nil {
		return nil, fmt.Errorf("select queue control: %w", err)
	}

	return queuecontrol.Reconstruct(queuecontrol.Record{
		RunState:         queuecontrol.RunState(runState),
		RunningRequestID: request.ID(running.V),
		UpdatedAt:        time.UnixMilli(updatedAt).UTC(),
	}), nil
}

// Claim は、記録の実行枠が空で動いているときだけ、実行枠と運転の状態を書く（設計書の並行制御「queue_controlの実行枠と…」）。
// Go の排他に頼らず条件付きの更新で決め、0件なら queuecontrol.ErrSlotTaken を返す。
func (r *QueueControlRepository) Claim(ctx context.Context, qc *queuecontrol.QueueControl) error {
	const q = `
		UPDATE queue_control
		SET
			run_state = ?,
			running_request_id = ?,
			updated_at = ?
		WHERE slot_id = 'main'
			AND running_request_id IS NULL
			AND run_state = 'active'
	`

	return r.write(ctx, q, qc, queuecontrol.ErrSlotTaken)
}

// Release は、記録の実行枠が released の依頼のときだけ、実行枠と運転の状態を書く。0件なら queuecontrol.ErrSlotEmpty を返す。
func (r *QueueControlRepository) Release(
	ctx context.Context,
	qc *queuecontrol.QueueControl,
	released request.ID,
) error {
	const q = `
		UPDATE queue_control
		SET
			run_state = ?,
			running_request_id = ?,
			updated_at = ?
		WHERE slot_id = 'main'
			AND running_request_id = ?
	`

	return r.write(ctx, q, qc, queuecontrol.ErrSlotEmpty, released.String())
}

// UpdateRunState は、記録の運転の状態が from で実行枠が qc と同じときだけ、運転の状態を書く（止める・再開する）。
// 実行枠は変えない。0件なら queuecontrol.ErrRunStateChanged を返す。
func (r *QueueControlRepository) UpdateRunState(
	ctx context.Context,
	qc *queuecontrol.QueueControl,
	from queuecontrol.RunState,
) error {
	const q = `
		UPDATE queue_control
		SET
			run_state = ?,
			running_request_id = ?,
			updated_at = ?
		WHERE slot_id = 'main'
			AND run_state = ?
			AND running_request_id IS ?
	`

	running := qc.RunningRequestID().String()

	return r.write(ctx, q, qc, queuecontrol.ErrRunStateChanged,
		string(from), sql.Null[string]{V: running, Valid: running != ""})
}

func (r *QueueControlRepository) write(
	ctx context.Context,
	q string,
	qc *queuecontrol.QueueControl,
	none error,
	cond ...any,
) error {
	running := qc.RunningRequestID().String()
	args := append([]any{
		string(qc.RunState()),
		sql.Null[string]{V: running, Valid: running != ""},
		qc.UpdatedAt().UnixMilli(),
	}, cond...)

	res, err := conn(ctx, r.db).ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("update queue control: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated queue control: %w", err)
	}

	if n == 0 {
		return none
	}

	return nil
}
