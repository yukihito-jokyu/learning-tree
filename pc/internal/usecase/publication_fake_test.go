package usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// fakePublicationRepository は、公開の記録の手書きの差し替え。行は保存した値の写しで持つ。
type fakePublicationRepository struct {
	mu        sync.Mutex
	pubs      []*publication.Publication
	published map[project.ID][]publication.PublishedVideo
	err       error // 設定すると全メソッドがこのエラーを返す
	saved     int   // Create・Update を呼んだ回数
}

func (r *fakePublicationRepository) FindByProject(_ context.Context, id project.ID) (*publication.Publication, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	for _, p := range r.pubs {
		if p.ProjectID() == id {
			return copyPublication(p), nil
		}
	}

	return nil, publication.ErrNotFound
}

func (r *fakePublicationRepository) List(context.Context) ([]*publication.Publication, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	items := make([]*publication.Publication, 0, len(r.pubs))
	for _, p := range r.pubs {
		items = append(items, copyPublication(p))
	}

	return items, nil
}

func (r *fakePublicationRepository) Create(_ context.Context, p *publication.Publication) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	r.saved++
	r.pubs = append(r.pubs, copyPublication(p))

	return nil
}

func (r *fakePublicationRepository) Update(_ context.Context, p *publication.Publication) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	i := slices.IndexFunc(r.pubs, func(o *publication.Publication) bool { return o.ProjectID() == p.ProjectID() })
	if i < 0 || r.pubs[i].Revision() != p.Revision()-1 {
		return ErrRevisionConflict
	}

	r.saved++
	r.pubs[i] = copyPublication(p)

	return nil
}

func (r *fakePublicationRepository) ListPublishedVideos(
	_ context.Context, id project.ID,
) ([]publication.PublishedVideo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	return slices.Clone(r.published[id]), nil
}

func (r *fakePublicationRepository) ReplacePublishedVideos(
	_ context.Context, id project.ID, videos []publication.PublishedVideo,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	if r.published == nil {
		r.published = map[project.ID][]publication.PublishedVideo{}
	}

	r.published[id] = slices.Clone(videos)

	return nil
}

// find は、保存した公開を返す（テストが結果を確かめるのに使う）。
func (r *fakePublicationRepository) find(id project.ID) *publication.Publication {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, p := range r.pubs {
		if p.ProjectID() == id {
			return p
		}
	}

	return nil
}

func copyPublication(p *publication.Publication) *publication.Publication {
	phrase, ok := p.Passphrase()

	rec := publication.Record{
		ProjectID:       p.ProjectID(),
		State:           p.State(),
		Scope:           p.Scope(),
		Roots:           p.Roots(),
		Viewer:          p.Viewer(),
		Slug:            p.Slug(),
		RunID:           p.RunID(),
		MapRevision:     p.MapRevision(),
		LastReflectedAt: p.LastReflectedAt(),
		Revision:        p.Revision(),
	}
	if ok {
		rec.Passphrase = &phrase
	}

	return publication.Reconstruct(rec)
}

// runRequest は、公開の処理の依頼と、その run。
type runRequest struct {
	request *request.Request
	run     publication.RunID
}

// fakePublishRequests は、公開の処理の依頼の記録の手書きの差し替え。
type fakePublishRequests struct {
	mu          sync.Mutex
	requests    []runRequest
	maxPosition int64
	err         error // 設定すると全メソッドがこのエラーを返す
}

func (r *fakePublishRequests) MaxQueuePosition(context.Context) (int64, error) {
	return r.maxPosition, r.err
}

func (r *fakePublishRequests) CreateInRun(_ context.Context, req *request.Request, run publication.RunID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	r.requests = append(r.requests, runRequest{request: req, run: run})

	return nil
}

func (r *fakePublishRequests) ListStatesByRun(_ context.Context, run publication.RunID) ([]request.State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var states []request.State

	for _, rr := range r.requests {
		if rr.run == run {
			states = append(states, rr.request.State())
		}
	}

	return states, nil
}

func (r *fakePublishRequests) AdoptOpenYouTubeRequests(
	_ context.Context, projectID project.ID, run publication.RunID, videoIDs []video.ID,
) ([]video.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var ids []video.ID

	for i, rr := range r.requests {
		if rr.request.ProjectID() != projectID || !adoptable(rr) || !slices.Contains(videoIDs, rr.request.VideoID()) {
			continue
		}

		r.requests[i].run = run

		if !slices.Contains(ids, rr.request.VideoID()) {
			ids = append(ids, rr.request.VideoID())
		}
	}

	return ids, nil
}

