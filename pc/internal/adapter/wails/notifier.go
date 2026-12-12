package wails

import (
	"context"
	"log/slog"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 知らせの名前（設計書の「中核から画面への知らせ」の event）。画面の notifications.ts と同じ名前にする。
const (
	eventQueueChanged       = "queue_changed"
	eventMapChanged         = "map_changed"
	eventConnectionChanged  = "connection_changed"
	eventPublicationChanged = "publication_changed"
	eventNotice             = "notice"
	// eventDevicePaired は、PC の記録に新しくスマホを加えたこと。ほかの5つの知らせは showModal の窓の覆いの下になり、
	// 「スマホをつなぐ」の窓を変えられないので足した（人が決めた（2026-12-09、PR #254 の質問で答えた））
	eventDevicePaired = "device_paired"
	// eventDeviceUnpaired は、スマホが自分を外し、PC の記録でも外したこと。画面は設定のつないだスマホの一覧を取り直す
	// （人が決めた（2026-12-12、#261 の質問で答えた））
	eventDeviceUnpaired = "device_unpaired"
)

// emitter は Wails のイベントを送る部分。main.go から app.Event を渡す。
type emitter interface {
	Emit(name string, data ...any) bool
}

// Notifier は中核の変化を画面へ知らせる。中身は対象の ID だけにし、画面は受けたら取り直す。
// usecase の port（Notifier）のメソッドは、使う usecase と一緒に port.go へ足す。呼ぶ側：
//   - RequestUsecase.Create の確定の後に QueueChanged と MapChanged（#29）
//   - AgentConnectionUsecase のつながりの変化で ConnectionChanged（#27）
//   - RelayConnectionUsecase のつながりの変化で RelayConnectionChanged（#73）
//   - QueueWorker の取り出し・終わり・進み具合で QueueChanged と MapChanged、足りない道具で Notice（#31）
//   - DeviceUsecase のスマホの記録で DevicePaired、記録できなかったときに Notice（#75）、スマホが自分を外したときに DeviceUnpaired（#261）
//   - NotificationWorker の、24時間たって消した知らせと、記録を読み書きできなかったこと（画面へは送らずログにだけ残す。#83）
type Notifier struct {
	events emitter
}

var (
	_ usecase.Notifier                = (*Notifier)(nil)
	_ usecase.RelayConnectionNotifier = (*Notifier)(nil)
	_ usecase.DeviceNotifier          = (*Notifier)(nil)
	_ usecase.NotificationNotifier    = (*Notifier)(nil)
)

// NewNotifier は Notifier を作る。
func NewNotifier(events emitter) *Notifier {
	return &Notifier{events: events}
}

// QueueChanged は作成キューが変わったことを知らせる。依頼の ID が空（キューの運転の状態の変化）なら、data に request_id を入れない
// （設計書の「中核から画面への知らせ」の data は、その知らせに要るものだけ）。
func (n *Notifier) QueueChanged(_ context.Context, requestID string) {
	data := map[string]string{}
	if requestID != "" {
		data["request_id"] = requestID
	}

	n.events.Emit(eventQueueChanged, data)
}

// MapChanged はプロジェクトのマップが変わったことを知らせる。
func (n *Notifier) MapChanged(_ context.Context, projectID string) {
	n.events.Emit(eventMapChanged, map[string]string{"project_id": projectID})
}

// ConnectionChanged は作成の AI とのつながりが変わったことを知らせる。agent は claude_code か codex、state は変わった後の状態。
func (n *Notifier) ConnectionChanged(_ context.Context, agent, state string) {
	n.events.Emit(eventConnectionChanged, map[string]string{"agent": agent, "state": state})
}

// RelayConnectionChanged は取り次ぎ役とのつながりが変わったことを知らせる。知らせの名前は作成の AI と同じ connection_changed で、
// 作成の AI の名前（agent）は入れず、変わった後の状態（state）だけを入れる。
func (n *Notifier) RelayConnectionChanged(_ context.Context, state string) {
	n.events.Emit(eventConnectionChanged, map[string]string{"state": state})
}

// PublicationChanged はプロジェクトの公開が変わったことを知らせる。
func (n *Notifier) PublicationChanged(_ context.Context, projectID string) {
	n.events.Emit(eventPublicationChanged, map[string]string{"project_id": projectID})
}

// DevicePaired は、PC の記録に新しくスマホを加えたことを知らせる。画面は「スマホをつなぐ」の窓を開いていれば、名前を入れて
// 「<名前>とつながりました」に変える。
func (n *Notifier) DevicePaired(_ context.Context, deviceID, name string) {
	n.events.Emit(eventDevicePaired, map[string]string{"device_id": deviceID, "name": name})
}

// DeviceUnpaired は、スマホが自分を外し、PC の記録でも外したことを知らせる。
func (n *Notifier) DeviceUnpaired(_ context.Context, deviceID string) {
	n.events.Emit(eventDeviceUnpaired, map[string]string{"device_id": deviceID})
}

// Notice は学習者に伝える1文を知らせる。中身は ID ではなく文で、画面はそのまま示す（設計書の data の message）。
// cause があれば、誤りの中身は画面へ送らずログにだけ残す。
func (n *Notifier) Notice(ctx context.Context, message string, cause error) {
	if cause != nil {
		slog.WarnContext(ctx, "notice", "message", message, "error", cause)
	}

	n.events.Emit(eventNotice, map[string]string{"message": message})
}

// NotificationExpired は、24時間たっても取り次ぎ役へ送れなかったスマホへの知らせを消したことを、ログにだけ残す（設計書の
// 「完了と失敗をスマホに知らせる」の3。学習者には見せない）。
func (*Notifier) NotificationExpired(ctx context.Context, id, requestID string) {
	slog.WarnContext(ctx, "pending notification expired", "notification_id", id, "request_id", requestID)
}

// NotificationFailed は、スマホへの知らせの記録を読み書きできずに送るのをやめたことを、ログにだけ残す。次に送るときにまた試す。
func (*Notifier) NotificationFailed(ctx context.Context, err error) {
	slog.WarnContext(ctx, "send pending notifications failed", "error", err)
}
