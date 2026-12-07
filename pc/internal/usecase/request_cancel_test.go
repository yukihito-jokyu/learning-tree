package usecase

import (
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestRequestUsecase_Cancel(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		state     request.State
		stateErr  error
		deleteErr error
		requestID string // 空なら用意した依頼の ID を使う
		wantState request.State
		// wantSaved は、記録に状態を書いたか。wantDeleted は、動画の行とフォルダを消したか。
		// wantStopped は、処理役に止めるよう伝えたか
		wantSaved   bool
		wantDeleted bool
		wantStopped bool
		wantErr     error
	}{
		{
			name:  "待ちはすぐ取り消し済みにし、作成中の動画の行とフォルダを消して、作成キューとマップの変化を知らせる",
			state: request.StateWaiting, wantState: request.StateCanceled, wantSaved: true, wantDeleted: true,
		},
		{
			name:  "失敗はすぐ取り消し済みにし、作成中の動画の行とフォルダを消す",
			state: request.StateFailed, wantState: request.StateCanceled, wantSaved: true, wantDeleted: true,
		},
		{
			name:  "作成中は取り消し中にして処理役に止めるよう伝え、動画はまだ消さない",
			state: request.StateRunning, wantState: request.StateCanceling, wantSaved: true, wantStopped: true,
		},
		{
			name:  "取り消し中への送り直しは、記録を変えず、知らせも止める指示も送らずに取り消し中を返す",
			state: request.StateCanceling, wantState: request.StateCanceling,
		},
		{
			name: "完了は取り消せず、今の状態 done の StateConflictError", state: request.StateDone,
			wantErr: &StateConflictError{CurrentState: "done"},
		},
		{
			name: "取り消し済みは取り消せず、今の状態 canceled の StateConflictError", state: request.StateCanceled,
			wantErr: &StateConflictError{CurrentState: "canceled"},
		},
		{
			name: "無い依頼なら ErrNotFound", state: request.StateWaiting, requestID: request.NewID().String(),
			wantErr: request.ErrNotFound,
		},
		{
			name: "ID が UUID の形でなければ ErrInvalidRequestID", state: request.StateWaiting, requestID: "x",
			wantErr: request.ErrInvalidRequestID,
		},
		{
			name:  "読んだ後に処理役が先に状態を変えていたら ErrRevisionConflict にし、知らせない",
			state: request.StateRunning, stateErr: ErrRevisionConflict, wantErr: ErrRevisionConflict,
		},
		{
			name:  "動画の行を消せなければエラーを包んで返し、フォルダを消さず知らせない",
			state: request.StateWaiting, deleteErr: errFake, wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newCancelFixture(tt.state, tt.stateErr, tt.deleteErr)
			f.uc.now = func() time.Time { return now }

			requestID := tt.requestID
			if requestID == "" {
				requestID = f.request.ID().String()
			}

			got, err := f.uc.Cancel(t.Context(), CancelRequestInput{RequestID: requestID})
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Cancel() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				f.checkUntouched(t)

				return
			}

			if want := (CancelRequestOutput{State: string(tt.wantState)}); *got != want {
				t.Errorf("Cancel() = %+v, want %+v", *got, want)
			}

			checkCancelSaved(t, f.requests, f.request.ID(), tt.wantSaved, tt.wantState)
			checkCancelDeleted(t, f.videos, f.folders, f.video.ID(), tt.wantDeleted)
			f.checkSignals(t, tt.wantSaved, tt.wantDeleted, tt.wantStopped)
		})
	}
}

// 書き出しの依頼を取り消しても、書き出す完了の動画の行とフォルダは消さない（遷移「canceling → canceled（実行が止まった）」の
// 種類ごとの後始末。ready の動画の行とフォルダは消さない）
func TestRequestUsecase_Cancel_export(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		state     request.State
		wantState request.State
	}{
		{name: "待ちの書き出しは取り消し済みにし、完了の動画は残す", state: request.StateWaiting, wantState: request.StateCanceled},
		{name: "失敗した書き出しは取り消し済みにし、完了の動画は残す", state: request.StateFailed, wantState: request.StateCanceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newCancelFixture(tt.state, nil, nil)
			f.video = video.Reconstruct(video.Record{
				ID: f.video.ID(), ProjectID: f.project.ID(), Title: "行列", FolderName: "videos/v1",
				State: video.StateReady, DurationMs: 1000,
			})
			f.videos.videos = []*video.Video{f.video}
			f.request = request.Reconstruct(request.Record{
				ID: f.request.ID(), ProjectID: f.project.ID(), VideoID: f.video.ID(), Kind: request.KindExport,
				Origin: request.OriginPC, Formats: []request.Format{request.FormatMP4},
				State: tt.state, QueuePosition: 1, Revision: 2,
			})
			f.requests.requests = []*request.Request{f.request}

			got, err := f.uc.Cancel(t.Context(), CancelRequestInput{RequestID: f.request.ID().String()})
			if err != nil {
				t.Fatalf("Cancel() error = %v", err)
			}

			if got.State != string(tt.wantState) {
				t.Errorf("Cancel() = %+v, want %s", *got, tt.wantState)
			}

			checkCancelSaved(t, f.requests, f.request.ID(), true, tt.wantState)
			checkCancelDeleted(t, f.videos, f.folders, f.video.ID(), false)

			if len(f.videos.videos) != 1 {
				t.Errorf("動画 = %d 本, want 完了の動画を残す", len(f.videos.videos))
			}
		})
	}
}

