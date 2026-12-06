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

// requestColumns は、依頼の1行を scanRequest で読む列の並び。
const requestColumns = `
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
	error_summary,
	created_at,
	started_at,
	finished_at
`

var _ usecase.RequestQueueRepository = (*RequestRepository)(nil)

// FindByID は ID で依頼を取る。なければ request.ErrNotFound を返す。
func (r *RequestRepository) FindByID(ctx context.Context, id request.ID) (*request.Request, error) {
	const q = `SELECT` + requestColumns + `FROM requests WHERE id = ?`

	return scanOne(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()), scanRequest, request.ErrNotFound)
}

// ListByState は、state の依頼を待ちの並びの順で返す。
func (r *RequestRepository) ListByState(ctx context.Context, state request.State) ([]*request.Request, error) {
	const q = `
		SELECT` + requestColumns + `
		FROM requests
		WHERE state = ?
		ORDER BY
			queue_position,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, string(state))
	if err != nil {
		return nil, fmt.Errorf("select requests by state: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, scanRequest)
}

// CountActive は、待ち・作成中・取り消し中の依頼の数を返す。
func (r *RequestRepository) CountActive(ctx context.Context) (int64, error) {
	const q = `
		SELECT
			count(*)
		FROM requests
		WHERE state IN ('waiting', 'running', 'canceling')
	`

	var n int64
	if err := conn(ctx, r.db).QueryRowContext(ctx, q).Scan(&n); err != nil {
		return 0, fmt.Errorf("count active requests: %w", err)
	}

	return n, nil
}

// UpdateState は、保存した版が r.Revision() - 1 のときだけ、状態・失敗の要約・始めた時刻・終えた時刻・版を書き換える。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *RequestRepository) UpdateState(ctx context.Context, req *request.Request) error {
	const q = `
		UPDATE requests
		SET
			state = ?,
			error_summary = ?,
			started_at = ?,
			finished_at = ?,
			revision = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(req.State()),
		sql.Null[string]{V: req.ErrorSummary(), Valid: req.ErrorSummary() != ""},
		nullMilli(req.StartedAt()),
		nullMilli(req.FinishedAt()),
		req.Revision(),
		req.ID().String(),
		req.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update request state: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated requests: %w", err)
	}

	if n == 0 {
		return usecase.ErrRevisionConflict
	}

	return nil
}

func scanRequest(row scanner) (*request.Request, error) {
	var (
		id, projectID, kind, origin, state                    string
		videoID, templateID, agent, instruction, errorSummary sql.Null[string]
		position, revision, createdAt                         int64
		startedAt, finishedAt                                 sql.Null[int64]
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
		&startedAt,
		&finishedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan request: %w", err)
	}

	return request.Reconstruct(request.Record{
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
		StartedAt:     fromNullMilli(startedAt),
		FinishedAt:    fromNullMilli(finishedAt),
	}), nil
}

// nullMilli は、時刻を UTC ミリ秒の列の値にする。ゼロの値は NULL にする。
func nullMilli(t time.Time) sql.Null[int64] {
	return sql.Null[int64]{V: t.UnixMilli(), Valid: !t.IsZero()}
}

// fromNullMilli は、UTC ミリ秒の列の値を時刻にする。NULL はゼロの値にする。
func fromNullMilli(v sql.Null[int64]) time.Time {
	if !v.Valid {
		return time.Time{}
	}

	return time.UnixMilli(v.V).UTC()
}
