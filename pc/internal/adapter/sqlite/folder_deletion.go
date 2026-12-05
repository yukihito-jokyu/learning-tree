package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.FolderDeletionRepository = (*FolderDeletionRepository)(nil)

// FolderDeletionRepository は、後で消すフォルダの記録の SQLite での実装。
type FolderDeletionRepository struct {
	db *sql.DB
}

// NewFolderDeletionRepository は FolderDeletionRepository を作る。
func NewFolderDeletionRepository(db *sql.DB) *FolderDeletionRepository {
	return &FolderDeletionRepository{db: db}
}

// Create は後で消すフォルダの行を1つ足す。
func (r *FolderDeletionRepository) Create(ctx context.Context, d *folderdeletion.FolderDeletion) error {
	const q = `
		INSERT INTO folder_deletions (
			path,
			created_at,
			attempts
		)
		VALUES (
			?,
			?,
			?
		)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q, d.Path(), d.CreatedAt().UnixMilli(), d.Attempts())
	if err != nil {
		return fmt.Errorf("insert folder deletion: %w", err)
	}

	return nil
}

// List はすべての行を、記録した順（同じ時刻ならパスの順）に、保存した値のまま返す。
func (r *FolderDeletionRepository) List(ctx context.Context) ([]folderdeletion.Record, error) {
	const q = `
		SELECT
			path,
			created_at,
			attempts
		FROM folder_deletions
		ORDER BY
			created_at,
			path
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select folder deletions: %w", err)
	}

	deletions, err := scanFolderDeletions(rows)

	return deletions, errors.Join(err, closeRows(rows))
}

// RecordFailure は path の行の消そうとした回数を1増やす。上限に達していたら増やさない。
// 行が無ければ folderdeletion.ErrNotFound を返す。
func (r *FolderDeletionRepository) RecordFailure(ctx context.Context, path string) error {
	const q = `
		UPDATE folder_deletions
		SET
			attempts = CASE
				WHEN attempts < 9223372036854775807 THEN attempts + 1
				ELSE attempts
			END
		WHERE path = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, path)
	if err != nil {
		return fmt.Errorf("update folder deletion: %w", err)
	}

	return requireAffected(res)
}

// Delete は path の行を消す。行が無ければ folderdeletion.ErrNotFound を返す。
func (r *FolderDeletionRepository) Delete(ctx context.Context, path string) error {
	const q = `
		DELETE FROM folder_deletions
		WHERE path = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q, path)
	if err != nil {
		return fmt.Errorf("delete folder deletion: %w", err)
	}

	return requireAffected(res)
}

// requireAffected は、書き換えた行が無ければ folderdeletion.ErrNotFound を返す。
func requireAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count folder deletions: %w", err)
	}

	if n == 0 {
		return folderdeletion.ErrNotFound
	}

	return nil
}

func scanFolderDeletions(rows *sql.Rows) ([]folderdeletion.Record, error) {
	deletions := []folderdeletion.Record{}

	for rows.Next() {
		var (
			path                string
			createdAt, attempts int64
		)

		if err := rows.Scan(&path, &createdAt, &attempts); err != nil {
			return nil, fmt.Errorf("scan folder deletion: %w", err)
		}

		deletions = append(
			deletions,
			folderdeletion.Record{Path: path, CreatedAt: time.UnixMilli(createdAt).UTC(), Attempts: attempts},
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read folder deletions: %w", err)
	}

	return deletions, nil
}
