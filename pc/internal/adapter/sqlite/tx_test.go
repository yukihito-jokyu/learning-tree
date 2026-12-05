package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTxManager_Do(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	errStop := errors.New("stop")

	tests := []struct {
		name      string
		nested    bool  // 2つ目の行を、中でもう一度 Do を呼んで足す
		fnErr     error // fn が最後に返すエラー
		wantCount int   // Do の後に残る行の数
		wantErr   error
	}{
		{name: "fn が成功したら、中で足した行をコミットする", wantCount: 2},
		{name: "fn が失敗したら、中で足した行をすべてロールバックしてエラーを返す", fnErr: errStop, wantErr: errStop},
		{name: "中の Do は外のトランザクションに合流し、外の失敗で一緒にロールバックする", nested: true, fnErr: errStop, wantErr: errStop},
		{name: "中の Do が成功したら、外のコミットで一緒にコミットする", nested: true, wantCount: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)
			tx := NewTxManager(db)

			addSecond := func(ctx context.Context) error { return repo.Create(ctx, newProject(t, "二つ目", now)) }
			if tt.nested {
				inner := addSecond
				addSecond = func(ctx context.Context) error { return tx.Do(ctx, inner) }
			}

			err := tx.Do(t.Context(), func(ctx context.Context) error {
				return errors.Join(repo.Create(ctx, newProject(t, "一つ目", now)), addSecond(ctx), tt.fnErr)
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Do() error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := repo.List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			if len(got) != tt.wantCount {
				t.Errorf("残った行 = %d, want %d", len(got), tt.wantCount)
			}
		})
	}
}