// cancelFixture は、取り消す依頼と、RequestUsecase が読み書きする fake。
type cancelFixture struct {
	uc       *RequestUsecase
	project  *project.Project
	video    *video.Video
	request  *request.Request
	requests *fakeRequestRepository
	videos   *fakeVideoRepository
	folders  *fakeFolderClient
	canceler *fakeQueueCanceler
	notifier *fakeNotifier
}

// newCancelFixture は、作成中の動画と、それを作る state の依頼を持つ記録で RequestUsecase を作る。
func newCancelFixture(state request.State, stateErr, deleteErr error) *cancelFixture {
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "線形代数", FolderPath: "/work/p1"})
	v := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "行列", FolderName: "videos/v1", State: video.StateMaking,
	})
	r := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: p.ID(), VideoID: v.ID(), Kind: request.KindRootCreate,
		Origin: request.OriginPC, Agent: request.AgentClaudeCode, Instruction: "行列を3分で",
		State: state, QueuePosition: 1, Revision: 2,
	})

	f := &cancelFixture{
		project:  p,
		video:    v,
		request:  r,
		requests: &fakeRequestRepository{requests: []*request.Request{r}, stateErr: stateErr},
		videos:   &fakeVideoRepository{videos: []*video.Video{v}, deleteErr: deleteErr},
		folders:  &fakeFolderClient{},
		canceler: &fakeQueueCanceler{},
		notifier: &fakeNotifier{},
	}
	f.uc = NewRequestUsecase(
		RequestRecords{
			Requests: f.requests,
			Videos:   f.videos,
			Projects: &fakeProjectRepository{projects: []*project.Project{p}},
		},
		recordingTxManager{},
		f.notifier,
		RequestClients{Canceler: f.canceler, Folders: f.folders},
	)

	return f
}

// checkUntouched は、失敗したときに、知らせず、フォルダを消さず、処理役に止めるよう伝えていないことを確かめる。
func (f *cancelFixture) checkUntouched(t *testing.T) {
	t.Helper()

	if len(f.notifier.calls) != 0 || len(f.folders.removedAll) != 0 || len(f.canceler.canceled) != 0 {
		t.Errorf("知らせ = %v・消したフォルダ = %v・止めた依頼 = %v, want どれも無し",
			f.notifier.calls, f.folders.removedAll, f.canceler.canceled)
	}
}

// checkSignals は、確定の後の知らせと、処理役に止めるよう伝えたかを確かめる。
func (f *cancelFixture) checkSignals(t *testing.T, saved, deleted, stopped bool) {
	t.Helper()

	var wantCalls []string
	if saved {
		wantCalls = append(wantCalls, "queue_changed:"+f.request.ID().String())
	}

	if deleted {
		wantCalls = append(wantCalls, "map_changed:"+f.project.ID().String())
	}

	checkNotified(t, f.notifier, wantCalls)

	var wantStopped []request.ID
	if stopped {
		wantStopped = []request.ID{f.request.ID()}
	}

	if !slices.Equal(f.canceler.canceled, wantStopped) {
		t.Errorf("止めるよう伝えた依頼 = %v, want %v", f.canceler.canceled, wantStopped)
	}
}

// checkCancelSaved は、トランザクションの中で、版を1つ上げた状態を書いたか（書かなかったか）を確かめる。
func checkCancelSaved(
	t *testing.T,
	requests *fakeRequestRepository,
	id request.ID,
	wantSaved bool,
	wantState request.State,
) {
	t.Helper()

	saved, ok := requests.savedStates[id]
	if !wantSaved {
		if ok {
			t.Errorf("書いた状態 = %+v, want 書かない", saved)
		}

		return
	}

	if saved.state != wantState || saved.revision != 3 || !saved.inTx {
		t.Errorf("書いた状態 = %+v, want %s 版 3 をトランザクションの中で", saved, wantState)
	}
}

// checkCancelDeleted は、作成中の動画の行と作りかけのフォルダを消したか（消さなかったか）を確かめる。
func checkCancelDeleted(t *testing.T, videos *fakeVideoRepository, folders *fakeFolderClient, id video.ID, want bool) {
	t.Helper()

	var wantDeleted []video.ID

	var wantRemoved []string

	if want {
		wantDeleted, wantRemoved = []video.ID{id}, []string{"/work/p1/videos/v1"}
	}

	if !slices.Equal(videos.deleted, wantDeleted) || !slices.Equal(folders.removedAll, wantRemoved) {
		t.Errorf("消した動画 = %v・フォルダ = %v, want %v・%v", videos.deleted, folders.removedAll, wantDeleted, wantRemoved)
	}
}
