// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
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
