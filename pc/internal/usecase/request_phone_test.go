package usecase

import (
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

const (
	phoneDeviceID        = "11111111-1111-4111-8111-111111111111"
	phoneClientRequestID = "22222222-2222-4222-8222-222222222222"
)

// スマホから「スマホの操作を取り次ぐ」の create_request で頼む（設計書の「スマホから頼む・キューを見る・操作する」の4・5）。
// 同じスマホの同じ client_request_id は前の依頼を返し、判定に使う作成の AI とつながっていなければ AGENT_OFFLINE で断り、
// モデルは PC の設定のそのAIの既定にする。
func TestRequestUsecase_CreateFromPhone(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := reconstructProject(project.NewID(), "線形代数", now, now)
	root := template.Reconstruct(template.Record{
		ID: template.NewID(), Kind: template.KindRoot, Name: "回", LengthLabel: "3分", Body: "{動画の題}",
		State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})
	ptr := func(s string) *string { return &s }
	valid := func() CreateRequestInput {
		return CreateRequestInput{
			Kind: "root", ProjectID: p.ID().String(), TemplateID: root.ID().String(), Title: "固有値",
			Description: "2行2列", DeviceID: phoneDeviceID, ClientRequestID: phoneClientRequestID,
		}
	}
	with := func(f func(*CreateRequestInput)) CreateRequestInput {
		in := valid()
		f(&in)

		return in
	}

	// existing は、同じスマホが同じ client_request_id で前に頼んだ依頼
	source, err := request.NewPhoneSource(phoneDeviceID, phoneClientRequestID)
	if err != nil {
		t.Fatal(err)
	}

	existingVideo, err := video.NewRoot(p.ID(), "前の依頼", now)
	if err != nil {
		t.Fatal(err)
	}

	newExisting := func() *request.Request {
		r, err := request.NewRootCreate(request.RootCreate{
			Project: p, Video: existingVideo, Template: root, Agent: request.AgentClaudeCode, QueuePosition: 1,
			Source: source,
		}, now)
		if err != nil {
			t.Fatal(err)
		}

		return r
	}

	tests := []struct {
		name          string
		settings      map[string]string
		connected     []agentconnection.Agent
		existing      bool // 同じ組の依頼が前からある
		raced         bool // 前の確かめの後、トランザクションの前に、同じ組の依頼が足される
		input         CreateRequestInput
		wantDuplicate bool
		wantAgent     request.Agent
		wantModel     string
		wantErr       error
	}{
		{
			name:      "スマホからの依頼は origin=phone で、スマホの ID と client_request_id を持つ",
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     valid(),
			wantAgent: request.AgentClaudeCode,
		},
		{
			name:          "同じスマホの同じ client_request_id なら、前の依頼を返して新しく作らない",
			existing:      true,
			input:         valid(),
			wantDuplicate: true,
		},
		{
			name:          "前の依頼を返すのは、作成の AI とつながっていなくても同じ",
			existing:      true,
			connected:     nil,
			input:         with(func(in *CreateRequestInput) { in.Title = "" }),
			wantDuplicate: true,
		},
		{
			name:          "確かめた後に同じ組の依頼が足されていたら、トランザクションの中で見つけて前の依頼を返す",
			connected:     []agentconnection.Agent{agentconnection.AgentClaudeCode},
			raced:         true,
			input:         valid(),
			wantDuplicate: true,
		},
		{
			name:     "既定の AI とつながっていなければ AGENT_OFFLINE で断り、足さない",
			settings: map[string]string{"default_agent": "codex"},
			connected: []agentconnection.Agent{
				agentconnection.AgentClaudeCode,
			},
			input:   valid(),
			wantErr: ErrAgentOffline,
		},
		{
			name:      "頼んだ AI とつながっていれば、既定の AI がつながっていなくても受ける",
			settings:  map[string]string{"default_agent": "codex"},
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     with(func(in *CreateRequestInput) { in.Agent = ptr("claude_code") }),
			wantAgent: request.AgentClaudeCode,
		},
		{
			name:      "AI の接続は題より先に確かめる",
			connected: nil,
			input:     with(func(in *CreateRequestInput) { in.Title = "  " }),
			wantErr:   ErrAgentOffline,
		},
		{
			name:      "題が空白だけなら ErrInvalidTitle で、足さない",
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     with(func(in *CreateRequestInput) { in.Title = "  " }),
			wantErr:   video.ErrInvalidTitle,
		},
		{
			name:      "モデルは PC の設定のそのAIの既定にする",
			settings:  map[string]string{"default_model_claude_code": "haiku"},
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     valid(),
			wantAgent: request.AgentClaudeCode,
			wantModel: "haiku",
		},
		{
			name:      "既定のモデルがそのAIの今の一覧に無ければ ErrInvalidModel",
			settings:  map[string]string{"default_model_claude_code": "sonnet"},
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     valid(),
			wantErr:   request.ErrInvalidModel,
		},
		{
			name:      "スマホはモデルを送らない。送れば ErrInvalidModel",
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     with(func(in *CreateRequestInput) { in.Model = ptr("haiku") }),
			wantErr:   request.ErrInvalidModel,
		},
		{
			name:      "client_request_id が UUID でなければ ErrInvalidClientRequestID",
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     with(func(in *CreateRequestInput) { in.ClientRequestID = "x" }),
			wantErr:   request.ErrInvalidClientRequestID,
		},
		{
			name:      "スマホの ID が UUID の版4でなければ ErrInvalidDeviceID",
			connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
			input:     with(func(in *CreateRequestInput) { in.DeviceID = "x" }),
			wantErr:   device.ErrInvalidDeviceID,
		},
		{
			name:      "PC の画面からの依頼は、作成の AI とつながっていなくても待ちに入れる",
			connected: nil,
			input:     with(func(in *CreateRequestInput) { in.DeviceID, in.ClientRequestID = "", "" }),
			wantAgent: request.AgentClaudeCode,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var existing *request.Request
			if tt.existing || tt.raced {
				existing = newExisting()
			}

			requests := requestsWith(existing, tt.existing, tt.raced)

			notifier := &fakeNotifier{}
			uc := newPhoneRequestUsecase(phoneRequestFakes{
				project: p, template: root, settings: tt.settings, connected: tt.connected,
				requests: requests, notifier: notifier,
			})
			uc.now = func() time.Time { return now }

			got, err := uc.Create(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}

			checkPhoneOutcome(t, got, phoneOutcome{
				requests: requests, notifier: notifier, existing: existing, projectID: p.ID().String(), input: tt.input,
				failed: tt.wantErr != nil, duplicate: tt.wantDuplicate,
				want: phoneWant{agent: tt.wantAgent, model: tt.wantModel},
			})
		})
	}
}

