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

// rowScanner は *sql.Row と *sql.Rows の共通の部分。
type rowScanner interface {
	Scan(dest ...any) error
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

// FindByID は id のプロジェクトを返す。無ければ project.ErrNotFound を返す。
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
		return nil, fmt.Errorf("select project: %w", err)
	}

	return p, nil
}

// UpdateOpenedAt は p の開いた時刻だけを保存する。版は比べず、変えない（開くのは中身の変更ではないため）。
func (r *ProjectRepository) UpdateOpenedAt(ctx context.Context, p *project.Project) error {
	const q = `
		UPDATE projects
		SET
			opened_at = ?
		WHERE id = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, p.OpenedAt().UnixMilli(), p.ID().String())
	if err != nil {
		return fmt.Errorf("update project opened_at: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if n == 0 {
		return project.ErrNotFound
	}

	return nil
}

func scanProject(row rowScanner) (*project.Project, error) {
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
