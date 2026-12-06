package usecase

import (
	"context"
	"errors"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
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
// Create と Remove は、作ったフォルダを created に持つ。RemoveAll は、消したフォルダを removedAll に持つ。
type fakeFolderClient struct {
	writable     []string
	called       int
	created      []string
	removedAll   []string
	createErr    error // 設定すると Create がこのエラーを返す
	removeErr    error // 設定すると Remove がこのエラーを返す
	removeAllErr error // 設定すると RemoveAll がこのエラーを返す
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

func (c *fakeFolderClient) RemoveAll(_ context.Context, path string) error {
	if c.removeAllErr != nil {
		return c.removeAllErr
	}

	c.removedAll = append(c.removedAll, path)

	return nil
}

// fakeFolderDeletionRepository は、後で消すフォルダを順に持つ記録。
type fakeFolderDeletionRepository struct {
	deletions   []*folderdeletion.FolderDeletion
	createdInTx int   // recordingTxManager のトランザクションの中で Create を呼んだ回数
	err         error // 設定すると全メソッドがこのエラーを返す
	createErr   error // 設定すると Create がこのエラーを返す
}

func (r *fakeFolderDeletionRepository) Create(ctx context.Context, d *folderdeletion.FolderDeletion) error {
	if inTx(ctx) {
		r.createdInTx++
	}

	if r.err != nil {
		return r.err
	}

	if r.createErr != nil {
		return r.createErr
	}

	r.deletions = append(r.deletions, folderdeletion.Reconstruct(d.Path(), d.CreatedAt(), d.Attempts()))

	return nil
}

func (r *fakeFolderDeletionRepository) List(context.Context) ([]*folderdeletion.FolderDeletion, error) {
	if r.err != nil {
		return nil, r.err
	}

	out := make([]*folderdeletion.FolderDeletion, 0, len(r.deletions))
	for _, d := range r.deletions {
		out = append(out, folderdeletion.Reconstruct(d.Path(), d.CreatedAt(), d.Attempts()))
	}

	return out, nil
}

func (r *fakeFolderDeletionRepository) Update(_ context.Context, d *folderdeletion.FolderDeletion) error {
	if r.err != nil {
		return r.err
	}

	for i, saved := range r.deletions {
		if saved.Path() == d.Path() {
			r.deletions[i] = folderdeletion.Reconstruct(d.Path(), d.CreatedAt(), d.Attempts())

			return nil
		}
	}

	return folderdeletion.ErrNotFound
}

func (r *fakeFolderDeletionRepository) Delete(_ context.Context, path string) error {
	if r.err != nil {
		return r.err
	}

	n := len(r.deletions)

	r.deletions = slices.DeleteFunc(
		r.deletions,
		func(d *folderdeletion.FolderDeletion) bool { return d.Path() == path },
	)
	if len(r.deletions) == n {
		return folderdeletion.ErrNotFound
	}

	return nil
}

// fakeProjectRepository は、足したプロジェクトを順に持つ記録。List はこの順のまま返す。
type fakeProjectRepository struct {
	projects         []*project.Project
	createdOutsideTx int   // recordingTxManager のトランザクションの外で Create を呼んだ回数
	updated          int   // Update で書き換えた回数
	err              error // 設定すると全メソッドがこのエラーを返す
	updateErr        error // 設定すると Update がこのエラーを返す
	deleteErr        error // 設定すると Delete がこのエラーを返す
	// defaultNames は、テンプレートごとの、それを既定にしているプロジェクトの名前
	defaultNames map[template.ID][]string
}

func (r *fakeProjectRepository) Create(ctx context.Context, p *project.Project) error {
	if !inTx(ctx) {
		r.createdOutsideTx++
	}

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

func (r *fakeProjectRepository) Delete(_ context.Context, id project.ID) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}

	n := len(r.projects)

	r.projects = slices.DeleteFunc(r.projects, func(p *project.Project) bool { return p.ID() == id })
	if len(r.projects) == n {
		return project.ErrNotFound
	}

	return nil
}

func (r *fakeProjectRepository) ListNamesByDefaultTemplate(_ context.Context, id template.ID) ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.defaultNames[id], nil
}

