package usecase

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestRequestUsecase_Retry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		state     request.State
		kind      request.Kind // 空なら元の動画の作成
		video     video.State  // 対象の動画の状態。空なら作成中。noVideo なら行を置かない
		noVideoID bool         // 依頼の video_id を NULL（空）にする。掃除で動画の行を消した後の形（ON DELETE SET NULL）
		repoErr   error        // 設定すると記録の読み書きがすべてこのエラーを返す
		stateErr  error
		requestID string // 空なら用意した依頼の ID を使う
		wantErr   error
	}{
		{
			name:  "失敗は待ちに戻し、並びを今の最大 + 1 にして、作成キューの変化を知らせ、処理役を起こす",
			state: request.StateFailed,
		},
		{
			name: "待ちへの送り直しは二重に並ばず、今の状態 waiting の StateConflictError", state: request.StateWaiting,
			wantErr: &StateConflictError{CurrentState: "waiting"},
		},
		{
			name: "作成中は試せず、今の状態 running の StateConflictError", state: request.StateRunning,
			wantErr: &StateConflictError{CurrentState: "running"},
		},
		{
			name: "取り消し中は試せず、今の状態 canceling の StateConflictError", state: request.StateCanceling,
			wantErr: &StateConflictError{CurrentState: "canceling"},
		},
		{
			name: "完了は試せず、今の状態 done の StateConflictError", state: request.StateDone,
			wantErr: &StateConflictError{CurrentState: "done"},
		},
		{
			name: "取り消し済みは試せず、今の状態 canceled の StateConflictError", state: request.StateCanceled,
			wantErr: &StateConflictError{CurrentState: "canceled"},
		},
		{
			name: "無い依頼なら ErrNotFound", state: request.StateFailed, requestID: request.NewID().String(),
			wantErr: request.ErrNotFound,
		},
		{
			name: "ID が UUID の形でなければ ErrInvalidRequestID", state: request.StateFailed, requestID: "x",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:  "読んだ後に取り消しが先に状態を変えていたら ErrRevisionConflict にし、知らせず起こさない",
			state: request.StateFailed, stateErr: ErrRevisionConflict, wantErr: ErrRevisionConflict,
		},
		{
			name:  "元の動画の作成の対象の動画が削除済みなら ErrParentDeleted にし、失敗のまま残して知らせず起こさない",
			state: request.StateFailed, video: video.StateDeleted, wantErr: ErrParentDeleted,
		},
		{
			name:  "元の動画の作成の対象の動画の行が無ければ ErrParentDeleted",
			state: request.StateFailed, video: noVideo, wantErr: ErrParentDeleted,
		},
		{
			name:  "書き出しの依頼の video_id が NULL なら（30日後の掃除で動画の行を消した後）ErrParentDeleted",
			state: request.StateFailed, kind: request.KindExport, video: noVideo, noVideoID: true,
			wantErr: ErrParentDeleted,
		},
		{
			name:  "YouTube の設定を変える依頼は対象の動画を確かめず、video_id が NULL でも待ちに戻す",
			state: request.StateFailed, kind: "youtube_update", video: noVideo, noVideoID: true,
		},
		{
			name:  "書き出しの対象の動画が残っていれば待ちに戻す",
			state: request.StateFailed, kind: request.KindExport, video: video.StateReady,
		},
		{
			name:  "書き出しの対象の動画が削除済みなら ErrParentDeleted",
			state: request.StateFailed, kind: request.KindExport, video: video.StateDeleted, wantErr: ErrParentDeleted,
		},
		{
			name:  "記録を読めなければエラーを包んで返す",
			state: request.StateFailed, repoErr: errFake, wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "線形代数", FolderPath: "/work/p1"})
			videoID, videos := retryVideos(p.ID(), tt.video)

			kind := tt.kind
			if kind == "" {
				kind = request.KindRootCreate
			}

			if tt.noVideoID {
				videoID = ""
			}

			r := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: p.ID(), VideoID: videoID, Kind: kind, Origin: request.OriginPC,
				Agent: request.AgentClaudeCode, State: tt.state, ErrorSummary: "声を作れなかった",
				QueuePosition: 1, Revision: 2,
			})
			requests := &fakeRequestRepository{
				requests: []*request.Request{r}, maxPosition: 4, err: tt.repoErr, stateErr: tt.stateErr,
			}
			notifier := &fakeNotifier{}
			waker := &fakeQueueWaker{}
			uc := NewRequestUsecase(
				RequestRecords{Requests: requests, Videos: &fakeVideoRepository{videos: videos}},
				recordingTxManager{}, notifier, RequestClients{Waker: waker},
			)

			requestID := tt.requestID
			if requestID == "" {
				requestID = r.ID().String()
			}

			got, err := uc.Retry(t.Context(), RetryRequestInput{RequestID: requestID})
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

// noVideo は、対象の動画の行を置かないことを表す、テストだけの状態。
const noVideo video.State = "none"

// retryVideos は、依頼の対象の動画の ID と、記録に置く動画の行を返す。state が空なら作成中の行を、noVideo なら行を置かない。
func retryVideos(projectID project.ID, state video.State) (video.ID, []*video.Video) {
	id := video.NewID()
	if state == noVideo {
		return id, nil
	}

	if state == "" {
		state = video.StateMaking
	}

	return id, []*video.Video{video.Reconstruct(video.Record{
		ID: id, ProjectID: projectID, Title: "固有値", FolderName: "videos/v", State: state,
	})}
}

// retryResult は、Retry の答えと、断ったか、記録に書いた状態。
type retryResult struct {
	got    *RetryRequestOutput
	failed bool
	saved  savedState
}

// checkRetried は、断ったときは状態を書かず（失敗のまま）知らせず起こさず、試せたときは並びを最後にした待ちをトランザクションの中で書き、
// 作成キューとマップの変化を知らせて処理役を1回起こしたことを確かめる。
func checkRetried(t *testing.T, res retryResult, notifier *fakeNotifier, waker *fakeQueueWaker, r *request.Request) {
	t.Helper()

	if res.failed {
		if res.saved != (savedState{}) {
			t.Errorf("書いた状態 = %+v, want 書かない", res.saved)
		}

		if len(notifier.calls) != 0 || waker.count() != 0 {
			t.Errorf("知らせ = %v・起こした回数 = %d, want どちらも無し", notifier.calls, waker.count())
		}

		return
	}

	if res.got.QueuePosition != 5 {
		t.Errorf("Retry() の待ちの並び = %d, want 5", res.got.QueuePosition)
	}

	if s := res.saved; s.state != request.StateWaiting || s.revision != 3 || s.position != 5 || !s.inTx {
		t.Errorf("書いた状態 = %+v, want waiting 版 3 並び 5 をトランザクションの中で", s)
	}

	checkNotified(t, notifier, []string{"queue_changed:" + r.ID().String(), "map_changed:" + r.ProjectID().String()})

	if waker.count() != 1 {
		t.Errorf("処理役を起こした回数 = %d, want 1", waker.count())
	}
}
