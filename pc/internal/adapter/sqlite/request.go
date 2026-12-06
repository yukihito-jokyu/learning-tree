package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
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

// ListQueue は、取り消し済みを除くすべての依頼を、待ちの並びの順で返す。題は作る動画の題で、動画が無ければ空にする。
func (r *RequestRepository) ListQueue(ctx context.Context) ([]usecase.QueuedRequest, error) {
	const q = `
		SELECT
			r.id,
			r.project_id,
			r.video_id,
			r.kind,
			r.origin,
			r.template_id,
			r.agent,
			r.instruction,
			r.state,
			r.queue_position,
			r.revision,
			r.error_summary,
			r.created_at,
			v.title
		FROM requests AS r
		LEFT JOIN videos AS v ON v.id = r.video_id
		WHERE r.state <> 'canceled'
		ORDER BY
			r.queue_position,
			r.id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select queue: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, scanQueuedRequest)
}

func scanQueuedRequest(row scanner) (usecase.QueuedRequest, error) {
	var (
		id, projectID, kind, origin, state                    string
		videoID, templateID, agent, instruction, errorSummary sql.Null[string]
		title                                                 sql.Null[string]
		position, revision, createdAt                         int64
	)

	err := row.Scan(
		&id,
		&projectID,
		&videoID,
		&kind,
		&origin,
		&templateID,
		&agent,
		&instruction,
		&state,
		&position,
		&revision,
		&errorSummary,
		&createdAt,
		&title,
	)
	if err != nil {
		return usecase.QueuedRequest{}, fmt.Errorf("scan queued request: %w", err)
	}

	return usecase.QueuedRequest{
		Request: request.Reconstruct(request.Record{
			ID:            request.ID(id),
			ProjectID:     project.ID(projectID),
			VideoID:       video.ID(videoID.V),
			Kind:          request.Kind(kind),
			Origin:        request.Origin(origin),
			TemplateID:    template.ID(templateID.V),
			Agent:         request.Agent(agent.V),
			Instruction:   instruction.V,
			State:         request.State(state),
			QueuePosition: position,
			Revision:      revision,
			ErrorSummary:  errorSummary.V,
			CreatedAt:     time.UnixMilli(createdAt).UTC(),
		}),
		Title: title.V,
	}, nil
}
