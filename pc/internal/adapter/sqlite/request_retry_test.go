package sqlite

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 設計書の確認「失敗した依頼と待ちの依頼が3件ある」。失敗した依頼をもう一度試し、別の失敗した依頼をやめると、
// 試した依頼は待ちの4番目になり、要約と時刻が消え、作成中の動画の行は残る。やめた依頼は取り消し済みになり、動画の行が消える。
func TestRequestUsecase_Retry_records(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	retried := createRootRequest(t, db, "行列", 1, now)
	dropped := createRootRequestIn(t, db, retried, "固有値", 2)
	waiting := []rootRequestFixture{
		createRootRequestIn(t, db, retried, "内積", 3),
		createRootRequestIn(t, db, retried, "外積", 4),
		createRootRequestIn(t, db, retried, "行列式", 5),
	}

	for _, f := range []rootRequestFixture{retried, dropped} {
		const q = `UPDATE requests SET state = 'failed', error_summary = '声を作れなかった', started_at = 1, finished_at = 2
			WHERE id = ?`
		execOrFatal(t, db, q, f.request.ID().String())
	}

	uc := newRetryUsecase(db)

	out, err := uc.Retry(t.Context(), usecase.RetryRequestInput{RequestID: retried.request.ID().String()})
	if err != nil {
		t.Fatalf("Retry() error = %v", err)
	}

	if out.QueuePosition != 6 {
		t.Errorf("Retry() の待ちの並び = %d, want 6", out.QueuePosition)
	}

	cancelIn := usecase.CancelRequestInput{RequestID: dropped.request.ID().String()}
	if _, err = uc.Cancel(t.Context(), cancelIn); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}

	got, err := NewRequestRepository(db).FindByID(t.Context(), retried.request.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != request.StateWaiting || got.Revision() != 1 || got.QueuePosition() != 6 ||
		got.ErrorSummary() != "" || !got.StartedAt().IsZero() || !got.FinishedAt().IsZero() {
		t.Errorf("試した依頼 = %s 版 %d 並び %d 要約 %q 始め %v 終わり %v, want waiting 版 1 並び 6 で要約と時刻なし",
			got.State(), got.Revision(), got.QueuePosition(), got.ErrorSummary(), got.StartedAt(), got.FinishedAt())
	}

	if _, err = NewVideoRepository(db).FindByID(t.Context(), retried.video.ID()); err != nil {
		t.Errorf("試した依頼の動画の FindByID() error = %v, want 残る", err)
	}

	checkCanceledRecords(t, db, dropped, cancelRecordWant{state: request.StateCanceled, revision: 1})

	wantOrder := []request.ID{
		waiting[0].request.ID(),
		waiting[1].request.ID(),
		waiting[2].request.ID(),
		retried.request.ID(),
	}
	if order := waitingOrder(t, db); !slices.Equal(order, wantOrder) {
		t.Errorf("待ちの順 = %v, want %v", order, wantOrder)
	}
}

func TestRequestUsecase_Retry_conflict(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state string
	}{
		{name: "待ちへの送り直しは二重に並ばない", state: "waiting"},
		{name: "作成中は試せない", state: "running"},
		{name: "完了は試せない", state: "done"},
		{name: "取り消し済みは試せない", state: "canceled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
			db := openDBWithForeignKeys(t)
			migrateApp(t, db)

			f := createRootRequest(t, db, "行列", 1, now)
			setRequestState(t, db, f.request.ID(), tt.state)

			_, err := newRetryUsecase(
				db,
			).Retry(t.Context(), usecase.RetryRequestInput{RequestID: f.request.ID().String()})

			conflict, ok := errors.AsType[*usecase.StateConflictError](err)
			if !ok || conflict.CurrentState != tt.state {
				t.Fatalf("Retry() error = %v, want 今の状態 %s の StateConflictError", err, tt.state)
			}

			got, err := NewRequestRepository(db).FindByID(t.Context(), f.request.ID())
			if err != nil {
				t.Fatal(err)
			}

			if string(got.State()) != tt.state || got.Revision() != 0 || got.QueuePosition() != 1 {
				t.Errorf(
					"依頼 = %s 版 %d 並び %d, want %s 版 0 並び 1",
					got.State(),
					got.Revision(),
					got.QueuePosition(),
					tt.state,
				)
			}
		})
	}
}

// 失敗した依頼をもう一度試すのと、スマホから取り消すのを、ほぼ同時に起こす。取り消しが先にコミットされたら、
// 取り消す前の版で書くもう一度試すは条件付きの更新で弾かれ、取り消し済みのまま残る。
func TestRequestRepository_UpdateState_retryAfterCancel(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	setRequestState(t, db, f.request.ID(), "failed")

	repo := NewRequestRepository(db)

	stale, err := repo.FindByID(t.Context(), f.request.ID())
	if err != nil {
		t.Fatal(err)
	}

	cancelIn := usecase.CancelRequestInput{RequestID: stale.ID().String()}
	if _, err = newRetryUsecase(db).Cancel(t.Context(), cancelIn); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}

	if err = stale.Retry(2); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), stale); !errors.Is(err, usecase.ErrRevisionConflict) {
		t.Fatalf("もう一度試すの UpdateState() error = %v, want ErrRevisionConflict", err)
	}

	got, err := repo.FindByID(t.Context(), stale.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != request.StateCanceled || got.Revision() != 1 || got.QueuePosition() != 1 {
		t.Errorf("依頼 = %s 版 %d 並び %d, want canceled 版 1 並び 1", got.State(), got.Revision(), got.QueuePosition())
	}
}

// waitingOrder は、待ちの依頼の ID を、待ちの並びの順に返す。
func waitingOrder(t *testing.T, db *sql.DB) []request.ID {
	t.Helper()

	queued, err := NewRequestRepository(db).ListQueue(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	var ids []request.ID

	for _, q := range queued {
		if q.Request.State() == request.StateWaiting {
			ids = append(ids, q.Request.ID())
		}
	}

	return ids
}

// newRetryUsecase は、本物の記録とトランザクションで、もう一度試すと取り消しを行う RequestUsecase を作る。
func newRetryUsecase(db *sql.DB) *usecase.RequestUsecase {
	return usecase.NewRequestUsecase(
		usecase.RequestRecords{
			Requests: NewRequestRepository(db),
			Videos:   NewVideoRepository(db),
			Projects: NewProjectRepository(db),
		},
		NewTxManager(db),
		nopNotifier{},
		usecase.RequestClients{Waker: nopNotifier{}, Canceler: nopCanceler{}, Folders: nopFolders{}},
	)
}
