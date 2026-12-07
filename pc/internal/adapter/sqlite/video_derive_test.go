// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestVideoRepository_CreateDerive(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	projects := NewProjectRepository(db)
	p := createProject(t, projects, now)
	parent := createVideo(t, repo, p.ID(), "第3回 io", now)
	execOrFatal(t, db, `UPDATE videos SET state = 'ready', duration_ms = 60000, revision = 1 WHERE id = ?`,
		parent.ID().String())

	ready, err := repo.FindByID(t.Context(), parent.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	derived, err := video.NewDerive(ready, 3100, "io.Copy", now)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.Create(t.Context(), derived); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.FindByID(t.Context(), derived.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	cut, ok := got.Cut()
	if want := (video.Cut{ParentID: parent.ID(), TimeMs: 3100, Term: "io.Copy"}); !ok || cut != want ||
		got.Title() != "io.Copy" || got.State() != video.StateMaking {
		t.Errorf("保存した派生 = cut %+v(%v) 題 %q %q, want cut %+v 題 io.Copy making", cut, ok, got.Title(), got.State(), want)
	}

	roots, derivedCount, err := repo.CountByProject(t.Context(), p.ID())
	if err != nil || roots != 1 || derivedCount != 1 {
		t.Errorf("CountByProject() = %d, %d, %v, want 元の動画 1 と派生 1", roots, derivedCount, err)
	}

	// プロジェクトを消すと、参照の制約で派生の行も同じ書き込みで消える（プロジェクトを削除する #21 からの引き継ぎ）
	if err = projects.Delete(t.Context(), p.ID()); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err = repo.FindByID(t.Context(), derived.ID()); !errors.Is(err, video.ErrNotFound) {
		t.Errorf("プロジェクトを消した後の派生の FindByID() error = %v, want ErrNotFound", err)
	}
}

func TestVideoRepository_MarkReadyDerive(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)

	tests := []struct {
		name         string
		savedVersion int64 // 保存してある版。作成中にした版（0）と違えば別の変更が先に保存されたことになる
		want         string
		wantErr      error
	}{
		{
			name: "版が合えば、状態・長さ・作成の AI が付けた題・版・時刻を書き換える",
			want: fmt.Sprintf("ready 1500 %q 版 1 %v", "io.Copy のしくみ", now),
		},
		{
			name: "版が違えば ErrRevisionConflict で、行を変えない", savedVersion: 2,
			want: fmt.Sprintf("making 0 %q 版 2 %v", "io.Copy", base), wantErr: usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewVideoRepository(db)
			v := createMakingDerive(t, db, repo, base)
			execOrFatal(t, db, `UPDATE videos SET revision = ? WHERE id = ?`, tt.savedVersion, v.ID().String())

			v.AdoptDeckTitle("io.Copy のしくみ")

			if err := v.MarkReady(1500, now); err != nil {
				t.Fatal(err)
			}

			err := repo.MarkReady(t.Context(), v)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("MarkReady() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.FindByID(t.Context(), v.ID())
			if err != nil {
				t.Fatalf("FindByID() error = %v", err)
			}

			row := fmt.Sprintf(
				"%s %d %q 版 %d %v",
				got.State(),
				got.DurationMs(),
				got.Title(),
				got.Revision(),
				got.UpdatedAt(),
			)
			if row != tt.want {
				t.Errorf("保存した行 = %s, want %s", row, tt.want)
			}
		})
	}
}

// createMakingDerive は、題が「io.Copy」の作成中の派生を now に保存する。切り出し元の行は要らないので、参照の制約を見ない接続で足す。
func createMakingDerive(t *testing.T, db *sql.DB, repo *VideoRepository, now time.Time) *video.Video {
	t.Helper()

	p := createProject(t, NewProjectRepository(db), now)
	v := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Cut: &video.Cut{ParentID: video.NewID(), TimeMs: 1, Term: "io.Copy"},
		Title: "io.Copy", FolderName: "videos/d", State: video.StateMaking, CreatedAt: now, UpdatedAt: now,
	})

	if err := repo.Create(t.Context(), v); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	return v
}
