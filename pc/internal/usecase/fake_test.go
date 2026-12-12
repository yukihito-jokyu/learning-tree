package usecase

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pairingcode"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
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
	// removeAllErrs は、パスごとに RemoveAll が返すエラー
	removeAllErrs map[string]error
	resolveErr    error // 設定すると ResolveInside がこのエラーを返す
	// removeAllHook を設定すると、RemoveAll の初めに呼ぶ（消した時点の様子を見るとき）
	removeAllHook func()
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
	if c.removeAllHook != nil {
		c.removeAllHook()
	}

	if c.removeAllErr != nil {
		return c.removeAllErr
	}

	if err := c.removeAllErrs[path]; err != nil {
		return err
	}

	c.removedAll = append(c.removedAll, path)

	return nil
}

// ResolveInside は、folder と rel をつないだパスを返す。
func (c *fakeFolderClient) ResolveInside(_ context.Context, folder, rel string) (string, error) {
	if c.resolveErr != nil {
		return "", c.resolveErr
	}

	return filepath.Join(folder, rel), nil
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
	// opened は UpdateOpenedAt で書いた、プロジェクトごとの最後に開いた時刻
	opened map[project.ID]time.Time
}

// UpdateOpenedAt は、持っているプロジェクトなら書いた時刻を opened に残す。無ければ project.ErrNotFound を返す。
func (r *fakeProjectRepository) UpdateOpenedAt(_ context.Context, id project.ID, openedAt time.Time) error {
	if r.err != nil {
		return r.err
	}

	for _, p := range r.projects {
		if p.ID() != id {
			continue
		}

		if r.opened == nil {
			r.opened = map[project.ID]time.Time{}
		}

		r.opened[id] = openedAt

		return nil
	}

	return project.ErrNotFound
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

// UpdateDeletingAt は、持っているプロジェクトの削除中の印を p のものにする。無ければ project.ErrNotFound を返す。
func (r *fakeProjectRepository) UpdateDeletingAt(_ context.Context, p *project.Project) error {
	if r.err != nil {
		return r.err
	}

	for i, saved := range r.projects {
		if saved.ID() == p.ID() {
			r.projects[i] = reconstructCopy(p)

			return nil
		}
	}

	return project.ErrNotFound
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
		DeletingAt:              p.DeletingAt(),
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
	usages         []TemplateUsage
	usagesErr      error // 設定すると ListUsages がこのエラーを返す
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

func (r *fakeTemplateRepository) ListUsages(context.Context) ([]TemplateUsage, error) {
	if r.usagesErr != nil {
		return nil, r.usagesErr
	}

	return r.usages, nil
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

// fakeConnectResult は、fakeAgentClient の Connect の1回分の結果。err が nil ならつながり、drop が閉じるか ctx が止まると部品が終わる。
// stopDelay は、ctx が止まってから部品が終わるまでの時間（本物の部品は止めるのに時間がかかる）。
// dropReason は、drop で終わったときに送る理由。空なら ReasonExited。
type fakeConnectResult struct {
	err        error
	drop       chan struct{}
	dropReason agentconnection.Reason
	stopDelay  time.Duration
}

// fakeAgentClient は、作成の AI ごとに決めた結果を順に返す。結果が尽きたら、ctx が止まるまで待つ（取り込みが長いときと同じ）。
// Models は、作成の AI ごとに models を返す。modelsErr があればそのエラーを返す。modelCalls は Models を呼んだ AI を順に残す。
type fakeAgentClient struct {
	mu         sync.Mutex
	results    map[agentconnection.Agent][]fakeConnectResult
	calls      map[agentconnection.Agent]int
	exited     map[agentconnection.Agent][]chan struct{} // つながった部品の、終わると閉じるチャネル
	models     map[agentconnection.Agent][]agentconnection.Model
	modelsErr  map[agentconnection.Agent]error
	modelCalls []agentconnection.Agent
}

func newFakeAgentClient(results map[agentconnection.Agent][]fakeConnectResult) *fakeAgentClient {
	return &fakeAgentClient{
		results: results,
		calls:   map[agentconnection.Agent]int{agentconnection.AgentClaudeCode: 0, agentconnection.AgentCodex: 0},
		exited: map[agentconnection.Agent][]chan struct{}{
			agentconnection.AgentClaudeCode: nil,
			agentconnection.AgentCodex:      nil,
		},
	}
}

func (c *fakeAgentClient) Connect(
	ctx context.Context,
	agent agentconnection.Agent,
) (<-chan agentconnection.Reason, error) {
	c.mu.Lock()
	c.calls[agent]++

	if len(c.results[agent]) == 0 {
		c.mu.Unlock()
		<-ctx.Done()

		return nil, fmt.Errorf("connect: %w", ctx.Err())
	}

	r := c.results[agent][0]
	c.results[agent] = c.results[agent][1:]

	if r.err != nil {
		c.mu.Unlock()

		return nil, r.err
	}

	exited := make(chan struct{})
	c.exited[agent] = append(c.exited[agent], exited)
	c.mu.Unlock()

	drop := r.drop
	if drop == nil {
		drop = make(chan struct{})
	}

	reasons := make(chan agentconnection.Reason, 1)

	go func() {
		reason := agentconnection.ReasonExited

		select {
		case <-ctx.Done():
			time.Sleep(r.stopDelay)
		case <-drop:
			if r.dropReason != agentconnection.ReasonNone {
				reason = r.dropReason
			}
		}

		// 本物と同じく、部品が終わってから理由を送る
		close(exited)

		reasons <- reason

		close(reasons)
	}()

	return reasons, nil
}

func (c *fakeAgentClient) Models(_ context.Context, agent agentconnection.Agent) ([]agentconnection.Model, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.modelCalls = append(c.modelCalls, agent)

	if err := c.modelsErr[agent]; err != nil {
		return nil, err
	}

	return slices.Clone(c.models[agent]), nil
}

func (c *fakeAgentClient) modelCallCount(agent agentconnection.Agent) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	n := 0

	for _, a := range c.modelCalls {
		if a == agent {
			n++
		}
	}

	return n
}

func (c *fakeAgentClient) callCount(agent agentconnection.Agent) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.calls[agent]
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
	deleteErr        error // 設定すると DeleteMaking がこのエラーを返す
	renameErr        error // 設定すると Rename がこのエラーを返す
	softDeleteErr    error // 設定すると Delete がこのエラーを返す
	deleteGroupErr   error // 設定すると DeleteGroup がこのエラーを返す
	restoreErr       error // 設定すると Restore がこのエラーを返す
	reparentErr      error // 設定すると Reparent がこのエラーを返す
	mp4Err           error // 設定すると UpdateMP4Revision がこのエラーを返す
	contentErr       error // 設定すると UpdateContent がこのエラーを返す
	// mp4Hook を設定すると、UpdateMP4Revision の初めに呼ぶ（MP4 の命令の後、版を書く前に止めるテストに使う）。
	// UpdateMP4Revision は、SQLite と同じく止まった ctx では書かずに ctx の誤りを返す
	mp4Hook func()
	// cutChecked は MarkCutCheckNeeded で印を付けた親の ID を順に残す
	cutChecked []video.ID
	// deleted は DeleteMaking で消した動画の ID を順に残す
	deleted []video.ID
	// failed は ListFailedIDs が返す、作成の依頼が失敗している動画
	failed []video.ID
}

// ListFailedIDs は、failed のうち、そのプロジェクトの動画を返す。
func (r *fakeVideoRepository) ListFailedIDs(_ context.Context, projectID project.ID) ([]video.ID, error) {
	if r.err != nil {
		return nil, r.err
	}

	var ids []video.ID

	for _, v := range r.videos {
		if v.ProjectID() == projectID && slices.Contains(r.failed, v.ID()) {
			ids = append(ids, v.ID())
		}
	}

	return ids, nil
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

// ListByProject は、足した順のうち、そのプロジェクトの削除していない動画を写しで返す。
func (r *fakeVideoRepository) ListByProject(_ context.Context, projectID project.ID) ([]*video.Video, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*video.Video

	for _, v := range r.videos {
		if v.ProjectID() == projectID && v.State() != video.StateDeleted {
			out = append(out, copyVideo(v))
		}
	}

	return out, nil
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

func (r *fakeVideoRepository) FindByID(_ context.Context, id video.ID) (*video.Video, error) {
	if r.err != nil {
		return nil, r.err
	}

	for _, v := range r.videos {
		if v.ID() == id {
			return copyVideo(v), nil
		}
	}

	return nil, video.ErrNotFound
}

func (r *fakeVideoRepository) MarkReady(_ context.Context, v *video.Video) error {
	if r.err != nil {
		return r.err
	}

	for i, cur := range r.videos {
		if cur.ID() != v.ID() {
			continue
		}

		if cur.Revision() != v.Revision()-1 {
			return ErrRevisionConflict
		}

		r.videos[i] = copyVideo(v)

		return nil
	}

	return ErrRevisionConflict
}

// Rename は、版が v.Revision() - 1 の動画を v の写しに置き換える。版が違えば ErrRevisionConflict を返す。
func (r *fakeVideoRepository) Rename(_ context.Context, v *video.Video) error {
	if r.err != nil {
		return r.err
	}

	if r.renameErr != nil {
		return r.renameErr
	}

	i := slices.IndexFunc(r.videos, func(cur *video.Video) bool { return cur.ID() == v.ID() })
	if i < 0 || r.videos[i].Revision() != v.Revision()-1 {
		return ErrRevisionConflict
	}

	r.videos[i] = copyVideo(v)

	return nil
}

// UpdateMP4Revision は、完了の動画の最後に MP4 を書き出したときの内容の版を v のものにする。完了の動画が無ければ
// video.ErrNotFound を返す。
func (r *fakeVideoRepository) UpdateMP4Revision(ctx context.Context, v *video.Video) error {
	if r.mp4Hook != nil {
		r.mp4Hook()
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("update mp4 revision: %w", err)
	}

	if r.err != nil {
		return r.err
	}

	if r.mp4Err != nil {
		return r.mp4Err
	}

	i := slices.IndexFunc(
		r.videos,
		func(cur *video.Video) bool { return cur.ID() == v.ID() && cur.State() == video.StateReady },
	)
	if i < 0 {
		return video.ErrNotFound
	}

	r.videos[i] = copyVideo(v)

	return nil
}

// UpdateContent は、版が v.Revision() - 1 の動画を v の写しに置き換える。版が違えば ErrRevisionConflict を返す。
func (r *fakeVideoRepository) UpdateContent(_ context.Context, v *video.Video) error {
	if r.err != nil {
		return r.err
	}

	if r.contentErr != nil {
		return r.contentErr
	}

	i := slices.IndexFunc(r.videos, func(cur *video.Video) bool { return cur.ID() == v.ID() })
	if i < 0 || r.videos[i].Revision() != v.Revision()-1 {
		return ErrRevisionConflict
	}

	r.videos[i] = copyVideo(v)

	return nil
}

// MarkCutCheckNeeded は、親の ID を cutChecked に残す。
func (r *fakeVideoRepository) MarkCutCheckNeeded(_ context.Context, parentID video.ID, _ time.Time) error {
	if r.err != nil {
		return r.err
	}

	r.cutChecked = append(r.cutChecked, parentID)

	return nil
}

// DeleteMaking は、作成中の動画を videos から外し、ID を deleted に残す。作成中の動画が無ければ video.ErrNotFound を返す。
func (r *fakeVideoRepository) DeleteMaking(_ context.Context, id video.ID) error {
	if r.err != nil {
		return r.err
	}

	if r.deleteErr != nil {
		return r.deleteErr
	}

	i := slices.IndexFunc(r.videos, func(v *video.Video) bool { return v.ID() == id && v.State() == video.StateMaking })
	if i < 0 {
		return video.ErrNotFound
	}

	r.videos = slices.Delete(r.videos, i, i+1)
	r.deleted = append(r.deleted, id)

	return nil
}

// ListDescendants は、切り出し元をたどって、id の動画の削除していない子孫を足した順に写しで返す。削除済みの先はたどらない。
func (r *fakeVideoRepository) ListDescendants(_ context.Context, id video.ID) ([]*video.Video, error) {
	if r.err != nil {
		return nil, r.err
	}

	parents := map[video.ID]bool{id: true}

	var out []*video.Video

	for changed := true; changed; {
		changed = false

		for _, v := range r.videos {
			cut, ok := v.Cut()
			if !ok || !parents[cut.ParentID] || parents[v.ID()] || v.State() == video.StateDeleted {
				continue
			}

			parents[v.ID()] = true
			changed = true
		}
	}

	for _, v := range r.videos {
		if v.ID() != id && parents[v.ID()] {
			out = append(out, copyVideo(v))
		}
	}

	return out, nil
}

// Delete は、版が v.Revision() - 1 の動画を v の写しに置き換える。版が違えば ErrRevisionConflict を返す。
func (r *fakeVideoRepository) Delete(_ context.Context, v *video.Video) error {
	if r.err != nil {
		return r.err
	}

	if r.softDeleteErr != nil {
		return r.softDeleteErr
	}

	i := slices.IndexFunc(r.videos, func(cur *video.Video) bool { return cur.ID() == v.ID() })
	if i < 0 || r.videos[i].Revision() != v.Revision()-1 {
		return ErrRevisionConflict
	}

	r.videos[i] = copyVideo(v)

	return nil
}

// ListExpiredGroups は、削除した時刻が cutoff 以下のまとまりを、削除した順（同じ時刻なら足した順）に重ねずに返す。
func (r *fakeVideoRepository) ListExpiredGroups(_ context.Context, cutoff time.Time) ([]video.DeleteGroupID, error) {
	if r.err != nil {
		return nil, r.err
	}

	expired := slices.DeleteFunc(slices.Clone(r.videos), func(v *video.Video) bool {
		return v.State() != video.StateDeleted || v.DeletedAt().After(cutoff)
	})
	slices.SortStableFunc(expired, func(a, b *video.Video) int { return a.DeletedAt().Compare(b.DeletedAt()) })

	var groups []video.DeleteGroupID

	for _, v := range expired {
		if !slices.Contains(groups, v.DeleteGroupID()) {
			groups = append(groups, v.DeleteGroupID())
		}
	}

	return groups, nil
}

// ListGroupWithDescendants は、まとまりの動画と、切り出し元をたどった子孫（状態を問わない）を足した順に写しで返す。
func (r *fakeVideoRepository) ListGroupWithDescendants(
	_ context.Context,
	group video.DeleteGroupID,
) ([]*video.Video, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*video.Video

	for _, v := range r.videos {
		if r.inGroupTree(v, group) {
			out = append(out, copyVideo(v))
		}
	}

	return out, nil
}

// DeleteGroup は、まとまりの削除した時刻が cutoff 以下の動画と、その子孫を videos から外す（表の ON DELETE CASCADE と同じ）。
// 外す動画が無ければ video.ErrNotFound を返す。
func (r *fakeVideoRepository) DeleteGroup(_ context.Context, group video.DeleteGroupID, cutoff time.Time) error {
	if r.err != nil {
		return r.err
	}

	if r.deleteGroupErr != nil {
		return r.deleteGroupErr
	}

	if !slices.ContainsFunc(r.videos, func(v *video.Video) bool {
		return v.State() == video.StateDeleted && v.DeleteGroupID() == group && !v.DeletedAt().After(cutoff)
	}) {
		return video.ErrNotFound
	}

	// 外しながらたどると親を見失うので、先に外す動画を決める
	gone := map[video.ID]bool{}

	for _, v := range r.videos {
		if r.inGroupTree(v, group) {
			gone[v.ID()] = true
		}
	}

	r.videos = slices.DeleteFunc(r.videos, func(v *video.Video) bool { return gone[v.ID()] })

	return nil
}

// ListDeleted は、そのプロジェクトの削除済みの動画を、削除した時刻の新しい順（同じなら足した順）に写しで返す。
func (r *fakeVideoRepository) ListDeleted(_ context.Context, projectID project.ID) ([]*video.Video, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*video.Video

	for _, v := range r.videos {
		if v.ProjectID() == projectID && v.State() == video.StateDeleted {
			out = append(out, copyVideo(v))
		}
	}

	slices.SortStableFunc(out, func(a, b *video.Video) int { return b.DeletedAt().Compare(a.DeletedAt()) })

	return out, nil
}

// ListGroup は、削除のまとまりの動画を足した順に写しで返す。
func (r *fakeVideoRepository) ListGroup(_ context.Context, group video.DeleteGroupID) ([]*video.Video, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*video.Video

	for _, v := range r.videos {
		if v.DeleteGroupID() == group {
			out = append(out, copyVideo(v))
		}
	}

	return out, nil
}

// Restore は、版が v.Revision() - 1 の動画を v の写しに置き換える。版が違えば ErrRevisionConflict を返す。
func (r *fakeVideoRepository) Restore(_ context.Context, v *video.Video) error {
	if r.err != nil {
		return r.err
	}

	if r.restoreErr != nil {
		return r.restoreErr
	}

	i := slices.IndexFunc(r.videos, func(cur *video.Video) bool { return cur.ID() == v.ID() })
	if i < 0 || r.videos[i].Revision() != v.Revision()-1 {
		return ErrRevisionConflict
	}

	r.videos[i] = copyVideo(v)

	return nil
}

// Reparent は、版が v.Revision() - 1 の動画を v の写しに置き換える。版が違えば ErrRevisionConflict を返す。
func (r *fakeVideoRepository) Reparent(_ context.Context, v *video.Video) error {
	if r.err != nil {
		return r.err
	}

	if r.reparentErr != nil {
		return r.reparentErr
	}

	i := slices.IndexFunc(r.videos, func(cur *video.Video) bool { return cur.ID() == v.ID() })
	if i < 0 || r.videos[i].Revision() != v.Revision()-1 {
		return ErrRevisionConflict
	}

	r.videos[i] = copyVideo(v)

	return nil
}

// inGroupTree は、v がまとまりの動画か、その子孫かを返す。
func (r *fakeVideoRepository) inGroupTree(v *video.Video, group video.DeleteGroupID) bool {
	for cur := v; cur != nil; {
		if cur.DeleteGroupID() == group {
			return true
		}

		cut, ok := cur.Cut()
		if !ok {
			return false
		}

		i := slices.IndexFunc(r.videos, func(p *video.Video) bool { return p.ID() == cut.ParentID })
		if i < 0 {
			return false
		}

		cur = r.videos[i]
	}

	return false
}

// copyVideo は、記録が渡す・受け取る動画を別のものにする（呼び手が変えても記録が変わらないように）。
// mp4RevisionOf は、最後に MP4 を書き出したときの内容の版を、まだなら nil にして返す。
func mp4RevisionOf(v *video.Video) *int64 {
	rev, ok := v.MP4Revision()
	if !ok {
		return nil
	}

	return &rev
}

func copyVideo(v *video.Video) *video.Video {
	var cut *video.Cut
	if c, ok := v.Cut(); ok {
		cut = &c
	}

	return video.Reconstruct(video.Record{
		ID:              v.ID(),
		ProjectID:       v.ProjectID(),
		Cut:             cut,
		Title:           v.Title(),
		FolderName:      v.FolderName(),
		State:           v.State(),
		DurationMs:      v.DurationMs(),
		NeedsCutCheck:   v.NeedsCutCheck(),
		TitleEdited:     v.TitleEdited(),
		ContentRevision: v.ContentRevision(),
		MP4Revision:     mp4RevisionOf(v),
		Voice:           v.Voice(),
		DeletedAt:       v.DeletedAt(),
		DeleteGroupID:   v.DeleteGroupID(),
		Revision:        v.Revision(),
		CreatedAt:       v.CreatedAt(),
		UpdatedAt:       v.UpdatedAt(),
	})
}

// fakeRequestQueueRepository は、処理役が読み書きする依頼の記録。依頼は ID で持ち、渡すときは写しにする。
type fakeRequestQueueRepository struct {
	mu       sync.Mutex
	requests []*request.Request
	err      error // 設定すると全メソッドがこのエラーを返す
}

func (r *fakeRequestQueueRepository) FindByID(_ context.Context, id request.ID) (*request.Request, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	for _, req := range r.requests {
		if req.ID() == id {
			return copyRequest(req), nil
		}
	}

	return nil, request.ErrNotFound
}

func (r *fakeRequestQueueRepository) ListByState(_ context.Context, state request.State) ([]*request.Request, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var out []*request.Request

	for _, req := range r.requests {
		if req.State() == state {
			out = append(out, copyRequest(req))
		}
	}

	slices.SortFunc(out, func(a, b *request.Request) int { return int(a.QueuePosition() - b.QueuePosition()) })

	return out, nil
}

func (r *fakeRequestQueueRepository) CountActive(context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return 0, r.err
	}

	var n int64

	for _, req := range r.requests {
		if req.State().IsActive() {
			n++
		}
	}

	return n, nil
}

func (r *fakeRequestQueueRepository) UpdateState(_ context.Context, req *request.Request) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	for i, cur := range r.requests {
		if cur.ID() != req.ID() {
			continue
		}

		if cur.Revision() != req.Revision()-1 {
			return ErrRevisionConflict
		}

		r.requests[i] = copyRequest(req)

		return nil
	}

	return ErrRevisionConflict
}

// UpdateParams は、依頼の種類ごとの引数（送信先の場所）だけを今の記録に写す。版は変えない。
func (r *fakeRequestQueueRepository) UpdateParams(_ context.Context, req *request.Request) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	for i, cur := range r.requests {
		if cur.ID() != req.ID() {
			continue
		}

		rec := recordOf(cur)
		rec.Upload.URL = req.Upload().URL
		rec.Upload.File = req.Upload().File
		r.requests[i] = request.Reconstruct(rec)

		return nil
	}

	return request.ErrNotFound
}

