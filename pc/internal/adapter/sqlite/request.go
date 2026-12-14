package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var (
	_ usecase.RequestRepository         = (*RequestRepository)(nil)
	_ usecase.RequestDeletionRepository = (*RequestRepository)(nil)
	_ usecase.PublishRequestRepository  = (*RequestRepository)(nil)
	_ usecase.DeviceRequestReader       = (*RequestRepository)(nil)
)

// RequestRepository は作成の依頼の記録の SQLite での実装。
type RequestRepository struct {
	db *sql.DB
}

// NewRequestRepository は RequestRepository を作る。
func NewRequestRepository(db *sql.DB) *RequestRepository {
	return &RequestRepository{db: db}
}

// Create は依頼の行を1つ足す。結果・開始と終了の時刻など、待ちの間に持たない列は表の既定値にする。
// 種類ごとの引数（書き出しの形式）は params_json に書く。
func (r *RequestRepository) Create(ctx context.Context, req *request.Request) error {
	return r.insert(ctx, req, "")
}

// CreateInRun は、公開の処理 run の依頼（requests.publish_run_id）として、依頼の行を1つ足す。
func (r *RequestRepository) CreateInRun(ctx context.Context, req *request.Request, run publication.RunID) error {
	return r.insert(ctx, req, run)
}

// CreateInRunOf は、依頼 of と同じ公開の処理の run の依頼として（of が run に入っていなければ run に入れずに）、依頼の行を1つ足す
// （YouTube で消えた動画を上げ直す依頼を、限定公開に戻す依頼と同じ run で待つため）。of が無ければ request.ErrNotFound を返す。
func (r *RequestRepository) CreateInRunOf(ctx context.Context, req *request.Request, of request.ID) error {
	const q = `
		SELECT
			publish_run_id
		FROM requests
		WHERE id = ?
	`

	var run sql.Null[string]

	err := conn(ctx, r.db).QueryRowContext(ctx, q, of.String()).Scan(&run)
	if errors.Is(err, sql.ErrNoRows) {
		return request.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("select publish run of request: %w", err)
	}

	return r.insert(ctx, req, publication.RunID(run.V))
}

// ListStatesByRun は、公開の処理 run の依頼の状態を、待ちの並びの順に返す（重ねない）。
func (r *RequestRepository) ListStatesByRun(ctx context.Context, run publication.RunID) ([]request.State, error) {
	const q = `
		SELECT state
		FROM requests
		WHERE publish_run_id = ?
		ORDER BY
			queue_position,
			id
	`

	states, err := selectTexts[request.State](ctx, r.db, q, run.String())
	if err != nil {
		return nil, fmt.Errorf("select request states of run: %w", err)
	}

	return states, nil
}

// AdoptOpenYouTubeRequests は、プロジェクトの videoIDs の動画の、YouTube に上げる依頼と、公開の処理の run の YouTube の設定を
// 変える依頼のうち、待ち・作成中・取り消し中・失敗のものを、公開の処理 run の依頼にし、その動画の ID を重ねずに返す（公開の処理を
// 始め直したとき、前の run の続きの依頼を新しい run で待ち、同じ動画に依頼を二重に作らないため）。run の外の非公開にする依頼と、
// 載せる範囲の外の動画の依頼は移さない（範囲の外の失敗で、新しい run が進まなくならないように）。
// ID の並びは JSON の配列にして1つの値で渡し、json_each で開く。
func (r *RequestRepository) AdoptOpenYouTubeRequests(
	ctx context.Context, projectID project.ID, run publication.RunID, videoIDs []video.ID,
) ([]video.ID, error) {
	const q = `
		UPDATE requests
		SET
			publish_run_id = ?
		WHERE project_id = ?
			AND (
				kind = 'youtube_upload'
				OR (kind = 'youtube_update' AND publish_run_id IS NOT NULL)
			)
			AND state IN ('waiting', 'running', 'canceling', 'failed')
			AND video_id IN (SELECT value FROM json_each(?))
		RETURNING video_id
	`

	list, err := json.Marshal(videoIDs)
	if err != nil {
		return nil, fmt.Errorf("encode video ids: %w", err)
	}

	ids, err := selectTexts[video.ID](ctx, r.db, q, run.String(), projectID.String(), string(list))
	if err != nil {
		return nil, fmt.Errorf("adopt open youtube requests: %w", err)
	}

	slices.Sort(ids)

	return slices.Compact(ids), nil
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
		WHERE r.id = ?
	`

	return findRequest(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()))
}

// FindBySource は、source のスマホが同じ client_request_id で頼んだ依頼を取る（設計書の「作成キューに入れる依頼を作る」の
// 再送・重複）。なければ request.ErrNotFound を返す。
func (r *RequestRepository) FindBySource(ctx context.Context, source request.Source) (*request.Request, error) {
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
		WHERE r.device_id = ?
			AND r.client_request_id = ?
	`

	row := conn(ctx, r.db).QueryRowContext(ctx, q, source.DeviceID().String(), source.ClientRequestID())

	return findRequest(row)
}

