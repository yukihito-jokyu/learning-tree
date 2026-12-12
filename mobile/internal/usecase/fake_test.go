package usecase

import (
	"context"
	"strconv"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

type fakeDeviceStore struct {
	device  *device.Device // 置いてあるつなぎ込み。nil なら無い
	err     error          // 設定すると全メソッドがこのエラーを返す
	saved   []*device.Device
	deleted int // Delete を呼んだ回数
	// deleteErr を設定すると、Delete だけがこのエラーを返す
	deleteErr error
	// notifyOff は、スイッチ「できたら知らせる」がオフか（既定のオンを零値にする）
	notifyOff bool
	// loadErr・saveErr・loadNotifyErr・saveNotifyErr を設定すると、そのメソッドだけがこのエラーを返す
	loadErr, saveErr, loadNotifyErr, saveNotifyErr error
}

func (s *fakeDeviceStore) Load(_ context.Context) (*device.Device, error) {
	if s.err != nil {
		return nil, s.err
	}

	if s.loadErr != nil {
		return nil, s.loadErr
	}

	if s.device == nil {
		return nil, device.ErrNotPaired
	}

	return s.device, nil
}

func (s *fakeDeviceStore) Save(_ context.Context, d *device.Device) error {
	if s.err != nil {
		return s.err
	}

	if s.saveErr != nil {
		return s.saveErr
	}

	s.device = d
	s.saved = append(s.saved, d)

	return nil
}

func (s *fakeDeviceStore) LoadNotify(_ context.Context) (bool, error) {
	if s.err != nil {
		return false, s.err
	}

	if s.loadNotifyErr != nil {
		return false, s.loadNotifyErr
	}

	return !s.notifyOff, nil
}

func (s *fakeDeviceStore) SaveNotify(_ context.Context, enabled bool) error {
	if s.err != nil {
		return s.err
	}

	if s.saveNotifyErr != nil {
		return s.saveNotifyErr
	}

	s.notifyOff = !enabled

	return nil
}

type fakeRelayClient struct {
	device *device.Device // Pair が返すつなぎ込み
	err    error          // 設定すると全メソッドがこのエラーを返す
	sent   []string       // 取り次ぎ役へ送ったコードとスマホの名前を「<コード> <名前>」で順に残す
	// pushErr を設定すると、RegisterPush だけがこのエラーを返す。pushed は RegisterPush で送ったものを順に残す
	pushErr error
	pushed  []RegisterPushParams
	// pushStarted と pushRelease を設定すると、RegisterPush は送り始めたことを pushStarted で知らせ、pushRelease が閉じるまで待つ
	pushStarted chan<- struct{}
	pushRelease <-chan struct{}
}

func (c *fakeRelayClient) RegisterPush(_ context.Context, _ *device.Device, p RegisterPushParams) error {
	if c.pushStarted != nil {
		c.pushStarted <- struct{}{}

		<-c.pushRelease
	}

	c.pushed = append(c.pushed, p)
	if c.err != nil {
		return c.err
	}

	return c.pushErr
}

func (c *fakeRelayClient) Pair(_ context.Context, code device.Code, deviceName string) (*device.Device, error) {
	c.sent = append(c.sent, code.String()+" "+deviceName)
	if c.err != nil {
		return nil, c.err
	}

	return c.device, nil
}

func (s *fakeDeviceStore) Delete(_ context.Context) error {
	if s.err != nil {
		return s.err
	}

	if s.deleteErr != nil {
		return s.deleteErr
	}

	s.device = nil
	s.deleted++

	return nil
}

// fakePCClient は、PC への操作の差し替え。cursor ごとの答えを返し、受けた入力を順に残す。
type fakePCClient struct {
	projects map[string]*ListProjectsResult // cursor ごとの list_projects の答え
	videos   map[string]*ListVideosResult   // cursor ごとの list_videos の答え
	// templates は cursor ごとの list_templates の答え、created は create_request の答え
	templates map[string]*ListTemplatesResult
	created   *CreateRequestResult
	// queue は cursor ごとの list_queue の答え、canceled・retried は cancel_request・retry_request の答え
	queue    map[string]*ListQueueResult
	canceled *CancelRequestResult
	retried  *RetryRequestResult
	// fixContent・saved は get_fix_content・save_fix の答え
	fixContent *GetFixContentResult
	saved      *SaveFixResult
	err        error    // 設定すると全メソッドがこのエラーを返す
	tokens     []string // 操作に付けたスマホの鍵を順に残す
	sent       []string // 送った操作を「<op> <project_id> <cursor>」で順に残す
}

func (c *fakePCClient) ListProjects(
	_ context.Context,
	d *device.Device,
	p ListProjectsParams,
) (*ListProjectsResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "list_projects - "+p.Cursor)

	if c.err != nil {
		return nil, c.err
	}

	return c.projects[p.Cursor], nil
}