// UpdateState は、依頼の状態を書いたことにする（依頼は写しでないので、状態はもう変わっている）。
func (r *fakePublishRequests) UpdateState(context.Context, *request.Request) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.err
}

// ListOpenByVideos は、videoIDs の動画の待ち・作成中・取り消し中・失敗の依頼を、待ちの並びの順で返す。
func (r *fakePublishRequests) ListOpenByVideos(_ context.Context, videoIDs []video.ID) ([]*request.Request, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var open []*request.Request

	for _, rr := range r.requests {
		s := rr.request.State()
		if (s.IsActive() || s == request.StateFailed) && slices.Contains(videoIDs, rr.request.VideoID()) {
			open = append(open, rr.request)
		}
	}

	slices.SortFunc(open, func(a, b *request.Request) int { return cmp.Compare(a.QueuePosition(), b.QueuePosition()) })

	return open, nil
}

// ListOpenYouTubeByProject は、プロジェクトの YouTube の依頼のうち、待ち・作成中・取り消し中・失敗のものを、待ちの並びの順で返す。
func (r *fakePublishRequests) ListOpenYouTubeByProject(
	_ context.Context, projectID project.ID,
) ([]*request.Request, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var open []*request.Request

	for _, rr := range r.requests {
		s, kind := rr.request.State(), rr.request.Kind()
		youtube := kind == request.KindYouTubeUpload || kind == request.KindYouTubeUpdate

		if youtube && (s.IsActive() || s == request.StateFailed) && rr.request.ProjectID() == projectID {
			open = append(open, rr.request)
		}
	}

	slices.SortFunc(open, func(a, b *request.Request) int { return cmp.Compare(a.QueuePosition(), b.QueuePosition()) })

	return open, nil
}

// ListStatesByProject は、プロジェクトの依頼の状態を、重ねずに名前の順で返す。
func (r *fakePublishRequests) ListStatesByProject(_ context.Context, projectID project.ID) ([]request.State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var states []request.State

	for _, rr := range r.requests {
		if rr.request.ProjectID() == projectID && !slices.Contains(states, rr.request.State()) {
			states = append(states, rr.request.State())
		}
	}

	slices.Sort(states)

	return states, nil
}

// ListFailedByProject は、プロジェクトの全ての種類の失敗の依頼を、待ちの並びの順で返す。
func (r *fakePublishRequests) ListFailedByProject(_ context.Context, projectID project.ID) ([]*request.Request, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var failed []*request.Request

	for _, rr := range r.requests {
		if rr.request.State() == request.StateFailed && rr.request.ProjectID() == projectID {
			failed = append(failed, rr.request)
		}
	}

	slices.SortFunc(
		failed,
		func(a, b *request.Request) int { return cmp.Compare(a.QueuePosition(), b.QueuePosition()) },
	)

	return failed, nil
}

// ListByRun は、run の依頼を、待ちの並びの順で返す。
func (r *fakePublishRequests) ListByRun(_ context.Context, run publication.RunID) ([]*request.Request, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	var reqs []*request.Request

	for _, rr := range r.requests {
		if rr.run == run {
			reqs = append(reqs, rr.request)
		}
	}

	slices.SortFunc(reqs, func(a, b *request.Request) int { return cmp.Compare(a.QueuePosition(), b.QueuePosition()) })

	return reqs, nil
}

// AdoptRequests は、ids の依頼を run の依頼にする。
func (r *fakePublishRequests) AdoptRequests(_ context.Context, run publication.RunID, ids []request.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	for i, rr := range r.requests {
		if slices.Contains(ids, rr.request.ID()) {
			r.requests[i].run = run
		}
	}

	return nil
}

// inRun は、run の依頼を返す（テストが結果を確かめるのに使う）。
func (r *fakePublishRequests) inRun(run publication.RunID) []*request.Request {
	r.mu.Lock()
	defer r.mu.Unlock()

	var reqs []*request.Request

	for _, rr := range r.requests {
		if rr.run == run {
			reqs = append(reqs, rr.request)
		}
	}

	return reqs
}

// fakePublicMapClient は、取り次ぎ役の公開の情報のつなぎの手書きの差し替え。
// errUnauthorized は、取り次ぎ役が PC の鍵が合わないと断った（401 の UNAUTHORIZED）ときに PublicMapClient が返す誤り。
var errUnauthorized = fmt.Errorf("%w: status 401", ErrPublicMapUnauthorized)