// LastCreatedAtByDevice は、スマホごとに、そのスマホが作った依頼の created_at の最大を返す（端末の一覧の「最後の依頼」。
// 人が決めた（2026-12-14、#341 の質問で答えた））。依頼が1つも無いスマホは含めない。
func (r *RequestRepository) LastCreatedAtByDevice(ctx context.Context) (map[device.ID]time.Time, error) {
	const q = `
		SELECT
			device_id,
			MAX(created_at)
		FROM requests
		WHERE device_id IS NOT NULL
		GROUP BY device_id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select last created at by device: %w", err)
	}

	last, err := scanLastCreatedAt(rows)
	if err = errors.Join(err, closeRows(rows)); err != nil {
		return nil, err
	}

	return last, nil
}

func scanLastCreatedAt(rows *sql.Rows) (map[device.ID]time.Time, error) {
	last := map[device.ID]time.Time{}

	for rows.Next() {
		var (
			rawID     string
			createdAt int64
		)
		if err := rows.Scan(&rawID, &createdAt); err != nil {
			return nil, fmt.Errorf("scan last created at: %w", err)
		}

		id, err := device.ParseID(rawID)
		if err != nil {
			return nil, fmt.Errorf("parse device id: %w", err)
		}

		last[id] = time.UnixMilli(createdAt).UTC()
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read last created at: %w", err)
	}

	return last, nil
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

	return r.selectRequests(ctx, "open requests", q, string(list))
}

// ListOpenYouTubeByProject は、プロジェクトの YouTube に上げる依頼と YouTube の設定を変える依頼のうち、待ち・作成中・取り消し中・
// 失敗のものを、公開の処理の run に入っているかを問わず、待ちの並びの順で返す。
func (r *RequestRepository) ListOpenYouTubeByProject(
	ctx context.Context, projectID project.ID,
) ([]*request.Request, error) {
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
		WHERE r.project_id = ?
			AND r.kind IN ('youtube_upload', 'youtube_update')
			AND r.state IN ('waiting', 'running', 'canceling', 'failed')
		ORDER BY
			r.queue_position,
			r.id
	`

	return r.selectRequests(ctx, "open youtube requests", q, projectID.String())
}

// ListFailedByProject は、プロジェクトの依頼のうち、種類と run を問わず失敗のものを待ちの並びの順で返す。
func (r *RequestRepository) ListFailedByProject(ctx context.Context, projectID project.ID) ([]*request.Request, error) {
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
		WHERE r.project_id = ?
			AND r.state = 'failed'
		ORDER BY
			r.queue_position,
			r.id
	`

	return r.selectRequests(ctx, "failed requests", q, projectID.String())
}

// ListByRun は、公開の処理 run の依頼を、状態を問わず待ちの並びの順で返す。
func (r *RequestRepository) ListByRun(ctx context.Context, run publication.RunID) ([]*request.Request, error) {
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
		WHERE r.publish_run_id = ?
		ORDER BY
			r.queue_position,
			r.id
	`

	return r.selectRequests(ctx, "requests of run", q, run.String())
}

