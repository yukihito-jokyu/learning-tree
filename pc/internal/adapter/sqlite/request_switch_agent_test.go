package sqlite

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestRequestRepository_UpdateAgent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		target   string
		revision int64  // 書く版。保存した版は 0
		model    string // 書くモデル。保存したモデルは opus
		wantErr  error
	}{
		{name: "待ちで版が合えば、作成の AI・モデル・版を書く", target: "待ちB", revision: 1, model: "gpt-6.2-sol"},
		{name: "モデルが空なら NULL（指定しない）にする", target: "待ちB", revision: 1},
		{
			name:   "版が合わなければ ErrRevisionConflict で書かない",
			target: "待ちB", revision: 2, wantErr: usecase.ErrRevisionConflict,
		},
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
			execOrFatal(t, db, `UPDATE requests SET model = 'opus' WHERE id = ?`, saved.ID().String())

			changed := request.Reconstruct(request.Record{
				ID:            saved.ID(),
				ProjectID:     saved.ProjectID(),
				Kind:          saved.Kind(),
				Origin:        saved.Origin(),
				Agent:         request.AgentCodex,
				Model:         tt.model,
				Instruction:   saved.Instruction(),
				State:         request.StateWaiting,
				QueuePosition: saved.QueuePosition(),
				Revision:      tt.revision,
				CreatedAt:     saved.CreatedAt(),
			})

			repo := NewRequestRepository(db)

			err := repo.UpdateAgent(t.Context(), changed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateAgent() error = %v, want %v", err, tt.wantErr)
			}

			got, err := repo.FindByID(t.Context(), saved.ID())
			if err != nil {
				t.Fatal(err)
			}

			wantAgent, wantModel, wantRevision := saved.Agent(), "opus", int64(0)
			if tt.wantErr == nil {
				wantAgent, wantModel, wantRevision = request.AgentCodex, tt.model, tt.revision
			}

			if got.Agent() != wantAgent || got.Model() != wantModel || got.Revision() != wantRevision ||
				got.QueuePosition() != saved.QueuePosition() || got.Instruction() != saved.Instruction() {
				t.Errorf("保存した行 = %q %q 版 %d 並び %d 指示文 %q, want %q %q 版 %d 並び %d 指示文 %q",
					got.Agent(), got.Model(), got.Revision(), got.QueuePosition(), got.Instruction(),
					wantAgent, wantModel, wantRevision, saved.QueuePosition(), saved.Instruction())
			}
		})
	}
}

// TestRequestUsecase_SwitchAgent_WithTake は、AI の変更と処理役の取り出しが重なったときに、
// 本物の記録とトランザクションで、先にコミットした方の状態から判定され、作成中の依頼の AI が変わらないことを確かめる。
func TestRequestUsecase_SwitchAgent_WithTake(t *testing.T) {
	t.Parallel()

	db, byName, base := createReorderQueue(t)
	execOrFatal(t, db, `UPDATE requests SET state = 'done' WHERE id = ?`, byName["作成中"].ID().String())

	taken := createRootRequestIn(t, db, base, "取り出される", 0).request
	// 画面は取り出しの前の版を持っている
	revision := taken.Revision()

	takeNext(t, db)

	_, err := newReorderUsecase(db).SwitchAgent(t.Context(), usecase.SwitchAgentRequestInput{
		RequestID: taken.ID().String(), ExpectedRevision: revision, Agent: "codex",
	})

	conflict, ok := errors.AsType[*usecase.StateConflictError](err)
	if !ok || conflict.CurrentState != "running" {
		t.Fatalf("SwitchAgent() error = %v, want 今の状態 running の StateConflictError", err)
	}

	got, err := NewRequestRepository(db).FindByID(t.Context(), taken.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.Agent() != request.AgentClaudeCode {
		t.Errorf("作成中の作成の AI = %q, want 元の claude_code のまま", got.Agent())
	}
}
