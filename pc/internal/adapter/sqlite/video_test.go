// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"fmt"
	"slices"
	"testing"
	"time"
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

	got, err := repo.ListByProject(t.Context(), p.ID())
	if err != nil {
		t.Fatalf("ListByProject() error = %v", err)
	}

	rows := make([]string, 0, len(got))
	for _, v := range got {
		rows = append(rows, fmt.Sprintf("%s %s %d", v.ID(), v.State(), v.DurationMs()))
	}

	want := []string{first.ID().String() + " ready 1500", second.ID().String() + " making 0"}
	if !slices.Equal(rows, want) {
		t.Errorf("ListByProject() = %+v, want 削除していない動画を作った順に %+v", rows, want)
	}
}
