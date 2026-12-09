package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var (
	_ usecase.RequestQueueRepository  = (*RequestRepository)(nil)
	_ usecase.RequestParamsRepository = (*RequestRepository)(nil)
)

// ListByState は、state の依頼を待ちの並びの順で返す。
func (r *RequestRepository) ListByState(ctx context.Context, state request.State) ([]*request.Request, error) {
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
			r.params_json,
			r.result_json,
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
		WHERE r.state = ?
		ORDER BY
			r.queue_position,
			r.id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, string(state))
	if err != nil {
		return nil, fmt.Errorf("select requests by state: %w", err)
	}
	defer rows.Close()

	queued, err := scanAll(rows, scanQueuedRequest)
	if err != nil {
		return nil, err
	}

	reqs := make([]*request.Request, 0, len(queued))
	for _, q := range queued {
		reqs = append(reqs, q.Request)
	}

	return reqs, nil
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

// UpdateState は、保存した版が r.Revision() - 1 のときだけ、状態・結果・失敗の要約・始めた時刻・終えた時刻・待ちの並び・版を書き換える。
// 待ちの並びを変えるのは、もう一度試す（待ちの最後に戻す）ときだけ。結果を持つのは完了した書き出しだけ。
// 版が違えば usecase.ErrRevisionConflict を返す。
func (r *RequestRepository) UpdateState(ctx context.Context, req *request.Request) error {
	const q = `
		UPDATE requests
		SET
			state = ?,
			result_json = ?,
			error_summary = ?,
			started_at = ?,
			finished_at = ?,
			queue_position = ?,
			revision = ?
		WHERE id = ?
			AND revision = ?
	`

	result, err := encodeResult(req)
	if err != nil {
		return err
	}

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(req.State()),
		result,
		sql.Null[string]{V: req.ErrorSummary(), Valid: req.ErrorSummary() != ""},
		nullMilli(req.StartedAt()),
		nullMilli(req.FinishedAt()),
		req.QueuePosition(),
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

// UpdateParams は、依頼の種類ごとの引数（params_json）を書き換える。版は変えない（作成中の依頼の引数は処理役だけが書くため）。
// 依頼が無ければ request.ErrNotFound を返す。
func (r *RequestRepository) UpdateParams(ctx context.Context, req *request.Request) error {
	const q = `
		UPDATE requests
		SET
			params_json = ?
		WHERE id = ?
	`

	params, err := encodeParams(req)
	if err != nil {
		return err
	}

	res, err := conn(ctx, r.db).ExecContext(ctx, q, params, req.ID().String())
	if err != nil {
		return fmt.Errorf("update request params: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated requests: %w", err)
	}

	if n == 0 {
		return request.ErrNotFound
	}

	return nil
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
