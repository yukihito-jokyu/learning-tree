package usecase

import (
	"maps"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestRequestUsecase_Update(t *testing.T) {
	t.Parallel()

	queue := []reorderFixture{
		{name: "作成中", state: request.StateRunning, position: 1},
		{name: "待ち", state: request.StateWaiting, position: 2},
		{name: "失敗", state: request.StateFailed, position: 3},
	}

	tests := []struct {
		name            string
		updateErr       error
		target          string // 直す依頼の名前。空なら requestID をそのまま使う
		requestID       string
		revision        int64
		instruction     string
		wantInstruction string // 直した後の指示文。失敗のときは元の名前のまま
		wantErr         error
	}{
		{
			name:   "待ちの依頼は、前後の空白を除いた指示文に置き換え、版を上げて知らせる",
			target: "待ち", revision: 1, instruction: "  直した指示文\n", wantInstruction: "直した指示文",
		},
		{
			name:   "4000文字まで直せる",
			target: "待ち", revision: 1, instruction: strings.Repeat("あ", 4000),
			wantInstruction: strings.Repeat("あ", 4000),
		},
		{
			name:   "作成中の依頼は、今の状態 running の StateConflictError",
			target: "作成中", revision: 1, instruction: "直した指示文",
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name:   "失敗の依頼は、今の状態 failed の StateConflictError",
			target: "失敗", revision: 1, instruction: "直した指示文",
			wantErr: &StateConflictError{CurrentState: "failed"},
		},
		{
			name:   "状態の検査は版の検査より先（設計書の検査順）",
			target: "作成中", revision: 9, instruction: "直した指示文",
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name:   "画面の版が古ければ ErrRevisionConflict",
			target: "待ち", revision: 0, instruction: "直した指示文",
			wantErr: ErrRevisionConflict,
		},
		{
			name:      "無い依頼なら ErrNotFound",
			requestID: request.NewID().String(), revision: 1, instruction: "直した指示文",
			wantErr: request.ErrNotFound,
		},
		{
			name:   "空白だけの指示文は ErrInvalidInstruction",
			target: "待ち", revision: 1, instruction: " \n ",
			wantErr: request.ErrInvalidInstruction,
		},
		{
			name:   "4001文字の指示文は ErrInvalidInstruction",
			target: "待ち", revision: 1, instruction: strings.Repeat("あ", 4001),
			wantErr: request.ErrInvalidInstruction,
		},
		{
			name:   "指示文の検査は依頼の有無より先（作成中でも先に返す）",
			target: "作成中", revision: 1, instruction: "",
			wantErr: request.ErrInvalidInstruction,
		},
		{
			name:      "ID が UUID の形でなければ ErrInvalidRequestID",
			requestID: "x", revision: 1, instruction: "直した指示文",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:      "ID と指示文の両方が正しくなければ、ID の誤りを先に返す",
			requestID: "x", revision: 1, instruction: "",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:   "書けなければエラーを包んで返し、知らせない",
			target: "待ち", revision: 1, instruction: "直した指示文", updateErr: errFake,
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

			got, err := uc.Update(t.Context(), UpdateRequestInput{
				RequestID: requestID, ExpectedRevision: tt.revision, Instruction: tt.instruction,
			})
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkNothingReordered(t, requests, notifier)

				if len(requests.savedInstructions) != 0 {
					t.Errorf("書いた指示文 = %v, want 無し", requests.savedInstructions)
				}

				return
			}

			target := byName[tt.target]
			checkInstructionUpdated(t, requests, target, got, tt.wantInstruction)
			checkNotified(t, notifier, []string{"queue_changed:" + target.ID().String()})
		})
	}
}

// checkInstructionUpdated は、直した依頼の答えと、記録に UpdateInstruction で指示文を書いた（並びは書いていない）ことを確かめる。
func checkInstructionUpdated(
	t *testing.T,
	requests *fakeRequestRepository,
	target *request.Request,
	got *UpdateRequestOutput,
	wantInstruction string,
) {
	t.Helper()

	if want := (UpdateRequestOutput{Revision: 2, QueuePosition: target.QueuePosition()}); *got != want {
		t.Errorf("Update() = %+v, want %+v", *got, want)
	}

	want := map[request.ID]string{target.ID(): wantInstruction}
	if !maps.Equal(requests.savedInstructions, want) || len(requests.updated) != 0 || requests.updatedOutsideTx != 0 {
		t.Errorf("書いた指示文 = %v, 書いた並び = %v（トランザクションの外で %d 回）, want %v だけをトランザクションの中で",
			requests.savedInstructions, requests.updated, requests.updatedOutsideTx, want)
	}
}
