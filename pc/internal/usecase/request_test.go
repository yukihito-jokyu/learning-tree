package usecase

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestRequestUsecase_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := reconstructProject(project.NewID(), "線形代数", now, now)
	newTemplate := func(kind template.Kind, state template.State) *template.Template {
		return template.Reconstruct(template.Record{
			ID: template.NewID(), Kind: kind, Name: "回", LengthLabel: "3分",
			Body:  "{プロジェクト名}の{動画の題}（前：{前の回の題}）。{解説する内容}を{長さ}で{声}",
			State: state, Revision: 1, CreatedAt: now, UpdatedAt: now,
		})
	}
	root := newTemplate(template.KindRoot, template.StateSaved)
	derive := newTemplate(template.KindDerive, template.StateSaved)
	draft := newTemplate(template.KindRoot, template.StateDraft)
	ptr := func(s string) *string { return &s }
	valid := func() CreateRequestInput {
		return CreateRequestInput{
			Kind: "root", ProjectID: p.ID().String(), TemplateID: root.ID().String(),
			Title: " 行列の固有値 ", Description: "2行2列の例",
		}
	}
	with := func(f func(*CreateRequestInput)) CreateRequestInput {
		in := valid()
		f(&in)

		return in
	}

	tests := []struct {
		name            string
		defaultAgent    string
		defaultModels   map[string]string // 既定のモデルの設定（名前と値）
		videosErr       error
		requestsErr     error
		templatesErr    error
		settingsErr     error
		commitErr       error
		input           CreateRequestInput
		wantAgent       request.Agent
		wantModel       string
		wantInstruction string
		wantErr         error
	}{
		{
			name:            "作成中の動画と、指示文を写した待ちの依頼を、最大+1 の並びで作る",
			defaultAgent:    "codex",
			input:           valid(),
			wantAgent:       request.AgentCodex,
			wantInstruction: "線形代数の行列の固有値（前：行列の積）。2行2列の例を3分でvoicevox:3",
		},
		{
			name:            "AI を頼めば設定の既定より優先する",
			defaultAgent:    "codex",
			input:           with(func(in *CreateRequestInput) { in.Agent = ptr("claude_code") }),
			wantAgent:       request.AgentClaudeCode,
			wantInstruction: "線形代数の行列の固有値（前：行列の積）。2行2列の例を3分でvoicevox:3",
		},
		{
			name:            "既定の AI を保存していなければ Claude Code にする",
			input:           valid(),
			wantAgent:       request.AgentClaudeCode,
			wantInstruction: "線形代数の行列の固有値（前：行列の積）。2行2列の例を3分でvoicevox:3",
		},
		{
			name:            "モデルを送らなければ、設定の既定があっても指定しない（空）にする",
			defaultModels:   map[string]string{"default_model_claude_code": "haiku"},
			input:           valid(),
			wantAgent:       request.AgentClaudeCode,
			wantInstruction: "線形代数の行列の固有値（前：行列の積）。2行2列の例を3分でvoicevox:3",
		},
		{
			name:            "そのAIの今の一覧にあるモデルを持つ",
			input:           with(func(in *CreateRequestInput) { in.Model = ptr("haiku") }),
			wantAgent:       request.AgentClaudeCode,
			wantModel:       "haiku",
			wantInstruction: "線形代数の行列の固有値（前：行列の積）。2行2列の例を3分でvoicevox:3",
		},
		{
			name:    "そのAIの今の一覧に無いモデルは ErrInvalidModel で、足さない",
			input:   with(func(in *CreateRequestInput) { in.Model = ptr("sonnet") }),
			wantErr: request.ErrInvalidModel,
		},
		{
			name:    "空の文字列のモデルは ErrInvalidModel",
			input:   with(func(in *CreateRequestInput) { in.Model = ptr("") }),
			wantErr: request.ErrInvalidModel,
		},
		{
			name: "ほかの AI の一覧にあるモデルは ErrInvalidModel",
			input: with(func(in *CreateRequestInput) {
				in.Agent, in.Model = ptr("codex"), ptr("haiku")
			}),
			wantErr: request.ErrInvalidModel,
		},
		{
			name:          "そのAIの一覧が空なら、設定の既定のモデルは受ける",
			defaultModels: map[string]string{"default_model_codex": "gpt-6.2-sol"},
			input: with(func(in *CreateRequestInput) {
				in.Agent, in.Model = ptr("codex"), ptr("gpt-6.2-sol")
			}),
			wantAgent:       request.AgentCodex,
			wantModel:       "gpt-6.2-sol",
			wantInstruction: "線形代数の行列の固有値（前：行列の積）。2行2列の例を3分でvoicevox:3",
		},
		{
			name:          "そのAIの一覧が空なら、設定の既定でないモデルは ErrInvalidModel",
			defaultModels: map[string]string{"default_model_codex": "gpt-6.2-sol"},
			input: with(func(in *CreateRequestInput) {
				in.Agent, in.Model = ptr("codex"), ptr("gpt-6.2-astra")
			}),
			wantErr: request.ErrInvalidModel,
		},
		{
			name:    "kind が root・derive・instruct_fix のどれでもなければ ErrInvalidKind",
			input:   with(func(in *CreateRequestInput) { in.Kind = "apply_fix" }),
			wantErr: request.ErrInvalidKind,
		},
		{
			name:    "プロジェクトの ID が UUID の形でなければ ErrInvalidProjectID",
			input:   with(func(in *CreateRequestInput) { in.ProjectID = "x" }),
			wantErr: project.ErrInvalidProjectID,
		},
		{
			name:    "テンプレートの ID が無ければ ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = "" }),
			wantErr: request.ErrInvalidTemplateID,
		},
		{
			name:    "題が空白だけなら ErrInvalidTitle",
			input:   with(func(in *CreateRequestInput) { in.Title = "　 " }),
			wantErr: video.ErrInvalidTitle,
		},
		{
			name:    "題が101文字なら ErrInvalidTitle",
			input:   with(func(in *CreateRequestInput) { in.Title = strings.Repeat("あ", 101) }),
			wantErr: video.ErrInvalidTitle,
		},
		{
			name:    "解説する内容が4001文字なら ErrInvalidDescription",
			input:   with(func(in *CreateRequestInput) { in.Description = strings.Repeat("あ", 4001) }),
			wantErr: request.ErrInvalidDescription,
		},
		{
			name:    "題と内容の両方が正しくなければ、題の誤りを先に返す",
			input:   with(func(in *CreateRequestInput) { in.Title, in.Description = "", strings.Repeat("あ", 4001) }),
			wantErr: video.ErrInvalidTitle,
		},
		{
			name:    "題が空白だけでテンプレートの ID も空なら、題の誤りを先に返す",
			input:   with(func(in *CreateRequestInput) { in.Title, in.TemplateID = "   ", "" }),
			wantErr: video.ErrInvalidTitle,
		},
		{
			name: "解説する内容が長すぎてテンプレートの ID の形も違えば、内容の誤りを先に返す",
			input: with(func(in *CreateRequestInput) {
				in.Description, in.TemplateID = strings.Repeat("あ", 4001), "x"
			}),
			wantErr: request.ErrInvalidDescription,
		},
		{
			name:    "頼んだ AI が決まった値でなければ ErrInvalidAgent",
			input:   with(func(in *CreateRequestInput) { in.Agent = ptr("gpt") }),
			wantErr: request.ErrInvalidAgent,
		},
		{
			name:    "無いプロジェクトなら ErrNotFound",
			input:   with(func(in *CreateRequestInput) { in.ProjectID = project.NewID().String() }),
			wantErr: project.ErrNotFound,
		},
		{
			name:    "無いテンプレートなら ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = template.NewID().String() }),
			wantErr: request.ErrInvalidTemplateID,
		},
		{
			name:    "派生用のテンプレートなら ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = derive.ID().String() }),
			wantErr: request.ErrInvalidTemplateID,
		},
		{
			name:    "下書きのテンプレートなら ErrInvalidTemplateID",
			input:   with(func(in *CreateRequestInput) { in.TemplateID = draft.ID().String() }),
			wantErr: request.ErrInvalidTemplateID,
		},
		{name: "テンプレートを読めなければエラーを包んで返す", templatesErr: errFake, input: valid(), wantErr: errFake},
		{name: "設定を読めなければエラーを包んで返す", settingsErr: errFake, input: valid(), wantErr: errFake},
		{name: "動画の記録に書けなければエラーを包んで返す", videosErr: errFake, input: valid(), wantErr: errFake},
		{name: "依頼の記録に書けなければエラーを包んで返す", requestsErr: errFake, input: valid(), wantErr: errFake},
		{name: "確定に失敗したらエラーを返し、知らせない", commitErr: errFake, input: valid(), wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings := map[string]string{}
			if tt.defaultAgent != "" {
				settings["default_agent"] = tt.defaultAgent
			}

			maps.Copy(settings, tt.defaultModels)

			videos := &fakeVideoRepository{latestRootTitle: "行列の積", err: tt.videosErr}
			requests := &fakeRequestRepository{maxPosition: 4, err: tt.requestsErr}
			notifier := &fakeNotifier{}
			uc := NewRequestUsecase(RequestRecords{
				Requests: requests,
				Videos:   videos,
				Projects: &fakeProjectRepository{projects: []*project.Project{p}},
				Templates: &fakeTemplateRepository{
					templates: []*template.Template{root, derive, draft},
					err:       tt.templatesErr,
				},
				Settings: &fakeAppSettingRepository{settings: settings, err: tt.settingsErr},
			}, recordingTxManager{commitErr: tt.commitErr}, notifier,
				RequestClients{
					Waker:    notifier,
					Progress: &fakeQueueWaker{},
					// Claude Code は一覧を読めていて、Codex は一覧が空（つながっていないか読めなかった）
					Models: fakeAgentModelReader{
						agentconnection.AgentClaudeCode: {"opus", "haiku"},
						agentconnection.AgentCodex:      nil,
					},
				})
			uc.now = func() time.Time { return now }

			got, err := uc.Create(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				// 確定に失敗したときは、トランザクションの中では足してから戻されるので、足した数は見ない
				if tt.commitErr == nil && len(requests.requests) != 0 {
					t.Errorf("失敗したのに依頼を足した: %d", len(requests.requests))
				}

				checkNotified(t, notifier, nil)

				return
			}

			// 知らせを送った後に処理役を起こす
			checkNotified(
				t,
				notifier,
				[]string{"queue_changed:" + got.RequestID, "map_changed:" + p.ID().String(), "wake"},
			)

			checkCreatedRequest(t, got, videos, requests, createdRequestWant{
				projectID:   p.ID(),
				templateID:  root.ID(),
				agent:       tt.wantAgent,
				model:       tt.wantModel,
				instruction: tt.wantInstruction,
				now:         now,
			})
		})
	}
}