// get は、ID の依頼の今の記録を返す。
func (r *fakeRequestQueueRepository) get(id request.ID) *request.Request {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, req := range r.requests {
		if req.ID() == id {
			return req
		}
	}

	return nil
}

func copyRequest(r *request.Request) *request.Request {
	return request.Reconstruct(recordOf(r))
}

func recordOf(r *request.Request) request.Record {
	return request.Record{
		ID:            r.ID(),
		ProjectID:     r.ProjectID(),
		VideoID:       r.VideoID(),
		Kind:          r.Kind(),
		Origin:        r.Origin(),
		TemplateID:    r.TemplateID(),
		Agent:         r.Agent(),
		Model:         r.Model(),
		Instruction:   r.Instruction(),
		Formats:       r.Formats(),
		Outputs:       r.Outputs(),
		Upload:        r.Upload(),
		YouTubeChange: r.YouTubeChange(),
		State:         r.State(),
		QueuePosition: r.QueuePosition(),
		Revision:      r.Revision(),
		ErrorSummary:  r.ErrorSummary(),
		CreatedAt:     r.CreatedAt(),
		StartedAt:     r.StartedAt(),
		FinishedAt:    r.FinishedAt(),
	}
}

// fakeQueueControlRepository は、作成キューの運転の状態と実行枠の1行。Claim と Release は本物と同じ条件で書く。
// claims は、Claim で埋めた依頼の ID を順に残す。
type fakeQueueControlRepository struct {
	mu     sync.Mutex
	row    queuecontrol.Record
	claims []request.ID
	err    error // 設定すると全メソッドがこのエラーを返す
}

