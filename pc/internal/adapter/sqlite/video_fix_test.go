// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestVideoRepository_UpdateContent(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)

	tests := []struct {
		name         string
		savedVersion int64 // 保存してある版。読んだ版（1）と違えば別の変更が先に保存されたことになる
		wantErr      error
	}{
		{name: "内容の版・長さ・ナレーションの声・版・時刻を書き換える", savedVersion: 1},
		{name: "保存してある版が違えば ErrRevisionConflict で変えない", savedVersion: 2, wantErr: usecase.ErrRevisionConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newReparentSetup(t, base)
			execOrFatal(t, s.db, `UPDATE videos SET content_revision = 1 WHERE id = ?`, s.oldParent.String())

			v := s.find(t, s.oldParent)
			v.NarrateWith(voice.FromSettings("voicevox:3", ""))

			if _, err := v.MarkVoiceRemade(61000, now); err != nil {
				t.Fatal(err)
			}

			execOrFatal(t, s.db, `UPDATE videos SET revision = ? WHERE id = ?`, tt.savedVersion, s.oldParent.String())

			if err := s.repo.UpdateContent(t.Context(), v); !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateContent() error = %v, wantErr %v", err, tt.wantErr)
			}

			got := s.find(t, s.oldParent)

			want := fmt.Sprint(2, 61000, 2, now.UnixMilli(), "voicevox:3")
			if tt.wantErr != nil {
				want = fmt.Sprint(1, 60000, tt.savedVersion, base.UnixMilli(), "")
			}

			have := fmt.Sprint(
				got.ContentRevision(),
				got.DurationMs(),
				got.Revision(),
				got.UpdatedAt().UnixMilli(),
				got.Voice(),
			)
			if have != want {
				t.Errorf("保存した動画（内容の版・長さ・版・時刻・声） = %s, want %s", have, want)
			}
		})
	}
}

func TestVideoRepository_MarkCutCheckNeeded(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)

	tests := []struct {
		name         string
		savedCheck   int // 子の派生に保存してある印
		wantRevision int64
		wantUpdated  time.Time
	}{
		{name: "印の無い子の派生に印を付け、版と時刻を上げる", savedCheck: 0, wantRevision: 2, wantUpdated: now},
		{name: "もう印のある子の派生は変えない", savedCheck: 1, wantRevision: 1, wantUpdated: base},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newReparentSetup(t, base)
			execOrFatal(
				t,
				s.db,
				`UPDATE videos SET needs_cut_check = ? WHERE id = ?`,
				tt.savedCheck,
				s.derived.String(),
			)

			if err := s.repo.MarkCutCheckNeeded(t.Context(), s.oldParent, now); err != nil {
				t.Fatalf("MarkCutCheckNeeded() error = %v", err)
			}

			got := s.find(t, s.derived)
			if !got.NeedsCutCheck() || got.Revision() != tt.wantRevision || !got.UpdatedAt().Equal(tt.wantUpdated) {
				t.Errorf("子の派生 = 印 %v 版 %d %v, want 印付き 版 %d %v",
					got.NeedsCutCheck(), got.Revision(), got.UpdatedAt(), tt.wantRevision, tt.wantUpdated)
			}

			if other := s.find(t, s.newParent); other.NeedsCutCheck() || other.Revision() != 1 {
				t.Errorf("ほかの動画 = 印 %v 版 %d, want 変えない", other.NeedsCutCheck(), other.Revision())
			}
		})
	}
}
