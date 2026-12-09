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

// mp4File と oldFile は、送信先の場所に送る MP4 と、前に送っていた MP4。
var (
	mp4File = request.UploadFile{
		Revision:   3,
		Size:       10,
		ModifiedAt: time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC),
	}
	oldFile = request.UploadFile{
		Revision:   1,
		Size:       9,
		ModifiedAt: time.Date(2025, time.December, 1, 9, 0, 0, 0, time.UTC),
	}
)

func TestRequest_KeepUploadURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    request.Kind
		state   request.State
		url     string
		file    request.UploadFile
		wantErr error
	}{
		{
			name: "作成中の上げる依頼は送信先の場所と送る MP4 の版を持つ",
			kind: request.KindYouTubeUpload, state: request.StateRunning, url: uploadURL, file: mp4File,
		},
		{
			name: "空の場所で場所を捨て、MP4 はゼロの値にする",
			kind: request.KindYouTubeUpload, state: request.StateRunning, url: "", file: mp4File,
		},
		{
			name:  "版が1より小さければ ErrInvalidUploadFile",
			kind:  request.KindYouTubeUpload,
			state: request.StateRunning,
			url:   uploadURL,
			file: request.UploadFile{
				Revision:   0,
				Size:       10,
				ModifiedAt: mp4File.ModifiedAt,
			},
			wantErr: request.ErrInvalidUploadFile,
		},
		{
			name:  "大きさが 0 なら ErrInvalidUploadFile",
			kind:  request.KindYouTubeUpload,
			state: request.StateRunning,
			url:   uploadURL,
			file: request.UploadFile{
				Revision:   3,
				Size:       0,
				ModifiedAt: mp4File.ModifiedAt,
			},
			wantErr: request.ErrInvalidUploadFile,
		},
		{
			name: "大きさが 256GB を超えれば ErrInvalidUploadFile",
			kind: request.KindYouTubeUpload, state: request.StateRunning, url: uploadURL,
			file:    request.UploadFile{Revision: 3, Size: 256<<30 + 1, ModifiedAt: mp4File.ModifiedAt},
			wantErr: request.ErrInvalidUploadFile,
		},
		{
			name: "時刻が無ければ ErrInvalidUploadFile",
			kind: request.KindYouTubeUpload, state: request.StateRunning, url: uploadURL,
			file: request.UploadFile{Revision: 3, Size: 10}, wantErr: request.ErrInvalidUploadFile,
		},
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
				ID:     request.NewID(),
				Kind:   tt.kind,
				State:  tt.state,
				Upload: request.Upload{URL: "https://old", File: oldFile},
			})

			err := r.KeepUploadURL(tt.url, tt.file)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("KeepUploadURL() error = %v, wantErr %v", err, tt.wantErr)
			}

			want := request.Upload{URL: tt.url}
			if tt.url != "" {
				want.File = tt.file
			}

			if tt.wantErr != nil {
				want = request.Upload{URL: "https://old", File: oldFile}
			}

			if r.Upload().URL != want.URL || !r.Upload().File.Same(want.File) {
				t.Fatalf("Upload() = %+v, want %+v", r.Upload(), want)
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

func TestUploadFile_Same(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		other request.UploadFile
		want  bool
	}{
		{name: "ミリ秒より細かい違いは同じとみなす", other: request.UploadFile{
			Revision: 3, Size: 10, ModifiedAt: mp4File.ModifiedAt.Add(time.Microsecond),
		}, want: true},
		{name: "版が違う", other: request.UploadFile{Revision: 2, Size: 10, ModifiedAt: mp4File.ModifiedAt}},
		{name: "大きさが違う", other: request.UploadFile{Revision: 3, Size: 11, ModifiedAt: mp4File.ModifiedAt}},
		{name: "時刻が違う（同じ版・同じ大きさで描き直した）", other: request.UploadFile{
			Revision: 3, Size: 10, ModifiedAt: mp4File.ModifiedAt.Add(time.Second),
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := mp4File.Same(tt.other); got != tt.want {
				t.Errorf("Same() = %v, want %v", got, tt.want)
			}
		})
	}
}