func (r *fakeQueueControlRepository) Find(context.Context) (*queuecontrol.QueueControl, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	return queuecontrol.Reconstruct(r.row), nil
}

func (r *fakeQueueControlRepository) Claim(_ context.Context, q *queuecontrol.QueueControl) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	if r.row.RunningRequestID != "" || r.row.RunState != queuecontrol.RunStateActive {
		return queuecontrol.ErrSlotTaken
	}

	r.row = queuecontrol.Record{
		RunState:         q.RunState(),
		RunningRequestID: q.RunningRequestID(),
		UpdatedAt:        q.UpdatedAt(),
	}
	r.claims = append(r.claims, q.RunningRequestID())

	return nil
}

func (r *fakeQueueControlRepository) Release(
	_ context.Context,
	q *queuecontrol.QueueControl,
	released request.ID,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	if r.row.RunningRequestID != released {
		return queuecontrol.ErrSlotEmpty
	}

	r.row = queuecontrol.Record{
		RunState:         q.RunState(),
		RunningRequestID: q.RunningRequestID(),
		UpdatedAt:        q.UpdatedAt(),
	}

	return nil
}

func (r *fakeQueueControlRepository) UpdateRunState(
	_ context.Context,
	q *queuecontrol.QueueControl,
	from queuecontrol.RunState,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	if r.row.RunState != from || r.row.RunningRequestID != q.RunningRequestID() {
		return queuecontrol.ErrRunStateChanged
	}

	r.row.RunState = q.RunState()
	r.row.UpdatedAt = q.UpdatedAt()

	return nil
}

func (r *fakeQueueControlRepository) current() queuecontrol.Record {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.row
}

// fakeRequestLogRepository は、足したログを「<level> <message>」の形で依頼ごとに順に持つ。
type fakeRequestLogRepository struct {
	mu   sync.Mutex
	logs map[request.ID][]string
	err  error // 設定すると全メソッドがこのエラーを返す
}

func (r *fakeRequestLogRepository) Append(_ context.Context, l *requestlog.RequestLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	if r.logs == nil {
		r.logs = map[request.ID][]string{}
	}

	r.logs[l.RequestID()] = append(r.logs[l.RequestID()], string(l.Level())+" "+l.Message())

	return nil
}

func (r *fakeRequestLogRepository) ListByRequest(_ context.Context, id request.ID) ([]*requestlog.RequestLog, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	out := make([]*requestlog.RequestLog, 0, len(r.logs[id]))

	for i, s := range r.logs[id] {
		level, message, _ := strings.Cut(s, " ")
		out = append(out, requestlog.Reconstruct(requestlog.Record{
			RequestID: id, Seq: int64(i + 1), Level: requestlog.Level(level), Message: message,
		}))
	}

	return out, nil
}

func (r *fakeRequestLogRepository) of(id request.ID) []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return slices.Clone(r.logs[id])
}

// fakeAgentSessionClient は、つながっている作成の AI と、Prompt の結果を決める。
// updates は Prompt の中で順に onUpdate に渡す。block なら ctx が止まるまで返さない（作成中にアプリを終えるとき）。
type fakeAgentSessionClient struct {
	mu        sync.Mutex
	connected map[agentconnection.Agent]bool
	updates   []AgentUpdate
	result    *AgentResult
	err       error
	block     bool
	started   chan struct{} // Prompt を呼んだら閉じる（nil なら閉じない）
	prompts   []AgentPrompt
	// causes は、block で待っていた Prompt が戻ったときの、ctx を止めた理由（context.Cause）を順に残す
	causes   []error
	onPrompt func() // 設定すると Prompt の中で呼ぶ（作成中の処理役の様子を読むとき）
}

func (c *fakeAgentSessionClient) Connected(agent agentconnection.Agent) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.connected[agent]
}

func (c *fakeAgentSessionClient) Prompt(
	ctx context.Context,
	in AgentPrompt,
	onUpdate func(AgentUpdate),
) (*AgentResult, error) {
	c.mu.Lock()
	c.prompts = append(c.prompts, in)
	updates, result, err, block, started, onPrompt := c.updates, c.result, c.err, c.block, c.started, c.onPrompt
	// started は最初の Prompt でだけ閉じる
	c.started = nil
	c.mu.Unlock()

	if onPrompt != nil {
		onPrompt()
	}

	for _, u := range updates {
		onUpdate(u)
	}

	if started != nil {
		close(started)
	}

	if block {
		<-ctx.Done()

		c.mu.Lock()
		c.causes = append(c.causes, context.Cause(ctx))
		c.mu.Unlock()

		return nil, fmt.Errorf("prompt: %w", ctx.Err())
	}

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (c *fakeAgentSessionClient) promptsSent() []AgentPrompt {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.prompts)
}

// fakeCommandRunner は、足りない道具と、動画のフォルダを確かめた結果を決める。stopped は音声のサーバーを止めた回数。
// RenderMP4 は renderOutput と renderErr を、RenderPPTX は renderOutput と pptxErr を返し、どちらも書き出した動画のフォルダと
// 出力の場所を rendered に順に残す。renderHook を設定すると、返す前に呼ぶ（書き出しの間に取り消すテストに使う）。
type fakeCommandRunner struct {
	mu           sync.Mutex
	missing      []string
	missingErr   error
	inspection   *VideoInspection
	inspectErr   error
	stopErr      error
	stopped      int
	renderOutput string
	renderErr    error
	pptxErr      error
	renderHook   func(ctx context.Context)
	rendered     []string
}

func (c *fakeCommandRunner) RenderMP4(ctx context.Context, folder, out string) (string, error) {
	c.mu.Lock()
	err := c.renderErr
	c.mu.Unlock()

	return c.render(ctx, folder, out, err)
}

func (c *fakeCommandRunner) RenderPPTX(ctx context.Context, folder, out string) (string, error) {
	c.mu.Lock()
	err := c.pptxErr
	c.mu.Unlock()

	return c.render(ctx, folder, out, err)
}

func (c *fakeCommandRunner) MissingTools(context.Context) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.missing, c.missingErr
}

func (c *fakeCommandRunner) InspectVideo(context.Context, string) (*VideoInspection, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.inspectErr != nil {
		return nil, c.inspectErr
	}

	return c.inspection, nil
}

func (c *fakeCommandRunner) StopVoiceServer(context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stopped++

	return c.stopErr
}

// render は、書き出しの命令を rendered に残し、renderHook を呼んでから renderOutput と err を返す。
func (c *fakeCommandRunner) render(ctx context.Context, folder, out string, err error) (string, error) {
	c.mu.Lock()
	c.rendered = append(c.rendered, folder+" -> "+out)
	hook, text := c.renderHook, c.renderOutput
	c.mu.Unlock()

	if hook != nil {
		hook(ctx)
	}

	return text, err
}

func (c *fakeCommandRunner) stopCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.stopped
}

func (c *fakeCommandRunner) renders() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.rendered)
}

