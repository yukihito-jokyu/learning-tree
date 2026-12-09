package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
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
			default_root_template_id,
			default_derive_template_id,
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
		nullTemplateID(p.DefaultTemplates().Root()),
		nullTemplateID(p.DefaultTemplates().Derive()),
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
			default_root_template_id,
			default_derive_template_id,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at,
			deleting_at
		FROM projects
		WHERE id = ?
	`

	return scanOne(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()), scanProject, project.ErrNotFound)
}

// Update は、保存した版が p.Revision() - 1 のときだけ、名前・説明・既定のテンプレート・版・最後に変えた時刻を書き換える。
// 書き換えた行が無ければ usecase.ErrRevisionConflict を返す（同じトランザクションの中で取ってから直すので、行が無いことはない）。
func (r *ProjectRepository) Update(ctx context.Context, p *project.Project) error {
	const q = `
		UPDATE projects
		SET
			name = ?,
			description = ?,
			default_root_template_id = ?,
			default_derive_template_id = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		p.Name(),
		p.Description(),
		nullTemplateID(p.DefaultTemplates().Root()),
		nullTemplateID(p.DefaultTemplates().Derive()),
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

// UpdateDeletingAt は、ID のプロジェクトの削除中にした時刻（p.DeletingAt()）だけを書き換える。行が無ければ project.ErrNotFound を返す。
func (r *ProjectRepository) UpdateDeletingAt(ctx context.Context, p *project.Project) error {
	const q = `
		UPDATE projects
		SET
			deleting_at = ?
		WHERE id = ?
	`

	return execRows(ctx, r.db, q, project.ErrNotFound, p.DeletingAt().UnixMilli(), p.ID().String())
}

// UpdateOpenedAt は、ID のプロジェクトの最後に開いた時刻だけを書き換える。行が無いか削除中なら project.ErrNotFound を返す（削除中は開けない）。
func (r *ProjectRepository) UpdateOpenedAt(ctx context.Context, id project.ID, openedAt time.Time) error {
	const q = `
		UPDATE projects
		SET
			opened_at = ?
		WHERE id = ?
			AND deleting_at IS NULL
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, openedAt.UnixMilli(), id.String())
	if err != nil {
		return fmt.Errorf("update project opened at: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count opened projects: %w", err)
	}

	if n == 0 {
		return project.ErrNotFound
	}

	return nil
}

// List は削除中でないすべてのプロジェクトを、最近開いた順（同じ時刻なら id の順）に返す。
func (r *ProjectRepository) List(ctx context.Context) ([]*project.Project, error) {
	const q = `
		SELECT
			id,
			name,
			description,
			folder_path,
			default_root_template_id,
			default_derive_template_id,
			voice,
			revision,
			created_at,
			updated_at,
			opened_at,
			deleting_at
		FROM projects
		WHERE deleting_at IS NULL
		ORDER BY
			opened_at DESC,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select projects: %w", err)
	}

	projects, err := scanAll(rows, scanProject)

	return projects, errors.Join(err, closeRows(rows))
}

// Delete は ID のプロジェクトの行を消す。行が無ければ project.ErrNotFound を返す。
func (r *ProjectRepository) Delete(ctx context.Context, id project.ID) error {
	const q = `
		DELETE FROM projects
		WHERE id = ?
	`

	return deleteByID(ctx, r.db, q, id.String(), project.ErrNotFound)
}

// ListNamesByDefaultTemplate は、ID のテンプレートを元の動画か派生の既定にしているプロジェクトの名前を、
// 名前の順（同じ名前なら id の順）に返す。どれの既定でもなければ空を返す。削除中のプロジェクトは数えない。
func (r *ProjectRepository) ListNamesByDefaultTemplate(ctx context.Context, id template.ID) ([]string, error) {
	const q = `
		SELECT name
		FROM projects
		WHERE (default_root_template_id = ? OR default_derive_template_id = ?)
			AND deleting_at IS NULL
		ORDER BY
			name,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, id.String(), id.String())
	if err != nil {
		return nil, fmt.Errorf("select project names by default template: %w", err)
	}

	names, err := scanAll(rows, scanProjectName)

	return names, errors.Join(err, closeRows(rows))
}

// scanProjectName は、プロジェクトの名前だけの1行を読む。
func scanProjectName(row scanner) (string, error) {
	var name string
	if err := row.Scan(&name); err != nil {
		return "", fmt.Errorf("scan project name: %w", err)
	}

	return name, nil
}

// scanProject は1行を読む。行が無いときの sql.ErrNoRows は包んで返すので、errors.Is で見分ける。
func scanProject(row scanner) (*project.Project, error) {
	var (
		id, name, description, folderPath, voice string
		defaultRoot, defaultDerive               sql.Null[string]
		revision, createdAt, updatedAt, openedAt int64
		deletingAt                               sql.Null[int64]
	)

	err := row.Scan(
		&id,
		&name,
		&description,
		&folderPath,
		&defaultRoot,
		&defaultDerive,
		&voice,
		&revision,
		&createdAt,
		&updatedAt,
		&openedAt,
		&deletingAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan project: %w", err)
	}

	var deleting time.Time
	if deletingAt.Valid {
		deleting = time.UnixMilli(deletingAt.V).UTC()
	}

	return project.Reconstruct(project.Record{
		ID:                      project.ID(id),
		Name:                    name,
		Description:             description,
		FolderPath:              folderPath,
		DefaultRootTemplateID:   template.ID(defaultRoot.V),
		DefaultDeriveTemplateID: template.ID(defaultDerive.V),
		Voice:                   voice,
		Revision:                revision,
		CreatedAt:               time.UnixMilli(createdAt).UTC(),
		UpdatedAt:               time.UnixMilli(updatedAt).UTC(),
		OpenedAt:                time.UnixMilli(openedAt).UTC(),
		DeletingAt:              deleting,
	}), nil
}

// nullTemplateID は、選んでいない（空の）既定のテンプレートを NULL にして書き込む。
func nullTemplateID(id template.ID) sql.Null[string] {
	return sql.Null[string]{V: id.String(), Valid: id != ""}
}
