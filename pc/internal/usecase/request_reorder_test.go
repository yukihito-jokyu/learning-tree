package usecase

import (
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// reorderFixture は、並べ替えのテストに使う依頼の名前と状態と待ちの並び。版はすべて 1。
type reorderFixture struct {
	name     string
	state    request.State
	position int64
}

func TestRequestUsecase_Reorder(t *testing.T) {
	t.Parallel()

	// 作成中の1件の下に、待ちの3件と失敗の1件が並ぶ
	queue := []reorderFixture{
		{name: "作成中", state: request.StateRunning, position: 1},
		{name: "待ちA", state: request.StateWaiting, position: 2},
		{name: "失敗", state: request.StateFailed, position: 3},
		{name: "待ちB", state: request.StateWaiting, position: 4},
		{name: "待ちC", state: request.StateWaiting, position: 6},
	}

	tests := []struct {
		name          string
		updateErr     error
		target        string // 動かす依頼の名前。空なら requestID をそのまま使う
		requestID     string
		revision      int64
		direction     string
		wantPositions map[string]int64 // 変わった後の待ちの並び。nil なら変わらない
		wantErr       error
	}{
		{
			name:   "上へは、間の失敗を飛ばして1つ前の待ちと入れ替える",
			target: "待ちB", revision: 1, direction: "up",
			wantPositions: map[string]int64{"待ちA": 4, "待ちB": 2},
		},
		{
			name:   "下へは、1つ後ろの待ちと入れ替える",
			target: "待ちB", revision: 1, direction: "down",
			wantPositions: map[string]int64{"待ちB": 6, "待ちC": 4},
		},
		{
			name:   "いちばん上の待ちを上へは、作成中を越えられず、今の状態 waiting の StateConflictError",
			target: "待ちA", revision: 1, direction: "up",
			wantErr: &StateConflictError{CurrentState: "waiting"},
		},
		{
			name:   "いちばん下の待ちを下へは、隣に待ちが無いので StateConflictError",
			target: "待ちC", revision: 1, direction: "down",
			wantErr: &StateConflictError{CurrentState: "waiting"},
		},
		{
			name:   "作成中の依頼は、今の状態 running の StateConflictError",
			target: "作成中", revision: 1, direction: "down",
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name:   "失敗の依頼は、今の状態 failed の StateConflictError",
			target: "失敗", revision: 1, direction: "up",
			wantErr: &StateConflictError{CurrentState: "failed"},
		},
		{
			name:   "状態の検査は版の検査より先（設計書の検査順）",
			target: "作成中", revision: 9, direction: "down",
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name:   "画面の版が古ければ ErrRevisionConflict",
			target: "待ちB", revision: 0, direction: "up",
			wantErr: ErrRevisionConflict,
		},
		{
			name:      "無い依頼なら ErrNotFound",
			requestID: request.NewID().String(), revision: 1, direction: "up",
			wantErr: request.ErrNotFound,
		},
		{
			name:      "ID が UUID の形でなければ ErrInvalidRequestID",
			requestID: "x", revision: 1, direction: "up",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:   "向きが up と down のどちらでもなければ ErrInvalidDirection",
			target: "待ちB", revision: 1, direction: "left",
			wantErr: request.ErrInvalidDirection,
		},
		{
			name:      "ID と向きの両方が正しくなければ、ID の誤りを先に返す",
			requestID: "x", revision: 1, direction: "left",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:   "書けなければエラーを包んで返し、知らせない",
			target: "待ちB", revision: 1, direction: "up", updateErr: errFake,
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			byName, requests := buildReorderQueue(queue, tt.updateErr)

			requestID := tt.requestID
			if tt.target != "" {
				requestID = byName[tt.target].ID().String()
			}

			notifier := &fakeNotifier{}
			uc := NewRequestUsecase(
				RequestRecords{Requests: requests},
				recordingTxManager{},
				notifier,
				RequestClients{Waker: &fakeQueueWaker{}, Progress: &fakeQueueWaker{}},
			)

			got, err := uc.Reorder(t.Context(), ReorderRequestInput{
				RequestID: requestID, ExpectedRevision: tt.revision, Direction: tt.direction,
			})
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Reorder() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkNothingReordered(t, requests, notifier)

				return
			}

			target := byName[tt.target]
			if want := (ReorderRequestOutput{Revision: 2, QueuePosition: tt.wantPositions[tt.target]}); *got != want {
				t.Errorf("Reorder() = %+v, want %+v", *got, want)
			}

			checkReordered(t, requests, byName, tt.wantPositions)
			checkNotified(t, notifier, []string{"queue_changed:" + target.ID().String()})
		})
	}
}

// buildReorderQueue は、queue の依頼を持つ記録を作り、名前から依頼を引ける表と一緒に返す。
func buildReorderQueue(queue []reorderFixture, updateErr error) (map[string]*request.Request, *fakeRequestRepository) {
	byName := map[string]*request.Request{}
	requests := &fakeRequestRepository{updateErr: updateErr}

	for _, f := range queue {
		r := request.Reconstruct(request.Record{
			ID: request.NewID(), ProjectID: project.NewID(), Kind: request.KindRootCreate,
			Origin: request.OriginPC, Agent: request.AgentClaudeCode, Instruction: f.name,
			State: f.state, QueuePosition: f.position, Revision: 1,
			CreatedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		})
		byName[f.name] = r
		requests.requests = append(requests.requests, r)
	}

	return byName, requests
}

// checkNothingReordered は、失敗したときに、何も書かず、知らせもしていないことを確かめる。
func checkNothingReordered(t *testing.T, requests *fakeRequestRepository, notifier *fakeNotifier) {
	t.Helper()

	if len(requests.updated) != 0 || len(notifier.calls) != 0 {
		t.Errorf("書いた依頼 = %v, 知らせ = %v, want どちらも無し", requests.updated, notifier.calls)
	}
}

// checkReordered は、入れ替えた2件の待ちの並びと版、トランザクションの中で ID の小さい行から先に書いたことを確かめる。
func checkReordered(
	t *testing.T,
	requests *fakeRequestRepository,
	byName map[string]*request.Request,
	wantPositions map[string]int64,
) {
	t.Helper()

	var wantUpdated []request.ID

	for name, position := range wantPositions {
		r := byName[name]
		if r.QueuePosition() != position || r.Revision() != 2 {
			t.Errorf("%s = 並び %d 版 %d, want 並び %d 版 2", name, r.QueuePosition(), r.Revision(), position)
		}

		wantUpdated = append(wantUpdated, r.ID())
	}

	slices.Sort(wantUpdated)

	if !slices.Equal(requests.updated, wantUpdated) || requests.updatedOutsideTx != 0 {
		t.Errorf("書いた順 = %v（トランザクションの外で %d 回）, want %v をトランザクションの中で",
			requests.updated, requests.updatedOutsideTx, wantUpdated)
	}
}
