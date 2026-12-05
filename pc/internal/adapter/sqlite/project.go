package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.ProjectRepository = (*ProjectRepository)(nil)

// ProjectRepository はプロジェクトの記録の SQLite での実装。
type ProjectRepository struct {
	db *sql.DB
}

// NewProjectRepository は ProjectRepository を作る。
func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// Create はプロジェクトの行を1つ足す。
func (r *ProjectRepository) Create(ctx context.Context, p *project.Project) error {
	const q = `
		INSERT INTO projects (
			id,
			name,
			description,
			folder_path,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at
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
			?
		)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		p.ID().String(),
		p.Name(),
		p.Description(),
		p.FolderPath(),
		p.Voice(),
		p.Revision(),
		p.CreatedAt().UnixMilli(),
		p.UpdatedAt().UnixMilli(),
		p.OpenedAt().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("insert project: %w", err)
	}

	return nil
}

// FindByID は ID でプロジェクトを取る。なければ project.ErrNotFound を返す。
func (r *ProjectRepository) FindByID(ctx context.Context, id project.ID) (*project.Project, error) {
	const q = `
		SELECT
			id,
			name,
			description,
			folder_path,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at
		FROM projects
		WHERE id = ?
	`

	p, err := scanProject(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, project.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return p, nil
}

// Update は、保存した版が p.Revision() - 1 のときだけ、名前・説明・版・最後に変えた時刻を書き換える。
// 書き換えた行が無ければ usecase.ErrRevisionConflict を返す（同じトランザクションの中で取ってから直すので、行が無いことはない）。
func (r *ProjectRepository) Update(ctx context.Context, p *project.Project) error {
	const q = `
		UPDATE projects
		SET
			name = ?,
			description = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		p.Name(),
		p.Description(),
		p.Revision(),
		p.UpdatedAt().UnixMilli(),
		p.ID().String(),
		p.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update project: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated projects: %w", err)
	}

	if n == 0 {
		return usecase.ErrRevisionConflict
	}

	return nil
}

// List はすべてのプロジェクトを、最近開いた順（同じ時刻なら id の順）に返す。
func (r *ProjectRepository) List(ctx context.Context) ([]*project.Project, error) {
	const q = `
		SELECT
			id,
			name,
			description,
			folder_path,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at
		FROM projects
		ORDER BY
			opened_at DESC,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select projects: %w", err)
	}

	projects, err := scanProjects(rows)

	return projects, errors.Join(err, closeRows(rows))
}

// Delete は ID のプロジェクトの行を消す。行が無ければ project.ErrNotFound を返す。
func (r *ProjectRepository) Delete(ctx context.Context, id project.ID) error {
	const q = `
		DELETE FROM projects
		WHERE id = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, id.String())
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted projects: %w", err)
	}

	if n == 0 {
		return project.ErrNotFound
	}

	return nil
}

// scanner は *sql.Row と *sql.Rows の共通の部分。
type scanner interface {
	Scan(dest ...any) error
}

// scanProject は1行を読む。行が無いときの sql.ErrNoRows は包んで返すので、errors.Is で見分ける。
func scanProject(row scanner) (*project.Project, error) {
	var (
		id, name, description, folderPath, voice string
		revision, createdAt, updatedAt, openedAt int64
	)

	err := row.Scan(&id, &name, &description, &folderPath, &voice, &revision, &createdAt, &updatedAt, &openedAt)
	if err != nil {
		return nil, fmt.Errorf("scan project: %w", err)
	}

	return project.Reconstruct(project.Record{
		ID:          project.ID(id),
		Name:        name,
		Description: description,
		FolderPath:  folderPath,
		Voice:       voice,
		Revision:    revision,
		CreatedAt:   time.UnixMilli(createdAt).UTC(),
		UpdatedAt:   time.UnixMilli(updatedAt).UTC(),
		OpenedAt:    time.UnixMilli(openedAt).UTC(),
	}), nil
}

func scanProjects(rows *sql.Rows) ([]*project.Project, error) {
	projects := []*project.Project{}

	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}

		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read projects: %w", err)
	}

	return projects, nil
}
