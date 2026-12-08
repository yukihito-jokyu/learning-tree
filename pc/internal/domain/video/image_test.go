package video_test

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestParseImageKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    video.ImageKind
		wantErr error
	}{
		{name: "start は始まりの画面", in: "start", want: video.ImageStart},
		{name: "cut は切り出し点の画面", in: "cut", want: video.ImageCut},
		{name: "空は ErrInvalidImageKind", in: "", wantErr: video.ErrInvalidImageKind},
		{name: "大文字は ErrInvalidImageKind", in: "START", wantErr: video.ErrInvalidImageKind},
		{name: "ほかの種類は ErrInvalidImageKind", in: "end", wantErr: video.ErrInvalidImageKind},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := video.ParseImageKind(tt.in)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Fatalf("ParseImageKind(%q) = %q, %v, want %q, %v", tt.in, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestVideo_ImageName(t *testing.T) {
	t.Parallel()

	parentID := video.NewID()
	parent := func(state video.State, contentRevision int64) *video.Video {
		return video.Reconstruct(video.Record{ID: parentID, Title: "元", State: state, ContentRevision: contentRevision})
	}
	derived := func(state video.State) *video.Video {
		return video.Reconstruct(video.Record{
			ID: video.NewID(), Title: "派生", State: state, ContentRevision: 1,
			Cut: &video.Cut{ParentID: parentID, TimeMs: 134000, Term: "io.Reader"},
		})
	}
	root := func(state video.State, contentRevision int64) *video.Video {
		return video.Reconstruct(
			video.Record{ID: video.NewID(), Title: "元", State: state, ContentRevision: contentRevision},
		)
	}
	other := video.Reconstruct(video.Record{ID: video.NewID(), Title: "別", State: video.StateReady, ContentRevision: 1})

	tests := []struct {
		name   string
		video  *video.Video
		kind   video.ImageKind
		parent *video.Video
		want   string
		wantOK bool
	}{
		{
			name:   "完了の動画の始まりは内容の版から名付ける",
			video:  root(video.StateReady, 1),
			kind:   video.ImageStart,
			want:   "start-1.jpg",
			wantOK: true,
		},
		{
			name:   "手直しで内容の版が上がると始まりの名前が変わる",
			video:  root(video.StateReady, 3),
			kind:   video.ImageStart,
			want:   "start-3.jpg",
			wantOK: true,
		},
		{name: "作成中の動画は画像を持たない", video: root(video.StateMaking, 0), kind: video.ImageStart},
		{name: "削除済みの動画は画像を持たない", video: root(video.StateDeleted, 1), kind: video.ImageStart},
		{
			name: "派生の切り出し点は切り出し元の ID と内容の版と時刻から名付ける", video: derived(video.StateReady),
			kind: video.ImageCut, parent: parent(video.StateReady, 2),
			want: "cut-" + parentID.String() + "-2-134000.jpg", wantOK: true,
		},
		{
			name:   "切り出し元の手直しで内容の版が上がると切り出し点の名前が変わる",
			video:  derived(video.StateReady),
			kind:   video.ImageCut,
			parent: parent(video.StateReady, 5),
			want:   "cut-" + parentID.String() + "-5-134000.jpg",
			wantOK: true,
		},
		{
			name:   "元の動画は切り出し点の画像を持たない",
			video:  root(video.StateReady, 1),
			kind:   video.ImageCut,
			parent: parent(video.StateReady, 1),
		},
		{name: "切り出し元でない動画を渡すと名付けない", video: derived(video.StateReady), kind: video.ImageCut, parent: other},
		{name: "切り出し元を渡さないと名付けない", video: derived(video.StateReady), kind: video.ImageCut},
		{
			name:   "切り出し元が完了でなければ名付けない",
			video:  derived(video.StateReady),
			kind:   video.ImageCut,
			parent: parent(video.StateDeleted, 1),
		},
		{
			name:   "作成中の派生は切り出し点の画像を持たない",
			video:  derived(video.StateMaking),
			kind:   video.ImageCut,
			parent: parent(video.StateReady, 1),
		},
		{name: "知らない種類は名付けない", video: root(video.StateReady, 1), kind: video.ImageKind("end")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := tt.video.ImageName(tt.kind, tt.parent)
			if got != tt.want || ok != tt.wantOK {
				t.Fatalf("ImageName() = %q, %v, want %q, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
