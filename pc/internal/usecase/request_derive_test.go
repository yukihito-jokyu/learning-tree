package usecase

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// fakeDeckCueReader は、デッキの字幕を決める。decks は読んだデッキのフォルダを順に残す。
type fakeDeckCueReader struct {
	cues  []request.Cue
	err   error
	decks []string
}

func (r *fakeDeckCueReader) Cues(_ context.Context, deck string) ([]request.Cue, error) {
	r.decks = append(r.decks, deck)

	if r.err != nil {
		return nil, r.err
	}

	return r.cues, nil
}

// deriveFixture は、派生を頼むテストの記録。
type deriveFixture struct {
	project *project.Project
	parent  *video.Video
	derive  *template.Template
	root    *template.Template
}

func TestRequestUsecase_Create_derive(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	f := newDeriveFixture(now)
	making := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: f.project.ID(), Title: "作成中", FolderName: "videos/m", State: video.StateMaking,
	})
	deleted := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: f.project.ID(), Title: "消した", FolderName: "videos/d", State: video.StateDeleted,
		DurationMs: 60000,
	})
	other := readyVideo(project.NewID(), "別のプロジェクト", 60000, now)
	cut := func(ms int64) *int64 { return &ms }
	valid := func() CreateRequestInput {
		return CreateRequestInput{
			Kind: "derive", ProjectID: f.project.ID().String(), TemplateID: f.derive.ID().String(),
			ParentVideoID: f.parent.ID().String(), CutTimeMs: cut(3100), Term: " io.Copy ",
		}
	}
	with := func(change func(in *CreateRequestInput)) CreateRequestInput {
		in := valid()
		change(&in)

		return in
	}

	tests := []struct {
		name       string
		input      CreateRequestInput
		settings   map[string]string
		cuesErr    error
		wantErr    error
		wantOrigin bool // 指示文に「どこから来たか」の場面の文を入れたか
		wantNoCues bool // 字幕を読む前に断ったか
	}{
		{name: "切り出し元と時刻と用語から、作成中の派生と待ちの依頼を作る", input: valid(), wantOrigin: true},
		{
			name: "設定で「どこから来たか」の場面を切っていれば、指示文に入れない", input: valid(),
			settings: map[string]string{"add_origin_scene": "0"},
		},
		{
			name: "用語が空なら ErrInvalidTerm", input: with(func(in *CreateRequestInput) { in.Term = " " }),
			wantErr: video.ErrInvalidTerm, wantNoCues: true,
		},
		{
			name:    "切り出し元の ID の形が違えば ErrInvalidParentVideoID",
			input:   with(func(in *CreateRequestInput) { in.ParentVideoID = "x" }),
			wantErr: video.ErrInvalidParentVideoID, wantNoCues: true,
		},
		{
			name:    "切り出し点が無ければ ErrInvalidCutTimeMs",
			input:   with(func(in *CreateRequestInput) { in.CutTimeMs = nil }),
			wantErr: video.ErrInvalidCutTimeMs, wantNoCues: true,
		},
		{
			name:    "切り出し点が負なら ErrInvalidCutTimeMs",
			input:   with(func(in *CreateRequestInput) { in.CutTimeMs = cut(-1) }),
			wantErr: video.ErrInvalidCutTimeMs, wantNoCues: true,
		},
		{
			name:    "切り出し点が切り出し元の長さ以上なら ErrInvalidCutTimeMs",
			input:   with(func(in *CreateRequestInput) { in.CutTimeMs = cut(60000) }),
			wantErr: video.ErrInvalidCutTimeMs, wantNoCues: true,
		},
		{
			name:    "テンプレートの ID の形が違えば ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = "x" }),
			wantErr: request.ErrInvalidTemplateID, wantNoCues: true,
		},
		{
			name:    "元の動画用のテンプレートなら ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = f.root.ID().String() }),
			wantErr: request.ErrInvalidTemplateID, wantNoCues: true,
		},
		// テンプレートとモデルは字幕を読む前に確かめるので、字幕を読めない切り出し元でも欄の誤りを返す
		{
			name:    "字幕を読めなくても、元の動画用のテンプレートなら ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = f.root.ID().String() }),
			cuesErr: errFake, wantErr: request.ErrInvalidTemplateID, wantNoCues: true,
		},
		{
			name:    "字幕を読めなくても、無いテンプレートなら ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = template.NewID().String() }),
			cuesErr: errFake, wantErr: request.ErrInvalidTemplateID, wantNoCues: true,
		},
		{
			name:    "字幕を読めなくても、一覧に無いモデルなら ErrInvalidModel",
			input:   with(func(in *CreateRequestInput) { in.Model = new("haiku") }),
			cuesErr: errFake, wantErr: request.ErrInvalidModel, wantNoCues: true,
		},
		{
			name:    "作成の AI が決まった値でなければ ErrInvalidAgent",
			input:   with(func(in *CreateRequestInput) { in.Agent = new("gemini") }),
			wantErr: request.ErrInvalidAgent, wantNoCues: true,
		},
		{
			name:    "切り出し元が無ければ video.ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.ParentVideoID = video.NewID().String() }),
			wantErr: video.ErrNotFound, wantNoCues: true,
		},
		{
			name:    "切り出し元が削除済みなら video.ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.ParentVideoID = deleted.ID().String() }),
			wantErr: video.ErrNotFound, wantNoCues: true,
		},
		{
			name:    "切り出し元がほかのプロジェクトの動画なら video.ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.ParentVideoID = other.ID().String() }),
			wantErr: video.ErrNotFound, wantNoCues: true,
		},
		{
			name:    "切り出し元が作成中なら、今の状態 making の StateConflictError",
			input:   with(func(in *CreateRequestInput) { in.ParentVideoID = making.ID().String() }),
			wantErr: &StateConflictError{CurrentState: "making"}, wantNoCues: true,
		},
		{name: "字幕を読めなければエラーを包んで返す", input: valid(), cuesErr: errFake, wantErr: errFake},
		// 設計書の検査順（用語 → 切り出し元 → 切り出し点 → テンプレート）
		{
			name: "切り出し元が作成中なら、切り出し点が負でも StateConflictError",
			input: with(func(in *CreateRequestInput) {
				in.ParentVideoID = making.ID().String()
				in.CutTimeMs = cut(-1)
			}),
			wantErr: &StateConflictError{CurrentState: "making"}, wantNoCues: true,
		},
		{
			name: "切り出し元が作成中なら、テンプレートの ID の形が違っても StateConflictError",
			input: with(func(in *CreateRequestInput) {
				in.ParentVideoID = making.ID().String()
				in.TemplateID = "x"
			}),
			wantErr: &StateConflictError{CurrentState: "making"}, wantNoCues: true,
		},
		{
			name: "切り出し元が無ければ、切り出し点が無くても video.ErrNotFound",
			input: with(func(in *CreateRequestInput) {
				in.ParentVideoID = video.NewID().String()
				in.CutTimeMs = nil
			}),
			wantErr: video.ErrNotFound, wantNoCues: true,
		},
		{
			name: "切り出し点が長さの外なら、テンプレートの ID の形が違っても ErrInvalidCutTimeMs",
			input: with(func(in *CreateRequestInput) {
				in.CutTimeMs = cut(60000)
				in.TemplateID = "x"
			}),
			wantErr: video.ErrInvalidCutTimeMs, wantNoCues: true,
		},
		{
			name:    "用語が空なら、切り出し元が作成中でも ErrInvalidTerm",
			input:   with(func(in *CreateRequestInput) { in.Term = ""; in.ParentVideoID = making.ID().String() }),
			wantErr: video.ErrInvalidTerm, wantNoCues: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings := map[string]string{}
			maps.Copy(settings, tt.settings)

			videos := &fakeVideoRepository{videos: []*video.Video{f.parent, making, deleted, other}}
			requests := &fakeRequestRepository{maxPosition: 4}
			notifier := &fakeNotifier{}
			cues := &fakeDeckCueReader{
				cues: []request.Cue{
					{Text: "io.Reader から読む", StartMs: 0, EndMs: 3000},
					{Text: "io.Copy で写す", StartMs: 3000, EndMs: 6000},
					{Text: "ずっと後", StartMs: 40000, EndMs: 41000},
				},
				err: tt.cuesErr,
			}
			uc := NewRequestUsecase(RequestRecords{
				Requests:  requests,
				Videos:    videos,
				Projects:  &fakeProjectRepository{projects: []*project.Project{f.project}},
				Templates: &fakeTemplateRepository{templates: []*template.Template{f.root, f.derive}},
				Settings:  &fakeAppSettingRepository{settings: settings},
			}, recordingTxManager{}, notifier, RequestClients{
				Waker: notifier,
				Models: fakeAgentModelReader{
					agentconnection.AgentClaudeCode: {"opus"},
					agentconnection.AgentCodex:      nil,
				},
				Cues: cues,
			})
			uc.now = func() time.Time { return now }

			got, err := uc.Create(t.Context(), tt.input)
			if !sameError(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}

			if (len(cues.decks) == 0) != tt.wantNoCues {
				t.Errorf("字幕を読んだデッキ = %v, want 読まない %v", cues.decks, tt.wantNoCues)
			}

			if tt.wantErr != nil {
				checkNotCreated(t, videos, requests, notifier)

				return
			}

			checkNotified(t, notifier, []string{
				"queue_changed:" + got.RequestID, "map_changed:" + f.project.ID().String(), "wake",
			})
			checkDerived(t, f, derivedResult{
				decks: cues.decks, video: videos.videos[len(videos.videos)-1], requests: requests,
			}, tt.wantOrigin)
		})
	}
}

