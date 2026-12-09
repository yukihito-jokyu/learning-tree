package publication_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

const projectID project.ID = "11111111-2222-4333-8444-555555555555"

func TestNew(t *testing.T) {
	t.Parallel()

	p := publication.New(projectID)
	if p.State() != publication.StateUnpublished || p.Scope() != publication.ScopeAll ||
		p.Viewer() != publication.ViewerLink || p.Revision() != 0 || p.MapRevision() != 0 {
		t.Fatalf("New = %+v, want 公開していない・全て・リンク・版0", p)
	}

	if len(p.Slug()) != 12 || p.Slug() == publication.New(projectID).Slug() {
		t.Errorf("Slug = %q, want 12文字で毎回違う", p.Slug())
	}
}

func TestPublication_Start(t *testing.T) {
	t.Parallel()

	root := video.ID("22222222-2222-4333-8444-555555555555")

	tests := []struct {
		name           string
		state          publication.State
		in             publication.Start
		wantState      publication.State
		wantPassphrase bool
		wantErr        error
	}{
		{
			name:      "公開していないなら準備中にする",
			state:     publication.StateUnpublished,
			in:        publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerLink},
			wantState: publication.StatePreparing,
		},
		{
			name:      "公開中なら反映中にする",
			state:     publication.StatePublished,
			in:        publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerLink},
			wantState: publication.StateUpdating,
		},
		{
			name:           "合言葉がまだ無ければ、作り直すと言わなくても作る",
			state:          publication.StateUnpublished,
			in:             publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerPassphrase},
			wantState:      publication.StatePreparing,
			wantPassphrase: true,
		},
		{
			name:    "選んだ元の動画が無ければ ErrInvalidRootVideoIDs",
			state:   publication.StateUnpublished,
			in:      publication.Start{Scope: publication.ScopeSelected, Viewer: publication.ViewerLink},
			wantErr: publication.ErrInvalidRootVideoIDs,
		},
		{
			name:    "範囲の値が違えば ErrInvalidScope",
			state:   publication.StateUnpublished,
			in:      publication.Start{Scope: "some", Viewer: publication.ViewerLink},
			wantErr: publication.ErrInvalidScope,
		},
		{
			name:    "見られる人の値が違えば ErrInvalidViewer",
			state:   publication.StateUnpublished,
			in:      publication.Start{Scope: publication.ScopeAll, Viewer: "anyone"},
			wantErr: publication.ErrInvalidViewer,
		},
		{
			name:    "準備中なら ErrInvalidTransition",
			state:   publication.StatePreparing,
			in:      publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerLink},
			wantErr: publication.ErrInvalidTransition,
		},
		{
			name:    "公開をやめているなら ErrInvalidTransition",
			state:   publication.StateStopping,
			in:      publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerLink},
			wantErr: publication.ErrInvalidTransition,
		},
		{
			name:  "選んだ元の動画を持つ",
			state: publication.StateUnpublished,
			in: publication.Start{
				Scope: publication.ScopeSelected, Roots: []video.ID{root}, Viewer: publication.ViewerLink,
			},
			wantState: publication.StatePreparing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := withState(tt.state)
			before := p.RunID()

			plain, err := p.Start(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Start error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				assertUnchanged(t, p, tt.state, before)

				return
			}

			if p.State() != tt.wantState || p.RunID() == before || p.Revision() != 1 ||
				len(p.Roots()) != len(tt.in.Roots) {
				t.Errorf("Start = %+v, want 状態 %s・新しい run_id・版1・元の動画 %v", p, tt.wantState, tt.in.Roots)
			}

			assertPassphrase(t, p, plain, tt.wantPassphrase)
		})
	}
}

func TestPublication_StartKeepsPassphrase(t *testing.T) {
	t.Parallel()

	p := withState(publication.StateUnpublished)

	first, err := p.Start(publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerPassphrase})
	if err != nil {
		t.Fatal(err)
	}

	reflect(t, p)

	// 作り直すと言わなければ前の合言葉のまま。言えば新しく作る
	again, err := p.Start(publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerPassphrase})
	if err != nil || again != "" {
		t.Fatalf("Start = %q, %v, want 作らない", again, err)
	}

	if phrase, _ := p.Passphrase(); !phrase.Matches(first) {
		t.Error("前の合言葉で合わない")
	}

	reflect(t, p)

	renewed, err := p.Start(publication.Start{
		Scope: publication.ScopeAll, Viewer: publication.ViewerPassphrase, NewPassphrase: true,
	})
	if err != nil || renewed == "" || renewed == first {
		t.Fatalf("Start = %q, %v, want 新しい合言葉", renewed, err)
	}
}

