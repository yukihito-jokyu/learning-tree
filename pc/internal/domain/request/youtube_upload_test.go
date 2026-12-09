package request_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

const uploadURL = "https://www.googleapis.com/upload/youtube/v3/videos?upload_id=abc"

func TestNewYouTubeUpload(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		state   video.State
		wantErr error
	}{
		{name: "完了の動画なら待ちの依頼を作る", state: video.StateReady},
		{name: "作成中の動画なら ErrInvalidTransition", state: video.StateMaking, wantErr: request.ErrInvalidTransition},
		{name: "削除した動画なら ErrInvalidTransition", state: video.StateDeleted, wantErr: request.ErrInvalidTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{ID: video.NewID(), ProjectID: project.NewID(), State: tt.state})

			r, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: 4}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewYouTubeUpload() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if r.Kind() != request.KindYouTubeUpload || r.State() != request.StateWaiting || r.VideoID() != v.ID() ||
				r.ProjectID() != v.ProjectID() || r.QueuePosition() != 4 || r.NeedsAgent() || !r.NeedsTargetVideo() ||
				r.Upload() != (request.Upload{}) {
				t.Fatalf("NewYouTubeUpload() = %+v", r)
			}
		})
	}
}

func TestRequest_KeepUploadURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    request.Kind
		state   request.State
		url     string
		wantErr error
	}{
		{name: "作成中の上げる依頼は送信先の場所を持つ", kind: request.KindYouTubeUpload, state: request.StateRunning, url: uploadURL},
		{name: "空の場所で失効を表す", kind: request.KindYouTubeUpload, state: request.StateRunning, url: ""},
		{
			name:    "書き出しなら ErrInvalidKind",
			kind:    request.KindExport,
			state:   request.StateRunning,
			url:     uploadURL,
			wantErr: request.ErrInvalidKind,
		},
		{
			name:    "待ちなら ErrInvalidTransition",
			kind:    request.KindYouTubeUpload,
			state:   request.StateWaiting,
			url:     uploadURL,
			wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{
				ID: request.NewID(), Kind: tt.kind, State: tt.state, Upload: request.Upload{URL: "https://old"},
			})

			err := r.KeepUploadURL(tt.url)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("KeepUploadURL() error = %v, wantErr %v", err, tt.wantErr)
			}

			want := tt.url
			if tt.wantErr != nil {
				want = "https://old"
			}

			if r.Upload().URL != want {
				t.Fatalf("Upload().URL = %q, want %q", r.Upload().URL, want)
			}
		})
	}
}

func TestRequest_CompleteYouTubeUpload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    request.Kind
		state   request.State
		wantErr error
	}{
		{name: "作成中の上げる依頼を完了にして ID を持つ", kind: request.KindYouTubeUpload, state: request.StateRunning},
		{
			name:    "書き出しなら ErrInvalidKind",
			kind:    request.KindExport,
			state:   request.StateRunning,
			wantErr: request.ErrInvalidKind,
		},
		{
			name:    "失敗なら ErrInvalidTransition",
			kind:    request.KindYouTubeUpload,
			state:   request.StateFailed,
			wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{
				ID: request.NewID(), Kind: tt.kind, State: tt.state, Upload: request.Upload{URL: uploadURL},
			})

			err := r.CompleteYouTubeUpload("dQw4w9WgXcQ", time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CompleteYouTubeUpload() error = %v, wantErr %v", err, tt.wantErr)
			}

			wantState, want := tt.state, request.Upload{URL: uploadURL}
			if tt.wantErr == nil {
				wantState, want = request.StateDone, request.Upload{URL: uploadURL, YouTubeVideoID: "dQw4w9WgXcQ"}
			}

			if r.State() != wantState || r.Upload() != want {
				t.Fatalf("CompleteYouTubeUpload() = %s %+v, want %s %+v", r.State(), r.Upload(), wantState, want)
			}
		})
	}
}
