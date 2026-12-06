package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.RequestRepository = (*RequestRepository)(nil)

// RequestRepository は作成の依頼の記録の SQLite での実装。
type RequestRepository struct {
	db *sql.DB
}

// NewRequestRepository は RequestRepository を作る。
func NewRequestRepository(db *sql.DB) *RequestRepository {
	return &RequestRepository{db: db}
}

// Create は依頼の行を1つ足す。引数・結果・開始と終了の時刻など、待ちの間に持たない列は表の既定値にする。
func (r *RequestRepository) Create(ctx context.Context, req *request.Request) error {
	const q = `
		INSERT INTO requests (
			id,
			project_id,
			video_id,
			kind,
			origin,
			template_id,
			agent,
			instruction,
			state,
			queue_position,
			revision,
			created_at
		)
		VALUES (
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?
		)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		req.ID().String(),
		req.ProjectID().String(),
		req.VideoID().String(),
		string(req.Kind()),
		string(req.Origin()),
		req.TemplateID().String(),
		string(req.Agent()),
		req.Instruction(),
		string(req.State()),
		req.QueuePosition(),
		req.Revision(),
		req.CreatedAt().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("insert request: %w", err)
	}

	return nil
}

// MaxQueuePosition は、すべての依頼の待ちの並びの最大を返す。依頼が無ければ 0 を返す。
func (r *RequestRepository) MaxQueuePosition(ctx context.Context) (int64, error) {
	const q = `
		SELECT
			COALESCE(MAX(queue_position), 0)
		FROM requests
	`

	var position int64

	if err := conn(ctx, r.db).QueryRowContext(ctx, q).Scan(&position); err != nil {
		return 0, fmt.Errorf("select max queue position: %w", err)
	}

	return position, nil
}

// ListStatesByProject は、プロジェクトの依頼の状態を、重ねずに名前の順で返す。
func (r *RequestRepository) ListStatesByProject(ctx context.Context, projectID project.ID) ([]request.State, error) {
	const q = `
		SELECT DISTINCT
			state
		FROM requests
		WHERE project_id = ?
		ORDER BY
			state
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, projectID.String())
	if err != nil {
		return nil, fmt.Errorf("select request states: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, func(s scanner) (request.State, error) {
		var state string
		if err := s.Scan(&state); err != nil {
			return "", fmt.Errorf("scan request state: %w", err)
		}

		return request.State(state), nil
	})
}
