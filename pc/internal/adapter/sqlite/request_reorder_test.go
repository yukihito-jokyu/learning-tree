package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestRequestRepository_FindByID(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列の固有値", 3, now)

	tests := []struct {
		name         string
		id           request.ID
		wantPosition int64
		wantErr      error
	}{
		{name: "ある依頼を取る", id: f.request.ID(), wantPosition: 3},
		{name: "無い依頼なら ErrNotFound", id: request.NewID(), wantErr: request.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewRequestRepository(db).FindByID(t.Context(), tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindByID() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != tt.id || got.QueuePosition() != tt.wantPosition || got.State() != request.StateWaiting {
				t.Errorf("FindByID() = %s 並び %d %s", got.ID(), got.QueuePosition(), got.State())
			}
		})
	}
}

func TestRequestRepository_FindAdjacentWaiting(t *testing.T) {
	t.Parallel()

	db, byName, _ := createReorderQueue(t)

	tests := []struct {
		name      string
		position  int64
		direction request.Direction
		want      string
		wantErr   error
	}{
		{name: "上は、間の失敗を飛ばしてすぐ前の待ち", position: 4, direction: request.DirectionUp, want: "待ちA"},
		{name: "下は、すぐ後ろの待ち", position: 4, direction: request.DirectionDown, want: "待ちC"},
		{
			name:      "いちばん上の待ちの上は、作成中を数えず ErrNotFound",
			position:  2,
			direction: request.DirectionUp,
			wantErr:   request.ErrNotFound,
		},
		{name: "いちばん下の待ちの下は ErrNotFound", position: 6, direction: request.DirectionDown, wantErr: request.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewRequestRepository(db).FindAdjacentWaiting(t.Context(), tt.position, tt.direction)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindAdjacentWaiting() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != byName[tt.want].ID() {
				t.Errorf("FindAdjacentWaiting() = %s, want %s", got.Instruction(), tt.want)
			}
		})
	}
}

func TestRequestRepository_UpdatePosition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		target       string
		revision     int64 // 書く版。保存した版は 0
		wantPosition int64
		wantErr      error
	}{
		{name: "待ちで版が合えば、並びと版を書く", target: "待ちB", revision: 1, wantPosition: 9},
		{
			name:         "版が合わなければ ErrRevisionConflict で書かない",
			target:       "待ちB",
			revision:     2,
			wantPosition: 4,
			wantErr:      usecase.ErrRevisionConflict,
		},
		{
			name:         "待ちでなければ（処理役が取り出した）ErrRevisionConflict で書かない",
			target:       "作成中",
			revision:     1,
			wantPosition: 1,
			wantErr:      usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, byName, _ := createReorderQueue(t)
			saved := byName[tt.target]
			changed := request.Reconstruct(request.Record{
				ID: saved.ID(), ProjectID: saved.ProjectID(), Kind: saved.Kind(), Origin: saved.Origin(),
				State: request.StateWaiting, QueuePosition: 9, Revision: tt.revision, CreatedAt: saved.CreatedAt(),
			})

			repo := NewRequestRepository(db)

			err := repo.UpdatePosition(t.Context(), changed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdatePosition() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.FindByID(t.Context(), saved.ID())
			if err != nil {
				t.Fatal(err)
			}

			wantRevision := int64(0)
			if tt.wantErr == nil {
				wantRevision = tt.revision
			}

			if got.QueuePosition() != tt.wantPosition || got.Revision() != wantRevision {
				t.Errorf("保存した行 = 並び %d 版 %d, want 並び %d 版 %d",
					got.QueuePosition(), got.Revision(), tt.wantPosition, wantRevision)
			}
		})
	}
}

