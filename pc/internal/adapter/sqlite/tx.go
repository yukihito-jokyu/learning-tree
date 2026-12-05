package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.TxManager = (*TxManager)(nil)

// TxManager は usecase.TxManager の SQLite での実装。
type TxManager struct {
	db *sql.DB
}

// NewTxManager は TxManager を作る。
func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}

// Do は fn をトランザクションの中で動かす。すでにトランザクションの中なら合流する。
func (m *TxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
		}

		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