func TestRequestUsecase_Retry_derive(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		parentState  video.State // 空なら切り出し元の行を置かない
		removeTarget bool        // 対象の派生の行を置かない
		wantErr      error
	}{
		{name: "切り出し元が残っていれば待ちに戻す", parentState: video.StateReady},
		{name: "切り出し元が削除済みなら ErrParentDeleted", parentState: video.StateDeleted, wantErr: ErrParentDeleted},
		{name: "切り出し元の行が無ければ ErrParentDeleted", wantErr: ErrParentDeleted},
		{
			name: "対象の派生の行が無ければ ErrParentDeleted", parentState: video.StateReady, removeTarget: true,
			wantErr: ErrParentDeleted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := reconstructProject(project.NewID(), "Go 入門", now, now)
			parent := video.Reconstruct(video.Record{
				ID: video.NewID(), ProjectID: p.ID(), Title: "第3回", FolderName: "videos/p", State: tt.parentState,
				DurationMs: 60000,
			})
			target := video.Reconstruct(video.Record{
				ID: video.NewID(), ProjectID: p.ID(), Cut: &video.Cut{ParentID: parent.ID(), TimeMs: 1, Term: "io"},
				Title: "io", FolderName: "videos/t", State: video.StateMaking,
			})
			r := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: p.ID(), VideoID: target.ID(), Kind: request.KindDeriveCreate,
				Origin: request.OriginPC, Agent: request.AgentClaudeCode, State: request.StateFailed,
				ErrorSummary: "失敗", QueuePosition: 1, Revision: 2,
			})

			var videos []*video.Video
			if tt.parentState != "" {
				videos = append(videos, parent)
			}

			if !tt.removeTarget {
				videos = append(videos, target)
			}

			requests := &fakeRequestRepository{requests: []*request.Request{r}, maxPosition: 4}
			notifier := &fakeNotifier{}
			waker := &fakeQueueWaker{}
			uc := NewRequestUsecase(
				RequestRecords{Requests: requests, Videos: &fakeVideoRepository{videos: videos}},
				recordingTxManager{}, notifier, RequestClients{Waker: waker},
			)

			_, err := uc.Retry(t.Context(), RetryRequestInput{RequestID: r.ID().String()})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Retry() error = %v, wantErr %v", err, tt.wantErr)
			}

			if _, saved := requests.savedStates[r.ID()]; saved != (tt.wantErr == nil) {
				t.Errorf("状態を書いた = %v, want %v", saved, tt.wantErr == nil)
			}
		})
	}
}

