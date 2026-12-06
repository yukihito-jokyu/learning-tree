package sqlite

import (
	"errors"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestRequestRepository_UpdateInstruction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		target   string
		revision int64 // 書く版。保存した版は 0
		wantErr  error
	}{
		{name: "待ちで版が合えば、指示文と版を書く", target: "待ちB", revision: 1},
		{name: "版が合わなければ ErrRevisionConflict で書かない", target: "待ちB", revision: 2, wantErr: usecase.ErrRevisionConflict},
		{
			name:   "待ちでなければ（処理役が取り出した）ErrRevisionConflict で書かない",
			target: "作成中", revision: 1, wantErr: usecase.ErrRevisionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, byName, _ := createReorderQueue(t)
			saved := byName[tt.target]
			changed := request.Reconstruct(request.Record{
				ID: saved.ID(), ProjectID: saved.ProjectID(), Kind: saved.Kind(), Origin: saved.Origin(),
				Instruction: "直した指示文", State: request.StateWaiting, QueuePosition: saved.QueuePosition(),
				Revision: tt.revision, CreatedAt: saved.CreatedAt(),
			})

			repo := NewRequestRepository(db)

			err := repo.UpdateInstruction(t.Context(), changed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateInstruction() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.FindByID(t.Context(), saved.ID())
			if err != nil {
				t.Fatal(err)
			}

			wantInstruction, wantRevision := saved.Instruction(), int64(0)
			if tt.wantErr == nil {
				wantInstruction, wantRevision = "直した指示文", tt.revision
			}

			if got.Instruction() != wantInstruction || got.Revision() != wantRevision ||
				got.QueuePosition() != saved.QueuePosition() {
				t.Errorf("保存した行 = %q 版 %d 並び %d, want %q 版 %d 並び %d", got.Instruction(), got.Revision(),
					got.QueuePosition(), wantInstruction, wantRevision, saved.QueuePosition())
			}
		})
	}
}

// TestRequestUsecase_Update_WithTake は、指示文の直しと処理役の取り出しが重なったときに、
// 本物の記録とトランザクションで、先にコミットした方の状態から判定されることを確かめる
// （設計書の並行制御「待ちの依頼の順番・指示文・状態」の競合の勝敗）。
func TestRequestUsecase_Update_WithTake(t *testing.T) {
	t.Parallel()

	db, byName, base := createReorderQueue(t)
	execOrFatal(t, db, `UPDATE requests SET state = 'done' WHERE id = ?`, byName["作成中"].ID().String())

	taken := createRootRequestIn(t, db, base, "取り出される", 0).request
	// 画面は取り出しの前の版を持っている
	revision := taken.Revision()

	takeNext(t, db)

	_, err := newReorderUsecase(db).Update(t.Context(), usecase.UpdateRequestInput{
		RequestID: taken.ID().String(), ExpectedRevision: revision, Instruction: "直した指示文",
	})

	conflict, ok := errors.AsType[*usecase.StateConflictError](err)
	if !ok || conflict.CurrentState != "running" {
		t.Fatalf("Update() error = %v, want 今の状態 running の StateConflictError", err)
	}

	got, err := NewRequestRepository(db).FindByID(t.Context(), taken.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.Instruction() != taken.Instruction() {
		t.Errorf("作成中の指示文 = %q, want 元の %q のまま", got.Instruction(), taken.Instruction())
	}
}

// TestRequestUsecase_Update_Concurrent は、指示文の直しと取り出しを同時に走らせても、直しが成功したときだけ
// 指示文が変わり、負けたときは STATE_CONFLICT か REVISION_CONFLICT で元のままになることを、何度も確かめる。
func TestRequestUsecase_Update_Concurrent(t *testing.T) {
	t.Parallel()

	const rounds = 30

	for range rounds {
		db, byName, _ := createReorderQueue(t)
		execOrFatal(t, db, `UPDATE requests SET state = 'done' WHERE id = ?`, byName["作成中"].ID().String())

		target := byName["待ちA"] // 処理役が次に取り出す依頼
		uc := newReorderUsecase(db)

		var (
			wg        sync.WaitGroup
			updateErr error
		)

		wg.Go(func() {
			_, updateErr = uc.Update(t.Context(), usecase.UpdateRequestInput{
				RequestID: target.ID().String(), ExpectedRevision: target.Revision(), Instruction: "直した指示文",
			})
		})
		wg.Go(func() { takeNext(t, db) })
		wg.Wait()

		got, err := NewRequestRepository(db).FindByID(t.Context(), target.ID())
		if err != nil {
			t.Fatal(err)
		}

		_, conflict := errors.AsType[*usecase.StateConflictError](updateErr)

		switch {
		case updateErr == nil:
			// 直しが先。取り出しはその後に、直した版の依頼を作成中にする
			if got.Instruction() != "直した指示文" || got.State() != request.StateRunning || got.Revision() != 2 {
				t.Errorf("直しが先 = %q %s 版 %d, want 直した指示文 running 版 2", got.Instruction(), got.State(), got.Revision())
			}

		case conflict || errors.Is(updateErr, usecase.ErrRevisionConflict):
			if got.Instruction() != target.Instruction() || got.State() != request.StateRunning {
				t.Errorf("取り出しが先 = %q %s, want 元の %q running", got.Instruction(), got.State(), target.Instruction())
			}

		default:
			t.Errorf("Update() の思わぬエラー = %v", updateErr)
		}
	}
}