func TestPublication_Rerun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		state   publication.State
		wantErr error
	}{
		{name: "準備中なら新しい run_id にする", state: publication.StatePreparing},
		{name: "反映中なら新しい run_id にする", state: publication.StateUpdating},
		{
			name:    "公開中なら ErrInvalidTransition",
			state:   publication.StatePublished,
			wantErr: publication.ErrInvalidTransition,
		},
		{
			name: "公開していないなら ErrInvalidTransition", state: publication.StateUnpublished,
			wantErr: publication.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := withState(tt.state)

			err := p.Rerun()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Rerun error = %v, want %v", err, tt.wantErr)
			}

			if changed := p.RunID() != "run-1"; changed != (tt.wantErr == nil) || p.State() != tt.state {
				t.Errorf("Rerun = %+v", p)
			}
		})
	}
}

func TestPublication_Reflect(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1_700_000_000_000)

	tests := []struct {
		name        string
		state       publication.State
		run         publication.RunID
		mapRevision int64
		wantErr     error
	}{
		{name: "準備中の今の run なら公開中にする", state: publication.StatePreparing, run: "run-1", mapRevision: 1},
		{name: "反映中の今の run なら公開中にする", state: publication.StateUpdating, run: "run-1", mapRevision: 1},
		{
			name: "古い run なら ErrInvalidTransition", state: publication.StatePreparing, run: "run-0", mapRevision: 1,
			wantErr: publication.ErrInvalidTransition,
		},
		{
			name: "公開をやめているなら ErrInvalidTransition", state: publication.StateStopping, run: "run-1",
			mapRevision: 1, wantErr: publication.ErrInvalidTransition,
		},
		{
			name: "置いた版より新しくなければ ErrInvalidTransition", state: publication.StatePreparing, run: "run-1",
			mapRevision: 0, wantErr: publication.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := withState(tt.state)

			err := p.Reflect(tt.run, tt.mapRevision, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Reflect error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if p.State() != publication.StatePublished || p.RunID() != "" || p.MapRevision() != tt.mapRevision ||
				!p.LastReflectedAt().Equal(now) {
				t.Errorf("Reflect = %+v", p)
			}
		})
	}
}

func TestPublication_ReplaceMap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		state   publication.State
		wantErr error
	}{
		{name: "公開中なら版を進める", state: publication.StatePublished},
		{name: "反映中なら版を進める", state: publication.StateUpdating},
		{
			name:    "準備中なら ErrInvalidTransition",
			state:   publication.StatePreparing,
			wantErr: publication.ErrInvalidTransition,
		},
		{
			name: "公開していないなら ErrInvalidTransition", state: publication.StateUnpublished,
			wantErr: publication.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := withState(tt.state)

			err := p.ReplaceMap(p.NextMapRevision())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReplaceMap error = %v, want %v", err, tt.wantErr)
			}

			if (p.MapRevision() == 1) != (tt.wantErr == nil) || p.State() != tt.state || p.RunID() != "run-1" {
				t.Errorf("ReplaceMap = %+v", p)
			}
		})
	}
}

