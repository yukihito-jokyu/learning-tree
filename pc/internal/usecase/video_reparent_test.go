package usecase

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// reparentTree は、付け替えのテストの動画。A（元の動画）から B が、B から C が派生し、X も A から派生している。
// 作成中の M・削除済みの D・別のプロジェクトの E・元の動画 R2 も置く。
type reparentTree struct {
	a, b, c, x, m, d, e, r2 *video.Video
}

func TestVideoUsecase_Reparent(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	tr := newReparentTree()
	in := func(target, parent *video.Video, cutTimeMs int64) ReparentVideoInput {
		return ReparentVideoInput{
			VideoID: target.ID().String(), ParentVideoID: parent.ID().String(), CutTimeMs: cutTimeMs,
		}
	}

	tests := []struct {
		name          string
		videoErr      error
		reparentErr   error
		input         ReparentVideoInput
		want          VideoOutput
		wantErr       error
		wantConflicts string
	}{
		{
			name:  "派生を別の動画の時刻に付け替え、新しい親と時刻と版を返し、確かめてほしい印を外す",
			input: in(tr.c, tr.x, 12000),
			want: VideoOutput{
				ID: tr.c.ID().String(), ParentVideoID: tr.x.ID().String(), CutTimeMs: 12000, Term: "C",
				Title: "C", State: "ready", DurationMs: 60000, Revision: 1,
			},
		},
		{
			name:  "同じ切り出し元の別の時刻に付け替えられる",
			input: in(tr.b, tr.a, 0),
			want: VideoOutput{
				ID: tr.b.ID().String(), ParentVideoID: tr.a.ID().String(), CutTimeMs: 0, Term: "B",
				Title: "B", State: "ready", DurationMs: 120000, Revision: 1,
			},
		},
		{
			name:  "別の元の動画に付け替えられる",
			input: in(tr.b, tr.r2, 89999),
			want: VideoOutput{
				ID: tr.b.ID().String(), ParentVideoID: tr.r2.ID().String(), CutTimeMs: 89999, Term: "B",
				Title: "B", State: "ready", DurationMs: 120000, Revision: 1,
			},
		},
		{name: "自分自身なら ErrCycle", input: in(tr.c, tr.c, 0), wantErr: ErrCycle},
		{name: "子なら ErrCycle", input: in(tr.b, tr.c, 0), wantErr: ErrCycle},
		{
			name: "版も時刻も違っても、循環を先に ErrCycle", input: ReparentVideoInput{
				VideoID: tr.b.ID().
					String(),
				ParentVideoID:    tr.c.ID().String(),
				CutTimeMs:        60000,
				ExpectedRevision: 5,
			},
			wantErr: ErrCycle,
		},
		{
			name:    "動画の ID の形が違えば ErrInvalidVideoID",
			input:   ReparentVideoInput{VideoID: "x", ParentVideoID: tr.a.ID().String()},
			wantErr: video.ErrInvalidVideoID,
		},
		{
			name:    "新しい切り出し元の ID の形が違えば ErrInvalidParentVideoID",
			input:   ReparentVideoInput{VideoID: tr.b.ID().String(), ParentVideoID: "x"},
			wantErr: video.ErrInvalidParentVideoID,
		},
		{
			name: "時刻が負なら、記録を読む前に ErrInvalidCutTimeMs", videoErr: errVideoStore,
			input: in(tr.b, tr.a, -1), wantErr: video.ErrInvalidCutTimeMs,
		},
		{
			name:    "時刻が新しい切り出し元の長さなら ErrInvalidCutTimeMs",
			input:   in(tr.b, tr.r2, 90000),
			wantErr: video.ErrInvalidCutTimeMs,
		},
		{
			name: "時刻が違えば、版が違っても先に ErrInvalidCutTimeMs", input: ReparentVideoInput{
				VideoID: tr.b.ID().
					String(),
				ParentVideoID:    tr.r2.ID().String(),
				CutTimeMs:        90000,
				ExpectedRevision: 5,
			},
			wantErr: video.ErrInvalidCutTimeMs,
		},
		{
			name: "動画が無ければ ErrNotFound", wantErr: video.ErrNotFound,
			input: ReparentVideoInput{VideoID: video.NewID().String(), ParentVideoID: tr.a.ID().String()},
		},
		{name: "削除済みの動画なら ErrNotFound", input: in(tr.d, tr.a, 0), wantErr: video.ErrNotFound},
		{name: "元の動画なら ErrInvalidVideoID", input: in(tr.a, tr.r2, 0), wantErr: video.ErrInvalidVideoID},
		{name: "作成中の派生なら今の状態を付けて断る", input: in(tr.m, tr.x, 0), wantConflicts: "making"},
		{
			name: "新しい切り出し元が無ければ ErrNotFound", wantErr: video.ErrNotFound,
			input: ReparentVideoInput{VideoID: tr.b.ID().String(), ParentVideoID: video.NewID().String()},
		},
		{name: "新しい切り出し元が削除済みなら ErrNotFound", input: in(tr.b, tr.d, 0), wantErr: video.ErrNotFound},
		{name: "新しい切り出し元が別のプロジェクトなら ErrNotFound", input: in(tr.b, tr.e, 0), wantErr: video.ErrNotFound},
		{name: "新しい切り出し元が作成中なら今の状態を付けて断る", input: in(tr.c, tr.m, 0), wantConflicts: "making"},
		{
			name: "版が違えば ErrRevisionConflict", wantErr: ErrRevisionConflict,
			input: ReparentVideoInput{
				VideoID: tr.c.ID().String(), ParentVideoID: tr.x.ID().String(), ExpectedRevision: 1,
			},
		},
		{name: "記録を読めなければ包んで返す", videoErr: errVideoStore, input: in(tr.c, tr.x, 0), wantErr: errVideoStore},
		{name: "保存できなければ包んで返す", reparentErr: errVideoStore, input: in(tr.c, tr.x, 0), wantErr: errVideoStore},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: tr.all(), err: tt.videoErr, reparentErr: tt.reparentErr}
			uc := newVideoUsecaseFixture(VideoRecords{Videos: videos, Reparents: videos})
			uc.now = func() time.Time { return now }

			got, err := uc.Reparent(t.Context(), tt.input)
			if tt.wantConflicts != "" {
				checkStateConflict(t, err, tt.wantConflicts)
				checkNothingReparented(t, videos.videos)

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Reparent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkNothingReparented(t, videos.videos)

				return
			}

			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Reparent() = %+v, want %+v", *got, tt.want)
			}

			checkReparented(t, videos, tt.want, now)
		})
	}
}

