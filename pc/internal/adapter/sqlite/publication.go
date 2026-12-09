package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.PublicationRepository = (*PublicationRepository)(nil)

// PublicationRepository は、プロジェクトの公開の記録（publications・publication_roots・published_videos）の SQLite での実装。
type PublicationRepository struct {
	db *sql.DB
}

// NewPublicationRepository は PublicationRepository を作る。
func NewPublicationRepository(db *sql.DB) *PublicationRepository {
	return &PublicationRepository{db: db}
}

// FindByProject は、プロジェクトの公開を取る。無ければ publication.ErrNotFound を返す。
func (r *PublicationRepository) FindByProject(ctx context.Context, id project.ID) (*publication.Publication, error) {
	const q = `
		SELECT
			project_id,
			state,
			scope,
			viewer,
			passphrase_salt,
			passphrase_iterations,
			passphrase_hash,
			slug,
			run_id,
			map_revision,
			last_reflected_at,
			revision
		FROM publications
		WHERE project_id = ?
	`

	rec, err := scanPublication(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, publication.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	if rec.Roots, err = r.listRoots(ctx, id); err != nil {
		return nil, err
	}

	return publication.Reconstruct(rec), nil
}

// List は、全てのプロジェクトの公開を、プロジェクトの ID の順に返す。
func (r *PublicationRepository) List(ctx context.Context) ([]*publication.Publication, error) {
	const q = `
		SELECT
			project_id,
			state,
			scope,
			viewer,
			passphrase_salt,
			passphrase_iterations,
			passphrase_hash,
			slug,
			run_id,
			map_revision,
			last_reflected_at,
			revision
		FROM publications
		ORDER BY project_id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select publications: %w", err)
	}

	recs, err := scanAll(rows, scanPublication)
	if err = errors.Join(err, closeRows(rows)); err != nil {
		return nil, err
	}

	items := make([]*publication.Publication, 0, len(recs))

	for _, rec := range recs {
		if rec.Roots, err = r.listRoots(ctx, rec.ProjectID); err != nil {
			return nil, err
		}

		items = append(items, publication.Reconstruct(rec))
	}

	return items, nil
}

// Create は、公開の行と範囲の元の動画を加える。2つ以上の書き込みなので、呼び手が TxManager.Do で囲む。
func (r *PublicationRepository) Create(ctx context.Context, p *publication.Publication) error {
	const q = `
		INSERT INTO publications (
			project_id,
			state,
			scope,
			viewer,
			passphrase_salt,
			passphrase_iterations,
			passphrase_hash,
			slug,
			run_id,
			map_revision,
			last_reflected_at,
			revision
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	salt, iterations, hash := passphraseColumns(p)

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		p.ProjectID().String(),
		string(p.State()),
		string(p.Scope()),
		string(p.Viewer()),
		salt,
		iterations,
		hash,
		p.Slug().String(),
		nullIfEmpty(p.RunID().String()),
		p.MapRevision(),
		nullMilli(p.LastReflectedAt()),
		p.Revision(),
	)
	if err != nil {
		return fmt.Errorf("insert publication: %w", err)
	}

	return r.replaceRoots(ctx, p)
}

// Update は、保存した版が p.Revision() - 1 のときだけ、公開の行を書き換え、範囲の元の動画を置き換える。
// 版が違えば usecase.ErrRevisionConflict を返す。2つ以上の書き込みなので、呼び手が TxManager.Do で囲む。
func (r *PublicationRepository) Update(ctx context.Context, p *publication.Publication) error {
	const q = `
		UPDATE publications
		SET
			state = ?,
			scope = ?,
			viewer = ?,
			passphrase_salt = ?,
			passphrase_iterations = ?,
			passphrase_hash = ?,
			run_id = ?,
			map_revision = ?,
			last_reflected_at = ?,
			revision = ?
		WHERE project_id = ?
			AND revision = ?
	`

	salt, iterations, hash := passphraseColumns(p)

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(p.State()),
		string(p.Scope()),
		string(p.Viewer()),
		salt,
		iterations,
		hash,
		nullIfEmpty(p.RunID().String()),
		p.MapRevision(),
		nullMilli(p.LastReflectedAt()),
		p.Revision(),
		p.ProjectID().String(),
		p.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update publication: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated publications: %w", err)
	}

	if n == 0 {
		return usecase.ErrRevisionConflict
	}

	return r.replaceRoots(ctx, p)
}