// fakeRequestRepository は、足した依頼を順に持つ記録。
// MaxQueuePosition は maxPosition を、ListStatesByProject は states を、ListQueue は queued を返す。
// FindByID と FindAdjacentWaiting は requests から探し、UpdatePosition は書いた依頼の ID を updated に順に残す。
// UpdateInstruction は書いた指示文を、依頼の ID ごとに savedInstructions に写す（並びの書き込みとは別に残す）。
// UpdateAgent は書いた作成の AI とモデルを、依頼の ID ごとに savedAgents と savedModels に写す。
type fakeRequestRepository struct {
	requests         []*request.Request
	queued           []QueuedRequest
	createdOutsideTx int // recordingTxManager のトランザクションの外で Create を呼んだ回数
	maxPosition      int64
	states           []request.State
	err              error // 設定すると全メソッドがこのエラーを返す
	createErr        error // 設定すると Create がこのエラーを返す
	updateErr        error // 設定すると UpdatePosition・UpdateInstruction・UpdateAgent がこのエラーを返す
	updated          []request.ID
	updatedOutsideTx int // recordingTxManager のトランザクションの外で UpdatePosition・UpdateInstruction・UpdateAgent を呼んだ回数
	// savedInstructions は UpdateInstruction で書いた指示文。依頼の ID ごとに最後に書いたもの
	savedInstructions map[request.ID]string
	// savedAgents は UpdateAgent で書いた作成の AI。依頼の ID ごとに最後に書いたもの
	savedAgents map[request.ID]request.Agent
	// savedModels は UpdateAgent で書いたモデル。依頼の ID ごとに最後に書いたもの
	savedModels map[request.ID]string
	// stateErr を設定すると UpdateState がこのエラーを返す
	stateErr error
	// savedStates は UpdateState で書いた状態と版。依頼の ID ごとに最後に書いたもの
	savedStates map[request.ID]savedState
	// raceOnFindBySource を設定すると、初めの FindBySource の後にこの依頼を足す（確かめの後に同じ組の依頼が足される競合）
	raceOnFindBySource *request.Request
}

// FindBySource は、requests のうち、同じスマホの同じ client_request_id の依頼を返す。
func (r *fakeRequestRepository) FindBySource(_ context.Context, source request.Source) (*request.Request, error) {
	if r.err != nil {
		return nil, r.err
	}

	defer func() {
		if r.raceOnFindBySource != nil {
			r.requests = append(r.requests, r.raceOnFindBySource)
			r.raceOnFindBySource = nil
		}
	}()

	for _, req := range r.requests {
		if req.Source() == source {
			return req, nil
		}
	}

	return nil, request.ErrNotFound
}

// savedState は、UpdateState で書いた状態と版と待ちの並びと、トランザクションの中で書いたか。
type savedState struct {
	state    request.State
	revision int64
	position int64
	inTx     bool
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

func (r *fakeRequestRepository) FindByID(_ context.Context, id request.ID) (*request.Request, error) {
	if r.err != nil {
		return nil, r.err
	}

	for _, req := range r.requests {
		if req.ID() == id {
			return req, nil
		}
	}

	return nil, request.ErrNotFound
}

// FindAdjacentWaiting は、requests の待ちの依頼のうち、position のすぐ隣の並びのものを返す。
func (r *fakeRequestRepository) FindAdjacentWaiting(
	_ context.Context,
	position int64,
	direction request.Direction,
) (*request.Request, error) {
	if r.err != nil {
		return nil, r.err
	}

	var found *request.Request

	for _, req := range r.requests {
		if req.State() != request.StateWaiting {
			continue
		}

		p := req.QueuePosition()
		if direction == request.DirectionUp && p < position && (found == nil || p > found.QueuePosition()) {
			found = req
		}

		if direction == request.DirectionDown && p > position && (found == nil || p < found.QueuePosition()) {
			found = req
		}
	}

	if found == nil {
		return nil, request.ErrNotFound
	}

	return found, nil
}

// UpdatePosition は、書いた依頼の ID を順に updated に残す。
func (r *fakeRequestRepository) UpdatePosition(ctx context.Context, req *request.Request) error {
	if !inTx(ctx) {
		r.updatedOutsideTx++
	}

	if r.err != nil {
		return r.err
	}

	if r.updateErr != nil {
		return r.updateErr
	}

	r.updated = append(r.updated, req.ID())

	return nil
}

// UpdateInstruction は、書いた指示文を savedInstructions に写す。
func (r *fakeRequestRepository) UpdateInstruction(ctx context.Context, req *request.Request) error {
	if !inTx(ctx) {
		r.updatedOutsideTx++
	}

	if r.err != nil {
		return r.err
	}

	if r.updateErr != nil {
		return r.updateErr
	}

	if r.savedInstructions == nil {
		r.savedInstructions = map[request.ID]string{}
	}

	r.savedInstructions[req.ID()] = req.Instruction()

	return nil
}

// UpdateAgent は、書いた作成の AI とモデルを savedAgents と savedModels に写す。
func (r *fakeRequestRepository) UpdateAgent(ctx context.Context, req *request.Request) error {
	if !inTx(ctx) {
		r.updatedOutsideTx++
	}

	if r.err != nil {
		return r.err
	}

	if r.updateErr != nil {
		return r.updateErr
	}

	if r.savedAgents == nil {
		r.savedAgents = map[request.ID]request.Agent{}
	}

	r.savedAgents[req.ID()] = req.Agent()

	if r.savedModels == nil {
		r.savedModels = map[request.ID]string{}
	}

	r.savedModels[req.ID()] = req.Model()

	return nil
}

// UpdateState は、書いた状態と版を savedStates に写す。
func (r *fakeRequestRepository) UpdateState(ctx context.Context, req *request.Request) error {
	if r.err != nil {
		return r.err
	}

	if r.stateErr != nil {
		return r.stateErr
	}

	if r.savedStates == nil {
		r.savedStates = map[request.ID]savedState{}
	}

	r.savedStates[req.ID()] = savedState{
		state: req.State(), revision: req.Revision(), position: req.QueuePosition(), inTx: inTx(ctx),
	}

	return nil
}

// ListOpenByVideos は、requests のうち、videoIDs の動画の待ち・作成中・取り消し中・失敗の依頼を写しで返す。
func (r *fakeRequestRepository) ListOpenByVideos(_ context.Context, videoIDs []video.ID) ([]*request.Request, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*request.Request

	for _, req := range r.requests {
		if slices.Contains(videoIDs, req.VideoID()) && (req.State().IsActive() || req.State() == request.StateFailed) {
			out = append(out, copyRequest(req))
		}
	}

	return out, nil
}

// fakeQueueCanceler は、処理役に止めるよう伝えた依頼の ID を順に残す。
type fakeQueueCanceler struct {
	canceled []request.ID
}

func (c *fakeQueueCanceler) Cancel(id request.ID) {
	c.canceled = append(c.canceled, id)
}

// fakeNotifier は、画面への知らせを受けた順に残す。
// QueueChanged と MapChanged は「<知らせの名前>:<ID>」の形で calls に覚え、トランザクションの中で呼んだ回数を数える。
// ConnectionChanged は「<agent> <state>」の形で connectionChanged に覚える（つながりの見張りは別の goroutine から呼ぶので mu で守る）。
type fakeNotifier struct {
	mu                sync.Mutex
	calls             []string
	calledInTx        int
	connectionChanged []string
}

func (n *fakeNotifier) QueueChanged(ctx context.Context, requestID string) {
	n.record(ctx, "queue_changed:"+requestID)
}

func (n *fakeNotifier) MapChanged(ctx context.Context, projectID string) {
	n.record(ctx, "map_changed:"+projectID)
}

// Notice は、学習者に見せる文だけを残す。cause はログにだけ出るので、知らせの並びには入れない。
func (n *fakeNotifier) Notice(ctx context.Context, message string, _ error) {
	n.record(ctx, "notice:"+message)
}

// Wake は、処理役を起こしたことを知らせの並びに「wake」として残す（知らせとの順を確かめるため）。
func (n *fakeNotifier) Wake() {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.calls = append(n.calls, "wake")
}

func (n *fakeNotifier) ConnectionChanged(_ context.Context, agent, state string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.connectionChanged = append(n.connectionChanged, agent+" "+state)
}

func (n *fakeNotifier) record(ctx context.Context, call string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if inTx(ctx) {
		n.calledInTx++
	}

	n.calls = append(n.calls, call)
}

// connectionStates は、agent について知らせた状態を順に返す。
func (n *fakeNotifier) connectionStates(agent agentconnection.Agent) []string {
	n.mu.Lock()
	defer n.mu.Unlock()

	var states []string

	for _, s := range n.connectionChanged {
		if a, state, _ := strings.Cut(s, " "); a == string(agent) {
			states = append(states, state)
		}
	}

	return states
}

// fakeAfter は、頼まれた待ち時間を残し、待たずにすぐ時が来たことにする。
type fakeAfter struct {
	mu     sync.Mutex
	delays []time.Duration
}

func (f *fakeAfter) after(d time.Duration) <-chan time.Time {
	f.mu.Lock()
	f.delays = append(f.delays, d)
	f.mu.Unlock()

	ch := make(chan time.Time, 1)
	ch <- time.Time{}

	return ch
}

// fakeQueueWaker は、処理役を起こした回数を数え、決めた処理役の様子を返す。
type fakeQueueWaker struct {
	mu       sync.Mutex
	woken    int
	progress QueueProgress
}

func (w *fakeQueueWaker) Progress() QueueProgress {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.progress
}

func (w *fakeQueueWaker) Wake() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.woken++
}

func (w *fakeQueueWaker) count() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.woken
}

// fakeLocalTTSClient は、決めた状態かエラーを返す local-tts。speak は決めた WAV か speakErr を返し、読ませた中身を spoken に順に残す。
type fakeLocalTTSClient struct {
	status   *LocalTTSStatus
	err      error
	wav      []byte
	speakErr error
	spoken   []TTSSpeech
	// sample と addErr は AddVoice の答え。added に受けた声を順に残す。addCtxErr は答えるときの ctx の誤り
	sample    []byte
	addErr    error
	added     []TTSVoiceAddition
	addCtxErr error
	// adding があれば、AddVoice の中で呼ぶ（呼び手の取り消しや、アプリの終了を起こす）
	adding func()
	// statusHook があれば、Status の中で答える前に呼ぶ（読み取りの間に、ほかの登録を進める）
	statusHook func()
	// plan と planErr は Plan の答え。planned に受けた SSML を順に残す
	plan    string
	planErr error
	planned []string
	// seconds と speakFileErr は SpeakFile の答え。release があれば、閉じるか ctx が止まるまで答えない（止まったら
	// 止めた理由を持つ StepError）。fileMu の下で、受けた声と場所を spokenFiles に、止めた理由を stoppedBy に残す
	seconds      float64
	speakFileErr error
	release      chan struct{}
	// cleanup は、止められてから答えるまでの時間（子のプロセスと一時のフォルダの片付け）
	cleanup     time.Duration
	fileMu      sync.Mutex
	spokenFiles []spokenFile
	stoppedBy   []error
	// active は今答えていない SpeakFile と SpeakSSML の数、maxActive はその最大
	active    int
	maxActive int
	// ssmlErr は SpeakSSML の答え。lostMarks の印は、speak の記録から除く。fileMu の下で、受けた声と SSML を ssmls に残す。
	// SpeakSSML も release と cleanup で SpeakFile と同じく待ち、止めた理由を stoppedBy に残す
	ssmlErr   error
	lostMarks []string
	ssmls     []spokenSSML
}

