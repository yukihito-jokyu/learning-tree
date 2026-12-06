package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// querier は *sql.DB と *sql.Tx の共通の部分。使うメソッドだけを持つ。
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type txKey struct{}

// conn は ctx にトランザクションがあればそれを、なければ db を返す。
func conn(ctx context.Context, db *sql.DB) querier { //nolint:ireturn // *sql.DB と *sql.Tx を同じ型で扱うため
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}

	return db
}

// scanner は *sql.Row と *sql.Rows の共通の部分。
type scanner interface {
	Scan(dest ...any) error
}

// scanOne は1行を scan で読む。行が無ければ notFound を返す。
func scanOne[T any](row *sql.Row, scan func(scanner) (*T, error), notFound error) (*T, error) {
	v, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound
	}

	if err != nil {
		return nil, err
	}

	return v, nil
}

// scanAll は残りのすべての行を scan で読む。rows は呼び手が閉じる。
func scanAll[T any](rows *sql.Rows, scan func(scanner) (T, error)) ([]T, error) {
	items := []T{}

	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read rows: %w", err)
	}

	return items, nil
}

// deleteByID は、id の1行を消す DELETE の q を流す。消した行が無ければ notFound を返す。
func deleteByID(ctx context.Context, db *sql.DB, q, id string, notFound error) error {
	res, err := conn(ctx, db).ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete row: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted rows: %w", err)
	}

	if n == 0 {
		return notFound
	}

	return nil
}
