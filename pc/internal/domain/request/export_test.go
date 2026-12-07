package request_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestParseFormats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   []string
		want    []request.Format
		wantErr error
	}{
		{name: "MP4 を受ける", input: []string{"mp4"}, want: []request.Format{request.FormatMP4}},
		{name: "空は ErrInvalidFormats", input: []string{}, wantErr: request.ErrInvalidFormats},
		{name: "nil は ErrInvalidFormats", input: nil, wantErr: request.ErrInvalidFormats},
		{name: "知らない形式は ErrInvalidFormats", input: []string{"gif"}, wantErr: request.ErrInvalidFormats},
		{name: "PowerPoint を受ける", input: []string{"pptx"}, want: []request.Format{request.FormatPPTX}},
		{
			name:  "両方を送られた順のまま受ける",
			input: []string{"pptx", "mp4"},
			want:  []request.Format{request.FormatPPTX, request.FormatMP4},
		},
		{name: "重なりは ErrInvalidFormats", input: []string{"mp4", "mp4"}, wantErr: request.ErrInvalidFormats},
		{name: "3つ以上は ErrInvalidFormats", input: []string{"mp4", "pptx", "mp4"}, wantErr: request.ErrInvalidFormats},
		{name: "大文字の PowerPoint は ErrInvalidFormats", input: []string{"PPTX"}, wantErr: request.ErrInvalidFormats},
		{name: "大文字は ErrInvalidFormats", input: []string{"MP4"}, wantErr: request.ErrInvalidFormats},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ParseFormats(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseFormats() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("ParseFormats() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewExport(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	projectID := project.NewID()
	videoOf := func(state video.State) *video.Video {
		return video.Reconstruct(video.Record{
			ID: video.NewID(), ProjectID: projectID, Title: "第1回", FolderName: "videos/v",
			State: state, DurationMs: 1000, CreatedAt: now, UpdatedAt: now,
		})
	}
	mp4 := []request.Format{request.FormatMP4}

	tests := []struct {
		name    string
		video   *video.Video
		formats []request.Format
		wantErr error
	}{
		{name: "完了の動画の MP4 の書き出しを待ちで作る", video: videoOf(video.StateReady), formats: mp4},
		{
			name: "完了の動画の MP4 と PowerPoint の書き出しを待ちで作る", video: videoOf(video.StateReady),
			formats: []request.Format{request.FormatMP4, request.FormatPPTX},
		},
		{
			name:    "形式が空なら ErrInvalidFormats",
			video:   videoOf(video.StateReady),
			formats: []request.Format{},
			wantErr: request.ErrInvalidFormats,
		},
		{name: "形式が nil なら ErrInvalidFormats", video: videoOf(video.StateReady), wantErr: request.ErrInvalidFormats},
		{
			name: "知らない形式なら ErrInvalidFormats", video: videoOf(video.StateReady),
			formats: []request.Format{"gif"}, wantErr: request.ErrInvalidFormats,
		},
		{
			name: "形式が重なれば ErrInvalidFormats", video: videoOf(video.StateReady),
			formats: []request.Format{request.FormatMP4, request.FormatMP4}, wantErr: request.ErrInvalidFormats,
		},
		{
			name:    "作成中の動画は ErrInvalidTransition",
			video:   videoOf(video.StateMaking),
			formats: mp4,
			wantErr: request.ErrInvalidTransition,
		},
		{
			name:    "削除済みの動画は ErrInvalidTransition",
			video:   videoOf(video.StateDeleted),
			formats: mp4,
			wantErr: request.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r, err := request.NewExport(request.Export{Video: tt.video, Formats: tt.formats, QueuePosition: 7}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewExport() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if r != nil {
					t.Errorf("NewExport() = %v, want nil", r)
				}

				return
			}

			got := fmt.Sprintf("%s %s %s %s %q %q %v %s %d %v %v %v %s %v",
				r.ProjectID(), r.VideoID(), r.Kind(), r.Origin(), r.Agent(), r.Instruction(), r.Formats(), r.State(),
				r.QueuePosition(), r.Revision(), r.CreatedAt(), r.NeedsAgent(), r.FirstStage(), r.MakesVideo())
			want := fmt.Sprintf("%s %s export pc %q %q %v waiting 7 0 %v false export false",
				projectID, tt.video.ID(), "", "", tt.formats, now)

			if got != want {
				t.Errorf("NewExport() = %s, want %s", got, want)
			}
		})
	}
}

func TestFormat_OutputPath(t *testing.T) {
	t.Parallel()

	folder := filepath.Join(string(filepath.Separator)+"p", "videos", "v-1")

	tests := []struct {
		name   string
		format request.Format
		want   string
	}{
		{name: "MP4 は out/<フォルダ名>.mp4", format: request.FormatMP4, want: filepath.Join(folder, "out", "v-1.mp4")},
		{
			name:   "PowerPoint は out/<フォルダ名>.pptx",
			format: request.FormatPPTX,
			want:   filepath.Join(folder, "out", "v-1.pptx"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.format.OutputPath(folder); got != tt.want {
				t.Errorf("OutputPath() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestRequest_CompleteExport(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		kind        request.Kind
		state       request.State
		wantState   request.State
		wantOutputs []string
		wantErr     error
	}{
		{
			name: "作成中の書き出しを完了にして場所を持つ", kind: request.KindExport, state: request.StateRunning,
			wantState: request.StateDone, wantOutputs: []string{"/p/out/v.mp4"},
		},
		{
			name: "待ちは ErrInvalidTransition", kind: request.KindExport, state: request.StateWaiting,
			wantState: request.StateWaiting, wantErr: request.ErrInvalidTransition,
		},
		{
			name: "書き出しでなければ ErrInvalidKind", kind: request.KindRootCreate, state: request.StateRunning,
			wantState: request.StateRunning, wantErr: request.ErrInvalidKind,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{ID: request.NewID(), Kind: tt.kind, State: tt.state, Revision: 1})

			err := r.CompleteExport([]string{"/p/out/v.mp4"}, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CompleteExport() error = %v, want %v", err, tt.wantErr)
			}

			if r.State() != tt.wantState || !slices.Equal(r.Outputs(), tt.wantOutputs) {
				t.Errorf(
					"CompleteExport() の後 = %s %v, want %s %v",
					r.State(),
					r.Outputs(),
					tt.wantState,
					tt.wantOutputs,
				)
			}
		})
	}
}

func TestRequest_MakesVideo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		kind request.Kind
		want bool
	}{
		{name: "元の動画の作成", kind: request.KindRootCreate, want: true},
		{name: "派生の作成", kind: request.KindDeriveCreate, want: true},
		{name: "書き出しは動画を作らない", kind: request.KindExport, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := request.Reconstruct(request.Record{ID: request.NewID(), Kind: tt.kind})
			if got := r.MakesVideo(); got != tt.want {
				t.Errorf("MakesVideo() = %v, want %v", got, tt.want)
			}
		})
	}
}
