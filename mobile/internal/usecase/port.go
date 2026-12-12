package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// 取り次ぎ役との通信の結果のエラー（mobile-implement の rules 5.3）。
var (
	// ErrInvalidInput は、取り次ぎ役が1通の形を誤りとしたこと（400 INVALID_INPUT）を表す。
	ErrInvalidInput = errors.New("usecase: invalid input")
	// ErrRelayUnavailable は、取り次ぎ役の住所が無い・つながらない・答えが読めないことを表す。
	ErrRelayUnavailable = errors.New("usecase: relay unavailable")
	// ErrPCOffline は、PC が取り次ぎ役とつながっていないこと（503 PC_OFFLINE）を表す。
	ErrPCOffline = errors.New("usecase: pc offline")
	// ErrResultUnknown は、待ち時間を過ぎて PC で処理されたかが分からないこと（504 RESULT_UNKNOWN）を表す。
	ErrResultUnknown = errors.New("usecase: result unknown")
	// ErrAppUpdateRequired は、取り次ぎ役がこのアプリの取り決めの版を受けないこと（426 APP_UPDATE_REQUIRED）を表す。
	ErrAppUpdateRequired = errors.New("usecase: app update required")
)

// RejectedError は、PC の境界が操作を断ったこと（409 の rejected）を表す。Code は PC の AppError のコード、
// Detail は補足の field（無ければ空）。CurrentState は STATE_CONFLICT の今の状態（無ければ空。手直しの保存で、前の声の
// 作り直しの写しが残って断られたことを見分けるのに使う）。
type RejectedError struct {
	Code         string
	Detail       string
	CurrentState string
}

func (e *RejectedError) Error() string { return "pc rejected: " + e.Code }

// DeviceStore は、このスマホのつなぎ込みを端末の暗号化した保管に置く。
type DeviceStore interface {
	Load(ctx context.Context) (*device.Device, error)
	Save(ctx context.Context, d *device.Device) error
	// Delete は、つなぎ込みを保管から消す（設計書の phone_storage の削除の単位。鍵を断られたとき）。
	// スイッチ「できたら知らせる」の値（notify_enabled）は残す。
	Delete(ctx context.Context) error
	// LoadNotify は、スイッチ「できたら知らせる」の値（phone_storage の notify_enabled）を読む。置いていなければ既定のオン。
	LoadNotify(ctx context.Context) (bool, error)
	// SaveNotify は、スイッチ「できたら知らせる」の値を置く。つなぎ込みは変えない。
	SaveNotify(ctx context.Context, enabled bool) error
}

// PCClient は、取り次ぎ役を通して PC の中核に操作を送る（設計書の「スマホの操作を取り次ぐ」の op ごとに1つ）。
type PCClient interface {
	ListProjects(ctx context.Context, d *device.Device, p ListProjectsParams) (*ListProjectsResult, error)
	ListVideos(ctx context.Context, d *device.Device, p ListVideosParams) (*ListVideosResult, error)
	ListTemplates(ctx context.Context, d *device.Device, p ListTemplatesParams) (*ListTemplatesResult, error)
	CreateRequest(ctx context.Context, d *device.Device, p CreateRequestParams) (*CreateRequestResult, error)
	ListQueue(ctx context.Context, d *device.Device, p ListQueueParams) (*ListQueueResult, error)
	CancelRequest(ctx context.Context, d *device.Device, p CancelRequestParams) (*CancelRequestResult, error)
	RetryRequest(ctx context.Context, d *device.Device, p RetryRequestParams) (*RetryRequestResult, error)
	GetFixContent(ctx context.Context, d *device.Device, p GetFixContentParams) (*GetFixContentResult, error)
	SaveFix(ctx context.Context, d *device.Device, p SaveFixParams) (*SaveFixResult, error)
	// UnpairSelf は、このスマホを外すよう頼む（op=unpair_self。payload も答えの result も空）。
	UnpairSelf(ctx context.Context, d *device.Device) error
}

// ListProjectsParams は list_projects の入力。Cursor は前の答えの続きの位置で、空は始めから。
type ListProjectsParams struct {
	Cursor string
}

// ListProjectsResult は list_projects の答えの1回分。NextCursor は続きの位置で、続きが無ければ空。
type ListProjectsResult struct {
	Items      []ProjectSummary
	NextCursor string
}

// ProjectSummary はプロジェクトの一覧の1件。DefaultRootTemplateID・DefaultDeriveTemplateID はプロジェクトの既定の
// テンプレートで、選んでいなければ空。
type ProjectSummary struct {
	ID                      string
	Name                    string
	Description             string
	VideoCount              int64
	Making                  bool
	DefaultRootTemplateID   string
	DefaultDeriveTemplateID string
}

// ListVideosParams は list_videos の入力。
type ListVideosParams struct {
	ProjectID string
	Cursor    string
}

// ListVideosResult は list_videos の答えの1回分。Items は親の下に派生が続く順に並ぶ。
type ListVideosResult struct {
	Items      []VideoSummary
	NextCursor string
}