func TestRequestUsecase_List(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	waiting := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: project.NewID(), VideoID: video.NewID(), Kind: request.KindRootCreate,
		Origin: request.OriginPC, TemplateID: template.NewID(), Agent: request.AgentClaudeCode,
		Instruction: "行列の固有値を3分で", State: request.StateWaiting, QueuePosition: 2, Revision: 1,
		CreatedAt: createdAt,
	})
	failed := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: project.NewID(), Kind: request.Kind("export"), Origin: request.OriginPC,
		State: request.StateFailed, QueuePosition: 1, ErrorSummary: "書き出せませんでした。", CreatedAt: createdAt,
	})
	startedAt := createdAt.Add(time.Minute)
	running := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: project.NewID(), VideoID: video.NewID(), Kind: request.KindRootCreate,
		Origin: request.OriginPC, TemplateID: template.NewID(), Agent: request.AgentCodex,
		Instruction: "行列式を3分で", State: request.StateRunning, QueuePosition: 0, Revision: 2,
		CreatedAt: createdAt, StartedAt: startedAt,
	})
	resetAt := createdAt.Add(time.Hour)
	limited := QueueProgress{
		RequestID: running.ID(), Stage: request.StageVoice, LastLine: "声を作っています",
		Limits: make(map[agentconnection.Agent]time.Time, 1),
	}
	limited.Limits[agentconnection.AgentClaudeCode] = resetAt
	runningOut := RequestOutput{
		ID: running.ID().String(), Kind: "root_create", State: "running", QueuePosition: 0, Revision: 2, Origin: "pc",
		Agent: "codex", Instruction: "行列式を3分で", CreatedAt: createdAt, Stage: "script", StartedAt: startedAt,
	}
	waitingOut := RequestOutput{
		ID: waiting.ID().String(), Kind: "root_create", State: "waiting", QueuePosition: 2, Revision: 1,
		Origin: "pc", Agent: "claude_code", Instruction: "行列の固有値を3分で", CreatedAt: createdAt,
	}

	tests := []struct {
		name     string
		queued   []QueuedRequest
		progress QueueProgress
		repoErr  error
		want     []RequestOutput
		wantErr  error
	}{
		{
			name:   "記録の順のまま、題と画面に出す値を返す",
			queued: []QueuedRequest{{Request: failed}, {Request: waiting, Title: "行列の固有値"}},
			want: []RequestOutput{
				{
					ID: failed.ID().String(), Kind: "export", State: "failed", QueuePosition: 1, Origin: "pc",
					ErrorSummary: "書き出せませんでした。", CreatedAt: createdAt,
				},
				{
					ID: waiting.ID().String(), Kind: "root_create", State: "waiting", Title: "行列の固有値",
					QueuePosition: 2, Revision: 1, Origin: "pc", Agent: "claude_code",
					Instruction: "行列の固有値を3分で", CreatedAt: createdAt,
				},
			},
		},
		{
			name:     "作成中の依頼には処理役の段階と最後の1行と始めた時刻を、上限の AI の待ちの依頼には戻る時刻を入れる",
			queued:   []QueuedRequest{{Request: running}, {Request: waiting}},
			progress: limited,
			want: []RequestOutput{
				withFields(runningOut, func(o *RequestOutput) { o.Stage, o.LastLine = "voice", "声を作っています" }),
				withFields(waitingOut, func(o *RequestOutput) { o.ResetAt = resetAt }),
			},
		},
		{
			name:   "処理役がまだ始めていない作成中の依頼は台本の段階にし、上限でない待ちの依頼に戻る時刻を入れない",
			queued: []QueuedRequest{{Request: running}, {Request: waiting}},
			want:   []RequestOutput{runningOut, waitingOut},
		},
		{name: "1つも無ければ空の一覧を返す", want: []RequestOutput{}},
		{name: "読めなければエラーを包んで返す", repoErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewRequestUsecase(
				RequestRecords{Requests: &fakeRequestRepository{queued: tt.queued, err: tt.repoErr}},
				fakeTxManager{},
				&fakeNotifier{},
				RequestClients{Waker: &fakeQueueWaker{}, Progress: &fakeQueueWaker{progress: tt.progress}},
			)

			got, err := uc.List(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !slices.Equal(got.Items, tt.want) {
				t.Errorf("List() = %+v, want %+v", got.Items, tt.want)
			}
		})
	}
}

