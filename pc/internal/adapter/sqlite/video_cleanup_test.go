// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// cleanupFixture は、掃除のテストの記録。元の動画 root から child、child から grandchild を切り出した。
// grandchild を先に（at1 に groupEarly で）、root と child を後に（at2 に groupLate で）削除し、other は at3 に groupRecent で削除した。
// root には作成の依頼が、child には再生した範囲がある。
type cleanupFixture struct {
	db                                 *sql.DB
	repo                               *VideoRepository
	root, child, grandchild, other     *video.Video
	at1, at2, at3                      time.Time
	groupEarly, groupLate, groupRecent video.DeleteGroupID
	rootRequestID                      string
}

func TestVideoRepository_ListExpiredGroups(t *testing.T) {
	t.Parallel()

	f := newCleanupFixture(t)

	tests := []struct {
		name   string
		cutoff time.Time
		want   []video.DeleteGroupID
	}{
		{name: "削除した時刻が上限と同じまとまりも含め、削除した順に返す", cutoff: f.at2, want: []video.DeleteGroupID{
			f.groupEarly, f.groupLate,
		}},
		{name: "上限より1ミリ秒後に削除したまとまりは含めない", cutoff: f.at2.Add(-time.Millisecond), want: []video.DeleteGroupID{
			f.groupEarly,
		}},
		{name: "上限より前に削除したまとまりが無ければ空", cutoff: f.at1.Add(-time.Millisecond), want: []video.DeleteGroupID{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := f.repo.ListExpiredGroups(t.Context(), tt.cutoff)
			if err != nil {
				t.Fatalf("ListExpiredGroups() error = %v", err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("ListExpiredGroups() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVideoRepository_ListGroupWithDescendants(t *testing.T) {
	t.Parallel()

	f := newCleanupFixture(t)

	got, err := f.repo.ListGroupWithDescendants(t.Context(), f.groupLate)
	if err != nil {
		t.Fatalf("ListGroupWithDescendants() error = %v", err)
	}

	titles := make([]string, 0, len(got))
	for _, v := range got {
		titles = append(titles, v.Title())
	}

	// 孫は別のまとまりで先に削除したが、子の行を消すと一緒に消えるので含める
	if want := []string{"元", "孫", "子"}; !slices.Equal(titles, want) {
		t.Errorf("ListGroupWithDescendants() = %v, want まとまりと子孫を作った順に %v", titles, want)
	}
}

func TestVideoRepository_DeleteGroup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// cutoff は、fixture の時刻から上限を選ぶ
		cutoff  func(f cleanupFixture) time.Time
		wantErr error
		// wantLeft は、消した後に残る動画の題
		wantLeft []string
	}{
		{
			name:     "まとまりの行を消し、子孫と再生した範囲も消えて、依頼の動画は NULL になる",
			cutoff:   func(f cleanupFixture) time.Time { return f.at2 },
			wantLeft: []string{"別"},
		},
		{
			name:     "削除した時刻が上限より後なら ErrNotFound で、行を消さない",
			cutoff:   func(f cleanupFixture) time.Time { return f.at2.Add(-time.Millisecond) },
			wantErr:  video.ErrNotFound,
			wantLeft: []string{"元", "孫", "子", "別"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newCleanupFixture(t)

			err := f.repo.DeleteGroup(t.Context(), f.groupLate, tt.cutoff(f))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("DeleteGroup() error = %v, want %v", err, tt.wantErr)
			}

			if got := videoTitles(t, f.db); !slices.Equal(got, tt.wantLeft) {
				t.Errorf("残った動画 = %v, want %v", got, tt.wantLeft)
			}

			if tt.wantErr != nil {
				return
			}

			checkCleanupCascade(t, f)
		})
	}
}

// checkCleanupCascade は、まとまりの行を消した後に、子の再生した範囲が消え、元の動画の依頼が動画を NULL にして残ったかを確かめる。
func checkCleanupCascade(t *testing.T, f cleanupFixture) {
	t.Helper()

	var ranges int64
	if err := f.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM watched_ranges`).Scan(&ranges); err != nil {
		t.Fatal(err)
	}

	if ranges != 0 {
		t.Errorf("再生した範囲 = %d 行, want 0", ranges)
	}

	var videoID sql.Null[string]

	err := f.db.QueryRowContext(t.Context(), `SELECT video_id FROM requests WHERE id = ?`, f.rootRequestID).
		Scan(&videoID)
	if err != nil {
		t.Fatalf("依頼を読めない: %v", err)
	}

	if videoID.Valid {
		t.Errorf("依頼の video_id = %q, want NULL", videoID.V)
	}
}

// videoTitles は、残っている動画の題を作った順（同じ時刻なら題の順）に返す。
func videoTitles(t *testing.T, db *sql.DB) []string {
	t.Helper()

	titles, err := listStrings[string](t.Context(), db, "titles", `SELECT title FROM videos ORDER BY created_at, title`)
	if err != nil {
		t.Fatal(err)
	}

	return titles
}

func newCleanupFixture(t *testing.T) cleanupFixture {
	t.Helper()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	// 子孫の行・再生した範囲・依頼の動画は表の外部キーで変わるので、アプリと同じく外部キーを効かせる
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	req := createRootRequest(t, db, "元", 1, base)
	p := req.project
	f := cleanupFixture{
		db:            db,
		repo:          repo,
		root:          req.video,
		grandchild:    createVideo(t, repo, p.ID(), "孫", base.Add(time.Minute)),
		child:         createVideo(t, repo, p.ID(), "子", base.Add(2*time.Minute)),
		other:         createVideo(t, repo, p.ID(), "別", base.Add(3*time.Minute)),
		at1:           base.Add(time.Hour),
		at2:           base.Add(2 * time.Hour),
		at3:           base.Add(3 * time.Hour),
		groupEarly:    video.NewDeleteGroupID(),
		groupLate:     video.NewDeleteGroupID(),
		groupRecent:   video.NewDeleteGroupID(),
		rootRequestID: req.request.ID().String(),
	}

	setCut(t, db, f.root, f.child)
	setCut(t, db, f.child, f.grandchild)
	markDeleted(t, db, f.grandchild, f.groupEarly, f.at1)
	markDeleted(t, db, f.root, f.groupLate, f.at2)
	markDeleted(t, db, f.child, f.groupLate, f.at2)
	markDeleted(t, db, f.other, f.groupRecent, f.at3)
	execOrFatal(t, db, `INSERT INTO watched_ranges (video_id, start_ms, end_ms) VALUES (?, 0, 1000)`,
		f.child.ID().String())

	return f
}

// markDeleted は、v に削除の印を付ける。
func markDeleted(t *testing.T, db *sql.DB, v *video.Video, group video.DeleteGroupID, at time.Time) {
	t.Helper()

	execOrFatal(t, db, `UPDATE videos SET state = 'deleted', deleted_at = ?, delete_group_id = ? WHERE id = ?`,
		at.UnixMilli(), group.String(), v.ID().String())
}
