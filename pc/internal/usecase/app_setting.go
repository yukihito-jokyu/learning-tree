package usecase

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

// UpdateAppSettingInput は、設定を1つ保存するときの入力。
type UpdateAppSettingInput struct {
	Key   string
	Value string
}

// AppSettingOutput は、設定の1つ。
type AppSettingOutput struct {
	Key   string
	Value string
}

// AppSettingListOutput は、保存してある設定の一覧。
type AppSettingListOutput struct {
	Items []AppSettingOutput
}

// AppSettingUsecase はアプリの設定の操作。
type AppSettingUsecase struct {
	settings AppSettingRepository
	folders  FolderClient
}

// NewAppSettingUsecase は AppSettingUsecase を作る。
func NewAppSettingUsecase(settings AppSettingRepository, folders FolderClient) *AppSettingUsecase {
	return &AppSettingUsecase{settings: settings, folders: folders}
}

// List は、保存してある設定をすべて返す（設計書の「記録を読み取る」の op=settings）。
func (uc *AppSettingUsecase) List(ctx context.Context) (*AppSettingListOutput, error) {
	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	items := make([]AppSettingOutput, 0, len(settings))
	for _, s := range settings {
		items = append(items, newAppSettingOutput(s))
	}

	return &AppSettingListOutput{Items: items}, nil
}

// Update は、設定を1つ検査して保存する（設計書の「設定を保存する」）。
// 検査は、名前・値の形・projects_root なら書き込める既存のフォルダか、の順に行う。
func (uc *AppSettingUsecase) Update(ctx context.Context, in UpdateAppSettingInput) (*AppSettingOutput, error) {
	s, err := appsetting.New(in.Key, in.Value)
	if err != nil {
		return nil, err
	}

	if s.Key() == appsetting.KeyProjectsRoot {
		if err := uc.folders.CheckWritable(ctx, s.Value()); err != nil {
			return nil, fmt.Errorf("%w: %w", appsetting.ErrInvalidValue, err)
		}
	}

	if err := uc.settings.Save(ctx, s); err != nil {
		return nil, fmt.Errorf("save app setting: %w", err)
	}

	out := newAppSettingOutput(s)

	return &out, nil
}

func newAppSettingOutput(s *appsetting.AppSetting) AppSettingOutput {
	return AppSettingOutput{Key: s.Key().String(), Value: s.Value()}
}
