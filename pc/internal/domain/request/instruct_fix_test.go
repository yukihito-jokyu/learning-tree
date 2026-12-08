package request_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestNewInstructFix(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	projectID := project.NewID()
	videoOf := func(state video.State) *video.Video {
		return video.Reconstruct(video.Record{
			ID: video.NewID(), ProjectID: projectID, Title: "第1回", FolderName: "videos/v",
			State: state, DurationMs: 1000, CreatedAt: now, UpdatedAt: now,
		})
	}

	tests := []struct {
		name            string
		video           *video.Video
		instruction     string
		wantInstruction string
		wantErr         error
	}{
		{
			name: "完了の動画の手直しを、前後の空白を除いた指示文で待ちに作る", video: videoOf(video.StateReady),
			instruction: "  2つ目の場面の図を大きくして\n", wantInstruction: "2つ目の場面の図を大きくして",
		},
		{
			name: "4000文字ちょうどは受ける", video: videoOf(video.StateReady),
			instruction: strings.Repeat("あ", 4000), wantInstruction: strings.Repeat("あ", 4000),
		},
		{
			name: "4001文字は ErrInvalidInstruction", video: videoOf(video.StateReady),
			instruction: strings.Repeat("あ", 4001), wantErr: request.ErrInvalidInstruction,
		},
		{
			name: "空白だけは ErrInvalidInstruction", video: videoOf(video.StateReady),
			instruction: " \n ", wantErr: request.ErrInvalidInstruction,
		},
		{
			name: "指示文が空なら、作成中の動画でも ErrInvalidInstruction", video: videoOf(video.StateMaking),
			instruction: "", wantErr: request.ErrInvalidInstruction,
		},
		{
			name: "作成中の動画は ErrInvalidTransition", video: videoOf(video.StateMaking),
			instruction: "直す", wantErr: request.ErrInvalidTransition,
		},
		{
			name: "削除済みの動画は ErrInvalidTransition", video: videoOf(video.StateDeleted),
			instruction: "直す", wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r, err := request.NewInstructFix(request.InstructFix{
				Video: tt.video, Instruction: tt.instruction, Agent: request.AgentCodex, Model: "gpt-5",
				QueuePosition: 4,
			}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewInstructFix() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			got := fmt.Sprintf("%s %s %s %s %s %s %s %d %v agent=%v %s video=%v voice=%v backup=%v %q",
				r.ProjectID(), r.VideoID(), r.Kind(), r.Origin(), r.Agent(), r.Model(), r.State(),
				r.QueuePosition(), r.CreatedAt(), r.NeedsAgent(), r.FirstStage(), r.MakesVideo(), r.RemakesVoice(),
				r.BacksUpVideo(), r.TemplateID())
			want := fmt.Sprintf(
				"%s %s instruct_fix pc codex gpt-5 waiting 4 %v agent=true script video=false voice=true"+
					" backup=true %q",
				projectID,
				tt.video.ID(),
				now,
				"",
			)

			if got != want {
				t.Errorf("NewInstructFix() = %s, want %s", got, want)
			}

			if r.Instruction() != tt.wantInstruction {
				t.Errorf("Instruction() = %q, want %q", r.Instruction(), tt.wantInstruction)
			}
		})
	}
}

func TestRequest_BacksUpVideo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind request.Kind
		want bool
	}{
		{kind: request.KindRootCreate, want: false},
		{kind: request.KindDeriveCreate, want: false},
		{kind: request.KindExport, want: false},
		{kind: request.KindApplyFix, want: true},
		{kind: request.KindInstructFix, want: true},
	}

	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{ID: request.NewID(), Kind: tt.kind, State: request.StateRunning})
			if got := r.BacksUpVideo(); got != tt.want {
				t.Errorf("BacksUpVideo() = %v, want %v", got, tt.want)
			}
		})
	}
}
