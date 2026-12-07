package usecase

import (
	"errors"
	"reflect"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestCollapsedBranchUsecase_Collapse(t *testing.T) {
	t.Parallel()

	f := newBranchFixture()
	pid := f.p.ID().String()
	tests := append([]branchCase{
		{
			name: "派生へ出る枝を閉じる", saved: []video.ID{f.grandchild.ID()}, projectID: pid,
			videoID: f.child.ID().String(), want: []video.ID{f.grandchild.ID(), f.child.ID()},
		},
		{
			name: "作成中の派生へ出る枝も閉じる", projectID: pid, videoID: f.grandchild.ID().String(),
			want: []video.ID{f.grandchild.ID()},
		},
		{
			name: "もう閉じている枝を閉じても変わらない", saved: []video.ID{f.child.ID()}, projectID: pid,
			videoID: f.child.ID().String(), want: []video.ID{f.child.ID()},
		},
	}, sharedBranchCases(f)...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc, branches := newBranchUsecase(f, tt.saved, tt.videoErr, tt.branchErr)

			err := uc.Collapse(t.Context(), CollapseBranchInput{ProjectID: tt.projectID, VideoID: tt.videoID})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Collapse() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := savedIDs(branches); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("branches = %v, want %v", got, tt.want)
			}

			if branches.addedOutside != 0 {
				t.Errorf("Add outside tx = %d, want 0", branches.addedOutside)
			}
		})
	}
}

func TestCollapsedBranchUsecase_Expand(t *testing.T) {
	t.Parallel()

	f := newBranchFixture()
	pid := f.p.ID().String()
	tests := append([]branchCase{
		{
			name: "閉じている枝を開き、ほかの枝は変えない", saved: []video.ID{f.child.ID(), f.grandchild.ID()},
			projectID: pid, videoID: f.child.ID().String(), want: []video.ID{f.grandchild.ID()},
		},
		{
			name: "閉じていない枝を開いても変わらない", saved: []video.ID{f.grandchild.ID()}, projectID: pid,
			videoID: f.child.ID().String(), want: []video.ID{f.grandchild.ID()},
		},
	}, sharedBranchCases(f)...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc, branches := newBranchUsecase(f, tt.saved, tt.videoErr, tt.branchErr)

			err := uc.Expand(t.Context(), ExpandBranchInput{ProjectID: tt.projectID, VideoID: tt.videoID})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Expand() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := savedIDs(branches); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("branches = %v, want %v", got, tt.want)
			}

			if branches.addedOutside != 0 {
				t.Errorf("Remove outside tx = %d, want 0", branches.addedOutside)
			}
		})
	}
}

func TestCollapsedBranchUsecase_CollapseAll(t *testing.T) {
	t.Parallel()

	f := newBranchFixture()
	pid := f.p.ID().String()

	tests := []struct {
		name      string
		saved     []video.ID
		projectID string
		videoErr  error
		branchErr error
		want      []video.ID
		wantErr   error
	}{
		{
			name: "元の動画から出る枝を閉じ、派生の派生へ出る枝の開き閉じは残す", saved: []video.ID{f.grandchild.ID()},
			projectID: pid, want: []video.ID{f.grandchild.ID(), f.child.ID()},
		},
		{
			name: "もう閉じていれば変わらない", saved: []video.ID{f.child.ID()}, projectID: pid,
			want: []video.ID{f.child.ID()},
		},
		{name: "プロジェクトの ID の形が違えば ErrInvalidProjectID", projectID: "x", wantErr: project.ErrInvalidProjectID},
		{name: "プロジェクトが無ければ ErrNotFound", projectID: project.NewID().String(), wantErr: project.ErrNotFound},
		{name: "動画を読めなければ包んで返す", projectID: pid, videoErr: errFake, wantErr: errFake},
		{name: "枝を書けなければ包んで返す", projectID: pid, branchErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc, branches := newBranchUsecase(f, tt.saved, tt.videoErr, tt.branchErr)

			err := uc.CollapseAll(t.Context(), CollapseAllBranchesInput{ProjectID: tt.projectID})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CollapseAll() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := savedIDs(branches); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("branches = %v, want %v", got, tt.want)
			}

			if branches.addedOutside != 0 {
				t.Errorf("Add outside tx = %d, want 0", branches.addedOutside)
			}
		})
	}
}

// branchFixture は、枝のテストで使うプロジェクトと動画（元の動画・派生・派生の派生・削除した派生・別のプロジェクトの派生）。
type branchFixture struct {
	p, other                                  *project.Project
	root, child, grandchild, deleted, foreign *video.Video
}