// TestVideoUsecase_Reparent_crossed は、同じ元の動画の派生 X と Y を、互いの下へ続けて付け替えると、後のほうが
// ErrCycle で断られ、循環が保存されないことを確かめる（verification.md の C016。中核はトランザクションを1つずつ流す）。
func TestVideoUsecase_Reparent_crossed(t *testing.T) {
	t.Parallel()

	tr := newReparentTree()
	y := derivedFixture(tr.a, "Y", video.StateReady, 30000)
	videos := &fakeVideoRepository{videos: append(tr.all(), y)}
	uc := newVideoUsecaseFixture(VideoRecords{Videos: videos, Reparents: videos})

	first := ReparentVideoInput{VideoID: tr.x.ID().String(), ParentVideoID: y.ID().String(), CutTimeMs: 1000}
	if _, err := uc.Reparent(t.Context(), first); err != nil {
		t.Fatalf("Reparent(X → Y) error = %v", err)
	}

	second := ReparentVideoInput{VideoID: y.ID().String(), ParentVideoID: tr.x.ID().String(), CutTimeMs: 1000}
	if _, err := uc.Reparent(t.Context(), second); !errors.Is(err, ErrCycle) {
		t.Fatalf("Reparent(Y → X) error = %v, want ErrCycle", err)
	}

	saved, err := videos.FindByID(t.Context(), y.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if cut, _ := saved.Cut(); cut.ParentID != tr.a.ID() || saved.Revision() != 0 {
		t.Errorf("断った Y の切り出し元 = %s 版 %d, want A 版 0", cut.ParentID, saved.Revision())
	}
}

// TestVideoUsecase_Reparent_deletedAncestor は、新しい切り出し元の親が削除済みでも、その先をたどって循環を見つけることを確かめる。
func TestVideoUsecase_Reparent_deletedAncestor(t *testing.T) {
	t.Parallel()

	tr := newReparentTree()
	// B の下に削除済みの P があり、P の下に（P と別に元に戻した）完了の Q がある
	p := derivedFixture(tr.b, "P", video.StateDeleted, 30000)
	q := derivedFixture(p, "Q", video.StateReady, 30000)
	videos := &fakeVideoRepository{videos: append(tr.all(), p, q)}
	uc := newVideoUsecaseFixture(VideoRecords{Videos: videos, Reparents: videos})

	in := ReparentVideoInput{VideoID: tr.b.ID().String(), ParentVideoID: q.ID().String()}
	if _, err := uc.Reparent(t.Context(), in); !errors.Is(err, ErrCycle) {
		t.Fatalf("Reparent(B → Q) error = %v, want ErrCycle", err)
	}
}

// derivedFixture は、parent の、題を用語と同じにした派生を作る。parent の長さの半分の時刻から切り出し、確かめてほしい印を付ける。
func derivedFixture(parent *video.Video, title string, state video.State, durationMs int64) *video.Video {
	id := video.NewID()

	return video.Reconstruct(video.Record{
		ID:            id,
		ProjectID:     parent.ProjectID(),
		Cut:           &video.Cut{ParentID: parent.ID(), TimeMs: parent.DurationMs() / 2, Term: title},
		Title:         title,
		FolderName:    "videos/" + id.String(),
		State:         state,
		DurationMs:    durationMs,
		NeedsCutCheck: true,
		CreatedAt:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
}

// checkNothingReparented は、断った後にどの動画も付け替えて保存されていないことを確かめる。
func checkNothingReparented(t *testing.T, videos []*video.Video) {
	t.Helper()

	for _, v := range videos {
		if v.Revision() != 0 {
			t.Errorf("断った後に %q が版 %d で保存された", v.Title(), v.Revision())
		}
	}
}

// checkReparented は、want の動画が新しい切り出し元・時刻・版・時刻で、確かめてほしい印を外して保存されたことを確かめる。
func checkReparented(t *testing.T, videos *fakeVideoRepository, want VideoOutput, now time.Time) {
	t.Helper()

	saved, err := videos.FindByID(t.Context(), video.ID(want.ID))
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	cut, _ := saved.Cut()
	if cut.ParentID.String() != want.ParentVideoID || cut.TimeMs != want.CutTimeMs || saved.NeedsCutCheck() ||
		saved.Revision() != 1 || !saved.UpdatedAt().Equal(now) {
		t.Errorf("保存した動画 = %+v 印 %v 版 %d %v", cut, saved.NeedsCutCheck(), saved.Revision(), saved.UpdatedAt())
	}
}

func newReparentTree() reparentTree {
	pid := project.NewID()
	a := videoFixture(pid, "A", video.StateReady, 180000)
	r2 := videoFixture(pid, "R2", video.StateReady, 90000)
	b := derivedFixture(a, "B", video.StateReady, 120000)
	c := derivedFixture(b, "C", video.StateReady, 60000)
	x := derivedFixture(a, "X", video.StateReady, 30000)
	m := derivedFixture(a, "M", video.StateMaking, 0)
	d := videoFixture(pid, "D", video.StateDeleted, 60000)
	e := videoFixture(project.NewID(), "E", video.StateReady, 60000)

	return reparentTree{a: a, b: b, c: c, x: x, m: m, d: d, e: e, r2: r2}
}

func (tr reparentTree) all() []*video.Video {
	return []*video.Video{tr.a, tr.b, tr.c, tr.x, tr.m, tr.d, tr.e, tr.r2}
}