// fakeTxManager は、fn をそのまま呼ぶ。
type fakeTxManager struct{}

func (fakeTxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// inTxKey は、recordingTxManager が fn に渡す ctx に付ける、トランザクションの中の印。
type inTxKey struct{}

// recordingTxManager は、トランザクションの中の印を付けた ctx で fn を呼ぶ。
// commitErr を設定すると、fn が成功した後にそれを返す（確定の失敗）。
type recordingTxManager struct {
	commitErr error
}

func (m recordingTxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if err := fn(context.WithValue(ctx, inTxKey{}, true)); err != nil {
		return err
	}

	return m.commitErr
}

// inTx は、ctx が recordingTxManager のトランザクションの中かを返す。
func inTx(ctx context.Context) bool {
	v, _ := ctx.Value(inTxKey{}).(bool)

	return v
}

// reconstructCopy は、p と同じ値の別のプロジェクトを作る。
func reconstructCopy(p *project.Project) *project.Project {
	return project.Reconstruct(project.Record{
		ID:                      p.ID(),
		Name:                    p.Name(),
		Description:             p.Description(),
		FolderPath:              p.FolderPath(),
		DefaultRootTemplateID:   p.DefaultTemplates().Root(),
		DefaultDeriveTemplateID: p.DefaultTemplates().Derive(),
		Voice:                   p.Voice(),
		Revision:                p.Revision(),
		CreatedAt:               p.CreatedAt(),
		UpdatedAt:               p.UpdatedAt(),
		OpenedAt:                p.OpenedAt(),
	})
}

// fakeTemplateRepository は、足したテンプレートを順に持つ記録。List はこの順のまま返す。
type fakeTemplateRepository struct {
	templates      []*template.Template
	foundOutsideTx int   // recordingTxManager のトランザクションの外で FindByID を呼んだ回数
	updated        int   // Update で書き換えた回数
	err            error // 設定すると全メソッドがこのエラーを返す
	updateErr      error // 設定すると Update がこのエラーを返す
	createErr      error // 設定すると Create がこのエラーを返す
	deleteErr      error // 設定すると Delete がこのエラーを返す
}

func (r *fakeTemplateRepository) Create(_ context.Context, t *template.Template) error {
	if r.err != nil {
		return r.err
	}

	if r.createErr != nil {
		return r.createErr
	}

	r.templates = append(r.templates, t)

	return nil
}

func (r *fakeTemplateRepository) FindByID(ctx context.Context, id template.ID) (*template.Template, error) {
	if !inTx(ctx) {
		r.foundOutsideTx++
	}

	if r.err != nil {
		return nil, r.err
	}

	for _, t := range r.templates {
		if t.ID() == id {
			// 記録から読むたびに別の値になるよう、写しを返す
			return reconstructTemplateCopy(t), nil
		}
	}

	return nil, template.ErrNotFound
}

func (r *fakeTemplateRepository) Update(_ context.Context, t *template.Template) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	for i, saved := range r.templates {
		if saved.ID() != t.ID() {
			continue
		}

		if saved.Revision() != t.Revision()-1 {
			return ErrRevisionConflict
		}

		r.templates[i] = reconstructTemplateCopy(t)
		r.updated++

		return nil
	}

	return template.ErrNotFound
}

func (r *fakeTemplateRepository) List(context.Context) ([]*template.Template, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.templates, nil
}

func (r *fakeTemplateRepository) Delete(_ context.Context, id template.ID) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}

	n := len(r.templates)

	r.templates = slices.DeleteFunc(r.templates, func(t *template.Template) bool { return t.ID() == id })
	if len(r.templates) == n {
		return template.ErrNotFound
	}

	return nil
}

