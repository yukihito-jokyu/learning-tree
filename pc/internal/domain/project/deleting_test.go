package project_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// TestProject_StartDeleting は、公開中のプロジェクトを削除するときに削除中の印を付け、2度目は断ることを確かめる
// （本体の設計書の「プロジェクトを削除する」の許可状態。非公開にし終えるまで削除中として残すことは人が決めた（2026-12-09、
// #259 の質問で答えた）。印で持つことと、2度目を断ることは人が決めた（2026-12-10、PR #264 の質問で答えた））。
func TestProject_StartDeleting(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := base.Add(time.Hour)

	tests := []struct {
		name           string
		deletingAt     time.Time // 保存した削除中の印。ゼロは削除中でない
		wantDeletingAt time.Time
		wantErr        error
	}{
		{name: "削除中でなければ、今の時刻で削除中にする", wantDeletingAt: now},
		{
			name: "もう削除中なら ErrInvalidTransition を返し、印を変えない", deletingAt: base,
			wantDeletingAt: base, wantErr: project.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := project.Reconstruct(project.Record{
				ID: project.NewID(), Name: "線形代数", FolderPath: "/r/x", Revision: 2,
				CreatedAt: base, UpdatedAt: base, OpenedAt: base, DeletingAt: tt.deletingAt,
			})

			err := p.StartDeleting(now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("StartDeleting error = %v, want %v", err, tt.wantErr)
			}

			if !p.Deleting() || !p.DeletingAt().Equal(tt.wantDeletingAt) || p.Revision() != 2 {
				t.Errorf(
					"削除中 = %v・印 = %v・版 = %d, want true・%v・2（版は変えない）",
					p.Deleting(), p.DeletingAt(), p.Revision(), tt.wantDeletingAt,
				)
			}
		})
	}
}
