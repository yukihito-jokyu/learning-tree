// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestVideoRepository_ListDescendants(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	root := createVideo(t, repo, p.ID(), "元", base)
	grandchild := createVideo(t, repo, p.ID(), "孫", base.Add(time.Minute))
	child := createVideo(t, repo, p.ID(), "子", base.Add(2*time.Minute))
	gone := createVideo(t, repo, p.ID(), "消した子", base.Add(3*time.Minute))
	goneChild := createVideo(t, repo, p.ID(), "消した子の子", base.Add(4*time.Minute))
	createVideo(t, repo, p.ID(), "別の元", base)

	setCut(t, db, root, child)
	setCut(t, db, child, grandchild)
	setCut(t, db, root, gone)
	setCut(t, db, gone, goneChild)
	execOrFatal(t, db, `UPDATE videos SET state = 'deleted', deleted_at = 1, delete_group_id = 'g' WHERE id = ?`,
		gone.ID().String())

	got, err := repo.ListDescendants(t.Context(), root.ID())
	if err != nil {
		t.Fatalf("ListDescendants() error = %v", err)
	}

	titles := make([]string, 0, len(got))
	for _, v := range got {
		titles = append(titles, v.Title())
	}

	// 消した子の子は削除の印が無くても、削除済みの子の先なのでたどらない
	if want := []string{"孫", "子"}; !slices.Equal(titles, want) {
		t.Errorf("ListDescendants() = %v, want 削除していない子孫を作った順に %v", titles, want)
	}
}

func TestVideoRepository_Delete(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)
	group := video.NewDeleteGroupID()

	tests := []struct {
		name         string
		savedVersion int64 // 保存してある版。読んだときの版（1）と違えば別の変更が先に保存されたことになる
		want         string
		wantErr      error
	}{
		{
			name: "版が合えば、状態と削除の印とまとまりと版と時刻を書き換える",
			want: fmt.Sprintf("deleted %v %s 版 2 %v", now, group, now),
		},
		{
			name: "版が違えば ErrRevisionConflict で、行を変えない", savedVersion: 3,
			want: fmt.Sprintf("ready %v  版 3 %v", time.Time{}, base), wantErr: usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, v := readyVideoToDelete(t, base, tt.savedVersion)
			if err := v.Delete(group, now); err != nil {
				t.Fatal(err)
			}

			err := repo.Delete(t.Context(), v)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, want %v", err, tt.wantErr)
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

func TestRequestRepository_ListOpenByVideos(t *testing.T) {
	t.Parallel()

	db := openDB(t, 0)
	migrateApp(t, db)

	base := createRootRequest(t, db, "待ち", 1, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	states := []string{"running", "canceling", "failed", "done", "canceled"}
	fixtures := []rootRequestFixture{base}

	for i, state := range states {
		f := createRootRequestIn(t, db, base, state, int64(i+2))
		setRequestState(t, db, f.request.ID(), state)

		fixtures = append(fixtures, f)
	}

	other := createRootRequestIn(t, db, base, "ほかの動画", 9)

	ids := []video.ID{}
	for _, f := range fixtures {
		ids = append(ids, f.video.ID())
	}

	got, err := NewRequestRepository(db).ListOpenByVideos(t.Context(), ids)
	if err != nil {
		t.Fatalf("ListOpenByVideos() error = %v", err)
	}

	gotIDs := make([]request.ID, 0, len(got))
	for _, r := range got {
		gotIDs = append(gotIDs, r.ID())
	}

	want := []request.ID{
		fixtures[0].request.ID(), fixtures[1].request.ID(), fixtures[2].request.ID(), fixtures[3].request.ID(),
	}
	if !slices.Equal(gotIDs, want) || slices.Contains(gotIDs, other.request.ID()) {
		t.Errorf("ListOpenByVideos() = %v, want 待ち・作成中・取り消し中・失敗を並びの順に %v", gotIDs, want)
	}
}

// setCut は、child を parent の 1000 ミリ秒から切り出した派生にする。
func setCut(t *testing.T, db *sql.DB, parent, child *video.Video) {
	t.Helper()

	execOrFatal(t, db, `UPDATE videos SET parent_video_id = ?, cut_time_ms = 1000, term = 'x' WHERE id = ?`,
		parent.ID().String(), child.ID().String())
}

// readyVideoToDelete は、版 1 の完了の動画を足して読み、savedVersion が 0 でなければ、読んだ後に保存してある版をそれに変える。
func readyVideoToDelete(t *testing.T, base time.Time, savedVersion int64) (*VideoRepository, *video.Video) {
	t.Helper()

	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	created := createVideo(t, repo, p.ID(), "第1回", base)
	execOrFatal(t, db, `UPDATE videos SET state = 'ready', duration_ms = 1000, revision = 1 WHERE id = ?`,
		created.ID().String())

	v, err := repo.FindByID(t.Context(), created.ID())
	if err != nil {
		t.Fatal(err)
	}

	if savedVersion != 0 {
		execOrFatal(t, db, `UPDATE videos SET revision = ? WHERE id = ?`, savedVersion, v.ID().String())
	}

	return repo, v
}