// AdoptRequests は、ids の依頼を公開の処理 run の依頼にする。ID の並びは JSON の配列にして1つの値で渡し、json_each で開く。
func (r *RequestRepository) AdoptRequests(ctx context.Context, run publication.RunID, ids []request.ID) error {
	const q = `
		UPDATE requests
		SET
			publish_run_id = ?
		WHERE id IN (SELECT value FROM json_each(?))
	`

	list, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("encode request ids: %w", err)
	}

	if _, err = conn(ctx, r.db).ExecContext(ctx, q, run.String(), string(list)); err != nil {
		return fmt.Errorf("adopt requests: %w", err)
	}

	return nil
}

// selectRequests は、作成キューの1行と同じ列を読む q を args で流し、依頼を返す。what は誤りに付ける読んだものの名前。
func (r *RequestRepository) selectRequests(
	ctx context.Context,
	what, q string,
	args ...any,
) ([]*request.Request, error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("select %s: %w", what, err)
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
		paramsJSON, resultJSON                         string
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
		&paramsJSON,
		&resultJSON,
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

	var (
		params requestParams
		result requestResult
	)

	if err = json.Unmarshal([]byte(paramsJSON), &params); err != nil {
		return usecase.QueuedRequest{}, fmt.Errorf("decode request params: %w", err)
	}

	if err = json.Unmarshal([]byte(resultJSON), &result); err != nil {
		return usecase.QueuedRequest{}, fmt.Errorf("decode request result: %w", err)
	}

	return usecase.QueuedRequest{
		Request: request.Reconstruct(request.Record{
			ID:          request.ID(id),
			ProjectID:   project.ID(projectID),
			VideoID:     video.ID(videoID.V),
			Kind:        request.Kind(kind),
			Origin:      request.Origin(origin),
			TemplateID:  template.ID(templateID.V),
			Agent:       request.Agent(agent.V),
			Model:       model.V,
			Instruction: instruction.V,
			Formats:     params.formats(),
			Outputs:     result.Outputs,
			Upload: request.Upload{
				URL:            params.UploadURL,
				File:           params.uploadFile(),
				YouTubeVideoID: youtubeupload.ID(result.YouTubeVideoID),
			},
			YouTubeChange: params.youtubeChange(),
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

// nullIfEmpty は、空の文字列を NULL にする（requests.model の NULL は「指定しない」。作成の AI・テンプレート・動画の無い依頼の
// agent・template_id・video_id も NULL にする）。
func nullIfEmpty(s string) sql.Null[string] {
	return sql.Null[string]{V: s, Valid: s != ""}
}

// requestParams は params_json の中身（設計書の requests.params_json の「種類ごとの引数」）。書き出しの形式と、
// YouTube に上げる依頼の送信先の場所と、YouTube の設定を変える依頼で送る値を持つ。
type requestParams struct {
	Formats   []string `json:"formats,omitempty"`
	UploadURL string   `json:"uploadUrl,omitempty"`
	// UploadRevision・UploadSize・UploadModifiedAt は、送信先の場所に送っている MP4 の内容の版と大きさと、
	// 最後に書いた時刻（UTC ミリ秒）
	UploadRevision   int64 `json:"uploadRevision,omitempty"`
	UploadSize       int64 `json:"uploadSize,omitempty"`
	UploadModifiedAt int64 `json:"uploadModifiedAt,omitempty"`
	// YouTubeVideoID・Privacy・Title は、YouTube の設定を変える依頼の、YouTube の動画の ID と、変えた後の公開の設定と題
	// （変えないものは書かない）
	YouTubeVideoID string `json:"youTubeVideoId,omitempty"`
	Privacy        string `json:"privacy,omitempty"`
	Title          string `json:"title,omitempty"`
}

// youtubeChange は、YouTube の設定を変える依頼で送る値を返す。ほかの依頼はゼロの値。
func (p requestParams) youtubeChange() request.YouTubeChange {
	return request.YouTubeChange{
		YouTubeVideoID: youtubeupload.ID(p.YouTubeVideoID),
		Privacy:        youtubeupload.Privacy(p.Privacy),
		Title:          p.Title,
	}
}

// uploadFile は、送信先の場所に送っている MP4 の見分けを返す。場所が無ければゼロの値。
func (p requestParams) uploadFile() request.UploadFile {
	if p.UploadURL == "" {
		return request.UploadFile{}
	}

	return request.UploadFile{
		Revision: p.UploadRevision, Size: p.UploadSize, ModifiedAt: time.UnixMilli(p.UploadModifiedAt).UTC(),
	}
}

// requestResult は result_json の中身（設計書の requests.result_json の「出力の場所などの結果」）。書き出したファイルの場所と、
// YouTube に上げた動画の ID を持つ。
type requestResult struct {
	Outputs        []string `json:"outputs,omitempty"`
	YouTubeVideoID string   `json:"youTubeVideoId,omitempty"`
}

func (p requestParams) formats() []request.Format {
	if len(p.Formats) == 0 {
		return nil
	}

	out := make([]request.Format, len(p.Formats))
	for i, f := range p.Formats {
		out[i] = request.Format(f)
	}

	return out
}

// encodeParams は、依頼の種類ごとの引数を params_json の文字列にする。引数の無い依頼は '{}' にする。
func encodeParams(req *request.Request) (string, error) {
	up := req.Upload()

	change := req.YouTubeChange()

	p := requestParams{
		UploadURL:      up.URL,
		YouTubeVideoID: change.YouTubeVideoID.String(),
		Privacy:        string(change.Privacy),
		Title:          change.Title,
	}
	if up.URL != "" {
		p.UploadRevision, p.UploadSize = up.File.Revision, up.File.Size
		p.UploadModifiedAt = up.File.ModifiedAt.UnixMilli()
	}

	for _, f := range req.Formats() {
		p.Formats = append(p.Formats, string(f))
	}

	b, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("encode request params: %w", err)
	}

	return string(b), nil
}

// encodeResult は、依頼の結果を result_json の文字列にする。結果の無い依頼は '{}' にする。
func encodeResult(req *request.Request) (string, error) {
	b, err := json.Marshal(requestResult{
		Outputs:        req.Outputs(),
		YouTubeVideoID: req.Upload().YouTubeVideoID.String(),
	})
	if err != nil {
		return "", fmt.Errorf("encode request result: %w", err)
	}

	return string(b), nil
}

// insert は依頼の行を1つ足す。run が空でなければ、公開の処理の依頼（publish_run_id）にする。
func (r *RequestRepository) insert(ctx context.Context, req *request.Request, run publication.RunID) error {
	params, err := encodeParams(req)
	if err != nil {
		return err
	}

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
			params_json,
			state,
			queue_position,
			publish_run_id,
			revision,
			created_at,
			device_id,
			client_request_id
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
			?,
			?,
			?,
			?,
			?
		)
	`

	_, err = conn(ctx, r.db).ExecContext(ctx, q,
		req.ID().String(),
		req.ProjectID().String(),
		nullIfEmpty(req.VideoID().String()),
		string(req.Kind()),
		string(req.Origin()),
		nullIfEmpty(req.TemplateID().String()),
		nullIfEmpty(string(req.Agent())),
		nullIfEmpty(req.Model()),
		// 指示文は作成の AI が要る依頼だけが持ち、ほかの依頼（書き出し）は NULL にする（data.md の requests.instruction）
		sql.Null[string]{V: req.Instruction(), Valid: req.NeedsAgent()},
		params,
		string(req.State()),
		req.QueuePosition(),
		nullIfEmpty(run.String()),
		req.Revision(),
		req.CreatedAt().UnixMilli(),
		// スマホから頼んだ依頼だけが持ち、PC の依頼は NULL にする（data.md の requests.device_id・client_request_id）
		nullIfEmpty(req.Source().DeviceID().String()),
		nullIfEmpty(req.Source().ClientRequestID()),
	)
	if err != nil {
		return fmt.Errorf("insert request: %w", err)
	}

	return nil
}