// spokenSSML は、SpeakSSML が受けた声と SSML。
type spokenSSML struct {
	speech TTSSpeech
	ssml   string
}

// fakeMarkPattern は、偽の speak が記録する SSML の印。
var fakeMarkPattern = regexp.MustCompile(`<mark name="([^"]*)"/>`)

// spokenFile は、SpeakFile が受けた声と場所。
type spokenFile struct {
	speech TTSSpeech
	path   string
}

func (c *fakeLocalTTSClient) Status(context.Context) (*LocalTTSStatus, error) {
	if c.statusHook != nil {
		c.statusHook()
	}

	if c.err != nil {
		return nil, c.err
	}

	return c.status, nil
}

func (c *fakeLocalTTSClient) Speak(_ context.Context, speech TTSSpeech) ([]byte, error) {
	c.spoken = append(c.spoken, speech)

	if c.speakErr != nil {
		return nil, c.speakErr
	}

	return c.wav, nil
}

func (c *fakeLocalTTSClient) SpeakFile(ctx context.Context, speech TTSSpeech, path string) (float64, error) {
	c.fileMu.Lock()
	c.spokenFiles = append(c.spokenFiles, spokenFile{speech: speech, path: path})
	c.fileMu.Unlock()

	if err := c.hold(ctx); err != nil {
		return 0, err
	}

	if c.speakFileErr != nil {
		return 0, c.speakFileErr
	}

	return c.seconds, nil
}

// SpeakSSML は、SSML の印のうち lostMarks に無いものを記録した結果を use に渡す。
func (c *fakeLocalTTSClient) SpeakSSML(
	ctx context.Context,
	speech TTSSpeech,
	ssml string,
	use func(TTSSpeechResult) error,
) error {
	c.fileMu.Lock()
	c.ssmls = append(c.ssmls, spokenSSML{speech: speech, ssml: ssml})
	c.fileMu.Unlock()

	if err := c.hold(ctx); err != nil {
		return err
	}

	if c.ssmlErr != nil {
		return c.ssmlErr
	}

	var marks []string

	for _, m := range fakeMarkPattern.FindAllStringSubmatch(ssml, -1) {
		if !slices.Contains(c.lostMarks, m[1]) {
			marks = append(marks, m[1])
		}
	}

	return use(TTSSpeechResult{WAV: "/tts/speak-1/output.wav", Result: []byte(`{"audio_seconds": 1.5}`), Marks: marks})
}

func (c *fakeLocalTTSClient) Plan(_ context.Context, ssml string) (string, error) {
	c.planned = append(c.planned, ssml)

	if c.planErr != nil {
		return "", c.planErr
	}

	return c.plan, nil
}

func (c *fakeLocalTTSClient) AddVoice(ctx context.Context, addition TTSVoiceAddition) ([]byte, error) {
	c.added = append(c.added, addition)

	if c.adding != nil {
		c.adding()
	}

	c.addCtxErr = ctx.Err()

	if c.addErr != nil {
		return nil, c.addErr
	}

	return c.sample, nil
}

// hold は、答えていない数を数え、release があれば閉じるまで待つ。先に ctx が止まったら、片付けの時間の後に、止めた理由を
// 残して StepError を返す。
func (c *fakeLocalTTSClient) hold(ctx context.Context) error {
	c.fileMu.Lock()
	c.active++
	c.maxActive = max(c.maxActive, c.active)
	c.fileMu.Unlock()

	defer func() {
		c.fileMu.Lock()
		c.active--
		c.fileMu.Unlock()
	}()

	if c.release == nil {
		return nil
	}

	select {
	case <-c.release:
		return nil
	case <-ctx.Done():
		time.Sleep(c.cleanup)

		c.fileMu.Lock()
		c.stoppedBy = append(c.stoppedBy, context.Cause(ctx))
		c.fileMu.Unlock()

		return &StepError{Output: "local-tts speak: signal: killed: " + context.Cause(ctx).Error()}
	}
}

// spokenSSMLs は、SpeakSSML が受けた声と SSML を返す。
func (c *fakeLocalTTSClient) spokenSSMLs() []spokenSSML {
	c.fileMu.Lock()
	defer c.fileMu.Unlock()

	return slices.Clone(c.ssmls)
}

// files は、SpeakFile が受けた声と場所を返す。
func (c *fakeLocalTTSClient) files() []spokenFile {
	c.fileMu.Lock()
	defer c.fileMu.Unlock()

	return slices.Clone(c.spokenFiles)
}

// stopped は、SpeakFile を止めた理由を順に返す。
func (c *fakeLocalTTSClient) stopped() []error {
	c.fileMu.Lock()
	defer c.fileMu.Unlock()

	return slices.Clone(c.stoppedBy)
}

// mostActive は、同時に答えていなかった SpeakFile の数の最大を返す。
func (c *fakeLocalTTSClient) mostActive() int {
	c.fileMu.Lock()
	defer c.fileMu.Unlock()

	return c.maxActive
}

// fakeVoiceRegistrationRepository は、声の登録の行を名前で持つ記録。err を決めると全メソッドがそれを返す。
type fakeVoiceRegistrationRepository struct {
	rows map[string]*voiceregistration.VoiceRegistration
	err  error
	// updateErr を決めると Update だけがそれを返す。updatedCtxErr は Update を呼んだときの ctx の誤り
	updateErr     error
	updatedCtxErr error
	// onUpdate があれば、Update の初めに呼ぶ（行を書き換えに来たことを試しに知らせる）
	onUpdate func()
}

func newFakeVoiceRegistrationRepository(rows ...*voiceregistration.VoiceRegistration) *fakeVoiceRegistrationRepository {
	r := &fakeVoiceRegistrationRepository{rows: map[string]*voiceregistration.VoiceRegistration{}}
	for _, v := range rows {
		r.rows[v.Name()] = v
	}

	return r
}

// copyRegistration は、記録に書いた行の写しを作る（本物の記録のように、渡した値と読んだ値が別のものになる）。
func copyRegistration(v *voiceregistration.VoiceRegistration) *voiceregistration.VoiceRegistration {
	return voiceregistration.Reconstruct(voiceregistration.Record{
		ID:               v.ID(),
		Name:             v.Name(),
		Engine:           v.Engine(),
		RecordingSeconds: v.RecordingSeconds(),
		Transcript:       v.Transcript(),
		ConsentText:      v.ConsentText(),
		ConsentedAt:      v.ConsentedAt(),
		State:            v.State(),
		Error:            v.Reason(),
		CreatedAt:        v.CreatedAt(),
		UpdatedAt:        v.UpdatedAt(),
	})
}

func (r *fakeVoiceRegistrationRepository) Create(_ context.Context, v *voiceregistration.VoiceRegistration) error {
	if r.err != nil {
		return r.err
	}

	r.rows[v.Name()] = copyRegistration(v)

	return nil
}

func (r *fakeVoiceRegistrationRepository) FindByName(
	_ context.Context,
	name string,
) (*voiceregistration.VoiceRegistration, error) {
	if r.err != nil {
		return nil, r.err
	}

	v, ok := r.rows[name]
	if !ok {
		return nil, voiceregistration.ErrNotFound
	}

	return copyRegistration(v), nil
}

func (r *fakeVoiceRegistrationRepository) ListRegistering(
	context.Context,
) ([]*voiceregistration.VoiceRegistration, error) {
	if r.err != nil {
		return nil, r.err
	}

	out := []*voiceregistration.VoiceRegistration{}

	for _, v := range r.rows {
		if v.State() == voiceregistration.StateRegistering {
			out = append(out, copyRegistration(v))
		}
	}

	slices.SortFunc(
		out,
		func(a, b *voiceregistration.VoiceRegistration) int { return strings.Compare(a.Name(), b.Name()) },
	)

	return out, nil
}

func (r *fakeVoiceRegistrationRepository) Update(ctx context.Context, v *voiceregistration.VoiceRegistration) error {
	if r.onUpdate != nil {
		r.onUpdate()
	}

	r.updatedCtxErr = ctx.Err()

	if r.err != nil {
		return r.err
	}

	if r.updateErr != nil {
		return r.updateErr
	}

	r.rows[v.Name()] = copyRegistration(v)

	return nil
}

func (r *fakeVoiceRegistrationRepository) Delete(_ context.Context, id voiceregistration.ID) error {
	if r.err != nil {
		return r.err
	}

	for name, v := range r.rows {
		if v.ID() == id {
			delete(r.rows, name)

			return nil
		}
	}

	return voiceregistration.ErrNotFound
}

// fakeVoicevoxClient は、決めた話者かエラーを返す VOICEVOX ENGINE。話者を聞かれた場所を asked に順に残す。
// answerFirst は、err を決めていても初めのその回数だけは話者を答える（途中で止まった ENGINE）。
// 版は version か versionErr を返す。
type fakeVoicevoxClient struct {
	speakers    []VoicevoxSpeaker
	err         error
	answerFirst int
	asked       []string
	version     string
	versionErr  error
}

func (c *fakeVoicevoxClient) Speakers(_ context.Context, baseURL string) ([]VoicevoxSpeaker, error) {
	c.asked = append(c.asked, baseURL)

	if c.err != nil && len(c.asked) > c.answerFirst {
		return nil, c.err
	}

	return c.speakers, nil
}

func (c *fakeVoicevoxClient) Version(context.Context, string) (string, error) {
	if c.versionErr != nil {
		return "", c.versionErr
	}

	return c.version, nil
}

// fakeAppToolSessionReader は、決まったセッションを返す。
type fakeAppToolSessionReader struct {
	session AppToolSession
}

func (r fakeAppToolSessionReader) AppToolSession() AppToolSession { return r.session }

// fakeMotionDeckClient は、呼ばれた命令を calls に「命令 引数」の形で残し、決まった答えを返す。
// deck_voice では、ssml が SSMLDeck の答え、hashes がシーンごとの前の motion.hash、placed が置いた声、
// stepErrs が命令（ssml・timeline・place）ごとの誤り。ssmlOut は ssml の出力（空なら ssml ok）、ssmlReadErr は ssml の後に
// SSML を読めない誤り（出力と一緒に返す）。mu で守る。
type fakeMotionDeckClient struct {
	text        string
	stills      *DeckStills
	err         error // 設定すると全メソッドがこのエラーを返す
	ssml        []DeckSSML
	hashes      map[string]string
	voices      []string // NarrationVoices の答え
	stepErrs    map[string]error
	ssmlOut     string
	ssmlReadErr error
	mu          sync.Mutex
	calls       []string
	placed      []DeckNarration
	// initStarted があれば、InitDeck は呼ばれたらそれを閉じ、ctx が止まるまで答えない（呼出しが途中の様子）
	initStarted chan struct{}
}

