package request_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestParseKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    request.Kind
		wantErr error
	}{
		{name: "root は元の動画を作る", input: "root", want: request.KindRootCreate},
		{name: "derive は派生を作る", input: "derive", want: request.KindDeriveCreate},
		{name: "instruct_fix はまだ受けず ErrInvalidKind", input: "instruct_fix", wantErr: request.ErrInvalidKind},
		{name: "表の名前の root_create は ErrInvalidKind", input: "root_create", wantErr: request.ErrInvalidKind},
		{name: "空なら ErrInvalidKind", input: "", wantErr: request.ErrInvalidKind},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ParseKind(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseKind() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseKind() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveAgent(t *testing.T) {
	t.Parallel()

	ptr := func(s string) *string { return &s }

	tests := []struct {
		name         string
		requested    *string
		defaultAgent string
		want         request.Agent
		wantErr      error
	}{
		{name: "頼んだ AI があればそれにする", requested: ptr("codex"), defaultAgent: "claude_code", want: request.AgentCodex},
		{name: "頼んだ AI が無ければ設定の既定にする", defaultAgent: "codex", want: request.AgentCodex},
		{name: "既定を保存していなければ Claude Code にする", defaultAgent: "", want: request.AgentClaudeCode},
		{name: "既定が読めない値なら Claude Code にする", defaultAgent: "gpt", want: request.AgentClaudeCode},
		{name: "頼んだ AI が決まった値でなければ ErrInvalidAgent", requested: ptr("gpt"), wantErr: request.ErrInvalidAgent},
		{name: "頼んだ AI が空なら ErrInvalidAgent", requested: ptr(""), wantErr: request.ErrInvalidAgent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ResolveAgent(tt.requested, tt.defaultAgent)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ResolveAgent() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ResolveAgent() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewRootCreate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := project.Reconstruct(project.Record{
		ID: project.NewID(), Name: "線形代数", FolderPath: "/a/b", Voice: "voicevox:3",
		CreatedAt: now, UpdatedAt: now, OpenedAt: now,
	})

	v, err := video.NewRoot(p.ID(), "行列の固有値", now)
	if err != nil {
		t.Fatalf("NewRoot() error = %v", err)
	}

	newTemplate := func(kind template.Kind, state template.State) *template.Template {
		return template.Reconstruct(template.Record{
			ID: template.NewID(), Kind: kind, Name: "回", LengthLabel: "3分",
			Body:  "{プロジェクト名}：{前の回の題}の次に{動画の題}を{長さ}で。{解説する内容}",
			State: state, Revision: 1, CreatedAt: now, UpdatedAt: now,
		})
	}

	tests := []struct {
		name            string
		template        *template.Template
		description     string
		wantInstruction string
		wantErr         error
	}{
		{
			name:            "差し込む項目を置き換えた指示文で、待ちの依頼を作る",
			template:        newTemplate(template.KindRoot, template.StateSaved),
			description:     "2行2列の例",
			wantInstruction: "線形代数：行列の積の次に行列の固有値を3分で。2行2列の例",
		},
		{
			name:            "解説する内容がちょうど4000文字なら作れる",
			template:        newTemplate(template.KindRoot, template.StateSaved),
			description:     strings.Repeat("あ", 4000),
			wantInstruction: "線形代数：行列の積の次に行列の固有値を3分で。" + strings.Repeat("あ", 4000),
		},
		{
			name:        "解説する内容が4001文字なら ErrInvalidDescription",
			template:    newTemplate(template.KindRoot, template.StateSaved),
			description: strings.Repeat("あ", 4001),
			wantErr:     request.ErrInvalidDescription,
		},
		{
			name:     "派生用のテンプレートなら ErrInvalidTemplateID",
			template: newTemplate(template.KindDerive, template.StateSaved),
			wantErr:  request.ErrInvalidTemplateID,
		},
		{
			name:     "下書きのテンプレートなら ErrInvalidTemplateID",
			template: newTemplate(template.KindRoot, template.StateDraft),
			wantErr:  request.ErrInvalidTemplateID,
		},
		{
			name:        "内容とテンプレートの両方が正しくなければ、内容の誤りを先に返す",
			template:    newTemplate(template.KindDerive, template.StateDraft),
			description: strings.Repeat("あ", 4001),
			wantErr:     request.ErrInvalidDescription,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.NewRootCreate(request.RootCreate{
				Project:       p,
				Video:         v,
				Template:      tt.template,
				Description:   tt.description,
				PreviousTitle: "行列の積",
				Agent:         request.AgentCodex,
				QueuePosition: 7,
			}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewRootCreate() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Instruction() != tt.wantInstruction {
				t.Errorf("Instruction() = %q, want %q", got.Instruction(), tt.wantInstruction)
			}

			if got.Kind() != request.KindRootCreate || got.State() != request.StateWaiting ||
				got.Origin() != request.OriginPC || got.Agent() != request.AgentCodex ||
				got.ProjectID() != p.ID() || got.VideoID() != v.ID() || got.TemplateID() != tt.template.ID() ||
				got.QueuePosition() != 7 || got.Revision() != 0 || !got.CreatedAt().Equal(now) {
				t.Errorf("NewRootCreate() = %+v, want root_create waiting pc codex position 7", got)
			}
		})
	}
}

func TestState_IsActive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state request.State
		want  bool
	}{
		{name: "待ちは進行中", state: request.StateWaiting, want: true},
		{name: "作成中は進行中", state: request.StateRunning, want: true},
		{name: "取り消し中は進行中", state: request.StateCanceling, want: true},
		{name: "完了は進行中でない", state: request.StateDone},
		{name: "失敗は進行中でない", state: request.StateFailed},
		{name: "取り消し済みは進行中でない", state: request.StateCanceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.state.IsActive(); got != tt.want {
				t.Errorf("IsActive() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReconstruct(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name   string
		record request.Record
	}{
		{
			name: "失敗した元の動画の依頼は、失敗の要約まで保存した値のまま戻す",
			record: request.Record{
				ID:            request.NewID(),
				ProjectID:     project.NewID(),
				VideoID:       video.NewID(),
				Kind:          request.KindRootCreate,
				Origin:        request.OriginPC,
				TemplateID:    template.NewID(),
				Agent:         request.AgentCodex,
				Instruction:   "行列の固有値を3分で",
				State:         request.StateFailed,
				QueuePosition: 3,
				Revision:      2,
				ErrorSummary:  "声を作れませんでした。",
				CreatedAt:     createdAt,
			},
		},
		{
			name: "作成の AI・テンプレート・動画の無い依頼は、空のまま戻す",
			record: request.Record{
				ID:            request.NewID(),
				ProjectID:     project.NewID(),
				Kind:          request.Kind("youtube_update"),
				Origin:        request.OriginPC,
				State:         request.StateWaiting,
				QueuePosition: 1,
				CreatedAt:     createdAt,
			},
		},
		{
			name: "完了した書き出しは、形式と書き出したファイルの場所を戻す",
			record: request.Record{
				ID:            request.NewID(),
				ProjectID:     project.NewID(),
				VideoID:       video.NewID(),
				Kind:          request.KindExport,
				Origin:        request.OriginPC,
				Formats:       []request.Format{request.FormatMP4},
				Outputs:       []string{"/p/videos/v/out/v.mp4"},
				State:         request.StateDone,
				QueuePosition: 4,
				Revision:      2,
				CreatedAt:     createdAt,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(tt.record)

			got := request.Record{
				ID:            r.ID(),
				ProjectID:     r.ProjectID(),
				VideoID:       r.VideoID(),
				Kind:          r.Kind(),
				Origin:        r.Origin(),
				TemplateID:    r.TemplateID(),
				Agent:         r.Agent(),
				Instruction:   r.Instruction(),
				Formats:       r.Formats(),
				Outputs:       r.Outputs(),
				State:         r.State(),
				QueuePosition: r.QueuePosition(),
				Revision:      r.Revision(),
				ErrorSummary:  r.ErrorSummary(),
				CreatedAt:     r.CreatedAt(),
			}
			if !reflect.DeepEqual(got, tt.record) {
				t.Errorf("Reconstruct() = %+v, want %+v", got, tt.record)
			}
		})
	}
}
