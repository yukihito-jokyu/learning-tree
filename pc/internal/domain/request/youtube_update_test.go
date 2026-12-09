package request_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const maxYouTubeTitleLength = 100

func TestNewYouTubeUpdate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		videoID    video.ID
		change     request.YouTubeChange
		wantChange request.YouTubeChange
		wantErr    error
	}{
		{
			name:       "非公開にする依頼を、動画が消えた後でも（動画の ID が空でも）待ちで作る",
			change:     request.YouTubeChange{YouTubeVideoID: "abc", Privacy: youtubeupload.PrivacyPrivate},
			wantChange: request.YouTubeChange{YouTubeVideoID: "abc", Privacy: youtubeupload.PrivacyPrivate},
		},
		{
			name:       "限定公開に戻す依頼を作る",
			videoID:    video.NewID(),
			change:     request.YouTubeChange{YouTubeVideoID: "abc", Privacy: youtubeupload.PrivacyUnlisted},
			wantChange: request.YouTubeChange{YouTubeVideoID: "abc", Privacy: youtubeupload.PrivacyUnlisted},
		},
		{
			name:       "題を変える依頼は「<」と「>」を全角にして持つ",
			videoID:    video.NewID(),
			change:     request.YouTubeChange{YouTubeVideoID: "abc", Title: "chan<- と <-ch"},
			wantChange: request.YouTubeChange{YouTubeVideoID: "abc", Title: "chan＜- と ＜-ch"},
		},
		{
			name: "題が上限ちょうどなら作る",
			change: request.YouTubeChange{
				YouTubeVideoID: "abc", Title: strings.Repeat("あ", maxYouTubeTitleLength),
			},
			wantChange: request.YouTubeChange{
				YouTubeVideoID: "abc", Title: strings.Repeat("あ", maxYouTubeTitleLength),
			},
		},
		{
			name: "題が上限 + 1 なら ErrInvalidYouTubeChange",
			change: request.YouTubeChange{
				YouTubeVideoID: "abc", Title: strings.Repeat("あ", maxYouTubeTitleLength+1),
			},
			wantErr: request.ErrInvalidYouTubeChange,
		},
		{
			name:    "公開の設定も題も無ければ ErrInvalidYouTubeChange",
			change:  request.YouTubeChange{YouTubeVideoID: "abc"},
			wantErr: request.ErrInvalidYouTubeChange,
		},
		{
			name:    "公開の設定が限定公開でも非公開でもなければ ErrInvalidYouTubeChange",
			change:  request.YouTubeChange{YouTubeVideoID: "abc", Privacy: "public"},
			wantErr: request.ErrInvalidYouTubeChange,
		},
		{
			name:    "YouTube の動画の ID が読めなければ ErrInvalidYouTubeChange",
			change:  request.YouTubeChange{YouTubeVideoID: "a/b", Privacy: youtubeupload.PrivacyPrivate},
			wantErr: request.ErrInvalidYouTubeChange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projectID := project.NewID()

			r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
				ProjectID: projectID, VideoID: tt.videoID, Change: tt.change, QueuePosition: 7,
			}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewYouTubeUpdate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if r.Kind() != request.KindYouTubeUpdate || r.State() != request.StateWaiting ||
				r.ProjectID() != projectID || r.VideoID() != tt.videoID || r.QueuePosition() != 7 ||
				r.NeedsAgent() || r.NeedsTargetVideo() || r.FirstStage() != request.StageExport ||
				r.YouTubeChange() != tt.wantChange || !r.CreatedAt().Equal(now) {
				t.Fatalf("NewYouTubeUpdate() = %+v", r)
			}
		})
	}
}

func TestYouTubeChange_Hides(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change request.YouTubeChange
		want   bool
	}{
		{name: "非公開にする", change: request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate}, want: true},
		{name: "限定公開に戻す", change: request.YouTubeChange{Privacy: youtubeupload.PrivacyUnlisted}, want: false},
		{name: "題だけを変える", change: request.YouTubeChange{Title: "題"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.change.Hides(); got != tt.want {
				t.Fatalf("Hides() = %v, want %v", got, tt.want)
			}
		})
	}
}
