package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 知らせの名前（設計書の「中核から画面への知らせ」の event）。画面の notifications.ts と同じ名前にする。
// notice（data は message）は、送り手と画面での見せ方を #31 で作る。
const (
	eventQueueChanged       = "queue_changed"
	eventMapChanged         = "map_changed"
	eventConnectionChanged  = "connection_changed"
	eventPublicationChanged = "publication_changed"
)

// emitter は Wails のイベントを送る部分。main.go から app.Event を渡す。
type emitter interface {
	Emit(name string, data ...any) bool
}

// Notifier は中核の変化を画面へ知らせる。中身は対象の ID だけにし、画面は受けたら取り直す。
// usecase の port（Notifier）のメソッドは、使う usecase と一緒に port.go へ足す。ConnectionChanged は AgentConnectionUsecase が呼ぶ。
// ほかの呼ぶ側は次の PR が足す（port のメソッド・main.go の組み立て・fake・usecase のテストを含む）。
//   - #29（PR #156）：RequestUsecase.Create の確定の後に QueueChanged と MapChanged
type Notifier struct {
	events emitter
}

var _ usecase.Notifier = (*Notifier)(nil)

// NewNotifier は Notifier を作る。
func NewNotifier(events emitter) *Notifier {
	return &Notifier{events: events}
}

// QueueChanged は作成キューの依頼が変わったことを知らせる。
func (n *Notifier) QueueChanged(_ context.Context, requestID string) {
	n.events.Emit(eventQueueChanged, map[string]string{"request_id": requestID})
}

// MapChanged はプロジェクトのマップが変わったことを知らせる。
func (n *Notifier) MapChanged(_ context.Context, projectID string) {
	n.events.Emit(eventMapChanged, map[string]string{"project_id": projectID})
}

// ConnectionChanged は作成の AI とのつながりが変わったことを知らせる。agent は claude_code か codex、state は変わった後の状態。
func (n *Notifier) ConnectionChanged(_ context.Context, agent, state string) {
	n.events.Emit(eventConnectionChanged, map[string]string{"agent": agent, "state": state})
}

// PublicationChanged はプロジェクトの公開が変わったことを知らせる。
func (n *Notifier) PublicationChanged(_ context.Context, projectID string) {
	n.events.Emit(eventPublicationChanged, map[string]string{"project_id": projectID})
}
