// Package sqlite は、アプリの記録（SQLite）を読み書きする。
package sqlite

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// ErrMigrationGap は、移行のファイルの番号が 0001 から1ずつ続いていないこと（飛び・重なり）を表す。
var ErrMigrationGap = errors.New("sqlite: migration numbers are not continuous")

type migration struct {
	number int
	name   string
	body   string
}

// Migrate は、files の直下の移行のファイル（NNNN_<内容>.sql）のうち、記録の版（PRAGMA user_version）より
// 大きい番号のものを、番号の順にまとめて1つのトランザクションで流し、記録の版を最後の番号にする。
// 失敗したらロールバックし、記録を移行の前の版と表のまま残す。
func Migrate(ctx context.Context, db *sql.DB, files fs.FS) error {
	migrations, err := readMigrations(files)
	if err != nil {
		return err
	}

	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	// 番号は 0001 から続いているので、版 n の記録では先頭の n 個が流し済みである
	pending := migrations[min(max(current, 0), len(migrations)):]
	if len(pending) == 0 {
		return nil
	}

	return applyMigrations(ctx, db, pending)
}

// readMigrations は、移行のファイルを読んで番号の順に並べ、番号が 0001 から1ずつ続いているかを確かめる。
func readMigrations(files fs.FS) ([]migration, error) {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}

	migrations := make([]migration, 0, len(names))

	for _, name := range names {
		prefix, _, _ := strings.Cut(name, "_")

		number, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("parse migration number %s: %w", name, err)
		}

		body, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		migrations = append(migrations, migration{number: number, name: name, body: string(body)})
	}

	slices.SortFunc(migrations, func(a, b migration) int { return cmp.Compare(a.number, b.number) })

	for i, m := range migrations {
		if m.number != i+1 {
			return nil, fmt.Errorf("%s: %w", m.name, ErrMigrationGap)
		}
	}

	return migrations, nil
}

// applyMigrations は、pending を1つのトランザクションで流し、記録の版を最後の番号にする。
func applyMigrations(ctx context.Context, db *sql.DB, pending []migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}

	for _, m := range pending {
		if _, err := tx.ExecContext(ctx, m.body); err != nil {
			return errors.Join(fmt.Errorf("apply %s: %w", m.name, err), tx.Rollback())
		}
	}

	// PRAGMA は値をプレースホルダで渡せない。番号は移行のファイル名から作った整数である
	last := pending[len(pending)-1].number
	setVersion := "PRAGMA user_version = " + strconv.Itoa(last) //nolint:gosec // 外から来た値ではなく、ファイル名から作った整数

	if _, err := tx.ExecContext(ctx, setVersion); err != nil {
		return errors.Join(fmt.Errorf("set version %d: %w", last, err), tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}

	return nil
}
