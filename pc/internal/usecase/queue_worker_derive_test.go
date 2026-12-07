package usecase

import (
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestQueueWorker_drain_derive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		kind        request.Kind
		titleEdited bool
		deckTitle   string
		wantTitle   string
		wantPrompt  bool // 題を付けてデッキに書くよう頼む文を送ったか
	}{
		{
			name: "派生を作り終えると、作成の AI がデッキに書いた題にして完了にする", kind: request.KindDeriveCreate,
			deckTitle: "io.Copy のしくみ", wantTitle: "io.Copy のしくみ", wantPrompt: true,
		},
		{
			name: "学習者が作成中に題を変えていれば、その題のまま完了にする", kind: request.KindDeriveCreate,
			titleEdited: true, deckTitle: "io.Copy のしくみ", wantTitle: "io.Copy", wantPrompt: true,
		},
		{
			name: "デッキに題が無ければ、仮の題（用語）のまま完了にする", kind: request.KindDeriveCreate,
			wantTitle: "io.Copy", wantPrompt: true,
		},
		{
			name: "元の動画はデッキの題で変えない", kind: request.KindRootCreate,
			deckTitle: "io.Copy のしくみ", wantTitle: "io.Copy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode)
			v, r := waiting[0].video, waiting[0].request

			var cut *video.Cut
			if tt.kind == request.KindDeriveCreate {
				cut = &video.Cut{ParentID: video.NewID(), TimeMs: 3100, Term: "io.Copy"}
			}

			run.videos.videos[0] = video.Reconstruct(video.Record{
				ID: v.ID(), ProjectID: v.ProjectID(), Cut: cut, Title: "io.Copy", FolderName: v.FolderName(),
				State: video.StateMaking, TitleEdited: tt.titleEdited, CreatedAt: workerNow, UpdatedAt: workerNow,
			})
			run.requests.requests[0] = request.Reconstruct(request.Record{
				ID: r.ID(), ProjectID: r.ProjectID(), VideoID: r.VideoID(), Kind: tt.kind, Origin: r.Origin(),
				TemplateID: r.TemplateID(), Agent: r.Agent(), Instruction: r.Instruction(),
				State: r.State(), QueuePosition: r.QueuePosition(), CreatedAt: r.CreatedAt(),
			})
			run.commands.inspection = &VideoInspection{DurationMs: 183000, Title: tt.deckTitle}

			run.w.drain(t.Context())

			if got := run.requests.get(r.ID()).State(); got != request.StateDone {
				t.Fatalf("依頼の状態 = %q, want done", got)
			}

			got := run.videos.videos[0]
			if got.State() != video.StateReady || got.DurationMs() != 183000 || got.Title() != tt.wantTitle {
				t.Errorf(
					"動画 = %q %d %q, want ready 183000 %q",
					got.State(),
					got.DurationMs(),
					got.Title(),
					tt.wantTitle,
				)
			}

			prompts := run.agents.promptsSent()
			if len(prompts) != 1 || strings.Contains(prompts[0].Text, "script.json の title") != tt.wantPrompt {
				t.Errorf("送った指示 = %+v, want 題を頼む文 %v", prompts, tt.wantPrompt)
			}
		})
	}
}
