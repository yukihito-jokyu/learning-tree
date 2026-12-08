package usecase

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestRequestUsecase_Create_instructFix(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := reconstructProject(project.NewID(), "Go 入門", now, now)
	target := readyVideo(p.ID(), "第3回 io", 60000, now)
	making := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "作成中", FolderName: "videos/m", State: video.StateMaking,
	})
	deleted := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "消した", FolderName: "videos/d", State: video.StateDeleted,
		DurationMs: 60000,
	})
	other := readyVideo(project.NewID(), "別のプロジェクト", 60000, now)
	ptr := func(s string) *string { return &s }
	valid := func() CreateRequestInput {
		return CreateRequestInput{
			Kind: "instruct_fix", ProjectID: p.ID().String(), VideoID: target.ID().String(),
			Instruction: " 2つ目の場面の図を大きくして ",
		}
	}
	with := func(edit func(in *CreateRequestInput)) CreateRequestInput {
		in := valid()
		edit(&in)

		return in
	}
	// requestOn は、対象の動画の、状態が state の依頼（画面での手直しの反映）
	requestOn := func(state request.State) *request.Request {
		return request.Reconstruct(request.Record{
			ID: request.NewID(), ProjectID: p.ID(), VideoID: target.ID(), Kind: request.KindApplyFix,
			Origin: request.OriginPC, State: state, QueuePosition: 1,
		})
	}

	tests := []struct {
		name    string
		input   CreateRequestInput
		open    *request.Request // 対象の動画の、前からある依頼
		backup  bool             // open の写しが残っている
		wantErr error
		// wantAgent・wantModel は作った依頼の作成の AI とモデル
		wantAgent request.Agent
		wantModel string
	}{
		{
			name: "設定の既定の AI と「指定しない」モデルで、前後の空白を除いた直したいことを待ちに入れる", input: valid(),
			wantAgent: request.AgentClaudeCode,
		},
		{
			name:      "頼んだ AI とモデルにする",
			input:     with(func(in *CreateRequestInput) { in.Agent = ptr("claude_code"); in.Model = ptr("sonnet") }),
			wantAgent: request.AgentClaudeCode, wantModel: "sonnet",
		},
		{
			name: "失敗した依頼があっても頼める", input: valid(), open: requestOn(request.StateFailed),
			wantAgent: request.AgentClaudeCode,
		},
		{
			name: "完了した依頼の写しが残っていても頼める", input: valid(), open: requestOn(request.StateDone), backup: true,
			wantAgent: request.AgentClaudeCode,
		},
		{
			name:    "動画の ID の形が違えば ErrInvalidVideoID",
			input:   with(func(in *CreateRequestInput) { in.VideoID = "x"; in.Instruction = "" }),
			wantErr: video.ErrInvalidVideoID,
		},
		{
			name:    "直したいことが空白だけなら ErrInvalidInstruction",
			input:   with(func(in *CreateRequestInput) { in.Instruction = "  " }),
			wantErr: request.ErrInvalidInstruction,
		},
		{
			name:    "直したいことが4001文字なら ErrInvalidInstruction",
			input:   with(func(in *CreateRequestInput) { in.Instruction = strings.Repeat("あ", 4001) }),
			wantErr: request.ErrInvalidInstruction,
		},
		{
			name:    "AI の値が違えば ErrInvalidAgent",
			input:   with(func(in *CreateRequestInput) { in.Agent = ptr("gemini") }),
			wantErr: request.ErrInvalidAgent,
		},
		{
			name: "一覧に無いモデルは、動画が無くても ErrInvalidModel",
			input: with(
				func(in *CreateRequestInput) { in.Model = ptr("haiku"); in.VideoID = video.NewID().String() },
			),
			wantErr: request.ErrInvalidModel,
		},
		{
			name:    "動画が無ければ ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.VideoID = video.NewID().String() }),
			wantErr: video.ErrNotFound,
		},
		{
			name:    "削除済みの動画は ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.VideoID = deleted.ID().String() }),
			wantErr: video.ErrNotFound,
		},
		{
			name:    "ほかのプロジェクトの動画は ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.VideoID = other.ID().String() }),
			wantErr: video.ErrNotFound,
		},
		{
			name:    "作成中の動画は、動画の状態を付けて断る",
			input:   with(func(in *CreateRequestInput) { in.VideoID = making.ID().String() }),
			wantErr: &StateConflictError{CurrentState: "making"},
		},
		{
			name: "待ちの依頼があれば、動画の状態を付けて断る", input: valid(), open: requestOn(request.StateWaiting),
			wantErr: &StateConflictError{CurrentState: "ready"},
		},
		{
			name: "作成中の依頼があれば断る", input: valid(), open: requestOn(request.StateRunning),
			wantErr: &StateConflictError{CurrentState: "ready"},
		},
		{
			name: "取り消し中の依頼があれば断る", input: valid(), open: requestOn(request.StateCanceling),
			wantErr: &StateConflictError{CurrentState: "ready"},
		},
		{
			name: "写しで戻せなかった失敗の依頼の写しが残っていれば、写しの依頼の状態を付けて断る", input: valid(),
			open: requestOn(request.StateFailed), backup: true,
			wantErr: &StateConflictError{CurrentState: "failed"},
		},
		{
			name: "取り消した依頼の写しが残っていれば断る", input: valid(), open: requestOn(request.StateCanceled), backup: true,
			wantErr: &StateConflictError{CurrentState: "canceled"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run := newInstructFixRun(p, []*video.Video{target, making, deleted, other}, tt.open, tt.backup, now)

			got, err := run.uc.Create(t.Context(), tt.input)
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}

			if len(run.videos.videos) != 4 || run.videos.createdOutsideTx != 0 {
				t.Errorf("動画 = %d 件, want 4 件のまま（指示での手直しは動画を作らない）", len(run.videos.videos))
			}

			if tt.wantErr != nil {
				checkInstructFixRefused(t, run)

				return
			}

			checkNotified(t, run.notifier, []string{
				"queue_changed:" + got.RequestID, "map_changed:" + p.ID().String(), "wake",
			})
			checkInstructFixCreated(t, got, run.requests, instructFixWant{
				video: target.ID(), agent: tt.wantAgent, model: tt.wantModel, now: now,
			})
		})
	}
}

