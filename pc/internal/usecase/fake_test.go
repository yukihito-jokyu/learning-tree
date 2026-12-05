package usecase

import (
	"context"
	"errors"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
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
// Create と Remove は、作ったフォルダを created に持つ。
type fakeFolderClient struct {
	writable  []string
	called    int
	created   []string
	createErr error // 設定すると Create がこのエラーを返す
	removeErr error // 設定すると Remove がこのエラーを返す
}

func (c *fakeFolderClient) CheckWritable(_ context.Context, path string) error {
	c.called++

	if !slices.Contains(c.writable, path) {
		return errFake
	}

	return nil
}

func (c *fakeFolderClient) Create(_ context.Context, path string) error {
	if c.createErr != nil {
		return c.createErr
	}

	c.created = append(c.created, path)

	return nil
}

func (c *fakeFolderClient) Remove(_ context.Context, path string) error {
	if c.removeErr != nil {
		return c.removeErr
	}

	c.created = slices.DeleteFunc(c.created, func(p string) bool { return p == path })

	return nil
}

// fakeProjectRepository は、足したプロジェクトを順に持つ記録。List はこの順のまま返す。
type fakeProjectRepository struct {
	projects  []*project.Project
	updated   int   // Update で書き換えた回数
	err       error // 設定すると全メソッドがこのエラーを返す
	updateErr error // 設定すると Update がこのエラーを返す
}

func (r *fakeProjectRepository) Create(_ context.Context, p *project.Project) error {
	if r.err != nil {
		return r.err
	}

	r.projects = append(r.projects, p)

	return nil
}

func (r *fakeProjectRepository) FindByID(_ context.Context, id project.ID) (*project.Project, error) {
	if r.err != nil {
		return nil, r.err
	}

	for _, p := range r.projects {
		if p.ID() == id {
			// 記録から読むたびに別の値になるよう、写しを返す
			return reconstructCopy(p), nil
		}
	}

	return nil, project.ErrNotFound
}

func (r *fakeProjectRepository) Update(_ context.Context, p *project.Project) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	for i, saved := range r.projects {
		if saved.ID() != p.ID() {
			continue
		}

		if saved.Revision() != p.Revision()-1 {
			return ErrRevisionConflict
		}

		r.projects[i] = reconstructCopy(p)
		r.updated++

		return nil
	}

	return project.ErrNotFound
}

func (r *fakeProjectRepository) List(context.Context) ([]*project.Project, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.projects, nil
}

// fakeTxManager は、fn をそのまま呼ぶ。
type fakeTxManager struct{}

func (fakeTxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// reconstructCopy は、p と同じ値の別のプロジェクトを作る。
func reconstructCopy(p *project.Project) *project.Project {
	return project.Reconstruct(project.Record{
		ID:          p.ID(),
		Name:        p.Name(),
		Description: p.Description(),
		FolderPath:  p.FolderPath(),
		Voice:       p.Voice(),
		Revision:    p.Revision(),
		CreatedAt:   p.CreatedAt(),
		UpdatedAt:   p.UpdatedAt(),
		OpenedAt:    p.OpenedAt(),
	})
}
