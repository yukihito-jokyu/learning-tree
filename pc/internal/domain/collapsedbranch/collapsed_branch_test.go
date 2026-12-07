package collapsedbranch_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestNew(t *testing.T) {
	t.Parallel()

	projectID := project.NewID()
	root := rootVideo(projectID)
	derived := derivedVideo(projectID, root.ID())

	tests := []struct {
		name    string
		v       *video.Video
		wantErr error
	}{
		{name: "派生へ出る枝を作る", v: derived},
		{name: "元の動画には枝が無いので ErrInvalidVideoID", v: root, wantErr: collapsedbranch.ErrInvalidVideoID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := collapsedbranch.New(tt.v)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ProjectID() != projectID || got.VideoID() != tt.v.ID() {
				t.Errorf("New() = %v %v, want %v %v", got.ProjectID(), got.VideoID(), projectID, tt.v.ID())
			}
		})
	}
}

func TestRootBranches(t *testing.T) {
	t.Parallel()

	projectID := project.NewID()
	root := rootVideo(projectID)
	other := rootVideo(projectID)
	child := derivedVideo(projectID, root.ID())
	grandchild := derivedVideo(projectID, child.ID())
	otherChild := derivedVideo(projectID, other.ID())
	// 親が一覧に無い（削除した）派生
	orphan := derivedVideo(projectID, video.NewID())

	tests := []struct {
		name   string
		videos []*video.Video
		want   []video.ID
	}{
		{name: "動画が無ければ枝も無い", videos: nil, want: nil},
		{name: "元の動画だけなら枝は無い", videos: []*video.Video{root, other}, want: nil},
		{
			name:   "元の動画から出る枝だけを返し、派生の派生へ出る枝は返さない",
			videos: []*video.Video{root, child, grandchild, other, otherChild},
			want:   []video.ID{child.ID(), otherChild.ID()},
		},
		{name: "親が一覧に無い派生へ出る枝は返さない", videos: []*video.Video{root, orphan}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got []video.ID

			for _, b := range collapsedbranch.RootBranches(tt.videos) {
				if b.ProjectID() != projectID {
					t.Errorf("RootBranches() project = %v, want %v", b.ProjectID(), projectID)
				}

				got = append(got, b.VideoID())
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RootBranches() = %v, want %v", got, tt.want)
			}
		})
	}
}

func rootVideo(projectID project.ID) *video.Video {
	return video.Reconstruct(video.Record{ID: video.NewID(), ProjectID: projectID, State: video.StateReady})
}

func derivedVideo(projectID project.ID, parentID video.ID) *video.Video {
	return video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: projectID, State: video.StateReady,
		Cut: &video.Cut{ParentID: parentID, TimeMs: 1000, Term: "io.Reader"},
	})
}