func (c *fakeMotionDeckClient) Guide(_ context.Context, section agentconnection.GuideSection) (string, error) {
	c.call("guide " + string(section))

	return c.text, c.err
}

func (c *fakeMotionDeckClient) InitDeck(ctx context.Context, deck, title string) (string, error) {
	c.call("init " + deck + " " + title)

	// 途中で止まるのは最初の呼出しだけ
	c.mu.Lock()
	started := c.initStarted
	c.initStarted = nil
	c.mu.Unlock()

	if started != nil {
		close(started)
		<-ctx.Done()

		return "", fmt.Errorf("init deck: %w", context.Cause(ctx))
	}

	return c.text, c.err
}

func (c *fakeMotionDeckClient) CheckDeck(_ context.Context, deck string) (string, error) {
	c.call("check " + deck)

	return c.text, c.err
}

func (c *fakeMotionDeckClient) SSMLDeck(_ context.Context, deck string) ([]DeckSSML, string, error) {
	if err := c.step("ssml", "ssml "+deck); err != nil {
		return nil, "", err
	}

	out := c.ssmlOut
	if out == "" {
		out = "ssml ok"
	}

	if c.ssmlReadErr != nil {
		return nil, out, c.ssmlReadErr
	}

	return c.ssml, out, nil
}

func (c *fakeMotionDeckClient) NarrationHash(_ context.Context, _, scene string) (string, error) {
	return c.hashes[scene], c.err
}

func (c *fakeMotionDeckClient) NarrationVoices(_ context.Context, _ string) ([]string, error) {
	return c.voices, c.err
}

func (c *fakeMotionDeckClient) PlaceNarration(_ context.Context, deck string, n DeckNarration) error {
	if err := c.step("place", "place "+deck+" "+n.Scene); err != nil {
		return err
	}

	c.mu.Lock()
	c.placed = append(c.placed, n)
	c.mu.Unlock()

	return nil
}

func (c *fakeMotionDeckClient) TimelineDeck(_ context.Context, deck string) (string, error) {
	if err := c.step("timeline", "timeline "+deck); err != nil {
		return "", err
	}

	return c.text, nil
}

func (c *fakeMotionDeckClient) StillDeck(
	_ context.Context,
	deck string,
	scenes []string,
	page int,
) (*DeckStills, error) {
	c.call(fmt.Sprintf("still %s %v %d", deck, scenes, page))

	if c.err != nil {
		return nil, c.err
	}

	return c.stills, nil
}

// call は、呼ばれた命令を残す。
func (c *fakeMotionDeckClient) call(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.calls = append(c.calls, name)
}

// step は、呼ばれた命令を残し、全メソッドの誤りか、命令 kind の誤りを返す。
func (c *fakeMotionDeckClient) step(kind, name string) error {
	c.call(name)

	if c.err != nil {
		return c.err
	}

	return c.stepErrs[kind]
}

// called は、呼ばれた命令を順に返す。
func (c *fakeMotionDeckClient) called() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.calls)
}

// fakeRecordingConverter は、決めた長さかエラーを返す FFmpeg。渡された拡張子と大きさと切る長さを「webm 9 30」の形で measured に順に残す。
type fakeRecordingConverter struct {
	seconds  float64
	wav      []byte
	err      error
	measured []string
}

func (c *fakeRecordingConverter) Measure(
	_ context.Context,
	data []byte,
	ext string,
	maxSeconds float64,
) (*MeasuredRecording, error) {
	c.measured = append(c.measured, fmt.Sprintf("%s %d %g", ext, len(data), maxSeconds))

	if c.err != nil {
		return nil, c.err
	}

	return &MeasuredRecording{Seconds: c.seconds, WAV: c.wav}, nil
}

// fakeMachineClient は、決めた性能かエラーを返す PC。読まれた回数を calls に残す。
// wait があれば、閉じるか ctx が取り消されるまで答えを止める。entered があれば、読み始めたときに閉じる。
// ctxErr は答えるときの ctx の誤り（取り消されていなければ nil）。
type fakeMachineClient struct {
	spec    *MachineSpec
	err     error
	wait    chan struct{}
	entered chan struct{}
	calls   int
	ctxErr  error
}

func (c *fakeMachineClient) Spec(ctx context.Context) (*MachineSpec, error) {
	c.calls++

	if c.entered != nil {
		close(c.entered)
	}

	if c.wait != nil {
		select {
		case <-c.wait:
		case <-ctx.Done():
		}
	}

	c.ctxErr = ctx.Err()

	if c.err != nil {
		return nil, c.err
	}

	return c.spec, nil
}

// fakeWatchedRangeRepository は、再生した範囲を動画ごとに持つ記録。Replace は、同じ動画の r に含まれる範囲を消して r を足す。
type fakeWatchedRangeRepository struct {
	ranges          []*watchedrange.WatchedRange
	videos          []*video.Video // ListByProject で、範囲の動画のプロジェクトを引く
	replacedOutside int            // recordingTxManager のトランザクションの外で Replace を呼んだ回数
	err             error          // 設定すると全メソッドがこのエラーを返す
	replaceErr      error          // 設定すると Replace がこのエラーを返す
}

func (r *fakeWatchedRangeRepository) ListByVideo(
	_ context.Context,
	videoID video.ID,
) ([]*watchedrange.WatchedRange, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*watchedrange.WatchedRange

	for _, w := range r.ranges {
		if w.VideoID() == videoID {
			out = append(out, w)
		}
	}

	return out, nil
}

func (r *fakeWatchedRangeRepository) ListByProject(
	_ context.Context,
	projectID project.ID,
) ([]*watchedrange.WatchedRange, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*watchedrange.WatchedRange

	for _, w := range r.ranges {
		for _, v := range r.videos {
			if v.ID() == w.VideoID() && v.ProjectID() == projectID && v.State() != video.StateDeleted {
				out = append(out, w)
			}
		}
	}

	return out, nil
}

func (r *fakeWatchedRangeRepository) Replace(ctx context.Context, w *watchedrange.WatchedRange) error {
	if !inTx(ctx) {
		r.replacedOutside++
	}

	if r.err != nil {
		return r.err
	}

	if r.replaceErr != nil {
		return r.replaceErr
	}

	kept := []*watchedrange.WatchedRange{}

	for _, s := range r.ranges {
		if s.VideoID() != w.VideoID() || s.StartMs() < w.StartMs() || s.EndMs() > w.EndMs() {
			kept = append(kept, s)
		}
	}

	kept = append(kept, w)
	r.ranges = kept

	return nil
}

// fakeCollapsedBranchRepository は、閉じている枝を足した順に持つ記録。
type fakeCollapsedBranchRepository struct {
	branches     []*collapsedbranch.CollapsedBranch
	videos       []*video.Video // ListByProject で、削除した動画へ出る枝を除くのに使う
	addedOutside int            // recordingTxManager のトランザクションの外で Add か Remove を呼んだ回数
	err          error          // 設定すると全メソッドがこのエラーを返す
}

func (r *fakeCollapsedBranchRepository) ListByProject(
	_ context.Context,
	projectID project.ID,
) ([]*collapsedbranch.CollapsedBranch, error) {
	if r.err != nil {
		return nil, r.err
	}

	var out []*collapsedbranch.CollapsedBranch

	for _, b := range r.branches {
		deleted := slices.ContainsFunc(r.videos, func(v *video.Video) bool {
			return v.ID() == b.VideoID() && v.State() == video.StateDeleted
		})
		if b.ProjectID() == projectID && !deleted {
			out = append(out, b)
		}
	}

	return out, nil
}

func (r *fakeCollapsedBranchRepository) Add(ctx context.Context, b *collapsedbranch.CollapsedBranch) error {
	if !inTx(ctx) {
		r.addedOutside++
	}

	if r.err != nil {
		return r.err
	}

	if !slices.ContainsFunc(r.branches, func(s *collapsedbranch.CollapsedBranch) bool { return *s == *b }) {
		r.branches = append(r.branches, b)
	}

	return nil
}

func (r *fakeCollapsedBranchRepository) Remove(ctx context.Context, b *collapsedbranch.CollapsedBranch) error {
	if !inTx(ctx) {
		r.addedOutside++
	}

	if r.err != nil {
		return r.err
	}

	kept := slices.DeleteFunc(
		slices.Clone(r.branches),
		func(s *collapsedbranch.CollapsedBranch) bool { return *s == *b },
	)
	if len(kept) == len(r.branches) {
		return collapsedbranch.ErrNotFound
	}

	r.branches = kept

	return nil
}

// fakeAgentStates は、作成の AI ごとに、つながっているかを決める。無い AI はつながっていない。
type fakeAgentStates map[agentconnection.Agent]bool

func (s fakeAgentStates) Connected(agent agentconnection.Agent) bool { return s[agent] }

// fakeAgentModelReader は、作成の AI ごとの今のモデルの一覧の値を決める。表示名は値と同じにする。
type fakeAgentModelReader map[agentconnection.Agent][]string

func (r fakeAgentModelReader) Models(agent agentconnection.Agent) []agentconnection.Model {
	models := []agentconnection.Model{}

	for _, v := range r[agent] {
		m, err := agentconnection.NewModel(v, "")
		if err != nil {
			panic(err)
		}

		models = append(models, m)
	}

	return models
}

// imageCall は、fakeImageClient の TakeImages の1回の呼び出し。
type imageCall struct {
	deck  string
	shots []ImageShot
}

// fakeImageClient は、画面の画像を path ごとの中身で持つ。TakeImages は、takeErr にあるデッキでは失敗し、ほかでは撮った画像を置く。
type fakeImageClient struct {
	mu      sync.Mutex
	files   map[string]string
	takeErr map[string]error
	hasErr  error
	readErr error
	calls   []imageCall
}

func (c *fakeImageClient) TakeImages(_ context.Context, deck string, shots []ImageShot) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.calls = append(c.calls, imageCall{deck: deck, shots: slices.Clone(shots)})
	if err := c.takeErr[deck]; err != nil {
		return err
	}

	if c.files == nil {
		c.files = map[string]string{}
	}

	for _, s := range shots {
		c.files[s.Out] = fmt.Sprintf("jpeg@%d", s.AtMs)
	}

	return nil
}

