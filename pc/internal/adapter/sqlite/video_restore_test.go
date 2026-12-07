package sqlite

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestVideoRepository_ListDeletedAndListGroup(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	other := createProject(t, NewProjectRepository(db), base)
	root := createVideo(t, repo, p.ID(), "元", base)
	child := createVideo(t, repo, p.ID(), "子", base.Add(time.Minute))
	later := createVideo(t, repo, p.ID(), "後で消した", base.Add(2*time.Minute))
	elsewhere := createVideo(t, repo, other.ID(), "別のプロジェクト", base)

	createVideo(t, repo, p.ID(), "残す", base)

	markDeleted := func(v *video.Video, group string, at int64) {
		execOrFatal(t, db,
			`UPDATE videos SET state = 'deleted', deleted_at = ?, delete_group_id = ?, duration_ms = 1000 WHERE id = ?`,
			at, group, v.ID().String())
	}
	markDeleted(child, "a", 10)
	markDeleted(root, "a", 10)
	markDeleted(later, "b", 20)
	markDeleted(elsewhere, "c", 30)

	deleted, err := repo.ListDeleted(t.Context(), p.ID())
	if err != nil {
		t.Fatalf("ListDeleted() error = %v", err)
	}

	// 削除した時刻の新しい順、同じ時刻なら作った順。ほかのプロジェクトと削除していない動画は入れない
	if got, want := titlesOf(deleted), []string{"後で消した", "元", "子"}; !slices.Equal(got, want) {
		t.Errorf("ListDeleted() = %v, want %v", got, want)
	}

	group, err := repo.ListGroup(t.Context(), "a")
	if err != nil {
		t.Fatalf("ListGroup() error = %v", err)
	}

	if got, want := titlesOf(group), []string{"元", "子"}; !slices.Equal(got, want) {
		t.Errorf("ListGroup() = %v, want 作った順に %v", got, want)
	}

	none, err := repo.ListGroup(t.Context(), video.NewDeleteGroupID())
	if err != nil || len(none) != 0 {
		t.Errorf("無いまとまりの ListGroup() = %v, %v, want 空", titlesOf(none), err)
	}
}

func TestVideoRepository_Restore(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	deletedAt := base.Add(time.Hour)
	now := base.Add(2 * time.Hour)
	group := video.NewDeleteGroupID()

	tests := []struct {
		name         string
		savedVersion int64 // 削除した後に保存してある版。読んだときの版（2）と違えば別の変更が先に保存されたことになる
		want         string
		wantErr      error
	}{
		{
			name: "版が合えば、完了に戻して削除の印とまとまりを空にし、版と時刻を書き換える",
			want: fmt.Sprintf("ready %v  版 3 %v", time.Time{}, now),
		},
		{
			name:         "版が違えば ErrRevisionConflict で、行を変えない",
			savedVersion: 5,
			want: fmt.Sprintf(
				"deleted %v %s 版 5 %v",
				deletedAt,
				group,
				deletedAt,
			),
			wantErr: usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, v := deletedVideoToRestore(t, restoreFixture{
				base: base, deletedAt: deletedAt, now: now, group: group, savedVersion: tt.savedVersion,
			})

			err := repo.Restore(t.Context(), v)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Restore() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.FindByID(t.Context(), v.ID())
			if err != nil {
				t.Fatalf("FindByID() error = %v", err)
			}

			row := fmt.Sprintf("%s %v %s 版 %d %v",
				got.State(), got.DeletedAt(), got.DeleteGroupID(), got.Revision(), got.UpdatedAt())
			if row != tt.want {
				t.Errorf("保存した行 = %s, want %s", row, tt.want)
			}
		})
	}
}

// restoreFixture は、deletedVideoToRestore の材料。
type restoreFixture struct {
	base, deletedAt, now time.Time
	group                video.DeleteGroupID
	savedVersion         int64
}

// deletedVideoToRestore は、完了の動画を deletedAt に削除して保存し、now に元に戻した動画（保存の前）を返す。
// savedVersion が 0 でなければ、削除した後に保存してある版をそれに変える。
func deletedVideoToRestore(t *testing.T, f restoreFixture) (*VideoRepository, *video.Video) {
	t.Helper()

	repo, v := readyVideoToDelete(t, f.base, 0)
	if err := v.Delete(f.group, f.deletedAt); err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(t.Context(), v); err != nil {
		t.Fatal(err)
	}

	if f.savedVersion != 0 {
		execOrFatal(t, repo.db, `UPDATE videos SET revision = ? WHERE id = ?`, f.savedVersion, v.ID().String())
	}

	if err := v.Restore(f.now); err != nil {
		t.Fatal(err)
	}

	return repo, v
}

// titlesOf は、動画の題を順に返す。
func titlesOf(videos []*video.Video) []string {
	out := make([]string, 0, len(videos))
	for _, v := range videos {
		out = append(out, v.Title())
	}

	return out
}