func TestPublication_BlocksProjectDelete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		state publication.State
		want  bool
	}{
		{state: publication.StateUnpublished, want: false},
		{state: publication.StatePublished, want: false},
		{state: publication.StatePreparing, want: true},
		{state: publication.StateUpdating, want: true},
		{state: publication.StateStopping, want: true},
	}

	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			t.Parallel()

			if got := withState(tt.state).BlocksProjectDelete(); got != tt.want {
				t.Errorf("BlocksProjectDelete = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPublication_Targets(t *testing.T) {
	t.Parallel()

	const (
		rootA   video.ID = "00000000-0000-4000-8000-00000000000a"
		childA  video.ID = "00000000-0000-4000-8000-0000000000a1"
		grandA  video.ID = "00000000-0000-4000-8000-0000000000a2"
		rootB   video.ID = "00000000-0000-4000-8000-00000000000b"
		makingB video.ID = "00000000-0000-4000-8000-0000000000b1"
	)

	videos := []*video.Video{
		video.Reconstruct(video.Record{ID: rootA, ProjectID: projectID, State: video.StateReady}),
		video.Reconstruct(video.Record{
			ID: childA, ProjectID: projectID, State: video.StateReady, Cut: &video.Cut{ParentID: rootA},
		}),
		video.Reconstruct(video.Record{
			ID: grandA, ProjectID: projectID, State: video.StateReady, Cut: &video.Cut{ParentID: childA},
		}),
		video.Reconstruct(video.Record{ID: rootB, ProjectID: projectID, State: video.StateReady}),
		video.Reconstruct(video.Record{
			ID: makingB, ProjectID: projectID, State: video.StateMaking, Cut: &video.Cut{ParentID: rootB},
		}),
	}

	tests := []struct {
		name  string
		scope publication.Scope
		roots []video.ID
		want  []video.ID
	}{
		{name: "全てなら完了の動画だけ", scope: publication.ScopeAll, want: []video.ID{rootA, childA, grandA, rootB}},
		{
			name: "選んだ元の動画と子孫に限る", scope: publication.ScopeSelected, roots: []video.ID{rootA},
			want: []video.ID{rootA, childA, grandA},
		},
		{
			name: "作成中の子孫は載せない", scope: publication.ScopeSelected, roots: []video.ID{rootB},
			want: []video.ID{rootB},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := targetIDs(t, tt.scope, tt.roots, videos)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Targets = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestPublication_SameSettings は、準備中・反映中に送られた入力が、今の範囲・見られる人・合言葉を変えるかを確かめる
// （変えるなら公開の処理を始め直さずに断る。PR #253 の見直しの指摘）。
func TestPublication_SameSettings(t *testing.T) {
	t.Parallel()

	root, other := video.NewID(), video.NewID()
	selected := publication.Reconstruct(publication.Record{
		ProjectID: project.NewID(), State: publication.StatePreparing, Scope: publication.ScopeSelected,
		Roots: []video.ID{root, other}, Viewer: publication.ViewerLink, Slug: "abcdefghijkl", RunID: "run-1",
	})

	tests := []struct {
		name string
		in   publication.Start
		want bool
	}{
		{
			name: "同じ範囲（順が違う）と見られる人なら同じ",
			in: publication.Start{
				Scope: publication.ScopeSelected, Roots: []video.ID{other, root}, Viewer: publication.ViewerLink,
			},
			want: true,
		},
		{
			name: "範囲をすべてに変えれば違う",
			in:   publication.Start{Scope: publication.ScopeAll, Viewer: publication.ViewerLink},
		},
		{
			name: "選んだ元の動画を減らせば違う",
			in: publication.Start{
				Scope: publication.ScopeSelected, Roots: []video.ID{root}, Viewer: publication.ViewerLink,
			},
		},
		{
			name: "見られる人を変えれば違う",
			in: publication.Start{
				Scope: publication.ScopeSelected, Roots: []video.ID{root, other}, Viewer: publication.ViewerPassphrase,
			},
		},
		{
			name: "合言葉の作り直しを頼めば違う",
			in: publication.Start{
				Scope: publication.ScopeSelected, Roots: []video.ID{root, other}, Viewer: publication.ViewerLink,
				NewPassphrase: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := selected.SameSettings(tt.in); got != tt.want {
				t.Errorf("SameSettings() = %v, want %v", got, tt.want)
			}
		})
	}
}

func reflect(t *testing.T, p *publication.Publication) {
	t.Helper()

	if err := p.Reflect(p.RunID(), p.NextMapRevision(), time.UnixMilli(1)); err != nil {
		t.Fatal(err)
	}
}

func assertUnchanged(t *testing.T, p *publication.Publication, state publication.State, run publication.RunID) {
	t.Helper()

	if p.State() != state || p.RunID() != run || p.Revision() != 0 {
		t.Errorf("断ったのに変わった: %+v", p)
	}
}

// assertPassphrase は、合言葉を作ったか（want）と、作った合言葉 plain と保存したハッシュが合うかを確かめる。
func assertPassphrase(t *testing.T, p *publication.Publication, plain string, want bool) {
	t.Helper()

	phrase, ok := p.Passphrase()
	if want != (plain != "") || want != ok {
		t.Fatalf("合言葉 = %q（保存 %v）, want 作る %v", plain, ok, want)
	}

	if ok && (len(plain) != 12 || !phrase.Matches(plain) || phrase.Matches(plain+"x")) {
		t.Errorf("合言葉 %q とハッシュが合わない", plain)
	}
}

// targetIDs は、範囲 scope・元の動画 roots で videos から選んだ動画の ID を返す。
func targetIDs(t *testing.T, scope publication.Scope, roots []video.ID, videos []*video.Video) []video.ID {
	t.Helper()

	p := withState(publication.StateUnpublished)

	_, err := p.Start(publication.Start{Scope: scope, Roots: roots, Viewer: publication.ViewerLink})
	if err != nil {
		t.Fatal(err)
	}

	var got []video.ID
	for _, v := range p.Targets(videos) {
		got = append(got, v.ID())
	}

	return got
}

func withState(state publication.State) *publication.Publication {
	return publication.Reconstruct(publication.Record{
		ProjectID: projectID,
		State:     state,
		Scope:     publication.ScopeAll,
		Viewer:    publication.ViewerLink,
		Slug:      "abcdefghijkl",
		RunID:     "run-1",
	})
}