func (c *fakeImageClient) HasImage(_ context.Context, path string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.hasErr != nil {
		return false, c.hasErr
	}

	_, ok := c.files[path]

	return ok, nil
}

func (c *fakeImageClient) ReadImage(_ context.Context, path string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.readErr != nil {
		return nil, false, c.readErr
	}

	data, ok := c.files[path]
	if !ok {
		return nil, false, nil
	}

	return []byte(data), true, nil
}

func (c *fakeImageClient) taken() []imageCall {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.calls)
}

// fakeImageWaker は、画面の画像を頼まれたプロジェクトの ID を順に残す。
type fakeImageWaker struct {
	mu     sync.Mutex
	wanted []string
}

func (w *fakeImageWaker) WantImages(projectID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.wanted = append(w.wanted, projectID)
}

func (w *fakeImageWaker) list() []string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return slices.Clone(w.wanted)
}

// count は、知らせた回数を返す（処理役の流れと並んで読むので、鍵をかけて読む）。
func (n *fakeNotifier) count() int {
	n.mu.Lock()
	defer n.mu.Unlock()

	return len(n.calls)
}

// fakeVideoFileClient は、動画のフォルダのファイルをメモリに持つ。files は「フォルダ/名前」から中身、journals は記録のファイルの
// 内容の版、backups は写しのフォルダから、写したときの中身。
type fakeVideoFileClient struct {
	mu sync.Mutex
	// stats は、StatFile が返すファイルの大きさと時刻（場所から）
	stats    map[string]FileStat
	files    map[string][]byte
	journals map[string]FixJournal
	backups  map[string]map[string][]byte
	writeErr error // 設定すると WriteFix がこのエラーを返す
	// writeHook を設定すると、WriteFix の初めに呼ぶ（ファイルを置き換えている間に、ほかの操作が割り込んだことにする）
	writeHook func()
	// finishErr を設定すると、FinishFix がこのエラーを返す
	finishErr error
	// restoreHook を設定すると、RestoreBackup の初めに呼ぶ（写しで戻す直前に、画面の保存が割り込んだことにする）
	restoreHook func()
	// restoreErr を設定すると、RestoreBackup がこのエラーを返す
	restoreErr error
	// writes は WriteFix で書いた内容の版を順に残す。restored は RestoreBackup で戻したフォルダを順に残す
	writes   []int64
	restored []string
}

func newFakeVideoFileClient(files map[string][]byte) *fakeVideoFileClient {
	return &fakeVideoFileClient{
		files:    files,
		journals: map[string]FixJournal{},
		backups:  map[string]map[string][]byte{},
	}
}

// StatFile は stats にあるファイルの大きさと時刻を返し、無ければ ErrFileMissing を返す。
func (c *fakeVideoFileClient) StatFile(_ context.Context, path string) (FileStat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	s, ok := c.stats[path]
	if !ok {
		return FileStat{}, fmt.Errorf("stat %s: %w", path, ErrFileMissing)
	}

	return s, nil
}

func (c *fakeVideoFileClient) ReadFile(_ context.Context, folder, name string) ([]byte, error) {
	b, ok := c.files[filepath.Join(folder, name)]
	if !ok {
		return nil, errFake
	}

	return b, nil
}

// WriteFix は、files を置き換え、記録のファイルの内容の版を残す。
func (c *fakeVideoFileClient) WriteFix(
	_ context.Context,
	folder string,
	files map[string][]byte,
	j FixJournal,
) error {
	if c.writeHook != nil {
		c.writeHook()
	}

	if c.writeErr != nil {
		return c.writeErr
	}

	for name, b := range files {
		c.files[filepath.Join(folder, name)] = b
	}

	c.journals[folder] = j
	c.writes = append(c.writes, j.ContentRevision)

	return nil
}

func (c *fakeVideoFileClient) FinishFix(_ context.Context, folder string) error {
	if c.finishErr != nil {
		return c.finishErr
	}

	delete(c.journals, folder)

	return nil
}

func (c *fakeVideoFileClient) RecoverFix(_ context.Context, folder string) (FixJournal, bool, error) {
	j, ok := c.journals[folder]

	return j, ok, nil
}

// Backup は、folder の中のファイルを写して backup に持つ。
func (c *fakeVideoFileClient) Backup(_ context.Context, folder, backup string) error {
	copied := map[string][]byte{}

	for path, b := range c.files {
		if strings.HasPrefix(path, folder+string(filepath.Separator)) {
			copied[path] = b
		}
	}

	c.backups[backup] = copied

	return nil
}

// RestoreBackup は、写しがあれば folder のファイルを写しの中身に戻して写しを消す。
func (c *fakeVideoFileClient) RestoreBackup(_ context.Context, backup, folder string) (bool, error) {
	if c.restoreHook != nil {
		c.restoreHook()
	}

	if c.restoreErr != nil {
		return false, c.restoreErr
	}

	copied, ok := c.backups[backup]
	if !ok {
		return false, nil
	}

	for path := range c.files {
		if strings.HasPrefix(path, folder+string(filepath.Separator)) {
			delete(c.files, path)
		}
	}

	maps.Copy(c.files, copied)

	delete(c.backups, backup)

	c.restored = append(c.restored, folder)

	return true, nil
}

// ListBackups は、root の直下の写しの名前を返す。
func (c *fakeVideoFileClient) ListBackups(_ context.Context, root string) ([]string, error) {
	var names []string

	for path := range c.backups {
		if filepath.Dir(path) == root {
			names = append(names, filepath.Base(path))
		}
	}

	slices.Sort(names)

	return names, nil
}

// fakeCredentialStore は、OS の資格情報の保管の fake。client と account が nil なら、それぞれ無いものとして返す。
type fakeCredentialStore struct {
	client  *youtubeaccount.Client
	account *youtubeaccount.Account
	findErr error // 設定すると Find… がこのエラーを返す
	// 設定すると FindYouTubeAccount だけがこのエラーを返す
	accountErr error
	saveErr    error // 設定すると Save… がこのエラーを返す
	delErr     error // 設定すると DeleteYouTubeAccount がこのエラーを返す
	deleted    int   // DeleteYouTubeAccount を呼んだ回数
}

func (s *fakeCredentialStore) FindYouTubeClient(_ context.Context) (*youtubeaccount.Client, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}

	if s.client == nil {
		return nil, youtubeaccount.ErrClientMissing
	}

	return s.client, nil
}

func (s *fakeCredentialStore) SaveYouTubeClient(_ context.Context, client *youtubeaccount.Client) error {
	if s.saveErr != nil {
		return s.saveErr
	}

	s.client = client

	return nil
}

func (s *fakeCredentialStore) FindYouTubeAccount(_ context.Context) (*youtubeaccount.Account, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}

	if s.accountErr != nil {
		return nil, s.accountErr
	}

	if s.account == nil {
		return nil, youtubeaccount.ErrNotFound
	}

	return s.account, nil
}

func (s *fakeCredentialStore) SaveYouTubeAccount(_ context.Context, account *youtubeaccount.Account) error {
	if s.saveErr != nil {
		return s.saveErr
	}

	s.account = account

	return nil
}

func (s *fakeCredentialStore) DeleteYouTubeAccount(_ context.Context) error {
	s.deleted++
	if s.delErr != nil {
		return s.delErr
	}

	s.account = nil

	return nil
}

// fakeYouTubeClient は、Google の OAuth と YouTube Data API の fake。
type fakeYouTubeClient struct {
	fileClient *youtubeaccount.Client // ReadClientFile が返すクライアント
	readErr    error
	grant      *YouTubeGrant
	authErr    error
	channelID  string
	title      string
	channelErr error
	revokeErr  error

	authorized   []*youtubeaccount.Client // Authorize に渡されたクライアント
	channelReads int                      // FindChannel を呼んだ回数
	revoked      []string                 // Revoke に渡された更新用の鍵
}

func (c *fakeYouTubeClient) ReadClientFile(_ context.Context, _ string) (*youtubeaccount.Client, error) {
	if c.readErr != nil {
		return nil, c.readErr
	}

	return c.fileClient, nil
}

func (c *fakeYouTubeClient) Authorize(_ context.Context, client *youtubeaccount.Client) (*YouTubeGrant, error) {
	c.authorized = append(c.authorized, client)
	if c.authErr != nil {
		return nil, c.authErr
	}

	return c.grant, nil
}

func (c *fakeYouTubeClient) FindChannel(_ context.Context, _ string) (*YouTubeChannel, error) {
	c.channelReads++
	if c.channelErr != nil {
		return nil, c.channelErr
	}

	return &YouTubeChannel{ID: c.channelID, Title: c.title}, nil
}

func (c *fakeYouTubeClient) Revoke(ctx context.Context, refreshToken string) error {
	c.revoked = append(c.revoked, refreshToken)

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("revoke: %w", err)
	}

	return c.revokeErr
}

// fakeRelayCredentialStore は資格情報の保管の relay と relay_next。読み書きした順を calls に残す（配備の手順の順を確かめる）。
type fakeRelayCredentialStore struct {
	calls   *[]string
	relay   *relaycredential.Credential // nil なら無い
	next    *relaycredential.Credential // nil なら無い
	readErr error                       // 設定すると FindRelay と FindRelayNext がこのエラーを返す
	saveErr error
	saved   []*relaycredential.Credential
	// deleteErr を設定すると DeleteRelayNext がこのエラーを返す
	deleteErr error
	deleted   int
	// unpairMark は、スマホをまだ外していない pc_id の印（空なら無い）
	unpairMark string
}

func (s *fakeRelayCredentialStore) FindUnpairMark(_ context.Context) (string, error) {
	*s.calls = append(*s.calls, "find_unpair_mark")
	if s.readErr != nil {
		return "", s.readErr
	}

	return s.unpairMark, nil
}

func (s *fakeRelayCredentialStore) SaveUnpairMark(_ context.Context, pcID string) error {
	*s.calls = append(*s.calls, "save_unpair_mark")
	if s.saveErr != nil {
		return s.saveErr
	}

	s.unpairMark = pcID

	return nil
}

func (s *fakeRelayCredentialStore) DeleteUnpairMark(_ context.Context) error {
	*s.calls = append(*s.calls, "delete_unpair_mark")
	s.unpairMark = ""

	return nil
}

