// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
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

func TestVideoRepository_ListByProject(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	other := createProject(t, NewProjectRepository(db), base)

	second := createVideo(t, repo, p.ID(), "第2回", base.Add(time.Minute))
	first := createVideo(t, repo, p.ID(), "第1回", base)
	deleted := createVideo(t, repo, p.ID(), "消した回", base.Add(2*time.Minute))
	createVideo(t, repo, other.ID(), "別の回", base)

	execOrFatal(t, db, `UPDATE videos SET state = 'deleted', deleted_at = 1, delete_group_id = 'g' WHERE id = ?`,
		deleted.ID().String())
	execOrFatal(t, db, `UPDATE videos SET state = 'ready', duration_ms = 1500 WHERE id = ?`, first.ID().String())
	execOrFatal(
		t,
		db,
		`UPDATE videos SET parent_video_id = ?, cut_time_ms = 1200, term = 'io.Reader', needs_cut_check = 1
		WHERE id = ?`,
		first.ID().String(),
		second.ID().String(),
	)

	got, err := repo.ListByProject(t.Context(), p.ID())
	if err != nil {
		t.Fatalf("ListByProject() error = %v", err)
	}

	rows := make([]string, 0, len(got))
	for _, v := range got {
		cut, _ := v.Cut()
		rows = append(rows, fmt.Sprintf("%s %s %d %+v %v", v.ID(), v.State(), v.DurationMs(), cut, v.NeedsCutCheck()))
	}

	want := []string{
		first.ID().String() + " ready 1500 {ParentID: TimeMs:0 Term:} false",
		second.ID().String() + " making 0 {ParentID:" + first.ID().String() + " TimeMs:1200 Term:io.Reader} true",
	}
	if !slices.Equal(rows, want) {
		t.Errorf("ListByProject() = %+v, want 削除していない動画を作った順に、切り出し元と確かめの印を付けて %+v", rows, want)
	}
}

func TestVideoRepository_ListFailedIDs(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	a := createRootRequest(t, db, "待ち", 1, now)
	failed := createRootRequestIn(t, db, a, "失敗", 2)
	other := createRootRequest(t, db, "別のプロジェクトの失敗", 3, now)

	setRequestState(t, db, failed.request.ID(), "failed")
	setRequestState(t, db, other.request.ID(), "failed")

	got, err := NewVideoRepository(db).ListFailedIDs(t.Context(), a.project.ID())
	if err != nil {
		t.Fatalf("ListFailedIDs() error = %v", err)
	}

	if want := []video.ID{failed.request.VideoID()}; !slices.Equal(got, want) {
		t.Errorf("ListFailedIDs() = %v, want このプロジェクトの失敗の依頼の動画だけ %v", got, want)
	}
}

func TestVideoRepository_Rename(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)

	tests := []struct {
		name         string
		savedVersion int64 // 保存してある版。変える前の版（0）と違えば別の変更が先に保存されたことになる
		want         string
		wantErr      error
	}{
		{
			name: "版が合えば、題と変えた印と版と時刻を書き換える",
			want: fmt.Sprintf("%q 版 1 印 true %v", "fmt のしくみ", now),
		},
		{
			name: "版が違えば ErrRevisionConflict で、行を変えない", savedVersion: 3,
			want: fmt.Sprintf("%q 版 3 印 false %v", "第1回", base), wantErr: usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewVideoRepository(db)
			p := createProject(t, NewProjectRepository(db), base)
			v := createVideo(t, repo, p.ID(), "第1回", base)
			execOrFatal(t, db, `UPDATE videos SET revision = ? WHERE id = ?`, tt.savedVersion, v.ID().String())

			if err := v.Rename("fmt のしくみ", now); err != nil {
				t.Fatal(err)
			}

			err := repo.Rename(t.Context(), v)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Rename() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.FindByID(t.Context(), v.ID())
			if err != nil {
				t.Fatalf("FindByID() error = %v", err)
			}

			row := fmt.Sprintf("%q 版 %d 印 %v %v", got.Title(), got.Revision(), got.TitleEdited(), got.UpdatedAt())
			if row != tt.want {
				t.Errorf("保存した行 = %s, want %s", row, tt.want)
			}
		})
	}
}
