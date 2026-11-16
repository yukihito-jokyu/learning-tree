// Package store はアプリの記録（SQLite、M006）を開き、版を移行する。
package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // cgo の要らない SQLite（D005）
)

//go:embed migrations/*.sql
var migrations embed.FS

// Open は WAL・外部キー・待ち時間を付けて開く。
func Open(path string) (*sql.DB, error) {
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

type step struct {
	version int
	name    string
}

func steps() ([]step, error) {
	ents, err := fs.ReadDir(migrations, "migrations")
	if err != nil {
		return nil, err
	}
	var out []step
	for _, e := range ents {
		n, err := strconv.Atoi(strings.SplitN(e.Name(), "_", 2)[0])
		if err != nil {
			return nil, fmt.Errorf("移行のファイル名が NNNN_ で始まらない: %s", e.Name())
		}
		out = append(out, step{n, e.Name()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	for i, s := range out {
		if s.version != i+1 {
			return nil, fmt.Errorf("移行の版が 1 から連続していない: %s", s.name)
		}
	}
	return out, nil
}

// Migrate は PRAGMA user_version より新しい版を、版ごとに 1 つのトランザクションで当てる（T014）。
// 失敗した版はロールバックし、それより前の版は確定したまま返す。
func Migrate(ctx context.Context, db *sql.DB) (int, error) {
	var cur int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&cur); err != nil {
		return 0, err
	}
	all, err := steps()
	if err != nil {
		return cur, err
	}
	if cur > len(all) {
		return cur, fmt.Errorf("記録の版 %d がこのアプリの版 %d より新しい", cur, len(all))
	}
	for _, s := range all[cur:] {
		body, err := migrations.ReadFile("migrations/" + s.name)
		if err != nil {
			return cur, err
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return cur, err
		}
		if _, err := tx.ExecContext(ctx, string(body)); err != nil {
			_ = tx.Rollback()
			return cur, fmt.Errorf("移行 %s: %w", s.name, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", s.version)); err != nil {
			_ = tx.Rollback()
			return cur, err
		}
		if err := tx.Commit(); err != nil {
			return cur, err
		}
		cur = s.version
	}
	return cur, nil
}

// TryAcquireRunSlot は、実行枠が空のときだけ依頼の ID で埋める（D009）。埋めたら true を返す。
func TryAcquireRunSlot(ctx context.Context, db *sql.DB, requestID string) (bool, error) {
	r, err := db.ExecContext(ctx, "UPDATE queue_control SET running_request_id = ?, updated_at = ? WHERE slot_id = 'main' AND running_request_id IS NULL", requestID, time.Now().UnixMilli())
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}

// ReleaseRunSlot は、その依頼が持っている実行枠を空ける。
func ReleaseRunSlot(ctx context.Context, db *sql.DB, requestID string) error {
	_, err := db.ExecContext(ctx, "UPDATE queue_control SET running_request_id = NULL, updated_at = ? WHERE slot_id = 'main' AND running_request_id = ?", time.Now().UnixMilli(), requestID)
	return err
}
