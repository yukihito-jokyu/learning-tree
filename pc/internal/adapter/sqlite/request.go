package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var (
	_ usecase.RequestRepository         = (*RequestRepository)(nil)
	_ usecase.RequestDeletionRepository = (*RequestRepository)(nil)
)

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
			model,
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
		nullIfEmpty(req.Model()),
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
			r.model,
			r.instruction,
			r.state,
			r.queue_position,
			r.revision,
			r.error_summary,
			r.created_at,
			r.started_at,
			r.finished_at,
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

// FindByID は ID で依頼を取る。なければ request.ErrNotFound を返す。
func (r *RequestRepository) FindByID(ctx context.Context, id request.ID) (*request.Request, error) {
	const q = `
		SELECT
			r.id,
			r.project_id,
			r.video_id,
			r.kind,
			r.origin,
			r.template_id,
			r.agent,
			r.model,
			r.instruction,
			r.state,
			r.queue_position,
			r.revision,
			r.error_summary,
			r.created_at,
			r.started_at,
			r.finished_at,
			v.title
		FROM requests AS r
		LEFT JOIN videos AS v ON v.id = r.video_id
		WHERE r.id = ?
	`

	return findRequest(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()))
}

// FindAdjacentWaiting は、待ちの並びが position の待ちの依頼の、direction の向きのすぐ隣の待ちの依頼を取る。
// 待ちでない依頼は飛ばす。隣に待ちの依頼が無ければ request.ErrNotFound を返す。
func (r *RequestRepository) FindAdjacentWaiting(
	ctx context.Context,
	position int64,
	direction request.Direction,
) (*request.Request, error) {
	const up = `
		SELECT
			r.id,
			r.project_id,
			r.video_id,
			r.kind,
			r.origin,
			r.template_id,
			r.agent,
			r.model,
			r.instruction,
			r.state,
			r.queue_position,
			r.revision,
			r.error_summary,
			r.created_at,
			r.started_at,
			r.finished_at,
			v.title
		FROM requests AS r
		LEFT JOIN videos AS v ON v.id = r.video_id
		WHERE r.state = 'waiting'
			AND r.queue_position < ?
		ORDER BY
			r.queue_position DESC,
			r.id DESC
		LIMIT 1
	`

	const down = `
		SELECT
			r.id,
			r.project_id,
			r.video_id,
			r.kind,
			r.origin,
			r.template_id,
			r.agent,
			r.model,
			r.instruction,
			r.state,
			r.queue_position,
			r.revision,
			r.error_summary,
			r.created_at,
			r.started_at,
			r.finished_at,
			v.title
		FROM requests AS r
		LEFT JOIN videos AS v ON v.id = r.video_id
		WHERE r.state = 'waiting'
			AND r.queue_position > ?
		ORDER BY
			r.queue_position,
			r.id
		LIMIT 1
	`

	q := down
	if direction == request.DirectionUp {
		q = up
	}

	return findRequest(conn(ctx, r.db).QueryRowContext(ctx, q, position))
}

// UpdatePosition は、待ちのままで保存した版が req.Revision() - 1 のときだけ、待ちの並びと版を書き換える。
// 待ちでないか版が違えば usecase.ErrRevisionConflict を返す。
func (r *RequestRepository) UpdatePosition(ctx context.Context, req *request.Request) error {
	const q = `
		UPDATE requests
		SET
			queue_position = ?,
			revision = ?
		WHERE id = ?
			AND state = 'waiting'
			AND revision = ?
	`

	return r.updateWaiting(ctx, q, req, req.QueuePosition())
}

// UpdateInstruction は、待ちのままで保存した版が req.Revision() - 1 のときだけ、指示文と版を書き換える。
// 処理役が先に取り出した（待ちでなくなった）ときと版が違うときは、書かずに usecase.ErrRevisionConflict を返す。
func (r *RequestRepository) UpdateInstruction(ctx context.Context, req *request.Request) error {
	const q = `
		UPDATE requests
		SET
			instruction = ?,
			revision = ?
		WHERE id = ?
			AND state = 'waiting'
			AND revision = ?
	`

	return r.updateWaiting(ctx, q, req, req.Instruction())
}

