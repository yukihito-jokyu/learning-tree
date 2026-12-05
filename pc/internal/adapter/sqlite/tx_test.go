// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func TestTxManager_Do(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		fnErr     error
		nested    bool // Do の中でもう一度 Do を呼ぶ
		wantCount int  // 終わった後の projects の行の数
		wantErr   error
	}{
		{name: "fn が成功したら確定する", wantCount: 1},
		{name: "fn が失敗したら戻し、そのエラーを返す", fnErr: errTx, wantCount: 0, wantErr: errTx},
		{name: "中の Do は外のトランザクションに合流し、外の失敗で一緒に戻る", fnErr: errTx, nested: true, wantErr: errTx},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)
			tx := NewTxManager(db)

			create := func(ctx context.Context) error {
				return repo.Create(ctx, newProject(t, "線形代数", now))
			}

			inner := create
			if tt.nested {
				inner = func(ctx context.Context) error { return tx.Do(ctx, create) }
			}

			err := tx.Do(t.Context(), func(ctx context.Context) error {
				return errors.Join(inner(ctx), tt.fnErr)
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Do() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := countProjects(t, db); got != tt.wantCount {
				t.Errorf("行の数 = %d, want %d", got, tt.wantCount)
			}
		})
	}
}

// errTx は、トランザクションの中の処理の失敗。
var errTx = errors.New("tx test failure")

func countProjects(t *testing.T, db *sql.DB) int {
	t.Helper()

	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM projects").Scan(&n); err != nil {
		t.Fatalf("count projects: %v", err)
	}

	return n
}
