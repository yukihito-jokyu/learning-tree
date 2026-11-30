// Package wails は、画面から呼ぶ中核の入口（Wails のサービス）。
package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// appSettingUsecase は AppSettingService が使うアプリの設定の操作。
type appSettingUsecase interface {
	List(ctx context.Context) (*usecase.AppSettingListOutput, error)
	Update(ctx context.Context, in usecase.UpdateAppSettingInput) (*usecase.AppSettingOutput, error)
}

// AppSettingService は画面から呼ぶアプリの設定の操作。
type AppSettingService struct {
	uc appSettingUsecase
}

// NewAppSettingService は AppSettingService を作る。
func NewAppSettingService(uc appSettingUsecase) *AppSettingService {
	return &AppSettingService{uc: uc}
}

// List は保存してある設定をすべて返す（設計書の「記録を読み取る」の op=settings）。
func (s *AppSettingService) List(ctx context.Context) (*AppSettingListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := AppSettingListResponse{Items: make([]AppSettingResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, newAppSettingResponse(item))
	}

	return &res, nil
}

// Update は設定を1つ保存する（設計書の「設定を保存する」）。
func (s *AppSettingService) Update(ctx context.Context, req UpdateAppSettingRequest) (*AppSettingResponse, error) {
	out, err := s.uc.Update(ctx, usecase.UpdateAppSettingInput{Key: req.Key, Value: req.Value})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := newAppSettingResponse(*out)

	return &res, nil
}
