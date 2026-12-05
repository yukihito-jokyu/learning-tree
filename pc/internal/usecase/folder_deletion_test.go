package usecase

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
)

func TestFolderDeletionUsecase_Retry(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	folderA := "/r/0b6c1d4e-8f3a-4c2b-9d1e-2f3a4b5c6d7e"
	folderB := "/r/1c7d2e5f-9a4b-4d3c-8e2f-3a4b5c6d7e8f"
	saved := func() []*folderdeletion.FolderDeletion {
		return []*folderdeletion.FolderDeletion{
			folderdeletion.Reconstruct(folderA, base, 0),
			folderdeletion.Reconstruct(folderB, base, 2),
		}
	}

	tests := []struct {
		name         string
		saved        []*folderdeletion.FolderDeletion
		repoErr      error
		removeAllErr error
		wantRemoved  []string
		wantLeft     map[string]int64 // 残った行のパスと、消せなかった回数
		wantErr      error
	}{
		{
			name:        "記録したフォルダを順に中身ごと消し、行も消す",
			saved:       saved(),
			wantRemoved: []string{folderA, folderB},
			wantLeft:    map[string]int64{},
		},
		{
			name:         "消せなかったフォルダは回数を1増やして行を残し、理由を返す",
			saved:        saved(),
			removeAllErr: errRemove,
			wantLeft:     map[string]int64{folderA: 1, folderB: 3},
			wantErr:      errRemove,
		},
		{
			name: "パスがプロジェクトのフォルダの形でない行は、消さずに回数を1増やして残し、ほかの行は消す",
			saved: []*folderdeletion.FolderDeletion{
				folderdeletion.Reconstruct("/r", base, 0),
				folderdeletion.Reconstruct(folderA, base, 0),
				folderdeletion.Reconstruct("/r/notes", base, 4),
			},
			wantRemoved: []string{folderA},
			wantLeft:    map[string]int64{"/r": 1, "/r/notes": 5},
			wantErr:     folderdeletion.ErrInvalidPath,
		},
		{name: "記録が無ければ何もしない", wantLeft: map[string]int64{}},
		{name: "一覧を読めなければエラーを包んで返す", repoErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			folders := &fakeFolderClient{removeAllErr: tt.removeAllErr}
			deletions := &fakeFolderDeletionRepository{deletions: tt.saved, err: tt.repoErr}
			uc := NewFolderDeletionUsecase(folders, deletions)

			err := uc.Retry(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Retry() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !slices.Equal(folders.removedAll, tt.wantRemoved) {
				t.Errorf("中身ごと消したフォルダ = %v, want %v", folders.removedAll, tt.wantRemoved)
			}

			if tt.repoErr != nil {
				return
			}

			checkLeft(t, deletions, tt.wantLeft)
		})
	}
}

// checkLeft は、後で消すフォルダに残った行が、want のパスと消せなかった回数にちょうど合うことを確かめる。
func checkLeft(t *testing.T, deletions *fakeFolderDeletionRepository, want map[string]int64) {
	t.Helper()

	left := map[string]int64{}
	for _, d := range deletions.deletions {
		left[d.Path()] = d.Attempts()
	}

	if !maps.Equal(left, want) {
		t.Errorf("残った行 = %v, want %v", left, want)
	}
}