func TestRequestUsecase_Retry_instructFix(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		videoState  video.State // 空なら動画の行を置かない
		wantErr     error
		wantWaiting bool
	}{
		{name: "動画が残っていれば待ちに戻す", videoState: video.StateReady, wantWaiting: true},
		{name: "動画が削除済みなら ErrParentDeleted", videoState: video.StateDeleted, wantErr: ErrParentDeleted},
		{name: "動画の行が無ければ ErrParentDeleted", wantErr: ErrParentDeleted},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := reconstructProject(project.NewID(), "Go 入門", now, now)
			v := video.Reconstruct(video.Record{
				ID: video.NewID(), ProjectID: p.ID(), Title: "第3回", FolderName: "videos/v", State: tt.videoState,
				DurationMs: 60000,
			})
			r := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: p.ID(), VideoID: v.ID(), Kind: request.KindInstructFix,
				Origin: request.OriginPC, Agent: request.AgentClaudeCode, Instruction: "直す", State: request.StateFailed,
				ErrorSummary: "失敗", QueuePosition: 1, Revision: 2,
			})

			var videos []*video.Video
			if tt.videoState != "" {
				videos = append(videos, v)
			}

			requests := &fakeRequestRepository{requests: []*request.Request{r}, maxPosition: 4}
			uc := NewRequestUsecase(
				RequestRecords{Requests: requests, Videos: &fakeVideoRepository{videos: videos}},
				recordingTxManager{}, &fakeNotifier{}, RequestClients{Waker: &fakeQueueWaker{}},
			)

			_, err := uc.Retry(t.Context(), RetryRequestInput{RequestID: r.ID().String()})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Retry() error = %v, wantErr %v", err, tt.wantErr)
			}

			saved, ok := requests.savedStates[r.ID()]
			if ok != tt.wantWaiting || (ok && saved.state != request.StateWaiting) {
				t.Errorf("書いた状態 = %v（書いた %v）, want 待ちに戻す %v", saved.state, ok, tt.wantWaiting)
			}
		})
	}
}

// 取り消した指示での手直しは、完了の動画の行もフォルダも消さない（作成中の動画を作らない依頼）。
func TestRequestUsecase_Cancel_instructFixKeepsVideo(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := reconstructProject(project.NewID(), "Go 入門", now, now)
	v := readyVideo(p.ID(), "第3回", 60000, now)
	r := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: p.ID(), VideoID: v.ID(), Kind: request.KindInstructFix,
		Origin: request.OriginPC, Agent: request.AgentClaudeCode, Instruction: "直す", State: request.StateWaiting,
		QueuePosition: 1,
	})
	videos := &fakeVideoRepository{videos: []*video.Video{v}}
	folders := &fakeFolderClient{}
	uc := NewRequestUsecase(
		RequestRecords{
			Requests: &fakeRequestRepository{requests: []*request.Request{r}}, Videos: videos,
			Projects: &fakeProjectRepository{projects: []*project.Project{p}},
		},
		recordingTxManager{}, &fakeNotifier{}, RequestClients{Folders: folders, Canceler: &fakeQueueCanceler{}},
	)

	out, err := uc.Cancel(t.Context(), CancelRequestInput{RequestID: r.ID().String()})
	if err != nil {
		t.Fatal(err)
	}

	if out.State != string(request.StateCanceled) || len(videos.videos) != 1 || len(folders.removedAll) != 0 {
		t.Errorf("取り消し = %s, 動画 %d 件, 消したフォルダ %v, want 動画もフォルダも残す",
			out.State, len(videos.videos), folders.removedAll)
	}

	if want := filepath.Join(p.FolderPath(), "videos", "p1"); len(folders.removedAll) != 0 {
		t.Errorf("消したフォルダ = %v, want %s を消さない", folders.removedAll, want)
	}
}

