package usecase

import (
	"maps"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestRequestUsecase_SwitchAgent(t *testing.T) {
	t.Parallel()

	queue := []reorderFixture{
		{name: "作成中", state: request.StateRunning, position: 1},
		{name: "待ち", state: request.StateWaiting, position: 2},
		{name: "失敗", state: request.StateFailed, position: 3},
	}

	tests := []struct {
		name      string
		updateErr error
		settings  map[string]string // 設定の記録。nil なら Codex の既定のモデルだけを保存している
		listErr   error             // 設定を読むと返すエラー
		target    string            // 変える依頼の名前。「AIの要らない待ち」は作成の AI が要らない種類の待ちの依頼。空なら requestID をそのまま使う
		requestID string
		revision  int64
		agent     string
		wantAgent request.Agent
		wantModel string
		wantErr   error
	}{
		{
			name:   "待ちの依頼は、Codex に変え、モデルを Codex の既定にし、版を上げて知らせる",
			target: "待ち", revision: 1, agent: "codex", wantAgent: request.AgentCodex, wantModel: "gpt-6.2-sol",
		},
		{
			name:   "今と同じ AI でも、版を上げて書き、既定を保存していなければモデルは指定しない（空）にする",
			target: "待ち", revision: 1, agent: "claude_code", wantAgent: request.AgentClaudeCode,
		},
		{
			name:     "既定のモデルが空の文字列なら、指定しない（空）にする",
			settings: map[string]string{"default_model_codex": ""},
			target:   "待ち", revision: 1, agent: "codex", wantAgent: request.AgentCodex,
		},
		{
			name:   "設定を読めなければエラーを包んで返し、書かない",
			target: "待ち", revision: 1, agent: "codex", listErr: errFake,
			wantErr: errFake,
		},
		{
			name:   "作成中の依頼は、今の状態 running の StateConflictError",
			target: "作成中", revision: 1, agent: "codex",
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name:   "失敗の依頼は、今の状態 failed の StateConflictError",
			target: "失敗", revision: 1, agent: "codex",
			wantErr: &StateConflictError{CurrentState: "failed"},
		},
		{
			name:   "状態の検査は版の検査より先（設計書の検査順）",
			target: "作成中", revision: 9, agent: "codex",
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name:   "画面の版が古ければ ErrRevisionConflict",
			target: "待ち", revision: 0, agent: "codex",
			wantErr: ErrRevisionConflict,
		},
		{
			name:   "作成の AI が要らない種類は ErrInvalidAgent（設計書の「ほかの種類はINVALID_INPUT」）",
			target: "AIの要らない待ち", revision: 1, agent: "codex",
			wantErr: request.ErrInvalidAgent,
		},
		{
			name:      "無い依頼なら ErrNotFound",
			requestID: request.NewID().String(), revision: 1, agent: "codex",
			wantErr: request.ErrNotFound,
		},
		{
			name:   "claude_code か codex でなければ ErrInvalidAgent",
			target: "待ち", revision: 1, agent: "gemini",
			wantErr: request.ErrInvalidAgent,
		},
		{
			name:   "AI の検査は依頼の有無と状態より先（作成中でも先に返す）",
			target: "作成中", revision: 1, agent: "",
			wantErr: request.ErrInvalidAgent,
		},
		{
			name:      "ID が UUID の形でなければ ErrInvalidRequestID",
			requestID: "x", revision: 1, agent: "codex",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:      "ID と AI の両方が正しくなければ、ID の誤りを先に返す",
			requestID: "x", revision: 1, agent: "",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:   "書けなければエラーを包んで返し、知らせない",
			target: "待ち", revision: 1, agent: "codex", updateErr: errFake,
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			byName, requests := buildSwitchQueue(queue, tt.updateErr)

			requestID := tt.requestID
			if tt.target != "" {
				requestID = byName[tt.target].ID().String()
			}

			notifier := &fakeNotifier{}
			uc := NewRequestUsecase(
				RequestRecords{
					Requests: requests,
					Settings: &fakeAppSettingRepository{settings: savedOrCodexModel(tt.settings), err: tt.listErr},
				},
				recordingTxManager{},
				notifier,
				RequestClients{Waker: &fakeQueueWaker{}, Progress: &fakeQueueWaker{}},
			)

			got, err := uc.SwitchAgent(t.Context(), SwitchAgentRequestInput{
				RequestID: requestID, ExpectedRevision: tt.revision, Agent: tt.agent,
			})
			if !sameError(err, tt.wantErr) {
				t.Fatalf("SwitchAgent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkNothingReordered(t, requests, notifier)

				if len(requests.savedAgents) != 0 {
					t.Errorf("書いた作成の AI = %v, want 無し", requests.savedAgents)
				}

				return
			}

			target := byName[tt.target]
			checkAgentSwitched(t, requests, target, got, tt.wantAgent)

			checkModelSaved(t, requests, target, tt.wantModel)

			checkNotified(t, notifier, []string{"queue_changed:" + target.ID().String()})
		})
	}
}

// buildSwitchQueue は、queue の並びに、作成の AI が要らない種類の待ちの依頼（「AIの要らない待ち」）を足す。
func buildSwitchQueue(queue []reorderFixture, updateErr error) (map[string]*request.Request, *fakeRequestRepository) {
	byName, requests := buildReorderQueue(queue, updateErr)
	noAgent := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: project.NewID(), Kind: request.Kind("export"),
		Origin: request.OriginPC, State: request.StateWaiting, QueuePosition: 4, Revision: 1,
		CreatedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
	byName["AIの要らない待ち"] = noAgent
	requests.requests = append(requests.requests, noAgent)

	return byName, requests
}

// savedOrCodexModel は、settings が nil なら Codex の既定のモデルだけを保存した設定を返す。
func savedOrCodexModel(settings map[string]string) map[string]string {
	if settings == nil {
		return map[string]string{"default_model_codex": "gpt-6.2-sol"}
	}

	return settings
}

// checkModelSaved は、UpdateAgent で target のモデルを want にしたことを確かめる。
func checkModelSaved(t *testing.T, requests *fakeRequestRepository, target *request.Request, want string) {
	t.Helper()

	if w := map[request.ID]string{target.ID(): want}; !maps.Equal(requests.savedModels, w) {
		t.Errorf("書いたモデル = %v, want %v", requests.savedModels, w)
	}
}

// checkAgentSwitched は、変えた依頼の答えと、記録に UpdateAgent で作成の AI だけを書いたことを確かめる。
func checkAgentSwitched(
	t *testing.T,
	requests *fakeRequestRepository,
	target *request.Request,
	got *SwitchAgentRequestOutput,
	wantAgent request.Agent,
) {
	t.Helper()

	if want := (SwitchAgentRequestOutput{Revision: 2, QueuePosition: target.QueuePosition()}); *got != want {
		t.Errorf("SwitchAgent() = %+v, want %+v", *got, want)
	}

	want := map[request.ID]request.Agent{target.ID(): wantAgent}
	if !maps.Equal(requests.savedAgents, want) || len(requests.updated) != 0 || len(requests.savedInstructions) != 0 ||
		requests.updatedOutsideTx != 0 {
		t.Errorf("書いた作成の AI = %v, 並び = %v, 指示文 = %v（トランザクションの外で %d 回）, want %v だけをトランザクションの中で",
			requests.savedAgents, requests.updated, requests.savedInstructions, requests.updatedOutsideTx, want)
	}
}
