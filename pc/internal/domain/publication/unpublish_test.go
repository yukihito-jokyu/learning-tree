package publication_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
)

func TestPublication_Unpublish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		state   publication.State
		wantErr error
	}{
		{name: "公開中なら公開をやめているにする", state: publication.StatePublished},
		{name: "準備中なら公開をやめているにする", state: publication.StatePreparing},
		{name: "反映中なら公開をやめているにする", state: publication.StateUpdating},
		{name: "公開をやめている間なら、状態を変えずに run を替える", state: publication.StateStopping},
		{
			name:    "公開していなければ ErrInvalidTransition",
			state:   publication.StateUnpublished,
			wantErr: publication.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := withState(tt.state)

			err := p.Unpublish()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Unpublish error = %v, want %v", err, tt.wantErr)
			}

			checkUnpublished(t, p, tt.state, tt.wantErr != nil)
		})
	}
}

func TestPublication_FinishUnpublish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		state       publication.State
		run         publication.RunID
		mapRevision int64
		wantErr     error
	}{
		{name: "公開をやめている今の run なら公開していないにする", state: publication.StateStopping, run: "run-1", mapRevision: 3},
		{name: "消した版が置いた版と同じでもよい", state: publication.StateStopping, run: "run-1", mapRevision: 2},
		{
			name: "古い run なら ErrInvalidTransition", state: publication.StateStopping, run: "run-0", mapRevision: 3,
			wantErr: publication.ErrInvalidTransition,
		},
		{
			name: "公開をやめていなければ ErrInvalidTransition", state: publication.StatePublished, run: "run-1",
			mapRevision: 3, wantErr: publication.ErrInvalidTransition,
		},
		{
			name: "消した版が置いた版より古ければ ErrInvalidTransition", state: publication.StateStopping, run: "run-1",
			mapRevision: 1, wantErr: publication.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := publication.Reconstruct(publication.Record{
				ProjectID:       projectID,
				State:           tt.state,
				Scope:           publication.ScopeAll,
				Viewer:          publication.ViewerLink,
				Slug:            "abcdefghijkl",
				RunID:           "run-1",
				MapRevision:     2,
				LastReflectedAt: time.UnixMilli(1_700_000_000_000),
			})

			err := p.FinishUnpublish(tt.run, tt.mapRevision)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FinishUnpublish error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if p.State() != publication.StateUnpublished || p.RunID() != "" || p.MapRevision() != tt.mapRevision ||
				p.Revision() != 1 || !p.LastReflectedAt().IsZero() {
				t.Errorf(
					"FinishUnpublish = 状態 %s・run %s・版 %d・置いた版 %d",
					p.State(),
					p.RunID(),
					p.Revision(),
					p.MapRevision(),
				)
			}
		})
	}
}

// checkUnpublished は、断ったなら記録を変えず（from のまま）、受けたなら新しい run で公開をやめているにしたことを確かめる。
func checkUnpublished(t *testing.T, p *publication.Publication, from publication.State, rejected bool) {
	t.Helper()

	if rejected {
		if p.State() != from || p.RunID() != "run-1" || p.Revision() != 0 {
			t.Errorf("断ったのに変わった: %+v", p)
		}

		return
	}

	if p.State() != publication.StateStopping || p.RunID() == "" || p.RunID() == "run-1" || p.Revision() != 1 {
		t.Errorf("Unpublish = 状態 %s・run %s・版 %d, want stopping・新しい run・1", p.State(), p.RunID(), p.Revision())
	}

	if p.InProgress() || !p.BlocksProjectDelete() {
		t.Errorf("InProgress = %v・BlocksProjectDelete = %v, want false・true", p.InProgress(), p.BlocksProjectDelete())
	}
}
