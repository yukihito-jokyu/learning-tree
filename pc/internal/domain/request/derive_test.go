package request_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestNewDeriveCreate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := project.Reconstruct(project.Record{
		ID: project.NewID(), Name: "Go", FolderPath: "/a/b", Voice: "voicevox:3",
		CreatedAt: now, UpdatedAt: now, OpenedAt: now,
	})
	parent := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "第3回 io", FolderName: "videos/p",
		State: video.StateReady, DurationMs: 400000, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})
	newDerive := func(cutTimeMs int64) *video.Video {
		v, err := video.NewDerive(parent, cutTimeMs, "io.Copy", now)
		if err != nil {
			t.Fatalf("NewDerive() error = %v", err)
		}

		return v
	}
	newTemplate := func(kind template.Kind, state template.State, body string) *template.Template {
		return template.Reconstruct(template.Record{
			ID: template.NewID(), Kind: kind, Name: "用語", LengthLabel: "3分", Body: body,
			State: state, Revision: 1, CreatedAt: now, UpdatedAt: now,
		})
	}

	const body = "{プロジェクト名}の「{元の動画の題}」{時刻}の「{用語}」を{長さ}で{声}"

	saved := newTemplate(template.KindDerive, template.StateSaved, body)
	// 切り出し点 310000（05:10）を含む文、前後30秒ちょうどに始まる文、30秒より外の文
	cues := []request.Cue{
		{Text: "遠い前", StartMs: 279999, EndMs: 281000},
		{Text: "前", StartMs: 280000, EndMs: 300000},
		{Text: "含む", StartMs: 305000, EndMs: 310001},
		{Text: "終わったばかり", StartMs: 300000, EndMs: 310000},
		{Text: "後", StartMs: 340000, EndMs: 341000},
		{Text: "遠い後", StartMs: 340001, EndMs: 342000},
	}

	tests := []struct {
		name            string
		video           *video.Video
		template        *template.Template
		cues            []request.Cue
		addOriginScene  bool
		wantInstruction string
		wantErr         error
	}{
		{
			name:            "差し込む項目を置き換え、時刻を分:秒の2けたずつにした指示文で、待ちの依頼を作る",
			video:           newDerive(310999),
			template:        saved,
			wantInstruction: "Goの「第3回 io」05:10の「io.Copy」を3分でvoicevox:3",
		},
		{
			name:            "切り出し点 0 は 00:00",
			video:           newDerive(0),
			template:        saved,
			wantInstruction: "Goの「第3回 io」00:00の「io.Copy」を3分でvoicevox:3",
		},
		{
			name:            "字幕は切り出し点を含む文、前後の字幕は前後30秒に始まる文を、並びの順に改行でつなぐ",
			video:           newDerive(310000),
			template:        newTemplate(template.KindDerive, template.StateSaved, "{元の動画の題}{時刻}{用語}[{字幕}][{前後の字幕}]"),
			cues:            cues,
			wantInstruction: "第3回 io05:10io.Copy[含む][前\n含む\n終わったばかり\n後]",
		},
		{
			name:            "字幕が無ければ空にする",
			video:           newDerive(310000),
			template:        newTemplate(template.KindDerive, template.StateSaved, "{元の動画の題}{時刻}{用語}[{字幕}][{前後の字幕}]"),
			wantInstruction: "第3回 io05:10io.Copy[][]",
		},
		{
			name:           "「どこから来たか」の場面を入れるなら、元の動画の題と時刻と用語を示す決まった文を足す",
			video:          newDerive(310000),
			template:       saved,
			addOriginScene: true,
			wantInstruction: "Goの「第3回 io」05:10の「io.Copy」を3分でvoicevox:3\n\n最初の場面に「どこから来たか」の場面を入れ、" +
				"元の動画「第3回 io」の 05:10 に出てきた「io.Copy」から切り出した動画であることを示してください。",
		},
		{
			name:     "元の動画用のテンプレートなら ErrInvalidTemplateID",
			video:    newDerive(0),
			template: newTemplate(template.KindRoot, template.StateSaved, "{動画の題}{解説する内容}"),
			wantErr:  request.ErrInvalidTemplateID,
		},
		{
			name:     "下書きのテンプレートなら ErrInvalidTemplateID",
			video:    newDerive(0),
			template: newTemplate(template.KindDerive, template.StateDraft, body),
			wantErr:  request.ErrInvalidTemplateID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.NewDeriveCreate(request.DeriveCreate{
				Project: p, Video: tt.video, Parent: parent, Template: tt.template, Cues: tt.cues,
				AddOriginScene: tt.addOriginScene, Agent: request.AgentCodex, Model: "gpt-6.2-sol", QueuePosition: 7,
			}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewDeriveCreate() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Instruction() != tt.wantInstruction {
				t.Errorf("Instruction() = %q, want %q", got.Instruction(), tt.wantInstruction)
			}

			checkDeriveCreate(t, got, request.Record{
				ProjectID: p.ID(), VideoID: tt.video.ID(), TemplateID: tt.template.ID(), CreatedAt: now,
			})
		})
	}
}

// checkDeriveCreate は、指示文のほかの項目が、want のプロジェクト・動画・テンプレート・時刻の、
// PC から頼んだ Codex の派生の待ちの依頼であることを確かめる。
func checkDeriveCreate(t *testing.T, got *request.Request, want request.Record) {
	t.Helper()

	if got.Kind() != request.KindDeriveCreate || got.ProjectID() != want.ProjectID || got.VideoID() != want.VideoID ||
		got.TemplateID() != want.TemplateID || got.Origin() != request.OriginPC ||
		got.Agent() != request.AgentCodex || got.Model() != "gpt-6.2-sol" ||
		got.State() != request.StateWaiting || got.QueuePosition() != 7 || got.Revision() != 0 ||
		!got.CreatedAt().Equal(want.CreatedAt) {
		t.Errorf("NewDeriveCreate() = %+v, want 派生・待ち・並び 7・Codex", got)
	}
}
