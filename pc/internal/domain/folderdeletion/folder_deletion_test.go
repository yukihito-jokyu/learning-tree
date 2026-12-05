package folderdeletion_test

import (
	"errors"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
)

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	root := string(filepath.Separator)
	folder := filepath.Join(root, "Users", "a", "学習", "0b6c1d4e-8f3a-4c2b-9d1e-2f3a4b5c6d7e")

	tests := []struct {
		name    string
		path    string
		wantErr error
	}{
		{name: "整えた絶対パスなら作れて、回数は 0", path: folder},
		{name: "空なら ErrInvalidPath", path: "", wantErr: folderdeletion.ErrInvalidPath},
		{name: "相対パスなら ErrInvalidPath", path: filepath.Join("学習", "a"), wantErr: folderdeletion.ErrInvalidPath},
		{
			name:    "整っていない（.. を含む）なら ErrInvalidPath",
			path:    folder + string(filepath.Separator) + "..",
			wantErr: folderdeletion.ErrInvalidPath,
		},
		{name: "ファイルシステムの根なら ErrInvalidPath", path: root, wantErr: folderdeletion.ErrInvalidPath},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := folderdeletion.New(tt.path, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Path() != tt.path || !got.CreatedAt().Equal(now) || got.Attempts() != 0 {
				t.Errorf(
					"New() = (%q, %v, %d), want (%q, %v, 0)",
					got.Path(),
					got.CreatedAt(),
					got.Attempts(),
					tt.path,
					now,
				)
			}
		})
	}
}

func TestFolderDeletion_RecordFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attempts int64
		want     int64
	}{
		{name: "消せなかった回数を1増やす", attempts: 0, want: 1},
		{name: "上限に達していたら増やさない", attempts: math.MaxInt64, want: math.MaxInt64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := folderdeletion.Reconstruct("/r/a", time.Time{}, tt.attempts)
			d.RecordFailure()

			if d.Attempts() != tt.want {
				t.Errorf("Attempts() = %d, want %d", d.Attempts(), tt.want)
			}
		})
	}
}