// TestRequestUsecase_CreateOnDeletingProject は、削除中のプロジェクト（公開を止めてから消すのを待っている）への依頼を、
// スマホからでも PC からでも project.ErrNotFound で断り、足さないことを確かめる（#259 からの引き継ぎ。消えるはずの行が
// 残らないように）。
func TestRequestUsecase_CreateOnDeletingProject(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	root := template.Reconstruct(template.Record{
		ID: template.NewID(), Kind: template.KindRoot, Name: "回", LengthLabel: "3分", Body: "{動画の題}",
		State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})

	tests := []struct {
		name     string
		deviceID string
		clientID string
	}{
		{name: "スマホから", deviceID: phoneDeviceID, clientID: phoneClientRequestID},
		{name: "PC から"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := reconstructProject(project.NewID(), "線形代数", now, now)
			if err := p.StartDeleting(now); err != nil {
				t.Fatal(err)
			}

			requests := &fakeRequestRepository{}
			notifier := &fakeNotifier{}
			uc := newPhoneRequestUsecase(phoneRequestFakes{
				project: p, template: root, connected: []agentconnection.Agent{agentconnection.AgentClaudeCode},
				requests: requests, notifier: notifier,
			})
			uc.now = func() time.Time { return now }

			_, err := uc.Create(t.Context(), CreateRequestInput{
				Kind: "root", ProjectID: p.ID().String(), TemplateID: root.ID().String(), Title: "固有値",
				DeviceID: tt.deviceID, ClientRequestID: tt.clientID,
			})
			if !errors.Is(err, project.ErrNotFound) {
				t.Fatalf("Create() error = %v, want %v", err, project.ErrNotFound)
			}

			checkNotAdded(t, requests, notifier, nil)
		})
	}
}

// phoneRequestFakes は、スマホからの依頼のテストで RequestUsecase に渡す差し替え。connected の AI だけがつながっている。
type phoneRequestFakes struct {
	project   *project.Project
	template  *template.Template
	settings  map[string]string
	connected []agentconnection.Agent
	requests  *fakeRequestRepository
	notifier  *fakeNotifier
}