// reconstructTemplateCopy は、t と同じ値の別のテンプレートを作る。
func reconstructTemplateCopy(t *template.Template) *template.Template {
	return template.Reconstruct(template.Record{
		ID:          t.ID(),
		Kind:        t.Kind(),
		Name:        t.Name(),
		Description: t.Description(),
		LengthLabel: t.LengthLabel(),
		Body:        t.Body(),
		State:       t.State(),
		Revision:    t.Revision(),
		CreatedAt:   t.CreatedAt(),
		UpdatedAt:   t.UpdatedAt(),
	})
}

// fakeVideoRepository は、足した動画を順に持つ記録。
// LatestRootTitle は latestRootTitle を、CountByProject は roots と derived を返す。
type fakeVideoRepository struct {
	videos           []*video.Video
	createdOutsideTx int // recordingTxManager のトランザクションの外で Create を呼んだ回数
	latestRootTitle  string
	roots, derived   int64
	err              error // 設定すると全メソッドがこのエラーを返す
	createErr        error // 設定すると Create がこのエラーを返す
}

func (r *fakeVideoRepository) Create(ctx context.Context, v *video.Video) error {
	if !inTx(ctx) {
		r.createdOutsideTx++
	}

	if r.err != nil {
		return r.err
	}

	if r.createErr != nil {
		return r.createErr
	}

	r.videos = append(r.videos, v)

	return nil
}

func (r *fakeVideoRepository) LatestRootTitle(context.Context, project.ID) (string, error) {
	if r.err != nil {
		return "", r.err
	}

	return r.latestRootTitle, nil
}

func (r *fakeVideoRepository) CountByProject(context.Context, project.ID) (int64, int64, error) {
	if r.err != nil {
		return 0, 0, r.err
	}

	return r.roots, r.derived, nil
}

// fakeRequestRepository は、足した依頼を順に持つ記録。
// MaxQueuePosition は maxPosition を、ListStatesByProject は states を、ListQueue は queued を返す。
type fakeRequestRepository struct {
	requests         []*request.Request
	queued           []QueuedRequest
	createdOutsideTx int // recordingTxManager のトランザクションの外で Create を呼んだ回数
	maxPosition      int64
	states           []request.State
	err              error // 設定すると全メソッドがこのエラーを返す
	createErr        error // 設定すると Create がこのエラーを返す
}

func (r *fakeRequestRepository) Create(ctx context.Context, req *request.Request) error {
	if !inTx(ctx) {
		r.createdOutsideTx++
	}

	if r.err != nil {
		return r.err
	}

	if r.createErr != nil {
		return r.createErr
	}

	r.requests = append(r.requests, req)

	return nil
}

func (r *fakeRequestRepository) MaxQueuePosition(context.Context) (int64, error) {
	if r.err != nil {
		return 0, r.err
	}

	return r.maxPosition, nil
}

func (r *fakeRequestRepository) ListStatesByProject(context.Context, project.ID) ([]request.State, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.states, nil
}

func (r *fakeRequestRepository) ListQueue(context.Context) ([]QueuedRequest, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.queued, nil
}

// fakeNotifier は、呼んだ知らせを「<知らせの名前>:<ID>」の形で順に覚え、トランザクションの中で呼んだ回数を数える。
type fakeNotifier struct {
	calls      []string
	calledInTx int
}

func (n *fakeNotifier) QueueChanged(ctx context.Context, requestID string) {
	n.record(ctx, "queue_changed:"+requestID)
}

func (n *fakeNotifier) MapChanged(ctx context.Context, projectID string) {
	n.record(ctx, "map_changed:"+projectID)
}

func (n *fakeNotifier) record(ctx context.Context, call string) {
	if inTx(ctx) {
		n.calledInTx++
	}

	n.calls = append(n.calls, call)
}