type fakePublicMapClient struct {
	mu      sync.Mutex
	images  int
	maps    []PublicMap
	deleted []int64 // DeleteMap に渡した revision
	putErr  error   // 設定すると PutMap がこのエラーを返す
	err     error   // 設定すると全メソッドがこのエラーを返す
	// entered と release を設定すると、1回目の PutMap は entered を閉じてから release を待つ（並んだ流れを止めて見るため）
	entered, release chan struct{}
	blocked          bool
	deleteStale      int    // DeleteMap が先にこの回数だけ STALE を返す
	putStale         int    // PutMap が先にこの回数だけ STALE を返す
	staleAt          int64  // STALE の答えに入れる、取り次ぎ役の今の revision
	onDelete         func() // 設定すると DeleteMap が消した後に呼ぶ（消している間に記録が変わるのを見るため）
}

func (c *fakePublicMapClient) PutImage(
	context.Context, *relaycredential.Credential, publication.Slug, []byte,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.err != nil {
		return c.err
	}

	c.images++

	return nil
}

func (c *fakePublicMapClient) PutMap(
	_ context.Context, _ *relaycredential.Credential, _ publication.Slug, m PublicMap,
) error {
	c.mu.Lock()
	if c.release != nil && !c.blocked {
		c.blocked = true
		c.mu.Unlock()
		close(c.entered)
		<-c.release
		c.mu.Lock()
	}
	defer c.mu.Unlock()

	if c.err != nil {
		return c.err
	}

	if c.putErr != nil {
		return c.putErr
	}

	if c.putStale > 0 {
		c.putStale--

		return &PublicMapStaleError{Revision: c.staleAt}
	}

	c.maps = append(c.maps, m)

	return nil
}

func (c *fakePublicMapClient) DeleteMap(
	_ context.Context, _ *relaycredential.Credential, _ publication.Slug, revision int64,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.err != nil {
		return c.err
	}

	c.deleted = append(c.deleted, revision)

	if c.deleteStale > 0 {
		c.deleteStale--

		return &PublicMapStaleError{Revision: c.staleAt}
	}

	if c.onDelete != nil {
		c.onDelete()
	}

	return nil
}

// fakePublicationWaker は、公開の処理役を起こした回数を数える。
type fakePublicationWaker struct {
	mu    sync.Mutex
	count int
}

func (w *fakePublicationWaker) Advance() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.count++
}

// fakePublicationNotifier は、公開が変わった知らせを記録する。
type fakePublicationNotifier struct {
	mu      sync.Mutex
	changed []string
	notices []string // Notice の文
	causes  []error  // Notice のもとになった誤り
	queues  int      // QueueChanged を呼んだ回数
}

func (n *fakePublicationNotifier) QueueChanged(context.Context, string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.queues++
}

func (n *fakePublicationNotifier) Notice(_ context.Context, message string, cause error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.notices = append(n.notices, message)
	n.causes = append(n.causes, cause)
}

func (n *fakePublicationNotifier) PublicationChanged(_ context.Context, projectID string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.changed = append(n.changed, projectID)
}

func (n *fakePublicationNotifier) queueChangedCount() int {
	n.mu.Lock()
	defer n.mu.Unlock()

	return n.queues
}

var testRelayCredential = relaycredential.Reconstruct(
	"https://study.example.com", "11111111-2222-4333-8444-555555555555", "key",
)

// checkStateErr は、err が want か、want が StateConflictError なら同じ今の状態の StateConflictError であることを確かめる。
func checkStateErr(t *testing.T, err, want error) {
	t.Helper()

	if wantConflict, ok := errors.AsType[*StateConflictError](want); ok {
		conflict, isConflict := errors.AsType[*StateConflictError](err)
		if !isConflict || conflict.CurrentState != wantConflict.CurrentState {
			t.Fatalf("error = %v, want STATE_CONFLICT（%s）", err, wantConflict.CurrentState)
		}

		return
	}

	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

// adoptable は、rr が新しい run に移す依頼（待ち・作成中・取り消し中・失敗の、YouTube に上げる依頼か run の設定を変える依頼）かを返す。
func adoptable(rr runRequest) bool {
	open := rr.request.State().IsActive() || rr.request.State() == request.StateFailed
	kind := rr.request.Kind() == request.KindYouTubeUpload ||
		(rr.request.Kind() == request.KindYouTubeUpdate && rr.run != "")

	return open && kind
}