// TestRequestUsecase_Reorder_WithTake は、並べ替えと処理役の取り出しが重なったときに、
// 本物の記録とトランザクションで、先にコミットした方の状態から次が判定されることを確かめる
// （設計書の並行制御「待ちの依頼の順番・指示文・状態」の競合の勝敗）。
func TestRequestUsecase_Reorder_WithTake(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		target        string
		direction     string
		wantState     string           // 返る StateConflictError の今の状態
		wantPositions map[string]int64 // 取り出しの後に残る並び（変わらないこと）
	}{
		{
			name:   "画面が見ていたすぐ上の待ちを処理役が先に取り出したら、上へは作成中を越えられず STATE_CONFLICT",
			target: "待ちA", direction: "up", wantState: "waiting",
			wantPositions: map[string]int64{"待ちA": 2, "待ちB": 4, "待ちC": 6},
		},
		{
			name:   "動かす依頼そのものを処理役が先に取り出したら、今の状態 running の STATE_CONFLICT",
			target: "取り出される", direction: "down", wantState: "running",
			wantPositions: map[string]int64{"待ちA": 2, "待ちB": 4, "待ちC": 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, byName, base := createReorderQueue(t)
			// 作成中が終わり、いちばん上に待ちを1つ足して、処理役が次に取り出すのをその依頼にする
			execOrFatal(t, db, `UPDATE requests SET state = 'done' WHERE id = ?`, byName["作成中"].ID().String())

			byName["取り出される"] = createRootRequestIn(t, db, base, "取り出される", 0).request

			uc := newReorderUsecase(db)
			// 画面は取り出しの前の版を持っている
			revision := byName[tt.target].Revision()

			takeNext(t, db)

			_, err := uc.Reorder(t.Context(), usecase.ReorderRequestInput{
				RequestID: byName[tt.target].ID().String(), ExpectedRevision: revision, Direction: tt.direction,
			})

			conflict, ok := errors.AsType[*usecase.StateConflictError](err)
			if !ok || conflict.CurrentState != tt.wantState {
				t.Fatalf("Reorder() error = %v, want 今の状態 %s の StateConflictError", err, tt.wantState)
			}

			for name, want := range tt.wantPositions {
				if got := findPosition(t, db, byName[name].ID()); got != want {
					t.Errorf("%s の並び = %d, want %d", name, got, want)
				}
			}
		})
	}
}