// ListPublishedVideos は、最後に反映した動画の一覧を、動画の ID の順に返す。
func (r *PublicationRepository) ListPublishedVideos(
	ctx context.Context, id project.ID,
) ([]publication.PublishedVideo, error) {
	const q = `
		SELECT
			video_id,
			youtube_video_id,
			title_at_reflect,
			content_revision_at_reflect,
			reflected_at
		FROM published_videos
		WHERE project_id = ?
		ORDER BY video_id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, id.String())
	if err != nil {
		return nil, fmt.Errorf("select published videos: %w", err)
	}

	videos, err := scanAll(rows, scanPublishedVideo)
	if err = errors.Join(err, closeRows(rows)); err != nil {
		return nil, err
	}

	return videos, nil
}

// ReplacePublishedVideos は、プロジェクトの最後に反映した動画の一覧を videos に置き換える。2つ以上の書き込みなので、
// 呼び手が TxManager.Do で囲む。
func (r *PublicationRepository) ReplacePublishedVideos(
	ctx context.Context, id project.ID, videos []publication.PublishedVideo,
) error {
	const del = `
		DELETE FROM published_videos
		WHERE project_id = ?
	`

	const ins = `
		INSERT INTO published_videos (
			project_id,
			video_id,
			youtube_video_id,
			title_at_reflect,
			content_revision_at_reflect,
			reflected_at
		) VALUES (?, ?, ?, ?, ?, ?)
	`

	db := conn(ctx, r.db)

	if _, err := db.ExecContext(ctx, del, id.String()); err != nil {
		return fmt.Errorf("delete published videos: %w", err)
	}

	for _, v := range videos {
		_, err := db.ExecContext(ctx, ins,
			id.String(),
			v.VideoID.String(),
			v.YouTubeVideoID.String(),
			v.Title,
			v.ContentRevision,
			v.ReflectedAt.UnixMilli(),
		)
		if err != nil {
			return fmt.Errorf("insert published video: %w", err)
		}
	}

	return nil
}

func (r *PublicationRepository) listRoots(ctx context.Context, id project.ID) ([]video.ID, error) {
	const q = `
		SELECT video_id
		FROM publication_roots
		WHERE project_id = ?
		ORDER BY video_id
	`

	roots, err := selectTexts[video.ID](ctx, r.db, q, id.String())
	if err != nil {
		return nil, fmt.Errorf("select publication roots: %w", err)
	}

	return roots, nil
}

// selectTexts は、1つの文字列の列を返す問合せ q を流し、行の順に T にして返す。NULL は空にする。
func selectTexts[T ~string](ctx context.Context, db *sql.DB, q string, args ...any) ([]T, error) {
	rows, err := conn(ctx, db).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}

	texts, scanErr := scanAll(rows, func(s scanner) (T, error) {
		var v sql.Null[string]

		err := s.Scan(&v)

		return T(v.V), err
	})
	if err := errors.Join(scanErr, closeRows(rows)); err != nil {
		return nil, err
	}

	return texts, nil
}

func (r *PublicationRepository) replaceRoots(ctx context.Context, p *publication.Publication) error {
	const del = `
		DELETE FROM publication_roots
		WHERE project_id = ?
	`

	const ins = `
		INSERT INTO publication_roots (project_id, video_id)
		VALUES (?, ?)
	`

	db := conn(ctx, r.db)

	if _, err := db.ExecContext(ctx, del, p.ProjectID().String()); err != nil {
		return fmt.Errorf("delete publication roots: %w", err)
	}

	for _, id := range p.Roots() {
		if _, err := db.ExecContext(ctx, ins, p.ProjectID().String(), id.String()); err != nil {
			return fmt.Errorf("insert publication root: %w", err)
		}
	}

	return nil
}

// passphraseColumns は、合言葉の塩・反復回数・ハッシュの列の値を返す。合言葉がまだ無ければ全て NULL にする。
func passphraseColumns(p *publication.Publication) ([]byte, sql.Null[int64], []byte) {
	phrase, ok := p.Passphrase()
	if !ok {
		return nil, sql.Null[int64]{}, nil
	}

	return phrase.Salt(), sql.Null[int64]{V: int64(phrase.Iterations()), Valid: true}, phrase.Hash()
}

func scanPublication(row scanner) (publication.Record, error) {
	var (
		projectID, state, scope, viewer, slug string
		salt, hash                            []byte
		iterations                            sql.Null[int64]
		runID                                 sql.Null[string]
		mapRevision, revision                 int64
		lastReflectedAt                       sql.Null[int64]
	)

	err := row.Scan(
		&projectID,
		&state,
		&scope,
		&viewer,
		&salt,
		&iterations,
		&hash,
		&slug,
		&runID,
		&mapRevision,
		&lastReflectedAt,
		&revision,
	)
	if err != nil {
		return publication.Record{}, fmt.Errorf("scan publication: %w", err)
	}

	rec := publication.Record{
		ProjectID:       project.ID(projectID),
		State:           publication.State(state),
		Scope:           publication.Scope(scope),
		Viewer:          publication.Viewer(viewer),
		Slug:            publication.Slug(slug),
		RunID:           publication.RunID(runID.V),
		MapRevision:     mapRevision,
		LastReflectedAt: fromNullMilli(lastReflectedAt),
		Revision:        revision,
	}

	if hash != nil {
		phrase := publication.ReconstructPassphrase(salt, int(iterations.V), hash)
		rec.Passphrase = &phrase
	}

	return rec, nil
}

func scanPublishedVideo(row scanner) (publication.PublishedVideo, error) {
	var (
		videoID, youtubeVideoID, title string
		contentRevision, reflectedAt   int64
	)

	if err := row.Scan(&videoID, &youtubeVideoID, &title, &contentRevision, &reflectedAt); err != nil {
		return publication.PublishedVideo{}, fmt.Errorf("scan published video: %w", err)
	}

	return publication.PublishedVideo{
		VideoID:         video.ID(videoID),
		YouTubeVideoID:  youtubeupload.ID(youtubeVideoID),
		Title:           title,
		ContentRevision: contentRevision,
		ReflectedAt:     time.UnixMilli(reflectedAt).UTC(),
	}, nil
}
