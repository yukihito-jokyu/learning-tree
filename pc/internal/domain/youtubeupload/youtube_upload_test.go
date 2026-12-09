package youtubeupload_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const maxIDLength = 64

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    youtubeupload.ID
		wantErr error
	}{
		{name: "YouTube の 11 文字の ID を通す", input: "dQw4w9WgXcQ", want: "dQw4w9WgXcQ"},
		{name: "「-」と「_」を通す", input: "a-b_c", want: "a-b_c"},
		{
			name:  "上限ちょうどの長さを通す",
			input: strings.Repeat("a", maxIDLength),
			want:  youtubeupload.ID(strings.Repeat("a", maxIDLength)),
		},
		{name: "空なら ErrInvalidYouTubeVideoID", input: "", wantErr: youtubeupload.ErrInvalidYouTubeVideoID},
		{
			name:    "上限 + 1 の長さなら ErrInvalidYouTubeVideoID",
			input:   strings.Repeat("a", maxIDLength+1),
			wantErr: youtubeupload.ErrInvalidYouTubeVideoID,
		},
		{
			name:    "住所の区切りを含めば ErrInvalidYouTubeVideoID",
			input:   "abc/def",
			wantErr: youtubeupload.ErrInvalidYouTubeVideoID,
		},
		{
			name:    "HTML の記号を含めば ErrInvalidYouTubeVideoID",
			input:   `a"><b`,
			wantErr: youtubeupload.ErrInvalidYouTubeVideoID,
		},
		{name: "全角の英字を含めば ErrInvalidYouTubeVideoID", input: "ａｂｃ", wantErr: youtubeupload.ErrInvalidYouTubeVideoID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := youtubeupload.ParseID(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Fatalf("ParseID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	v := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: project.NewID(), State: video.StateReady, ContentRevision: 3,
	})

	u := youtubeupload.New("dQw4w9WgXcQ", v.ID(), v.ProjectID(), 3, now)

	want := youtubeupload.Record{
		ID:              "dQw4w9WgXcQ",
		VideoID:         v.ID(),
		ProjectID:       v.ProjectID(),
		ContentRevision: 3,
		Privacy:         youtubeupload.PrivacyUnlisted,
		Current:         true,
		UploadedAt:      now,
	}

	got := youtubeupload.Record{
		ID:               u.ID(),
		VideoID:          u.VideoID(),
		ProjectID:        u.ProjectID(),
		ContentRevision:  u.ContentRevision(),
		Privacy:          u.Privacy(),
		Current:          u.Current(),
		UploadedAt:       u.UploadedAt(),
		PrivacyChangedAt: u.PrivacyChangedAt(),
	}
	if got != want {
		t.Fatalf("New() = %+v, want %+v", got, want)
	}
}

func TestYouTubeUpload_Embeddable(t *testing.T) {
	t.Parallel()

	v := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, ContentRevision: 2})
	other := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, ContentRevision: 2})

	tests := []struct {
		name     string
		privacy  youtubeupload.Privacy
		current  bool
		revision int64
		v        *video.Video
		want     bool
	}{
		{
			name:     "今の行で限定公開で版が等しければ埋め込む",
			privacy:  youtubeupload.PrivacyUnlisted,
			current:  true,
			revision: 2,
			v:        v,
			want:     true,
		},
		{name: "非公開なら埋め込まない", privacy: youtubeupload.PrivacyPrivate, current: true, revision: 2, v: v},
		{name: "前の行なら埋め込まない", privacy: youtubeupload.PrivacyUnlisted, current: false, revision: 2, v: v},
		{name: "上げた後に中身を直した（版が古い）なら埋め込まない", privacy: youtubeupload.PrivacyUnlisted, current: true, revision: 1, v: v},
		{name: "別の動画の行なら埋め込まない", privacy: youtubeupload.PrivacyUnlisted, current: true, revision: 2, v: other},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := youtubeupload.Reconstruct(youtubeupload.Record{
				ID:              "dQw4w9WgXcQ",
				VideoID:         v.ID(),
				ContentRevision: tt.revision,
				Privacy:         tt.privacy,
				Current:         tt.current,
			})

			if got := u.Embeddable(tt.v); got != tt.want {
				t.Fatalf("Embeddable() = %v, want %v", got, tt.want)
			}
		})
	}
}
