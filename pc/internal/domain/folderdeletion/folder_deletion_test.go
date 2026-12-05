package folderdeletion_test

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
)

const projectID = "0b6c1d4e-8f3a-4c2b-9d1e-2f3a4b5c6d7e"

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	for _, tt := range pathCases() {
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

func TestReconstruct(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	folder := filepath.Join(string(filepath.Separator), "r", projectID)

	type testCase struct {
		name     string
		path     string
		attempts int64
		wantErr  error
	}

	tests := []testCase{
		{name: "消せなかった回数の上限まで戻せる", path: folder, attempts: math.MaxInt64},
		{
			name:     "消せなかった回数が負なら ErrInvalidAttempts",
			path:     folder,
			attempts: -1,
			wantErr:  folderdeletion.ErrInvalidAttempts,
		},
	}
	for _, c := range pathCases() {
		tests = append(tests, testCase{name: c.name, path: c.path, attempts: 2, wantErr: c.wantErr})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := folderdeletion.Reconstruct(
				folderdeletion.Record{Path: tt.path, CreatedAt: createdAt, Attempts: tt.attempts},
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Reconstruct() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Path() != tt.path || !got.CreatedAt().Equal(createdAt) || got.Attempts() != tt.attempts {
				t.Errorf(
					"Reconstruct() = (%q, %v, %d), want (%q, %v, %d)",
					got.Path(), got.CreatedAt(), got.Attempts(), tt.path, createdAt, tt.attempts,
				)
			}
		})
	}
}

// pathCases は、New と Reconstruct が同じ規則でパスを確かめることを見る表。
func pathCases() []struct {
	name    string
	path    string
	wantErr error
} {
	sep := string(filepath.Separator)
	root := filepath.Join(sep, "Users", "a", "学習")
	folder := filepath.Join(root, projectID)

	return []struct {
		name    string
		path    string
		wantErr error
	}{
		{name: "作業フォルダの下のプロジェクトの ID のフォルダなら通る", path: folder},
		{name: "作業フォルダの外でも、名前がプロジェクトの ID なら通る（作業フォルダは変えられるため）", path: filepath.Join(sep, "old", projectID)},
		{name: "空なら ErrInvalidPath", path: "", wantErr: folderdeletion.ErrInvalidPath},
		{name: "相対パスなら ErrInvalidPath", path: filepath.Join("学習", projectID), wantErr: folderdeletion.ErrInvalidPath},
		{name: "末尾に区切りがあれば ErrInvalidPath", path: folder + sep, wantErr: folderdeletion.ErrInvalidPath},
		{name: "整っていない（.. を含む）なら ErrInvalidPath", path: folder + sep + "..", wantErr: folderdeletion.ErrInvalidPath},
		{name: "ファイルシステムの根なら ErrInvalidPath", path: sep, wantErr: folderdeletion.ErrInvalidPath},
		{name: "作業フォルダそのものなら ErrInvalidPath", path: root, wantErr: folderdeletion.ErrInvalidPath},
		{
			name:    "作業フォルダの外の関係のないフォルダなら ErrInvalidPath",
			path:    filepath.Join(sep, "Users", "a"),
			wantErr: folderdeletion.ErrInvalidPath,
		},
		{
			name:    "名前が UUID でなければ ErrInvalidPath",
			path:    filepath.Join(root, "notes"),
			wantErr: folderdeletion.ErrInvalidPath,
		},
		{
			name:    "名前が大文字の UUID なら ErrInvalidPath（ID は小文字で作る）",
			path:    filepath.Join(root, strings.ToUpper(projectID)),
			wantErr: folderdeletion.ErrInvalidPath,
		},
		{
			name:    "名前がハイフンの無い UUID なら ErrInvalidPath",
			path:    filepath.Join(root, strings.ReplaceAll(projectID, "-", "")),
			wantErr: folderdeletion.ErrInvalidPath,
		},
	}
}
