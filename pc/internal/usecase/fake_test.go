package usecase

import (
	"context"
	"errors"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

// errFake は、fake が返す失敗。
var errFake = errors.New("fake failure")

// fakeAppSettingRepository は、名前ごとに値を持つ設定の記録。
type fakeAppSettingRepository struct {
	settings map[string]string
	err      error // 設定すると全メソッドがこのエラーを返す
}

func (r *fakeAppSettingRepository) List(context.Context) ([]*appsetting.AppSetting, error) {
	if r.err != nil {
		return nil, r.err
	}

	keys := make([]string, 0, len(r.settings))
	for k := range r.settings {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	out := make([]*appsetting.AppSetting, 0, len(keys))
	for _, k := range keys {
		out = append(out, appsetting.Reconstruct(k, r.settings[k]))
	}

	return out, nil
}

func (r *fakeAppSettingRepository) Save(_ context.Context, s *appsetting.AppSetting) error {
	if r.err != nil {
		return r.err
	}

	r.settings[s.Key().String()] = s.Value()

	return nil
}

// fakeFolderClient は、writable に入れたパスだけを書き込める既存のフォルダとみなす。
type fakeFolderClient struct {
	writable []string
	called   int
}

func (c *fakeFolderClient) CheckWritable(_ context.Context, path string) error {
	c.called++

	if !slices.Contains(c.writable, path) {
		return errFake
	}

	return nil
}
