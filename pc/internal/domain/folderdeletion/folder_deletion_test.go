package folderdeletion_test

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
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

	got := folderdeletion.Reconstruct(folder, createdAt, 2)
	if got.Path() != folder || !got.CreatedAt().Equal(createdAt) || got.Attempts() != 2 {
		t.Errorf(
			"Reconstruct() = (%q, %v, %d), want (%q, %v, 2)",
			got.Path(), got.CreatedAt(), got.Attempts(), folder, createdAt,
		)
	}
}

func TestFolderDeletion_CheckRemovable(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	for _, tt := range pathCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 保存した行は検証せずに戻すので、壊れた行も CheckRemovable で弾く
			d := folderdeletion.Reconstruct(tt.path, createdAt, 2)
			if err := d.CheckRemovable(); !errors.Is(err, tt.wantErr) {
				t.Errorf("CheckRemovable() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewForProject(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	sep := string(filepath.Separator)
	root := filepath.Join(sep, "Users", "a", "学習")
	otherID := "1c7d2e5f-9a4b-4d3c-8e2f-3a4b5c6d7e8f"

	id, err := project.ParseID(projectID)
	if err != nil {
		t.Fatalf("ParseID() error = %v", err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr error
	}{
		{name: "名前がそのプロジェクトの ID なら通る", path: filepath.Join(root, projectID)},
		{
			name:    "名前が別のプロジェクトの ID なら ErrInvalidPath",
			path:    filepath.Join(root, otherID),
			wantErr: folderdeletion.ErrInvalidPath,
		},
		{name: "作業フォルダそのものなら ErrInvalidPath", path: root, wantErr: folderdeletion.ErrInvalidPath},
		{
			name:    "名前が ID でも相対パスなら ErrInvalidPath",
			path:    filepath.Join("学習", projectID),
			wantErr: folderdeletion.ErrInvalidPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := folderdeletion.NewForProject(id, tt.path, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewForProject() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && (got.Path() != tt.path || !got.CreatedAt().Equal(now) || got.Attempts() != 0) {
				t.Errorf(
					"NewForProject() = (%q, %v, %d), want (%q, %v, 0)",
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

	folder := filepath.Join(string(filepath.Separator), "r", projectID)

	tests := []struct {
		name     string
		attempts int64
		want     int64
	}{
		{name: "0 から 1 に増える", attempts: 0, want: 1},
		{name: "上限の1つ手前から上限に増える", attempts: math.MaxInt64 - 1, want: math.MaxInt64},
		{name: "上限ならそれ以上は増えない", attempts: math.MaxInt64, want: math.MaxInt64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := folderdeletion.Reconstruct(folder, time.Time{}, tt.attempts)
			d.RecordFailure()

			if d.Attempts() != tt.want {
				t.Errorf("Attempts() = %d, want %d", d.Attempts(), tt.want)
			}
		})
	}
}

// pathCases は、New と CheckRemovable が同じ規則でパスを確かめることを見る表。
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
