// Package usecase は、画面とスマホから呼ぶ処理の手順を書く。外とのやりとりは port.go の interface を通す。
package usecase

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

// AppSettingRepository はアプリの設定の記録。
type AppSettingRepository interface {
	List(ctx context.Context) ([]*appsetting.AppSetting, error)
	Save(ctx context.Context, s *appsetting.AppSetting) error
}

// FolderClient は OS のフォルダを調べる。
type FolderClient interface {
	// CheckWritable は、path が既存のフォルダで書き込めるかを調べ、そうでなければエラーを返す。
	CheckWritable(ctx context.Context, path string) error
}
