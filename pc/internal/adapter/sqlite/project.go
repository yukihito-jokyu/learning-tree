package sqlite

import (
	"context"
	"database/sql"
	"fmt"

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
