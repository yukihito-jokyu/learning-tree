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
	return deleteRows(ctx, db, q, notFound, id)
}

// deleteRows は、args で行を選んで消す DELETE の q を流す。消した行が無ければ notFound を返す。
func deleteRows(ctx context.Context, db *sql.DB, q string, notFound error, args ...any) error {
	return execRows(ctx, db, q, notFound, args...)
}

// updateRows は、args で行を選んで書き換える UPDATE の q を流す。書き換えた行が無ければ notFound を返す。
func updateRows(ctx context.Context, db *sql.DB, q string, notFound error, args ...any) error {
	return execRows(ctx, db, q, notFound, args...)
}

// execRows は、args で行を選ぶ DELETE か UPDATE の q を流す。変えた行が無ければ notFound を返す。
func execRows(ctx context.Context, db *sql.DB, q string, notFound error, args ...any) error {
	res, err := conn(ctx, db).ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("exec rows: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count changed rows: %w", err)
	}

	if n == 0 {
		return notFound
	}

	return nil
}

// listStrings は、文字列の1列を返す SELECT の q を args で流し、各行を T にして返す。what は誤りの文に入れる、読んだもの。
func listStrings[T ~string](ctx context.Context, db *sql.DB, what, q string, args ...any) ([]T, error) {
	rows, err := conn(ctx, db).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("select %s: %w", what, err)
	}

	items, err := scanAll(rows, func(s scanner) (T, error) {
		var v string
		if scanErr := s.Scan(&v); scanErr != nil {
			return "", fmt.Errorf("scan %s: %w", what, scanErr)
		}

		return T(v), nil
	})

	return items, errors.Join(err, closeRows(rows))
}