// VideoSummary は動画の一覧の1件。元の動画では ParentVideoID・Term が空で CutTimeMs が0、YouTube に上がっていなければ
// YouTubeVideoID が空。YouTubeOutdated は前の内容の版だけが YouTube に上がっているか（公開中に手直しして、次の反映を待つ）。
// Depth は元の動画を0とした深さ。
type VideoSummary struct {
	ID              string
	Title           string
	State           string
	ParentVideoID   string
	CutTimeMs       int64
	Term            string
	DurationMs      int64
	Depth           int64
	YouTubeVideoID  string
	YouTubeOutdated bool
	Failed          bool
}

// ListTemplatesParams は list_templates の入力。Kind は root か derive で、空なら絞らない。
type ListTemplatesParams struct {
	Kind   string
	Cursor string
}

// ListTemplatesResult は list_templates の答えの1回分（保存済みのテンプレートだけ）。
type ListTemplatesResult struct {
	Items      []TemplateSummary
	NextCursor string
}

// TemplateSummary はテンプレートの一覧の1件。IsDefault は、どれかのプロジェクトの既定か。
type TemplateSummary struct {
	ID          string
	Kind        string
	Name        string
	Description string
	LengthLabel string
	IsDefault   bool
}

// CreateRequestParams は create_request の入力。ClientRequestID はスマホが作った依頼の UUID。Title・Description は root だけ、
// ParentVideoID・CutTimeMs・Term は derive だけ、VideoID・Instruction は instruct_fix だけで送る。TemplateID は instruct_fix では
// 送らない。Agent は空なら送らず、PC の設定の既定にする。
type CreateRequestParams struct {
	ClientRequestID string
	Kind            string
	ProjectID       string
	TemplateID      string
	Title           string
	Description     string
	ParentVideoID   string
	CutTimeMs       int64
	Term            string
	VideoID         string
	Instruction     string
	Agent           string
}

// CreateRequestResult は create_request の答え。Duplicate は、同じ client_request_id の前の依頼を返したか。
type CreateRequestResult struct {
	RequestID string
	VideoID   string
	Duplicate bool
}

// ListQueueParams は list_queue の入力。
type ListQueueParams struct {
	Cursor string
}

// ListQueueResult は list_queue の答えの1回分。Items は PC の待ちの並びの順（取り消し済みは含まない）。
type ListQueueResult struct {
	Items      []RequestSummary
	NextCursor string
}

// RequestSummary は作成キューの依頼の1件。Stage・StartedAt は作成中だけに入り、ほかは空とゼロの値。ErrorSummary は失敗の要約で、
// 無ければ空。Kind・State・Stage は PC の値（root_create・running・voice など）のまま。
type RequestSummary struct {
	ID            string
	Kind          string
	State         string
	Title         string
	QueuePosition int64
	Stage         string
	StartedAt     time.Time
	ErrorSummary  string
}

// CancelRequestParams は cancel_request の入力。
type CancelRequestParams struct {
	RequestID string
}

// CancelRequestResult は cancel_request の答え。State は取り消した後の状態（canceled か canceling）。
type CancelRequestResult struct {
	State string
}

// RetryRequestParams は retry_request の入力。
type RetryRequestParams struct {
	RequestID string
}

// RetryRequestResult は retry_request の答え。QueuePosition は待ちに戻した依頼の新しい並び（今の最大 + 1）。
type RetryRequestResult struct {
	QueuePosition int64
}

// GetFixContentParams は get_fix_content の入力。
type GetFixContentParams struct {
	VideoID string
}

// GetFixContentResult は get_fix_content の答え（場面の配列と内容の版）。
type GetFixContentResult struct {
	ContentRevision int64
	Scenes          []FixScene
}

// FixScene は、手直しの中身の1つの場面。Texts は場面の文字、Narrations はナレーションの文。
type FixScene struct {
	SceneID    string
	Texts      []FixElement
	Narrations []FixElement
}

// FixElement は、手直しの中身の1つの要素。Kind は text・code・narration のどれか。
type FixElement struct {
	ElementID string
	Kind      string
	Value     string
}

// SaveFixParams は save_fix の入力。ClientRequestID はスマホが作った UUID。
type SaveFixParams struct {
	ClientRequestID         string
	VideoID                 string
	ExpectedContentRevision int64
	Edits                   []FixEdit
}

// FixEdit は、画面で直した1つの要素。Target は text か narration。
type FixEdit struct {
	SceneID   string
	Target    string
	ElementID string
	Value     string
}

// SaveFixResult は save_fix の答え。RequestID は、ナレーションを直したときの声の作り直しの依頼の ID で、文字だけなら空。
type SaveFixResult struct {
	ContentRevision int64
	RequestID       string
}

// RelayClient は、取り次ぎ役のスマホの窓口と話す。
type RelayClient interface {
	Pair(ctx context.Context, code device.Code, deviceName string) (*device.Device, error)
	// RegisterPush は、知らせの届け先（FCM のトークン）と、知らせる種類を取り次ぎ役に置く（設計書「知らせの受け取りを登録する」）。
	RegisterPush(ctx context.Context, d *device.Device, p RegisterPushParams) error
}

// RegisterPushParams は「知らせの受け取りを登録する」の入力。NotifyDone・NotifyFailed は、作成が終わったとき・失敗したときに知らせるか。
type RegisterPushParams struct {
	PushToken    string
	NotifyDone   bool
	NotifyFailed bool
}