// withFields は、out を写して change で値を変えたものを返す。
func withFields(out RequestOutput, change func(o *RequestOutput)) RequestOutput {
	change(&out)

	return out
}

// checkNotified は、want の知らせを順に、すべて確定の後（トランザクションの外）で呼んだかを確かめる。
func checkNotified(t *testing.T, notifier *fakeNotifier, want []string) {
	t.Helper()

	if !slices.Equal(notifier.calls, want) || notifier.calledInTx != 0 {
		t.Errorf("知らせ = %v（トランザクションの中で %d 回）, want %v を確定の後に", notifier.calls, notifier.calledInTx, want)
	}
}

// createdRequestWant は、作った動画と依頼に期待する値。
type createdRequestWant struct {
	projectID   project.ID
	templateID  template.ID
	agent       request.Agent
	model       string
	instruction string
	now         time.Time
}

// checkCreatedRequest は、返した ID と、トランザクションの中で足した動画と依頼の値が合っているかを確かめる。
func checkCreatedRequest(
	t *testing.T,
	got *CreateRequestOutput,
	videos *fakeVideoRepository,
	requests *fakeRequestRepository,
	want createdRequestWant,
) {
	t.Helper()

	if len(videos.videos) != 1 || len(requests.requests) != 1 {
		t.Fatalf("足した動画 = %d, 依頼 = %d, want 1 と 1", len(videos.videos), len(requests.requests))
	}

	v, r := videos.videos[0], requests.requests[0]

	if wantOut := (CreateRequestOutput{RequestID: r.ID().String(), VideoID: v.ID().String()}); *got != wantOut {
		t.Errorf("Create() = %+v, want %+v", *got, wantOut)
	}

	if v.Title() != "行列の固有値" || v.ProjectID() != want.projectID || v.State() != video.StateMaking {
		t.Errorf("動画 = (%q, %q, %q), want (行列の固有値, %q, making)", v.Title(), v.ProjectID(), v.State(), want.projectID)
	}

	if r.VideoID() != v.ID() || r.ProjectID() != want.projectID || r.TemplateID() != want.templateID ||
		r.State() != request.StateWaiting || r.QueuePosition() != 5 || r.Agent() != want.agent ||
		r.Model() != want.model || r.Instruction() != want.instruction || !r.CreatedAt().Equal(want.now) {
		t.Errorf("依頼 = %+v, want 動画 %q・待ち・並び 5・%q・%q", r, v.ID(), want.agent, want.instruction)
	}

	if videos.createdOutsideTx != 0 || requests.createdOutsideTx != 0 {
		t.Errorf("トランザクションの外で足した: 動画 %d, 依頼 %d", videos.createdOutsideTx, requests.createdOutsideTx)
	}
}
