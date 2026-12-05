package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.AppSettingRepository = (*AppSettingRepository)(nil)

// AppSettingRepository はアプリの設定の記録の SQLite での実装。
type AppSettingRepository struct {
	db *sql.DB
}

// NewAppSettingRepository は AppSettingRepository を作る。
func NewAppSettingRepository(db *sql.DB) *AppSettingRepository {
	return &AppSettingRepository{db: db}
}

// List は保存してある設定を名前の順に返す。
func (r *AppSettingRepository) List(ctx context.Context) ([]*appsetting.AppSetting, error) {
	const q = `
		SELECT
			key,
			value
		FROM app_settings
		ORDER BY key
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select app settings: %w", err)
	}

	settings, err := scanAppSettings(rows)

	return settings, errors.Join(err, closeRows(rows))
}

// Save は設定を1つ保存する。同じ名前の行があれば値を置き換える。
func (r *AppSettingRepository) Save(ctx context.Context, s *appsetting.AppSetting) error {
	const q = `
		INSERT INTO app_settings (
			key,
			value
		)
		VALUES (
			?,
			?
		)
		ON CONFLICT (key) DO UPDATE SET
			value = excluded.value
	`

	if _, err := conn(ctx, r.db).ExecContext(ctx, q, s.Key().String(), s.Value()); err != nil {
		return fmt.Errorf("upsert app setting: %w", err)
	}

	return nil
}

func scanAppSettings(rows *sql.Rows) ([]*appsetting.AppSetting, error) {
	settings := []*appsetting.AppSetting{}

	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("scan app setting: %w", err)
		}

		settings = append(settings, appsetting.Reconstruct(key, value))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read app settings: %w", err)
	}

	return settings, nil
}

func closeRows(rows *sql.Rows) error {
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close rows: %w", err)
	}

	return nil
}
