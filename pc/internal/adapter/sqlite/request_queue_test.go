package sqlite

import (
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestRequestRepository_UpdateState(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	second := createRootRequestIn(t, db, f, "固有値", 2)
	repo := NewRequestRepository(db)

	r, err := repo.FindByID(t.Context(), f.request.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	started := now.Add(time.Minute)
	if err = r.Start(started); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), r); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}

	// 同じ版からもう一度書くと、版が違うので書かない
	if err = repo.UpdateState(t.Context(), r); !errors.Is(err, usecase.ErrRevisionConflict) {
		t.Fatalf("2回目の UpdateState() error = %v, want ErrRevisionConflict", err)
	}

	if err = r.Fail("接続が切れた", started.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), r); err != nil {
		t.Fatalf("失敗の UpdateState() error = %v", err)
	}

	got, err := repo.FindByID(t.Context(), r.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != request.StateFailed || got.Revision() != 2 || got.ErrorSummary() != "接続が切れた" ||
		!got.StartedAt().Equal(started) || !got.FinishedAt().Equal(started.Add(time.Minute)) {
		t.Errorf("読み直した依頼 = %s 版 %d %q %v %v",
			got.State(), got.Revision(), got.ErrorSummary(), got.StartedAt(), got.FinishedAt())
	}

	waiting, err := repo.ListByState(t.Context(), request.StateWaiting)
	if err != nil {
		t.Fatal(err)
	}

	if len(waiting) != 1 || waiting[0].ID() != second.request.ID() {
		t.Errorf("ListByState(waiting) = %v", waiting)
	}

	if n, err := repo.CountActive(t.Context()); err != nil || n != 1 {
		t.Errorf("CountActive() = %d, %v, want 1", n, err)
	}

	if _, err := repo.FindByID(t.Context(), request.NewID()); !errors.Is(err, request.ErrNotFound) {
		t.Errorf("無い ID の FindByID() error = %v, want ErrNotFound", err)
	}
}

func TestQueueControlRepository(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	repo := NewQueueControlRepository(db)

	q, err := repo.Find(t.Context())
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if q.RunState() != queuecontrol.RunStateActive || q.RunningRequestID() != "" {
		t.Fatalf("移行した行 = %s %q, want active・空", q.RunState(), q.RunningRequestID())
	}

	other := queuecontrol.Reconstruct(queuecontrol.Record{RunState: queuecontrol.RunStateActive})

	if err = q.Claim(f.request.ID(), false, now); err != nil {
		t.Fatal(err)
	}

	if err = repo.Claim(t.Context(), q); err != nil {
		t.Fatalf("Claim() error = %v", err)
	}

	// 先に読んだ別の取り出しは、記録の枠が埋まったので負ける
	if err = other.Claim(request.NewID(), true, now); err != nil {
		t.Fatal(err)
	}

	if err = repo.Claim(t.Context(), other); !errors.Is(err, queuecontrol.ErrSlotTaken) {
		t.Fatalf("2つ目の Claim() error = %v, want ErrSlotTaken", err)
	}

	if err = q.Release(now); err != nil {
		t.Fatal(err)
	}

	if err = repo.Release(t.Context(), q, request.NewID()); !errors.Is(err, queuecontrol.ErrSlotEmpty) {
		t.Fatalf("別の依頼の Release() error = %v, want ErrSlotEmpty", err)
	}

	if err = repo.Release(t.Context(), q, f.request.ID()); err != nil {
		t.Fatalf("Release() error = %v", err)
	}

	got, err := repo.Find(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got.RunState() != queuecontrol.RunStateStopped || got.RunningRequestID() != "" || !got.UpdatedAt().Equal(now) {
		t.Errorf("Release() の後 = %s %q %v, want stopped・空", got.RunState(), got.RunningRequestID(), got.UpdatedAt())
	}
}

func TestRequestLogRepository(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	other := createRootRequestIn(t, db, f, "固有値", 2)
	repo := NewRequestLogRepository(db)

	for _, a := range []struct {
		id      request.ID
		message string
	}{{f.request.ID(), "1行目"}, {other.request.ID(), "別の依頼"}, {f.request.ID(), "2行目"}} {
		l, err := requestlog.New(a.id, requestlog.LevelInfo, a.message, now)
		if err != nil {
			t.Fatal(err)
		}

		if err := repo.Append(t.Context(), l); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}

	logs, err := repo.ListByRequest(t.Context(), f.request.ID())
	if err != nil {
		t.Fatalf("ListByRequest() error = %v", err)
	}

	var got []string
	for _, l := range logs {
		got = append(got, strconv.FormatInt(l.Seq(), 10)+" "+l.Message())
	}

	if want := []string{"1 1行目", "2 2行目"}; !slices.Equal(got, want) {
		t.Errorf("ListByRequest() = %v, want %v", got, want)
	}

	// 依頼とともに消える
	execOrFatal(t, db, `DELETE FROM requests WHERE id = ?`, f.request.ID().String())

	if logs, err := repo.ListByRequest(t.Context(), f.request.ID()); err != nil || len(logs) != 0 {
		t.Errorf("依頼を消した後の ListByRequest() = %v, %v, want 空", logs, err)
	}
}

func TestVideoRepository_MarkReady(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	repo := NewVideoRepository(db)

	v, err := repo.FindByID(t.Context(), f.video.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	v.NarrateWith(voice.FromSettings("voicevox:8", ""))

	if err = v.MarkReady(183000, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if err = repo.MarkReady(t.Context(), v); err != nil {
		t.Fatalf("MarkReady() error = %v", err)
	}

	if err = repo.MarkReady(t.Context(), v); !errors.Is(err, usecase.ErrRevisionConflict) {
		t.Fatalf("2回目の MarkReady() error = %v, want ErrRevisionConflict", err)
	}

	got, err := repo.FindByID(t.Context(), v.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != video.StateReady || got.DurationMs() != 183000 || got.Revision() != 1 ||
		got.ContentRevision() != 1 || !got.UpdatedAt().Equal(now.Add(time.Hour)) ||
		got.FolderName() != f.video.FolderName() || got.Voice() != "voicevox:8" {
		t.Errorf("読み直した動画 = %s %d 版 %d 内容の版 %d %v %s %s", got.State(), got.DurationMs(), got.Revision(),
			got.ContentRevision(), got.UpdatedAt(), got.FolderName(), got.Voice())
	}

	if _, err := repo.FindByID(t.Context(), video.NewID()); !errors.Is(err, video.ErrNotFound) {
		t.Errorf("無い ID の FindByID() error = %v, want ErrNotFound", err)
	}
}