func (s *fakeRelayCredentialStore) FindRelay(_ context.Context) (*relaycredential.Credential, error) {
	*s.calls = append(*s.calls, "find_relay")

	return s.find(s.relay)
}

func (s *fakeRelayCredentialStore) FindRelayNext(_ context.Context) (*relaycredential.Credential, error) {
	*s.calls = append(*s.calls, "find_relay_next")

	return s.find(s.next)
}

func (s *fakeRelayCredentialStore) SaveRelayNext(_ context.Context, cred *relaycredential.Credential) error {
	*s.calls = append(*s.calls, "save_relay_next")
	if s.saveErr != nil {
		return s.saveErr
	}

	s.saved = append(s.saved, cred)
	s.next = cred

	return nil
}

func (s *fakeRelayCredentialStore) DeleteRelayNext(_ context.Context) error {
	*s.calls = append(*s.calls, "delete_relay_next")
	if s.deleteErr != nil {
		return s.deleteErr
	}

	s.deleted++
	s.next = nil

	return nil
}

func (s *fakeRelayCredentialStore) find(cred *relaycredential.Credential) (*relaycredential.Credential, error) {
	if s.readErr != nil {
		return nil, s.readErr
	}

	if cred == nil {
		return nil, relaycredential.ErrNotFound
	}

	return cred, nil
}

// fakeWranglerClient は wrangler。呼んだ順を calls に残し、配備に渡した中身を deployed に残す。
type fakeWranglerClient struct {
	calls    *[]string
	loginErr error
	noZone   bool
	zoneErr  error
	// noFCM は、Worker に FCM_SERVICE_ACCOUNT が無いこと（既定はある）。secretErr があれば確かめるときに返す。
	noFCM     bool
	secretErr error
	versionID string
	deployErr error
	deployed  []WranglerDeployment
}

func (c *fakeWranglerClient) CheckLogin(_ context.Context) error {
	*c.calls = append(*c.calls, "check_login")

	return c.loginErr
}

func (c *fakeWranglerClient) HasZone(_ context.Context, _ relaycredential.Host) (bool, error) {
	*c.calls = append(*c.calls, "has_zone")
	if c.zoneErr != nil {
		return false, c.zoneErr
	}

	return !c.noZone, nil
}

func (c *fakeWranglerClient) HasSecret(_ context.Context, name string) (bool, error) {
	*c.calls = append(*c.calls, "has_secret")
	if c.secretErr != nil {
		return false, c.secretErr
	}

	return name != relaycredential.NameFCMServiceAccount || !c.noFCM, nil
}

func (c *fakeWranglerClient) Deploy(_ context.Context, d WranglerDeployment) (string, error) {
	*c.calls = append(*c.calls, "deploy")
	c.deployed = append(c.deployed, d)

	if c.deployErr != nil {
		return "", c.deployErr
	}

	if d.DryRun {
		return "", nil
	}

	return c.versionID, nil
}

// fakeRelayCredentials は、資格情報の保管の relay と relay_next。nil なら無い。err があれば読むときに返す。
// PromoteRelayNext は、移そうとした資格情報を promoted に残し、relay を置き換えて relay_next を消す。
// promoteErr があれば、どちらも変えずにそれを返す。
type fakeRelayCredentials struct {
	current    *relaycredential.Credential
	next       *relaycredential.Credential
	err        error
	promoteErr error
	promoted   []*relaycredential.Credential
}

func (f *fakeRelayCredentials) FindRelay(context.Context) (*relaycredential.Credential, error) {
	if f.err != nil {
		return nil, f.err
	}

	if f.current == nil {
		return nil, relaycredential.ErrNotFound
	}

	return f.current, nil
}

func (f *fakeRelayCredentials) FindRelayNext(context.Context) (*relaycredential.Credential, error) {
	if f.err != nil {
		return nil, f.err
	}

	if f.next == nil {
		return nil, relaycredential.ErrNotFound
	}

	return f.next, nil
}

func (f *fakeRelayCredentials) PromoteRelayNext(_ context.Context, cred *relaycredential.Credential) error {
	f.promoted = append(f.promoted, cred)
	if f.promoteErr != nil {
		return f.promoteErr
	}

	f.current = cred
	f.next = nil

	return nil
}

// fakeRelayStep は、Connect の1回の結果。reason が空でなければ、その理由の ConnectError でつなげなかったことにする。
// 空なら、つながったあと ended の理由で終わったことにする。
type fakeRelayStep struct {
	reason relayconnection.Reason
	ended  relayconnection.Reason
}

// fakeRelayClient は、steps を順に返し、つないだ住所と鍵を「<住所> <鍵>」の形で dialed に残す。
// steps を使い切ったら stop を呼んで止め、つなげなかったことにする。
type fakeRelayClient struct {
	steps  []fakeRelayStep
	dialed []string
	stop   context.CancelFunc
}

func (f *fakeRelayClient) Connect(
	_ context.Context,
	cred *relaycredential.Credential,
) (<-chan relayconnection.Reason, error) {
	f.dialed = append(f.dialed, cred.RelayURL()+" "+cred.PCKey())

	if len(f.steps) == 0 {
		f.stop()

		return nil, errors.New("stopped")
	}

	step := f.steps[0]
	f.steps = f.steps[1:]

	if step.reason != relayconnection.ReasonNone {
		return nil, &relayconnection.ConnectError{Reason: step.reason}
	}

	ended := make(chan relayconnection.Reason, 1)
	ended <- step.ended

	return ended, nil
}

// fakePairingCodeClient は、code と err を返し、呼ばれた回数を calls に残す。
type fakePairingCodeClient struct {
	code  *pairingcode.PairingCode
	err   error
	calls int
}

func (f *fakePairingCodeClient) IssueCode(_ context.Context) (*pairingcode.PairingCode, error) {
	f.calls++

	if f.err != nil {
		return nil, f.err
	}

	return f.code, nil
}

// fakeRelayNotifier は、知らせた取り次ぎ役とのつながりの状態を順に残す。
type fakeRelayNotifier struct {
	states []string
}

func (n *fakeRelayNotifier) RelayConnectionChanged(_ context.Context, state string) {
	n.states = append(n.states, state)
}

// fakeYouTubeUploadRepository は、YouTube に上げた動画の記録。行は加えた順に持ち、Create は本物と同じく同じ動画の前の行を
// 今の行でなくし、同じ ID の行があればその行を今の行にする。
type fakeYouTubeUploadRepository struct {
	mu      sync.Mutex
	uploads []*youtubeupload.YouTubeUpload
	err     error // 設定すると全メソッドがこのエラーを返す
}

func (r *fakeYouTubeUploadRepository) Create(_ context.Context, u *youtubeupload.YouTubeUpload) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	found := false

	for i, cur := range r.uploads {
		if cur.VideoID() != u.VideoID() {
			continue
		}

		rec := youtubeUploadRecord(cur)
		rec.Current = cur.ID() == u.ID()
		found = found || rec.Current
		r.uploads[i] = youtubeupload.Reconstruct(rec)
	}

	if !found {
		r.uploads = append(r.uploads, u)
	}

	return nil
}

func (r *fakeYouTubeUploadRepository) ListCurrentByProject(
	_ context.Context, projectID project.ID,
) ([]*youtubeupload.YouTubeUpload, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	out := []*youtubeupload.YouTubeUpload{}

	for _, u := range r.uploads {
		if u.ProjectID() == projectID && u.Current() {
			out = append(out, u)
		}
	}

	return out, nil
}

func youtubeUploadRecord(u *youtubeupload.YouTubeUpload) youtubeupload.Record {
	return youtubeupload.Record{
		ID: u.ID(), VideoID: u.VideoID(), ProjectID: u.ProjectID(), ContentRevision: u.ContentRevision(),
		Privacy: u.Privacy(), Current: u.Current(), UploadedAt: u.UploadedAt(), PrivacyChangedAt: u.PrivacyChangedAt(),
		Title: u.Title(),
	}
}

// fakeSend は、fakeYouTubeUploadClient.SendUpload の1回の答え。
type fakeSend struct {
	id  string
	err error
}

// fakeYouTubeUploadClient は、YouTube の再開できる送信の fake。SendUpload は sends を順に返し、尽きたら最後のものを返す。
// sendHook を設定すると、SendUpload が答える前に呼ぶ（送信の間に取り消すテストに使う）。
type fakeYouTubeUploadClient struct {
	mu         sync.Mutex
	refreshErr error
	startURL   string
	startErr   error
	sends      []fakeSend
	sendHook   func()
	// statusID と statusErr は UploadStatus の答え
	statusID  string
	statusErr error

	refreshed []string             // Refresh に渡された更新用の鍵
	started   []YouTubeUploadStart // StartUpload に渡したもの
	sent      []string             // SendUpload に渡した送信先の場所
	queried   []string             // UploadStatus に渡した送信先の場所
}

func (c *fakeYouTubeUploadClient) Refresh(
	_ context.Context,
	_ *youtubeaccount.Client,
	refreshToken string,
) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.refreshed = append(c.refreshed, refreshToken)
	if c.refreshErr != nil {
		return "", c.refreshErr
	}

	return "access", nil
}

func (c *fakeYouTubeUploadClient) StartUpload(_ context.Context, _ string, upload YouTubeUploadStart) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.started = append(c.started, upload)
	if c.startErr != nil {
		return "", c.startErr
	}

	return c.startURL, nil
}

func (c *fakeYouTubeUploadClient) SendUpload(_ context.Context, _, uploadURL, _ string) (string, error) {
	c.mu.Lock()
	c.sent = append(c.sent, uploadURL)

	answer := fakeSend{err: errFake}
	if len(c.sends) > 0 {
		answer = c.sends[min(len(c.sent), len(c.sends))-1]
	}

	hook := c.sendHook
	c.mu.Unlock()

	if hook != nil {
		hook()
	}

	return answer.id, answer.err
}

// UploadStatus は、本物と同じく、止まった ctx では問い合わせずに ErrYouTubeCanceled を返す。
func (c *fakeYouTubeUploadClient) UploadStatus(ctx context.Context, _, uploadURL string, _ int64) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.queried = append(c.queried, uploadURL)

	if ctx.Err() != nil {
		return "", ErrYouTubeCanceled
	}

	return c.statusID, c.statusErr
}

// putFileStat は、c のファイル path の大きさと時刻を置く（書き出しの命令がファイルを描いたことにする）。
func putFileStat(c *fakeVideoFileClient, path string, s FileStat) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.stats == nil {
		c.stats = map[string]FileStat{}
	}

	c.stats[path] = s
}
