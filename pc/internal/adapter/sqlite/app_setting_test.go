// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

func TestAppSettingRepository(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		saves []string // projects_root に順に保存する値
		want  []string // 読み直した projects_root の値（行の数だけ）
	}{
		{name: "何も保存していないと、空の一覧", saves: []string{}, want: []string{}},
		{name: "保存すると、その値が読める", saves: []string{"/Users/a/学習"}, want: []string{"/Users/a/学習"}},
		{
			// flow:#13/E9
			name:  "保存した後に別のフォルダで保存し直すと、新しい値に置き換わり、行は1つのまま",
			saves: []string{"/Users/a/学習", "/Users/a/別の学習"},
			want:  []string{"/Users/a/別の学習"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewAppSettingRepository(db)

			for _, v := range tt.saves {
				if err := repo.Save(t.Context(), appsetting.Reconstruct("projects_root", v)); err != nil {
					t.Fatalf("Save() error = %v", err)
				}
			}

			checkProjectsRoot(t, repo, tt.want)
		})
	}
}

// checkProjectsRoot は、読み直した一覧が projects_root の want の値だけかを確かめる。
func checkProjectsRoot(t *testing.T, repo *AppSettingRepository, want []string) {
	t.Helper()

	got, err := repo.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(got) != len(want) {
		t.Fatalf("List() の行の数 = %d, want %d", len(got), len(want))
	}

	for i, s := range got {
		if s.Key() != appsetting.KeyProjectsRoot || s.Value() != want[i] {
			t.Errorf("List()[%d] = (%s, %s), want (projects_root, %s)", i, s.Key(), s.Value(), want[i])
		}
	}
}
