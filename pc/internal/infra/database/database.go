// Package database は、SQLite のアプリの記録を開く。
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite" // database/sql に "sqlite" の名前で SQLite の部品を登録する
)

const (
	driverName = "sqlite"

	// pragmas は、接続を開くたびに付ける設定。書き込みの方式を WAL にし（設計書の app_data_folder）、
	// 外部キーの検査を有効にし、ほかの書き込みを待つ時間を 5000 ミリ秒にする。
	pragmas = "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
)

// ErrInvalidPath は、記録のパスが空か、「?」を含むことを表す。
// SQLite の部品は最初の「?」から後ろを設定として読むので、そのままでは別のファイルを開いてしまう。
var ErrInvalidPath = errors.New("database: path is empty or contains '?'")

// Open は path の SQLite のアプリの記録を開く。ファイルがなければ作る（フォルダは呼ぶ側が作る）。
// 書き込みを1本にするため、接続は1本にする。
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if path == "" || strings.Contains(path, "?") {
		return nil, fmt.Errorf("open database %q: %w", path, ErrInvalidPath)
	}

	db, err := sql.Open(driverName, path+pragmas)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	// sql.Open はまだつながないので、ここでつないでファイルを作り、設定を当てる
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ping database: %w", err), db.Close())
	}

	return db, nil
}