func (c *fakePCClient) ListVideos(_ context.Context, d *device.Device, p ListVideosParams) (*ListVideosResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "list_videos "+p.ProjectID+" "+p.Cursor)

	if c.err != nil {
		return nil, c.err
	}

	return c.videos[p.Cursor], nil
}

func (c *fakePCClient) ListTemplates(
	_ context.Context,
	d *device.Device,
	p ListTemplatesParams,
) (*ListTemplatesResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "list_templates "+p.Kind+" "+p.Cursor)

	if c.err != nil {
		return nil, c.err
	}

	return c.templates[p.Cursor], nil
}

// CreateRequest は、送った依頼を「create_request <client_request_id> <kind> <project_id> <template_id> <parent_video_id>
// <cut_time_ms> <term> <agent>」で残す。
func (c *fakePCClient) CreateRequest(
	_ context.Context,
	d *device.Device,
	p CreateRequestParams,
) (*CreateRequestResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, strings.Join([]string{
		"create_request", p.ClientRequestID, p.Kind, p.ProjectID, p.TemplateID, p.ParentVideoID,
		strconv.FormatInt(p.CutTimeMs, 10), p.Term, p.Agent,
	}, " "))

	if c.err != nil {
		return nil, c.err
	}

	return c.created, nil
}

func (c *fakePCClient) ListQueue(_ context.Context, d *device.Device, p ListQueueParams) (*ListQueueResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "list_queue - "+p.Cursor)

	if c.err != nil {
		return nil, c.err
	}

	return c.queue[p.Cursor], nil
}

// CancelRequest は、送った取り消しを「cancel_request <request_id>」で残す。
func (c *fakePCClient) CancelRequest(
	_ context.Context,
	d *device.Device,
	p CancelRequestParams,
) (*CancelRequestResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "cancel_request "+p.RequestID)

	if c.err != nil {
		return nil, c.err
	}

	return c.canceled, nil
}

// RetryRequest は、送ったもう一度試すを「retry_request <request_id>」で残す。
func (c *fakePCClient) RetryRequest(
	_ context.Context,
	d *device.Device,
	p RetryRequestParams,
) (*RetryRequestResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "retry_request "+p.RequestID)

	if c.err != nil {
		return nil, c.err
	}

	return c.retried, nil
}

// GetFixContent は、読んだ手直しの中身を「get_fix_content <video_id>」で残す。
func (c *fakePCClient) GetFixContent(
	_ context.Context,
	d *device.Device,
	p GetFixContentParams,
) (*GetFixContentResult, error) {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "get_fix_content "+p.VideoID)

	if c.err != nil {
		return nil, c.err
	}

	return c.fixContent, nil
}

// SaveFix は、送った保存を「save_fix <client_request_id> <video_id> <内容の版> <場面>/<種類>/<要素>=<文> …」で残す。
func (c *fakePCClient) SaveFix(_ context.Context, d *device.Device, p SaveFixParams) (*SaveFixResult, error) {
	c.tokens = append(c.tokens, d.Token())

	parts := []string{"save_fix", p.ClientRequestID, p.VideoID, strconv.FormatInt(p.ExpectedContentRevision, 10)}
	for _, e := range p.Edits {
		parts = append(parts, e.SceneID+"/"+e.Target+"/"+e.ElementID+"="+e.Value)
	}

	c.sent = append(c.sent, strings.Join(parts, " "))

	if c.err != nil {
		return nil, c.err
	}

	return c.saved, nil
}

// UnpairSelf は、送った外す操作を「unpair_self」で残す。
func (c *fakePCClient) UnpairSelf(_ context.Context, d *device.Device) error {
	c.tokens = append(c.tokens, d.Token())
	c.sent = append(c.sent, "unpair_self")

	return c.err
}
