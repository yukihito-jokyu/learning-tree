// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestVideoRepository_Reparent(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)

	tests := []struct {
		name         string
		savedVersion int64 // 保存してある版。読んだ版（1）と違えば別の変更が先に保存されたことになる
		wantErr      error
	}{
		{name: "切り出し元・切り出し点・確かめてほしい印・版・時刻を書き換え、用語は残す", savedVersion: 1},
		{name: "保存してある版が違えば ErrRevisionConflict で変えない", savedVersion: 2, wantErr: usecase.ErrRevisionConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newReparentSetup(t, base)

			v := s.find(t, s.derived)
			if err := v.Reparent(s.find(t, s.newParent), 45000, now); err != nil {
				t.Fatal(err)
			}

			execOrFatal(t, s.db, `UPDATE videos SET revision = ? WHERE id = ?`, tt.savedVersion, s.derived.String())

			if err := s.repo.Reparent(t.Context(), v); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Reparent() error = %v, wantErr %v", err, tt.wantErr)
			}

			want := savedReparent{
				cut:        video.Cut{ParentID: s.newParent, TimeMs: 45000, Term: "io.Copy"},
				needsCheck: false, revision: 2, updatedAt: now,
			}
			if tt.wantErr != nil {
				want = savedReparent{
					cut:        video.Cut{ParentID: s.oldParent, TimeMs: 3100, Term: "io.Copy"},
					needsCheck: true, revision: tt.savedVersion, updatedAt: base,
				}
			}

			want.check(t, s.find(t, s.derived))
		})
	}
}

// reparentSetup は、同じプロジェクトの完了の元の動画2本（oldParent・newParent）と、oldParent の 3.1 秒から切り出した
// 完了の派生 derived（版 1、確かめてほしい印付き）を保存した記録。
type reparentSetup struct {
	db                            *sql.DB
	repo                          *VideoRepository
	oldParent, newParent, derived video.ID
}

func newReparentSetup(t *testing.T, base time.Time) reparentSetup {
	t.Helper()

	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)
	oldParent := createVideo(t, repo, p.ID(), "第1回 fmt", base)
	newParent := createVideo(t, repo, p.ID(), "第2回 io", base)
	execOrFatal(t, db, `UPDATE videos SET state = 'ready', duration_ms = 60000, revision = 1`)

	parent, err := repo.FindByID(t.Context(), oldParent.ID())
	if err != nil {
		t.Fatal(err)
	}

	derived, err := video.NewDerive(parent, 3100, "io.Copy", base)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.Create(t.Context(), derived); err != nil {
		t.Fatal(err)
	}

	execOrFatal(t, db, `UPDATE videos SET state = 'ready', duration_ms = 30000, needs_cut_check = 1, revision = 1
		WHERE id = ?`, derived.ID().String())

	return reparentSetup{
		db:        db,
		repo:      repo,
		oldParent: oldParent.ID(),
		newParent: newParent.ID(),
		derived:   derived.ID(),
	}
}

// find は、id の動画を記録から読む。
func (s reparentSetup) find(t *testing.T, id video.ID) *video.Video {
	t.Helper()

	v, err := s.repo.FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

// savedReparent は、保存された派生に望む切り出し元・確かめてほしい印・版・最後に変えた時刻。
type savedReparent struct {
	cut        video.Cut
	needsCheck bool
	revision   int64
	updatedAt  time.Time
}

func (w savedReparent) check(t *testing.T, got *video.Video) {
	t.Helper()

	cut, _ := got.Cut()
	if cut != w.cut || got.NeedsCutCheck() != w.needsCheck || got.Revision() != w.revision ||
		!got.UpdatedAt().Equal(w.updatedAt) {
		t.Errorf("保存した派生 = cut %+v 印 %v 版 %d %v, want %+v",
			cut, got.NeedsCutCheck(), got.Revision(), got.UpdatedAt(), w)
	}
}