func newPhoneRequestUsecase(f phoneRequestFakes) *RequestUsecase {
	settings := map[string]string{}
	maps.Copy(settings, f.settings)

	states := fakeAgentStates{agentconnection.AgentClaudeCode: false, agentconnection.AgentCodex: false}
	for _, a := range f.connected {
		states[a] = true
	}

	return NewRequestUsecase(RequestRecords{
		Requests:  f.requests,
		Sources:   f.requests,
		Videos:    &fakeVideoRepository{},
		Projects:  &fakeProjectRepository{projects: []*project.Project{f.project}},
		Templates: &fakeTemplateRepository{templates: []*template.Template{f.template}},
		Settings:  &fakeAppSettingRepository{settings: settings},
	}, recordingTxManager{}, f.notifier, RequestClients{
		Waker: f.notifier,
		Models: fakeAgentModelReader{
			agentconnection.AgentClaudeCode: {"opus", "haiku"},
			agentconnection.AgentCodex:      nil,
		},
		Agents: states,
	})
}

// checkNotAdded は、新しい依頼を足さず（前からある existing だけが残り）、知らせていないことを確かめる。
func checkNotAdded(t *testing.T, requests *fakeRequestRepository, notifier *fakeNotifier, existing *request.Request) {
	t.Helper()

	want := 0
	if existing != nil {
		want = 1
	}

	if len(requests.requests) != want {
		t.Errorf("依頼の数 = %d, want %d", len(requests.requests), want)
	}

	checkNotified(t, notifier, nil)
}

// phoneWant は、作った依頼に期待する作成の AI とモデル。
type phoneWant struct {
	agent request.Agent
	model string
}

// checkPhoneCreated は、1つの依頼を足し、AI・モデルと、入力の頼み手（スマホか PC か）を持つことを確かめる。
func checkPhoneCreated(
	t *testing.T,
	got *CreateRequestOutput,
	requests *fakeRequestRepository,
	in CreateRequestInput,
	want phoneWant,
) {
	t.Helper()

	wantAgent, wantModel := want.agent, want.model

	if got.Duplicate || len(requests.requests) != 1 {
		t.Fatalf("Create() = %+v, 依頼の数 %d", got, len(requests.requests))
	}

	r := requests.requests[0]
	if r.Agent() != wantAgent || r.Model() != wantModel {
		t.Errorf("AI・モデル = %q %q, want %q %q", r.Agent(), r.Model(), wantAgent, wantModel)
	}

	wantOrigin := request.OriginPhone
	if in.DeviceID == "" {
		wantOrigin = request.OriginPC
	}

	if r.Origin() != wantOrigin || r.Source().DeviceID().String() != in.DeviceID ||
		r.Source().ClientRequestID() != in.ClientRequestID {
		t.Errorf("頼み手 = %q %+v", r.Origin(), r.Source())
	}
}

// requestsWith は、依頼の記録の差し替えを作る。saved なら existing を前から置き、raced なら初めの FindBySource の後に足す。
func requestsWith(existing *request.Request, saved, raced bool) *fakeRequestRepository {
	requests := &fakeRequestRepository{maxPosition: 4}
	if saved {
		requests.requests = []*request.Request{existing}
	}

	if raced {
		requests.raceOnFindBySource = existing
	}

	return requests
}

// phoneOutcome は、Create の後に確かめる差し替えと期待。failed なら断った、duplicate なら existing を返した。
type phoneOutcome struct {
	requests  *fakeRequestRepository
	notifier  *fakeNotifier
	existing  *request.Request
	projectID string
	input     CreateRequestInput
	failed    bool
	duplicate bool
	want      phoneWant
}

// checkPhoneOutcome は、断ったか前の依頼を返したなら足さず知らせず、作ったなら1つ足して知らせたことを確かめる。
func checkPhoneOutcome(t *testing.T, got *CreateRequestOutput, o phoneOutcome) {
	t.Helper()

	switch {
	case o.failed:
		checkNotAdded(t, o.requests, o.notifier, o.existing)
	case o.duplicate:
		checkNotAdded(t, o.requests, o.notifier, o.existing)

		want := CreateRequestOutput{
			RequestID: o.existing.ID().String(), VideoID: o.existing.VideoID().String(), Duplicate: true,
		}
		if *got != want {
			t.Errorf("Create() = %+v, want %+v", *got, want)
		}

	default:
		checkPhoneCreated(t, got, o.requests, o.input, o.want)
		checkNotified(t, o.notifier, []string{
			"queue_changed:" + got.RequestID, "map_changed:" + o.projectID, "wake",
		})
	}
}
