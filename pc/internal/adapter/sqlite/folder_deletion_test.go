// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// idA と idB は、後で消すフォルダの名前にするプロジェクトの ID。
const (
	idA = "0b6c1d4e-8f3a-4c2b-9d1e-2f3a4b5c6d7e"
	idB = "1c7d2e5f-9a4b-4d3c-8e2f-3a4b5c6d7e8f"
)

// folderDeletionRow は、後で消すフォルダの1行の値。
type folderDeletionRow struct {
	Path      string
	CreatedAt int64
	Attempts  int64
}

func TestFolderDeletionRepository(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	pathA, pathB := "/r/"+idA, "/r/"+idB

	tests := []struct {
		name    string
		op      func(ctx context.Context, repo *FolderDeletionRepository) error // 2つの行を足した後に行う操作
		want    []folderDeletionRow
		wantErr error
	}{
		{
			name: "足した行を、記録した順に読める",
			op:   func(context.Context, *FolderDeletionRepository) error { return nil },
			want: []folderDeletionRow{
				{Path: pathB, CreatedAt: base.UnixMilli()},
				{Path: pathA, CreatedAt: base.Add(time.Hour).UnixMilli()},
			},
		},
		{
			name: "消せなかった回数を書き換える",
			op: func(ctx context.Context, repo *FolderDeletionRepository) error {
				d := folderdeletion.Reconstruct(pathA, base.Add(time.Hour), 0)
				d.RecordFailure()

				return repo.Update(ctx, d)
			},
			want: []folderDeletionRow{
				{Path: pathB, CreatedAt: base.UnixMilli()},
				{Path: pathA, CreatedAt: base.Add(time.Hour).UnixMilli(), Attempts: 1},
			},
		},
		{
			name: "パスの行を消す",
			op:   func(ctx context.Context, repo *FolderDeletionRepository) error { return repo.Delete(ctx, pathB) },
			want: []folderDeletionRow{{Path: pathA, CreatedAt: base.Add(time.Hour).UnixMilli()}},
		},
		{
			name: "無いパスを書き換えようとしたら ErrNotFound を返す",
			op: func(ctx context.Context, repo *FolderDeletionRepository) error {
				return repo.Update(ctx, folderdeletion.Reconstruct("/r/x", base, 1))
			},
			wantErr: folderdeletion.ErrNotFound,
		},
		{
			name: "無いパスを消そうとしたら ErrNotFound を返す",
			op: func(ctx context.Context, repo *FolderDeletionRepository) error {
				return repo.Delete(ctx, "/r/x")
			},
			wantErr: folderdeletion.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewFolderDeletionRepository(db)
			createFolderDeletion(t, repo, pathA, base.Add(time.Hour))
			createFolderDeletion(t, repo, pathB, base)

			err := tt.op(t.Context(), repo)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("op error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got := listFolderDeletions(t, repo); !slices.Equal(got, tt.want) {
				t.Errorf("行 = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFolderDeletionRepository_CreateSamePath(t *testing.T) {
	t.Parallel()

	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewFolderDeletionRepository(db)
	createFolderDeletion(t, repo, "/r/"+idA, time.Time{})

	d, err := folderdeletion.New("/r/"+idA, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(t.Context(), d); err == nil {
		t.Error("同じフォルダを2回記録できた")
	}
}

func TestProjectRepository_Delete(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		target  func(saved project.ID) project.ID
		wantErr error
	}{
		{name: "ID の行だけを消す", target: func(saved project.ID) project.ID { return saved }},
		{
			name:    "無い ID なら ErrNotFound を返す",
			target:  func(project.ID) project.ID { return project.NewID() },
			wantErr: project.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewProjectRepository(db)
			target := createProject(t, repo, now)
			other := createProject(t, repo, now)

			err := repo.Delete(t.Context(), tt.target(target.ID()))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}

			_, findErr := repo.FindByID(t.Context(), target.ID())
			if gone := errors.Is(findErr, project.ErrNotFound); gone != (tt.wantErr == nil) {
				t.Errorf("消した行が無いか = %v, want %v", gone, tt.wantErr == nil)
			}

			findProject(t, repo, other.ID())
		})
	}
}

func TestProjectDeletion_Rollback(t *testing.T) {
	t.Parallel()

	// プロジェクトの削除（設計書の「プロジェクトの削除で、記録を消した後…」）は、行を消すことと
	// 後で消すフォルダに入れることを1つのトランザクションで行う。途中で失敗したら両方が元に戻る
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	errStop := errors.New("stop")

	db := openDB(t, 0)
	migrateApp(t, db)

	projects := NewProjectRepository(db)
	deletions := NewFolderDeletionRepository(db)
	p := createProject(t, projects, now)

	err := NewTxManager(db).Do(t.Context(), func(ctx context.Context) error {
		d, err := folderdeletion.New(p.FolderPath(), now)
		if err != nil {
			return err
		}

		return errors.Join(projects.Delete(ctx, p.ID()), deletions.Create(ctx, d), errStop)
	})
	if !errors.Is(err, errStop) {
		t.Fatalf("Do() error = %v, want %v", err, errStop)
	}

	findProject(t, projects, p.ID())

	if got := listFolderDeletions(t, deletions); len(got) != 0 {
		t.Errorf("後で消すフォルダの行が残った: %+v", got)
	}
}

func TestFolderDeletionRepository_RawRow(t *testing.T) {
	t.Parallel()

	// 壊れた行（プロジェクトのフォルダの形でないパス）も、検証せずに戻して読める（消す前に CheckRemovable で確かめる）。
	// 回数が上限の行は、RecordFailure がそれ以上増やさないので、上限のまま書き戻る
	db := openDB(t, 0)
	migrateApp(t, db)

	const q = `INSERT INTO folder_deletions (path, created_at, attempts) VALUES ('/r', 0, 9223372036854775807)`
	if _, err := db.ExecContext(t.Context(), q); err != nil {
		t.Fatal(err)
	}

	repo := NewFolderDeletionRepository(db)

	deletions, err := repo.List(t.Context())
	if err != nil || len(deletions) != 1 {
		t.Fatalf("List() = %d 行, error = %v, want 1 行", len(deletions), err)
	}

	if err := deletions[0].CheckRemovable(); !errors.Is(err, folderdeletion.ErrInvalidPath) {
		t.Errorf("CheckRemovable() error = %v, want %v", err, folderdeletion.ErrInvalidPath)
	}

	deletions[0].RecordFailure()

	if err := repo.Update(t.Context(), deletions[0]); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	want := []folderDeletionRow{{Path: "/r", Attempts: math.MaxInt64}}
	if got := listFolderDeletions(t, repo); !slices.Equal(got, want) {
		t.Errorf("行 = %+v, want %+v", got, want)
	}
}

func createFolderDeletion(t *testing.T, repo *FolderDeletionRepository, path string, now time.Time) {
	t.Helper()

	d, err := folderdeletion.New(path, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(t.Context(), d); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func listFolderDeletions(t *testing.T, repo *FolderDeletionRepository) []folderDeletionRow {
	t.Helper()

	deletions, err := repo.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	rows := make([]folderDeletionRow, 0, len(deletions))
	for _, d := range deletions {
		rows = append(
			rows,
			folderDeletionRow{Path: d.Path(), CreatedAt: d.CreatedAt().UnixMilli(), Attempts: d.Attempts()},
		)
	}

	return rows
}