// TestRequestUsecase_Reorder_Concurrent は、並べ替えと取り出しを同時に何度も走らせても、
// 作成中は1件だけで、待ちの並びの値の組が崩れない（入れ替えだけが起きる）ことを確かめる。
func TestRequestUsecase_Reorder_Concurrent(t *testing.T) {
	t.Parallel()

	db, byName, _ := createReorderQueue(t)
	execOrFatal(t, db, `UPDATE requests SET state = 'done' WHERE id = ?`, byName["作成中"].ID().String())

	before := listPositions(t, db)
	uc := newReorderUsecase(db)

	for err := range runReorders(t, db, uc, byName) {
		t.Errorf("Reorder() の思わぬエラー = %v", err)
	}

	var running int

	err := db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM requests WHERE state = 'running'`).Scan(&running)
	if err != nil {
		t.Fatal(err)
	}

	if after := listPositions(t, db); running != 1 || !slices.Equal(after, before) {
		t.Errorf("作成中 = %d 件, 並びの値 = %v, want 1 件と %v", running, after, before)
	}
}

// runReorders は、待ちの3件を上へ下へ並べ替える操作を20回ずつ同時に走らせ、途中で取り出しを1回まぜる。
// 決まりどおりでないエラーを集めて返す。
func runReorders(t *testing.T, db *sql.DB, uc *usecase.RequestUsecase, byName map[string]*request.Request) []error {
	t.Helper()

	const rounds = 20

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)

	for i := range rounds {
		direction := "up"
		if i%2 == 0 {
			direction = "down"
		}

		for _, name := range []string{"待ちA", "待ちB", "待ちC"} {
			wg.Go(func() {
				err := reorderLatest(t, db, uc, byName[name].ID(), direction)
				if err == nil {
					return
				}

				mu.Lock()
				defer mu.Unlock()

				errs = append(errs, err)
			})
		}

		if i == rounds/2 {
			wg.Go(func() { takeNext(t, db) })
		}
	}

	wg.Wait()

	return errs
}

// reorderLatest は、画面と同じく取り直した版で並べ替える。同時の別の操作に負けた REVISION_CONFLICT と
// STATE_CONFLICT は決まりどおりなので nil にし、ほかのエラーだけを返す。
func reorderLatest(t *testing.T, db *sql.DB, uc *usecase.RequestUsecase, id request.ID, direction string) error {
	t.Helper()

	r, err := NewRequestRepository(db).FindByID(t.Context(), id)
	if err != nil {
		return err
	}

	_, err = uc.Reorder(t.Context(), usecase.ReorderRequestInput{
		RequestID: r.ID().String(), ExpectedRevision: r.Revision(), Direction: direction,
	})

	_, conflict := errors.AsType[*usecase.StateConflictError](err)
	if conflict || errors.Is(err, usecase.ErrRevisionConflict) {
		return nil
	}

	return err
}

// createReorderQueue は、作成中の1件の下に、待ちの3件と失敗の1件を並べた記録を作る。版はすべて 0。
// 名前は依頼の指示文の頭に入れ、名前から依頼を引ける表を返す。
func createReorderQueue(t *testing.T) (*sql.DB, map[string]*request.Request, rootRequestFixture) {
	t.Helper()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	// 本物と同じく接続を1本にし、書き込みのトランザクションを1つずつにする（infra/database）
	db.SetMaxOpenConns(1)
	migrateApp(t, db)

	running := createRootRequest(t, db, "作成中", 1, now)
	byName := map[string]*request.Request{"作成中": running.request}

	for _, f := range []struct {
		name     string
		position int64
	}{{"待ちA", 2}, {"失敗", 3}, {"待ちB", 4}, {"待ちC", 6}} {
		byName[f.name] = createRootRequestIn(t, db, running, f.name, f.position).request
	}

	setRequestState(t, db, running.request.ID(), "running")
	setRequestState(t, db, byName["失敗"].ID(), "failed")

	return db, byName, running
}

// nopNotifier は、知らせと処理役を起こす合図を捨て、処理役の様子は空を返す。記録とトランザクションだけを確かめるテストで使う。
type nopNotifier struct{}

func (nopNotifier) QueueChanged(context.Context, string)              {}
func (nopNotifier) MapChanged(context.Context, string)                {}
func (nopNotifier) ConnectionChanged(context.Context, string, string) {}
func (nopNotifier) Notice(context.Context, string, error)             {}
func (nopNotifier) Wake()                                             {}
func (nopNotifier) Progress() usecase.QueueProgress                   { return usecase.QueueProgress{} }

// newReorderUsecase は、本物の記録とトランザクションで並べ替えを行う RequestUsecase を作る。
func newReorderUsecase(db *sql.DB) *usecase.RequestUsecase {
	return usecase.NewRequestUsecase(
		usecase.RequestRecords{Requests: NewRequestRepository(db)},
		NewTxManager(db),
		nopNotifier{},
		usecase.RequestClients{Waker: nopNotifier{}, Progress: nopNotifier{}},
	)
}

// takeNext は、処理役の取り出し（遷移「waiting → running」）を、設計書の決まりの形で真似る。
// 1つのトランザクションで、待ちの並びの最小の待ちの依頼を、待ちのときだけ作成中にして版を上げる。
// 処理役は #31 で作るので、ここでは表 requests の条件付き更新だけを流す。
func takeNext(t *testing.T, db *sql.DB) {
	t.Helper()

	const q = `
		UPDATE requests
		SET
			state = 'running',
			revision = revision + 1
		WHERE id = (
			SELECT id
			FROM requests
			WHERE state = 'waiting'
			ORDER BY
				queue_position,
				id
			LIMIT 1
		)
			AND state = 'waiting'
	`

	err := NewTxManager(db).Do(t.Context(), func(ctx context.Context) error {
		_, err := conn(ctx, db).ExecContext(ctx, q)

		return err
	})
	if err != nil {
		t.Errorf("取り出し error = %v", err)
	}
}

// findPosition は、依頼の保存した待ちの並びを返す。
func findPosition(t *testing.T, db *sql.DB, id request.ID) int64 {
	t.Helper()

	r, err := NewRequestRepository(db).FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return r.QueuePosition()
}

// listPositions は、すべての依頼の待ちの並びの値を小さい順に返す。
func listPositions(t *testing.T, db *sql.DB) []int64 {
	t.Helper()

	rows, err := db.QueryContext(t.Context(), `SELECT queue_position FROM requests ORDER BY queue_position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	positions, err := scanAll(rows, func(s scanner) (int64, error) {
		var p int64
		if scanErr := s.Scan(&p); scanErr != nil {
			return 0, scanErr
		}

		return p, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return positions
}
