package request_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestNewApplyFix(t *testing.T) {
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
		name    string
		video   *video.Video
		wantErr error
	}{
		{name: "完了の動画の反映を待ちで作る", video: videoOf(video.StateReady)},
		{
			name:    "作成中の動画は ErrInvalidTransition",
			video:   videoOf(video.StateMaking),
			wantErr: request.ErrInvalidTransition,
		},
		{
			name:    "削除済みの動画は ErrInvalidTransition",
			video:   videoOf(video.StateDeleted),
			wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r, err := request.NewApplyFix(request.ApplyFix{Video: tt.video, QueuePosition: 4}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewApplyFix() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			got := fmt.Sprintf("%s %s %s %s %q %s %d %v %v %s %v %v",
				r.ProjectID(), r.VideoID(), r.Kind(), r.Origin(), r.Agent(), r.State(),
				r.QueuePosition(), r.CreatedAt(), r.NeedsAgent(), r.FirstStage(), r.MakesVideo(), r.RemakesVoice())
			want := fmt.Sprintf("%s %s apply_fix pc %q waiting 4 %v false voice false true",
				projectID, tt.video.ID(), "", now)

			if got != want {
				t.Errorf("NewApplyFix() = %s, want %s", got, want)
			}
		})
	}
}

func TestRequest_BackupPath(t *testing.T) {
	t.Parallel()

	id := request.NewID()
	r := request.Reconstruct(request.Record{ID: id, Kind: request.KindApplyFix, State: request.StateRunning})
	folder := filepath.Join(string(filepath.Separator)+"p", "math")

	if got, want := r.BackupPath(folder), filepath.Join(folder, ".lt-backup", id.String()); got != want {
		t.Errorf("BackupPath() = %s, want %s", got, want)
	}

	if got, want := request.BackupRoot(folder), filepath.Join(folder, ".lt-backup"); got != want {
		t.Errorf("BackupRoot() = %s, want %s", got, want)
	}
}
