package usecase

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// スマホからのもう一度試す（DeviceID がある）は、その依頼の作成の AI とつながっていなければ AGENT_OFFLINE で断り、記録を変えない
// （設計書の「スマホの操作を取り次ぐ」の許可状態と検査順）。AI を使わない依頼と、PC の画面からのもう一度試すは AI の接続を見ない。
func TestRequestUsecase_RetryFromPhone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		deviceID  string
		agent     request.Agent
		kind      request.Kind
		state     request.State
		connected bool
		requestID string // 空なら用意した依頼の ID を使う
		wantErr   error
	}{
		{
			name: "スマホから、依頼の AI とつながっていれば待ちに戻す", deviceID: testRetryDeviceID,
			agent: request.AgentCodex, state: request.StateFailed, connected: true,
		},
		{
			name: "スマホから、依頼の AI とつながっていなければ ErrAgentOffline", deviceID: testRetryDeviceID,
			agent: request.AgentCodex, state: request.StateFailed, wantErr: ErrAgentOffline,
		},
		{
			name:     "AI の接続は状態より先に見る（待ちの依頼でも AI がつながっていなければ ErrAgentOffline）",
			deviceID: testRetryDeviceID,
			agent:    request.AgentCodex,
			state:    request.StateWaiting,
			wantErr:  ErrAgentOffline,
		},
		{
			name: "無い依頼は AI の接続より先に ErrNotFound", deviceID: testRetryDeviceID, agent: request.AgentCodex,
			state: request.StateFailed, requestID: request.NewID().String(), wantErr: request.ErrNotFound,
		},
		{
			name: "AI を使わない依頼（書き出し）は AI の接続を見ない", deviceID: testRetryDeviceID,
			kind: request.KindExport, state: request.StateFailed,
		},
		{
			name: "PC の画面からは AI の接続を見ない", agent: request.AgentCodex, state: request.StateFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "線形代数", FolderPath: "/work/p1"})
			videoID, videos := retryVideos(p.ID(), "")

			kind := tt.kind
			if kind == "" {
				kind = request.KindRootCreate
			}

			r := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: p.ID(), VideoID: videoID, Kind: kind, Origin: request.OriginPC,
				Agent: tt.agent, State: tt.state, QueuePosition: 1, Revision: 2,
			})
			requests := &fakeRequestRepository{requests: []*request.Request{r}, maxPosition: 4}
			notifier := &fakeNotifier{}
			waker := &fakeQueueWaker{}
			agents := fakeAgentStates{agentconnection.AgentClaudeCode: true, agentconnection.AgentCodex: tt.connected}
			uc := NewRequestUsecase(
				RequestRecords{Requests: requests, Videos: &fakeVideoRepository{videos: videos}},
				recordingTxManager{}, notifier, RequestClients{Waker: waker, Agents: agents},
			)

			requestID := tt.requestID
			if requestID == "" {
				requestID = r.ID().String()
			}

			got, err := uc.Retry(t.Context(), RetryRequestInput{RequestID: requestID, DeviceID: tt.deviceID})
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Retry() error = %v, wantErr %v", err, tt.wantErr)
			}

			checkRetried(
				t,
				retryResult{got: got, failed: tt.wantErr != nil, saved: requests.savedStates[r.ID()]},
				notifier,
				waker,
				r,
			)
		})
	}
}

// testRetryDeviceID は、もう一度試すを送ってきたスマホの ID。
const testRetryDeviceID = "11111111-1111-4111-8111-111111111111"