func newBranchFixture() branchFixture {
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go"})
	other := project.Reconstruct(project.Record{ID: project.NewID(), Name: "別"})
	root := videoFixture(p.ID(), "第3回 io", video.StateReady, 504000)
	child := branchDerivedFixture(p.ID(), root.ID(), video.StateReady)
	otherRoot := videoFixture(other.ID(), "別の動画", video.StateReady, 1000)

	return branchFixture{
		p: p, other: other, root: root, child: child,
		grandchild: branchDerivedFixture(p.ID(), child.ID(), video.StateMaking),
		deleted:    branchDerivedFixture(p.ID(), root.ID(), video.StateDeleted),
		foreign:    branchDerivedFixture(other.ID(), otherRoot.ID(), video.StateReady),
	}
}

func (f branchFixture) videos() []*video.Video {
	return []*video.Video{f.root, f.child, f.grandchild, f.deleted, f.foreign}
}

func branchDerivedFixture(projectID project.ID, parentID video.ID, state video.State) *video.Video {
	return video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: projectID, Title: "派生", State: state, DurationMs: 60000,
		Cut: &video.Cut{ParentID: parentID, TimeMs: 1000, Term: "io.Reader"},
	})
}

// newBranchUsecase は、f の動画とプロジェクトと、saved の枝を持つ記録で CollapsedBranchUsecase を作る。
func newBranchUsecase(
	f branchFixture, saved []video.ID, videoErr, branchErr error,
) (*CollapsedBranchUsecase, *fakeCollapsedBranchRepository) {
	branches := &fakeCollapsedBranchRepository{videos: f.videos(), err: branchErr}
	for _, id := range saved {
		branches.branches = append(branches.branches, collapsedbranch.Reconstruct(f.p.ID(), id))
	}

	uc := NewCollapsedBranchUsecase(
		branches,
		&fakeVideoRepository{videos: f.videos(), err: videoErr},
		&fakeProjectRepository{projects: []*project.Project{f.p, f.other}},
		recordingTxManager{},
	)

	return uc, branches
}

func savedIDs(branches *fakeCollapsedBranchRepository) []video.ID {
	var ids []video.ID
	for _, b := range branches.branches {
		ids = append(ids, b.VideoID())
	}

	return ids
}

// branchCase は、Collapse と Expand の表の1行。
type branchCase struct {
	name      string
	saved     []video.ID
	projectID string
	videoID   string
	videoErr  error
	branchErr error
	want      []video.ID
	wantErr   error
}

// sharedBranchCases は、Collapse と Expand で同じになる検査の行。
func sharedBranchCases(f branchFixture) []branchCase {
	pid := f.p.ID().String()
	saved := []video.ID{f.grandchild.ID()}

	return []branchCase{
		{
			name: "プロジェクトの ID の形が違えば ErrInvalidProjectID", saved: saved, projectID: "x",
			videoID: f.child.ID().String(), want: saved, wantErr: project.ErrInvalidProjectID,
		},
		{
			name: "動画の ID の形が違えば ErrInvalidVideoID", saved: saved, projectID: pid, videoID: "x",
			want: saved, wantErr: video.ErrInvalidVideoID,
		},
		{
			name: "動画が無ければ ErrNotFound", saved: saved, projectID: pid, videoID: video.NewID().String(),
			want: saved, wantErr: video.ErrNotFound,
		},
		{
			name: "削除した動画なら ErrNotFound", saved: saved, projectID: pid, videoID: f.deleted.ID().String(),
			want: saved, wantErr: video.ErrNotFound,
		},
		{
			name: "ほかのプロジェクトの動画なら ErrNotFound", saved: saved, projectID: pid,
			videoID: f.foreign.ID().String(), want: saved, wantErr: video.ErrNotFound,
		},
		{
			name: "元の動画には枝が無いので ErrInvalidVideoID", saved: saved, projectID: pid,
			videoID: f.root.ID().String(), want: saved, wantErr: collapsedbranch.ErrInvalidVideoID,
		},
		{
			name: "動画を読めなければ包んで返す", saved: saved, projectID: pid, videoID: f.child.ID().String(),
			videoErr: errFake, want: saved, wantErr: errFake,
		},
		{
			name: "枝を書けなければ包んで返す", projectID: pid, videoID: f.child.ID().String(),
			branchErr: errFake, wantErr: errFake,
		},
	}
}