func newDeriveFixture(now time.Time) deriveFixture {
	p := reconstructProject(project.NewID(), "Go 入門", now, now)
	newTemplate := func(kind template.Kind) *template.Template {
		return template.Reconstruct(template.Record{
			ID: template.NewID(), Kind: kind, Name: "用語", LengthLabel: "1分",
			Body:  "{元の動画の題}の{時刻}の{用語}（{字幕}／{前後の字幕}）を{長さ}で",
			State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
		})
	}

	return deriveFixture{
		project: p,
		parent:  readyVideo(p.ID(), "第3回 io", 60000, now),
		derive:  newTemplate(template.KindDerive),
		root:    newTemplate(template.KindRoot),
	}
}

func readyVideo(projectID project.ID, title string, durationMs int64, now time.Time) *video.Video {
	return video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: projectID, Title: title, FolderName: "videos/p1", State: video.StateReady,
		DurationMs: durationMs, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})
}

// derivedResult は、派生を頼んだ後の、字幕を読んだデッキと、足した動画と、依頼の記録。
type derivedResult struct {
	decks    []string
	video    *video.Video
	requests *fakeRequestRepository
}

// checkNotCreated は、断ったときに、動画も依頼も足さず、知らせないことを確かめる。
func checkNotCreated(
	t *testing.T,
	videos *fakeVideoRepository,
	requests *fakeRequestRepository,
	notifier *fakeNotifier,
) {
	t.Helper()

	if len(requests.requests) != 0 || len(videos.videos) != 4 {
		t.Errorf("失敗したのに足した: 依頼 %d 動画 %d", len(requests.requests), len(videos.videos))
	}

	checkNotified(t, notifier, nil)
}

