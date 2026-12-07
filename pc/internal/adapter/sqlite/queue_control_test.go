package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestQueueControlRepository_UpdateRunState(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	running := request.NewID()

	tests := []struct {
		name    string
		saved   queuecontrol.Record // 記録の行
		write   queuecontrol.Record // 書く値（実行枠は読んだときの値）
		from    queuecontrol.RunState
		wantErr error
		wantRow queuecontrol.Record
	}{
		{
			name:    "読んだときと同じなら運転の状態を書く",
			saved:   queuecontrol.Record{RunState: queuecontrol.RunStateActive},
			write:   queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: now},
			from:    queuecontrol.RunStateActive,
			wantRow: queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: now},
		},
		{
			name:    "運転の状態が変わっていれば書かない",
			saved:   queuecontrol.Record{RunState: queuecontrol.RunStateStopped},
			write:   queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: now},
			from:    queuecontrol.RunStateStopping,
			wantErr: queuecontrol.ErrRunStateChanged,
			wantRow: queuecontrol.Record{RunState: queuecontrol.RunStateStopped},
		},
		{
			name:    "読んだ後に取り出しが実行枠を埋めていれば、すぐ止める値を書かない",
			saved:   queuecontrol.Record{RunState: queuecontrol.RunStateActive, RunningRequestID: running},
			write:   queuecontrol.Record{RunState: queuecontrol.RunStateStopped, UpdatedAt: now},
			from:    queuecontrol.RunStateActive,
			wantErr: queuecontrol.ErrRunStateChanged,
			wantRow: queuecontrol.Record{RunState: queuecontrol.RunStateActive, RunningRequestID: running},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			saved := tt.saved
			if saved.RunningRequestID != "" {
				f := createRootRequest(t, db, "行列", 1, now)
				saved.RunningRequestID = f.request.ID()
				tt.wantRow.RunningRequestID = f.request.ID()
			}

			setQueueControl(t, db, saved)

			repo := NewQueueControlRepository(db)

			err := repo.UpdateRunState(t.Context(), queuecontrol.Reconstruct(tt.write), tt.from)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateRunState() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.Find(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			if got.RunState() != tt.wantRow.RunState || got.RunningRequestID() != tt.wantRow.RunningRequestID ||
				(tt.wantErr == nil && !got.UpdatedAt().Equal(tt.wantRow.UpdatedAt)) {
				t.Errorf("記録 = %s %q %v, want %+v", got.RunState(), got.RunningRequestID(), got.UpdatedAt(), tt.wantRow)
			}
		})
	}
}

// 止めるのと処理役の取り出しを、本物の記録とトランザクションで同時に走らせる。どちらが先に確定しても、止めた答えと記録が合う：
// 止めた答えが stopped なら取り出しは負けて依頼は待ちのまま、stopping なら取り出しが先に勝っていて、実行枠にその依頼がある。
func TestQueueControlUsecase_Pause_concurrentClaim(t *testing.T) {
	t.Parallel()

	const rounds = 30

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	// アプリと同じく接続を1つにし、トランザクションを順に通す（infra/database）
	db.SetMaxOpenConns(1)
	migrateApp(t, db)

	base := createRootRequest(t, db, "行列", 1, now)
	records := claimRecords{
		tx:       NewTxManager(db),
		queue:    NewQueueControlRepository(db),
		requests: NewRequestRepository(db),
	}
	uc := usecase.NewQueueControlUsecase(records.queue, records.tx, nopNotifier{}, nopNotifier{})
	seen := map[string]int{}

	for i := range rounds {
		f := base
		if i > 0 {
			f = createRootRequestIn(t, db, base, "行列"+strconv.Itoa(i), int64(i+1))
		}

		setQueueControl(t, db, queuecontrol.Record{RunState: queuecontrol.RunStateActive, UpdatedAt: now})

		var (
			wg       sync.WaitGroup
			out      *usecase.QueueControlOutput
			pauseErr error
			claimErr error
		)

		wg.Go(func() { out, pauseErr = uc.Pause(t.Context()) })
		wg.Go(func() { claimErr = records.claim(t.Context(), f.request.ID(), now) })
		wg.Wait()

		if pauseErr != nil {
			t.Fatalf("%d回目の Pause() error = %v", i, pauseErr)
		}

		seen[out.RunState]++

		checkPauseRace(t, records, f.request.ID(), out.RunState, claimErr)
	}

	t.Logf("答えの数 = %v", seen)
}

// checkPauseRace は、止めた答え（answer）と取り出しの結果が、記録の実行枠・運転の状態・依頼の状態と合うことを確かめる。
func checkPauseRace(t *testing.T, records claimRecords, id request.ID, answer string, claimErr error) {
	t.Helper()

	row, err := records.queue.Find(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	r, err := records.requests.FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	// 取り出しが負けたか・依頼の状態・運転の状態・実行枠の依頼
	wants := map[string]string{
		"stopped":  fmt.Sprintf("true %s %s %q", request.StateWaiting, queuecontrol.RunStateStopped, ""),
		"stopping": fmt.Sprintf("false %s %s %q", request.StateRunning, queuecontrol.RunStateStopping, id),
	}

	lost := errors.Is(claimErr, queuecontrol.ErrSlotTaken)
	got := fmt.Sprintf("%v %s %s %q", lost, r.State(), row.RunState(), row.RunningRequestID())

	want, ok := wants[answer]
	if !ok || got != want || (!lost && claimErr != nil) {
		t.Errorf("止めた答え %q のとき = %s（取り出し %v）, want %s", answer, got, claimErr, want)
	}
}

// claimRecords は、処理役の取り出しが読み書きする本物の記録。
type claimRecords struct {
	tx       *TxManager
	queue    *QueueControlRepository
	requests *RequestRepository
}

// claim は、処理役の取り出し（usecase.QueueWorker の claim）と同じ1つのトランザクションで、実行枠を埋めて依頼を作成中にする。
func (c claimRecords) claim(ctx context.Context, id request.ID, now time.Time) error {
	return c.tx.Do(ctx, func(ctx context.Context) error {
		r, err := c.requests.FindByID(ctx, id)
		if err != nil {
			return err
		}

		qc, err := c.queue.Find(ctx)
		if err != nil {
			return err
		}

		if err = r.Start(now); err != nil {
			return err
		}

		if err = qc.Claim(id, true, now); err != nil {
			return err
		}

		if err = c.requests.UpdateState(ctx, r); err != nil {
			return err
		}

		return c.queue.Claim(ctx, qc)
	})
}

// setQueueControl は、作成キューの運転の状態と実行枠の行を row にする。
func setQueueControl(t *testing.T, db *sql.DB, row queuecontrol.Record) {
	t.Helper()

	const q = `
		UPDATE queue_control
		SET
			run_state = ?,
			running_request_id = ?,
			updated_at = ?
		WHERE slot_id = 'main'
	`

	running := row.RunningRequestID.String()

	_, err := db.ExecContext(t.Context(), q, string(row.RunState),
		sql.Null[string]{V: running, Valid: running != ""}, row.UpdatedAt.UnixMilli())
	if err != nil {
		t.Fatalf("set queue control: %v", err)
	}
}