// UpdateAgent は、待ちのままで保存した版が req.Revision() - 1 のときだけ、作成の AI・モデル・版を書き換える。
// モデルの空は NULL（指定しない）にする。処理役が先に取り出した（待ちでなくなった）ときと版が違うときは、
// 書かずに usecase.ErrRevisionConflict を返す。
func (r *RequestRepository) UpdateAgent(ctx context.Context, req *request.Request) error {
	const q = `
		UPDATE requests
		SET
			agent = ?,
			model = ?,
			revision = ?
		WHERE id = ?
			AND state = 'waiting'
			AND revision = ?
	`

	return r.updateWaiting(ctx, q, req, string(req.Agent()), nullIfEmpty(req.Model()))
}

// ListOpenByVideos は、videoIDs の動画の依頼のうち、待ち・作成中・取り消し中・失敗のものを、待ちの並びの順で返す。
// ID の並びは JSON の配列にして1つの値で渡し、json_each で開く（数の決まらない IN の並びを SQL の文に組まないため）。
func (r *RequestRepository) ListOpenByVideos(ctx context.Context, videoIDs []video.ID) ([]*request.Request, error) {
	const q = `
		SELECT
			r.id,
			r.project_id,
			r.video_id,
			r.kind,
			r.origin,
			r.template_id,
			r.agent,
			r.model,
			r.instruction,
			r.state,
			r.queue_position,
			r.revision,
			r.error_summary,
			r.created_at,
			r.started_at,
			r.finished_at,
			v.title
		FROM requests AS r
		LEFT JOIN videos AS v ON v.id = r.video_id
		WHERE r.video_id IN (SELECT value FROM json_each(?))
			AND r.state IN ('waiting', 'running', 'canceling', 'failed')
		ORDER BY
			r.queue_position,
			r.id
	`

	ids := make([]string, 0, len(videoIDs))
	for _, id := range videoIDs {
		ids = append(ids, id.String())
	}

	list, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("encode video ids: %w", err)
	}

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, string(list))
	if err != nil {
		return nil, fmt.Errorf("select open requests: %w", err)
	}

	queued, err := scanAll(rows, scanQueuedRequest)
	if err = errors.Join(err, closeRows(rows)); err != nil {
		return nil, err
	}

	reqs := make([]*request.Request, 0, len(queued))
	for _, q := range queued {
		reqs = append(reqs, q.Request)
	}

	return reqs, nil
}

// updateWaiting は、待ちの依頼の列と版を書き換える条件付きの更新 q を、values・新しい版・ID・保存した版の順の値で流す。
// 1行も変わらなければ（待ちでないか版が違えば）usecase.ErrRevisionConflict を返す。
func (r *RequestRepository) updateWaiting(ctx context.Context, q string, req *request.Request, values ...any) error {
	args := append(slices.Clone(values), req.Revision(), req.ID().String(), req.Revision()-1)

	res, err := conn(ctx, r.db).ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("update waiting request: %w", err)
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

// findRequest は、1行を読んで依頼に戻す。行が無ければ request.ErrNotFound を返す。
func findRequest(row *sql.Row) (*request.Request, error) {
	q, err := scanQueuedRequest(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, request.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return q.Request, nil
}

func scanQueuedRequest(row scanner) (usecase.QueuedRequest, error) {
	var (
		id, projectID, kind, origin, state             string
		videoID, templateID, agent, model, instruction sql.Null[string]
		errorSummary                                   sql.Null[string]
		title                                          sql.Null[string]
		position, revision, createdAt                  int64
		startedAt, finishedAt                          sql.Null[int64]
	)

	err := row.Scan(
		&id,
		&projectID,
		&videoID,
		&kind,
		&origin,
		&templateID,
		&agent,
		&model,
		&instruction,
		&state,
		&position,
		&revision,
		&errorSummary,
		&createdAt,
		&startedAt,
		&finishedAt,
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
			Model:         model.V,
			Instruction:   instruction.V,
			State:         request.State(state),
			QueuePosition: position,
			Revision:      revision,
			ErrorSummary:  errorSummary.V,
			CreatedAt:     time.UnixMilli(createdAt).UTC(),
			StartedAt:     fromNullMilli(startedAt),
			FinishedAt:    fromNullMilli(finishedAt),
		}),
		Title: title.V,
	}, nil
}

// nullIfEmpty は、空の文字列を NULL にする（requests.model の NULL は「指定しない」）。
func nullIfEmpty(s string) sql.Null[string] {
	return sql.Null[string]{V: s, Valid: s != ""}
}