// instructFixRun は、指示での手直しを頼むテストの usecase と記録。before は頼む前の依頼の数。
type instructFixRun struct {
	uc       *RequestUsecase
	videos   *fakeVideoRepository
	requests *fakeRequestRepository
	notifier *fakeNotifier
	before   int
}

// newInstructFixRun は、動画 videos と、対象の動画の前からある依頼 open（nil なら無し）と、その写しが残っているか backup で
// usecase を作る。Claude Code のモデルの一覧は opus と sonnet。
func newInstructFixRun(
	p *project.Project,
	videos []*video.Video,
	open *request.Request,
	backup bool,
	now time.Time,
) *instructFixRun {
	run := &instructFixRun{
		videos:   &fakeVideoRepository{videos: videos},
		requests: &fakeRequestRepository{maxPosition: 4},
		notifier: &fakeNotifier{},
	}
	files := newFakeVideoFileClient(map[string][]byte{})

	if open != nil {
		run.requests.requests = append(run.requests.requests, open)
	}

	if backup {
		files.backups[open.BackupPath(p.FolderPath())] = map[string][]byte{}
	}

	run.before = len(run.requests.requests)
	run.uc = NewRequestUsecase(RequestRecords{
		Requests: run.requests,
		Open:     run.requests,
		Videos:   run.videos,
		Projects: &fakeProjectRepository{projects: []*project.Project{p}},
		Settings: &fakeAppSettingRepository{settings: map[string]string{"default_model_claude_code": "opus"}},
	}, recordingTxManager{}, run.notifier, RequestClients{
		Waker: run.notifier,
		Models: fakeAgentModelReader{
			agentconnection.AgentClaudeCode: {"opus", "sonnet"},
			agentconnection.AgentCodex:      nil,
		},
		Files: files,
	})
	run.uc.now = func() time.Time { return now }

	return run
}

// instructFixWant は、作った指示での手直しの依頼に期待する値。
type instructFixWant struct {
	video video.ID
	agent request.Agent
	model string
	now   time.Time
}

// checkInstructFixCreated は、答えの ID と、トランザクションの中で足した依頼の値を確かめる。
func checkInstructFixCreated(
	t *testing.T,
	got *CreateRequestOutput,
	requests *fakeRequestRepository,
	want instructFixWant,
) {
	t.Helper()

	if requests.createdOutsideTx != 0 || len(requests.requests) == 0 {
		t.Fatalf("依頼 = %d 件（トランザクションの外 %d 回）", len(requests.requests), requests.createdOutsideTx)
	}

	r := requests.requests[len(requests.requests)-1]
	if got.RequestID != r.ID().String() || got.VideoID != want.video.String() {
		t.Errorf("答え = %+v, want 依頼 %s 動画 %s", got, r.ID(), want.video)
	}

	if r.Kind() != request.KindInstructFix || r.VideoID() != want.video || r.State() != request.StateWaiting ||
		r.QueuePosition() != 5 || r.Agent() != want.agent || r.Model() != want.model ||
		r.Instruction() != "2つ目の場面の図を大きくして" || r.TemplateID() != "" || !r.CreatedAt().Equal(want.now) {
		t.Errorf("依頼 = %s %s %s %d %s %q %q %q %v", r.Kind(), r.VideoID(), r.State(), r.QueuePosition(),
			r.Agent(), r.Model(), r.Instruction(), r.TemplateID(), r.CreatedAt())
	}
}

// checkInstructFixRefused は、断ったときに、依頼を足さず、知らせないことを確かめる。
func checkInstructFixRefused(t *testing.T, run *instructFixRun) {
	t.Helper()

	if len(run.requests.requests) != run.before {
		t.Errorf("断ったのに依頼を足した: %d", len(run.requests.requests))
	}

	checkNotified(t, run.notifier, nil)
}
