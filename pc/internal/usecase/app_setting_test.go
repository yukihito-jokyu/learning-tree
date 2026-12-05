package usecase

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

const (
	folderA = "/Users/a/学習"
	folderB = "/Users/a/別の学習"
)

func TestAppSettingUsecase_List(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		saved   map[string]string
		repoErr error
		want    AppSettingListOutput
		wantErr error
	}{
		{
			// flow:#13/E7
			name:  "projects_root を保存していないと、projects_root のない一覧が返る",
			saved: map[string]string{},
			want:  AppSettingListOutput{Items: []AppSettingOutput{}},
		},
		{
			name:  "保存してある設定が返る",
			saved: map[string]string{"projects_root": folderA},
			want:  AppSettingListOutput{Items: []AppSettingOutput{{Key: "projects_root", Value: folderA}}},
		},
		{
			name:    "記録を読めないと、エラーを包んで返す",
			saved:   map[string]string{},
			repoErr: errFake,
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved, err: tt.repoErr}
			uc := NewAppSettingUsecase(repo, &fakeFolderClient{})

			got, err := uc.List(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if len(got.Items) != len(tt.want.Items) || (len(got.Items) > 0 && got.Items[0] != tt.want.Items[0]) {
				t.Errorf("List() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAppSettingUsecase_Update(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		saved      map[string]string
		repoErr    error
		input      UpdateAppSettingInput
		want       AppSettingOutput
		wantSaved  map[string]string
		wantCalled int // フォルダを調べた回数
		wantErr    error
		wantCode   string // DescribeError(err, "SAVE_FAILED") のコード
	}{
		{
			// flow:#13/E8
			name:       "書き込める既存のフォルダの絶対パスなら保存し、保存した値を返す",
			saved:      map[string]string{},
			input:      UpdateAppSettingInput{Key: "projects_root", Value: folderA},
			want:       AppSettingOutput{Key: "projects_root", Value: folderA},
			wantSaved:  map[string]string{"projects_root": folderA},
			wantCalled: 1,
		},
		{
			name:       "保存したあとに別のフォルダで保存し直すと、新しい値に置き換わる",
			saved:      map[string]string{"projects_root": folderA},
			input:      UpdateAppSettingInput{Key: "projects_root", Value: folderB},
			want:       AppSettingOutput{Key: "projects_root", Value: folderB},
			wantSaved:  map[string]string{"projects_root": folderB},
			wantCalled: 1,
		},
		{
			// E11〜E13（ない・ファイル・書き込めない）の見分けは adapter/folder のテストで確かめる
			name:       "フォルダを調べて書き込めないと、INVALID_INPUT（value）になり、保存しない",
			saved:      map[string]string{},
			input:      UpdateAppSettingInput{Key: "projects_root", Value: "/missing"},
			wantSaved:  map[string]string{},
			wantCalled: 1,
			wantErr:    appsetting.ErrInvalidValue,
			wantCode:   "APP_SETTING_INVALID_VALUE",
		},
		{
			name:       "値が1001文字なら、フォルダを調べる前に INVALID_INPUT（value）になる",
			saved:      map[string]string{},
			input:      UpdateAppSettingInput{Key: "projects_root", Value: "/" + strings.Repeat("あ", 1000)},
			wantSaved:  map[string]string{},
			wantCalled: 0,
			wantErr:    appsetting.ErrInvalidValue,
			wantCode:   "APP_SETTING_INVALID_VALUE",
		},
		{
			name:      "theme に dark を渡すと、フォルダを調べずに保存し、保存した値を返す",
			saved:     map[string]string{"projects_root": folderA, "theme": "light"},
			input:     UpdateAppSettingInput{Key: "theme", Value: "dark"},
			want:      AppSettingOutput{Key: "theme", Value: "dark"},
			wantSaved: map[string]string{"projects_root": folderA, "theme": "dark"},
		},
		{
			name:      "theme に決まった値にない auto を渡すと INVALID_INPUT（value）になり、保存しない",
			saved:     map[string]string{},
			input:     UpdateAppSettingInput{Key: "theme", Value: "auto"},
			wantSaved: map[string]string{},
			wantErr:   appsetting.ErrInvalidValue,
			wantCode:  "APP_SETTING_INVALID_VALUE",
		},
		{
			name:      "名前が relay_url（中核だけが書く名前）なら INVALID_INPUT（key）になり、保存しない",
			saved:     map[string]string{},
			input:     UpdateAppSettingInput{Key: "relay_url", Value: "wss://example.com"},
			wantSaved: map[string]string{},
			wantErr:   appsetting.ErrInvalidKey,
			wantCode:  "APP_SETTING_INVALID_KEY",
		},
		{
			// flow:#13/E18
			name:       "記録への書き込みが失敗すると、SAVE_FAILED になる",
			saved:      map[string]string{},
			repoErr:    errFake,
			input:      UpdateAppSettingInput{Key: "projects_root", Value: folderA},
			wantSaved:  map[string]string{},
			wantCalled: 1,
			wantErr:    errFake,
			wantCode:   "SAVE_FAILED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved, err: tt.repoErr}
			folders := &fakeFolderClient{writable: []string{folderA, folderB}}
			uc := NewAppSettingUsecase(repo, folders)

			got, err := uc.Update(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			checkUpdate(t, repo, folders, tt.wantSaved, tt.wantCalled)

			if tt.wantErr != nil {
				if info, _ := DescribeError(err, "SAVE_FAILED"); info.Code != tt.wantCode {
					t.Errorf("DescribeError() = %s, want %s", info.Code, tt.wantCode)
				}

				return
			}

			if *got != tt.want {
				t.Errorf("Update() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// checkUpdate は、記録に残った設定と、フォルダを調べた回数を確かめる。
func checkUpdate(
	t *testing.T,
	repo *fakeAppSettingRepository,
	folders *fakeFolderClient,
	wantSaved map[string]string,
	wantCalled int,
) {
	t.Helper()

	if !maps.Equal(repo.settings, wantSaved) {
		t.Errorf("記録 = %v, want %v", repo.settings, wantSaved)
	}

	if folders.called != wantCalled {
		t.Errorf("フォルダを調べた回数 = %d, want %d", folders.called, wantCalled)
	}
}
