// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
)

func TestWatchedRangeRepository_Replace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		saved  [][2]int64
		merged [2]int64
		want   []string
	}{
		{name: "行が無ければ足す", merged: [2]int64{0, 5000}, want: []string{"0-5000"}},
		{
			name: "含まれる行を消して、まとめた行を足す", saved: [][2]int64{{0, 1000}, {2000, 3000}, {9000, 9500}},
			merged: [2]int64{0, 3000}, want: []string{"0-3000", "9000-9500"},
		},
		{
			name: "始まりが同じ行は広げた行に置き換わる", saved: [][2]int64{{1000, 2000}},
			merged: [2]int64{1000, 4000}, want: []string{"1000-4000"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
			db := openDB(t, 0)
			migrateApp(t, db)

			p := createProject(t, NewProjectRepository(db), base)
			v := createVideo(t, NewVideoRepository(db), p.ID(), "第1回", base)
			other := createVideo(t, NewVideoRepository(db), p.ID(), "第2回", base)
			repo := NewWatchedRangeRepository(db)

			for _, s := range tt.saved {
				execOrFatal(t, db, `INSERT INTO watched_ranges (video_id, start_ms, end_ms) VALUES (?, ?, ?)`,
					v.ID().String(), s[0], s[1])
			}

			execOrFatal(
				t,
				db,
				`INSERT INTO watched_ranges (video_id, start_ms, end_ms) VALUES (?, 0, 9999)`,
				other.ID().String(),
			)

			err := repo.Replace(t.Context(), watchedrange.Reconstruct(v.ID(), tt.merged[0], tt.merged[1]))
			if err != nil {
				t.Fatalf("Replace() error = %v", err)
			}

			if got := rangesOf(t, repo, v.ID()); !slices.Equal(got, tt.want) {
				t.Errorf("Replace() 後の範囲 = %v, want %v", got, tt.want)
			}

			if got := rangesOf(t, repo, other.ID()); !slices.Equal(got, []string{"0-9999"}) {
				t.Errorf("ほかの動画の範囲 = %v, want 変わらない", got)
			}
		})
	}
}

func TestWatchedRangeRepository_ListByProject(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	videos := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	otherProject := createProject(t, NewProjectRepository(db), base)
	v := createVideo(t, videos, p.ID(), "第1回", base)
	deleted := createVideo(t, videos, p.ID(), "消した回", base)
	elsewhere := createVideo(t, videos, otherProject.ID(), "別の回", base)

	for _, row := range []struct {
		id         video.ID
		start, end int64
	}{{v.ID(), 6000, 7000}, {v.ID(), 0, 1000}, {deleted.ID(), 0, 1000}, {elsewhere.ID(), 0, 1000}} {
		execOrFatal(t, db, `INSERT INTO watched_ranges (video_id, start_ms, end_ms) VALUES (?, ?, ?)`,
			row.id.String(), row.start, row.end)
	}

	execOrFatal(t, db, `UPDATE videos SET state = 'deleted', deleted_at = 1, delete_group_id = 'g' WHERE id = ?`,
		deleted.ID().String())

	got, err := NewWatchedRangeRepository(db).ListByProject(t.Context(), p.ID())
	if err != nil {
		t.Fatalf("ListByProject() error = %v", err)
	}

	rows := make([]string, 0, len(got))
	for _, r := range got {
		rows = append(rows, fmt.Sprintf("%s %d-%d", r.VideoID(), r.StartMs(), r.EndMs()))
	}

	want := []string{v.ID().String() + " 0-1000", v.ID().String() + " 6000-7000"}
	if !slices.Equal(rows, want) {
		t.Errorf("ListByProject() = %v, want 削除していない動画の範囲を始まりの順に %v", rows, want)
	}
}

func TestWatchedRangeTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		start    int64
		end      int64
		wantFail bool
	}{
		{name: "始まりが 0 で終わりがその後なら入る", start: 0, end: 1},
		{name: "始まりが負なら入らない", start: -1, end: 1, wantFail: true},
		{name: "終わりが始まりと同じなら入らない", start: 5, end: 5, wantFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
			db := openDB(t, 0)
			migrateApp(t, db)

			p := createProject(t, NewProjectRepository(db), base)
			v := createVideo(t, NewVideoRepository(db), p.ID(), "第1回", base)

			_, err := db.ExecContext(
				t.Context(),
				`INSERT INTO watched_ranges (video_id, start_ms, end_ms) VALUES (?, ?, ?)`,
				v.ID().String(),
				tt.start,
				tt.end,
			)
			if (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

func TestWatchedRangeTable_DeleteWithVideo(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	repo := NewWatchedRangeRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	v := createVideo(t, NewVideoRepository(db), p.ID(), "第1回", base)
	execOrFatal(t, db, `INSERT INTO watched_ranges (video_id, start_ms, end_ms) VALUES (?, 0, 1000)`, v.ID().String())
	execOrFatal(t, db, `DELETE FROM videos WHERE id = ?`, v.ID().String())

	if got := rangesOf(t, repo, v.ID()); len(got) != 0 {
		t.Errorf("動画の行を消した後の範囲 = %v, want 動画とともに消える", got)
	}
}

func rangesOf(t *testing.T, repo *WatchedRangeRepository, id video.ID) []string {
	t.Helper()

	got, err := repo.ListByVideo(t.Context(), id)
	if err != nil {
		t.Fatalf("ListByVideo() error = %v", err)
	}

	out := make([]string, 0, len(got))
	for _, r := range got {
		out = append(out, fmt.Sprintf("%d-%d", r.StartMs(), r.EndMs()))
	}

	return out
}
