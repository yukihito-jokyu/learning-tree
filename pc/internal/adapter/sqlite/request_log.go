package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.RequestLogRepository = (*RequestLogRepository)(nil)

// RequestLogRepository は依頼ごとのログの記録の SQLite での実装。
type RequestLogRepository struct {
	db *sql.DB
}

// NewRequestLogRepository は RequestLogRepository を作る。
func NewRequestLogRepository(db *sql.DB) *RequestLogRepository {
	return &RequestLogRepository{db: db}
}

// Append は、依頼の今の最大の順番 + 1 でログの1行を足す。書き込みは1本なので、順番は重ならない。
func (r *RequestLogRepository) Append(ctx context.Context, l *requestlog.RequestLog) error {
	const q = `
		INSERT INTO request_logs (
			request_id,
			seq,
			at,
			level,
			message
		)
		SELECT
			?,
			coalesce(max(seq), 0) + 1,
			?,
			?,
			?
		FROM request_logs
		WHERE request_id = ?
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		l.RequestID().String(),
		l.At().UnixMilli(),
		string(l.Level()),
		l.Message(),
		l.RequestID().String(),
	)
	if err != nil {
		return fmt.Errorf("insert request log: %w", err)
	}

	return nil
}

// ListByRequest は、依頼のログを順番に返す。
func (r *RequestLogRepository) ListByRequest(ctx context.Context, id request.ID) ([]*requestlog.RequestLog, error) {
	const q = `
		SELECT
			seq,
			at,
			level,
			message
		FROM request_logs
		WHERE request_id = ?
		ORDER BY
			seq
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, id.String())
	if err != nil {
		return nil, fmt.Errorf("select request logs: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, func(s scanner) (*requestlog.RequestLog, error) {
		var (
			seq, at        int64
			level, message string
		)

		if err := s.Scan(&seq, &at, &level, &message); err != nil {
			return nil, fmt.Errorf("scan request log: %w", err)
		}

		return requestlog.Reconstruct(requestlog.Record{
			RequestID: id,
			Seq:       seq,
			At:        time.UnixMilli(at).UTC(),
			Level:     requestlog.Level(level),
			Message:   message,
		}), nil
	})
}