// checkDerived は、切り出し元のデッキの字幕を読み、作成中の派生と、指示文を埋めた待ちの依頼を足したことを確かめる。
func checkDerived(t *testing.T, f deriveFixture, res derivedResult, wantOrigin bool) {
	t.Helper()

	decks, v, requests := res.decks, res.video, res.requests

	if want := "/r/" + f.project.ID().String() + "/videos/p1"; len(decks) != 1 || decks[0] != want {
		t.Errorf("字幕を読んだデッキ = %v, want [%s]", decks, want)
	}

	cut, ok := v.Cut()
	if want := (video.Cut{ParentID: f.parent.ID(), TimeMs: 3100, Term: "io.Copy"}); !ok || cut != want ||
		v.Title() != "io.Copy" || v.State() != video.StateMaking {
		t.Errorf("足した動画 = cut %+v 題 %q %q, want cut %+v 題 io.Copy making", cut, v.Title(), v.State(), want)
	}

	if len(requests.requests) != 1 || requests.createdOutsideTx != 0 {
		t.Fatalf("足した依頼 = %d（トランザクションの外 %d）, want 中で 1", len(requests.requests), requests.createdOutsideTx)
	}

	r := requests.requests[0]
	if r.Kind() != request.KindDeriveCreate || r.VideoID() != v.ID() || r.QueuePosition() != 5 ||
		r.Agent() != request.AgentClaudeCode || r.State() != request.StateWaiting {
		t.Errorf("足した依頼 = %s %s 並び %d %s %s", r.Kind(), r.VideoID(), r.QueuePosition(), r.Agent(), r.State())
	}

	wantText := "第3回 ioの00:03のio.Copy（io.Copy で写す／io.Reader から読む\nio.Copy で写す）を1分で"
	if !strings.HasPrefix(r.Instruction(), wantText) {
		t.Errorf("指示文 = %q, want %q で始まる", r.Instruction(), wantText)
	}

	if got := strings.Contains(r.Instruction(), "どこから来たか"); got != wantOrigin {
		t.Errorf("指示文に「どこから来たか」の場面の文 = %v, want %v", got, wantOrigin)
	}
}
