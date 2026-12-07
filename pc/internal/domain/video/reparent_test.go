package video_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestVideo_Reparent(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	projectID := project.NewID()
	oldParent := video.NewID()
	ready := sameProjectVideo(projectID, video.StateReady, 60000)
	making := sameProjectVideo(projectID, video.StateMaking, 0)
	deleted := sameProjectVideo(projectID, video.StateDeleted, 60000)
	elsewhere := parentVideo(video.StateReady)

	tests := []struct {
		name      string
		state     video.State
		root      bool
		parent    *video.Video
		self      bool
		cutTimeMs int64
		wantErr   error
	}{
		{name: "完了の派生を、同じプロジェクトの完了の動画の時刻に付け替える", state: video.StateReady, parent: ready, cutTimeMs: 3100},
		{name: "時刻が 0 なら付け替えられる", state: video.StateReady, parent: ready},
		{name: "時刻が長さ - 1 なら付け替えられる", state: video.StateReady, parent: ready, cutTimeMs: 59999},
		{
			name: "時刻が長さなら ErrInvalidCutTimeMs", state: video.StateReady, parent: ready, cutTimeMs: 60000,
			wantErr: video.ErrInvalidCutTimeMs,
		},
		{
			name: "時刻が -1 なら ErrInvalidCutTimeMs", state: video.StateReady, parent: ready, cutTimeMs: -1,
			wantErr: video.ErrInvalidCutTimeMs,
		},
		{name: "削除済みの派生なら ErrNotFound", state: video.StateDeleted, parent: ready, wantErr: video.ErrNotFound},
		{
			name: "作成中の派生なら ErrInvalidTransition", state: video.StateMaking, parent: ready,
			wantErr: video.ErrInvalidTransition,
		},
		{
			name: "元の動画なら ErrInvalidTransition", state: video.StateReady, root: true, parent: ready,
			wantErr: video.ErrInvalidTransition,
		},
		{
			name: "自分自身なら ErrInvalidParentVideoID", state: video.StateReady, self: true,
			wantErr: video.ErrInvalidParentVideoID,
		},
		{
			name: "別のプロジェクトの動画なら ErrInvalidParentVideoID", state: video.StateReady, parent: elsewhere,
			wantErr: video.ErrInvalidParentVideoID,
		},
		{
			name: "切り出し元が作成中なら ErrInvalidTransition", state: video.StateReady, parent: making,
			wantErr: video.ErrInvalidTransition,
		},
		{
			name: "切り出し元が削除済みなら ErrNotFound", state: video.StateReady, parent: deleted,
			wantErr: video.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v, cut := reparentTarget(projectID, oldParent, tt.root, tt.state, created)

			parent := tt.parent
			if tt.self {
				parent = v
			}

			err := v.Reparent(parent, tt.cutTimeMs, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Reparent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkUnchanged(t, v, cut, created)

				return
			}

			checkReparented(t, v, video.Cut{ParentID: parent.ID(), TimeMs: tt.cutTimeMs, Term: "io.Copy"}, now)
		})
	}
}

// reparentTarget は、付け替える動画（版 2、確かめてほしい印付き）と、その切り出し元を作る。root なら元の動画にする。
func reparentTarget(
	projectID project.ID,
	oldParent video.ID,
	root bool,
	state video.State,
	created time.Time,
) (*video.Video, *video.Cut) {
	var cut *video.Cut
	if !root {
		cut = &video.Cut{ParentID: oldParent, TimeMs: 1000, Term: "io.Copy"}
	}

	return video.Reconstruct(video.Record{
		ID:            video.NewID(),
		ProjectID:     projectID,
		Cut:           cut,
		Title:         "io.Copyとは",
		FolderName:    "videos/d",
		State:         state,
		DurationMs:    30000,
		NeedsCutCheck: true,
		Revision:      2,
		CreatedAt:     created,
		UpdatedAt:     created,
	}), cut
}

// checkReparented は、付け替えた動画が切り出し元 want を持ち、確かめてほしい印を外し、版を上げ、時刻を now にしたかを確かめる。
func checkReparented(t *testing.T, v *video.Video, want video.Cut, now time.Time) {
	t.Helper()

	got, _ := v.Cut()
	if got != want || v.NeedsCutCheck() || v.Revision() != 3 || !v.UpdatedAt().Equal(now) {
		t.Errorf("Reparent() = cut %+v needsCutCheck %v revision %d updatedAt %v, want cut %+v false 3 %v",
			got, v.NeedsCutCheck(), v.Revision(), v.UpdatedAt(), want, now)
	}
}

// checkUnchanged は、断った付け替えが動画を変えていないかを確かめる。
func checkUnchanged(t *testing.T, v *video.Video, cut *video.Cut, created time.Time) {
	t.Helper()

	got, derived := v.Cut()
	if derived != (cut != nil) || (cut != nil && got != *cut) || !v.NeedsCutCheck() || v.Revision() != 2 ||
		!v.UpdatedAt().Equal(created) {
		t.Errorf(
			"Reparent() changed the video: cut %+v needsCutCheck %v revision %d",
			got,
			v.NeedsCutCheck(),
			v.Revision(),
		)
	}
}

func sameProjectVideo(projectID project.ID, state video.State, durationMs int64) *video.Video {
	return video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: projectID, Title: "第3回 io", FolderName: "videos/p",
		State: state, DurationMs: durationMs, Revision: 1,
	})
}
