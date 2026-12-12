package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
)

// notificationResendInterval は、残っている知らせを送り直す間隔（設計書の「完了と失敗をスマホに知らせる」の3。
// つながっている間は5分ごとに古い順に送り直す）。
const notificationResendInterval = 5 * time.Minute

// NotificationWorker は、スマホから頼んだ依頼が終わったときの知らせを、取り次ぎ役へ古い順に送る処理役（設計書の
// 「完了と失敗をスマホに知らせる」）。アプリに1つだけ置き、1つの流れで1件ずつ送るので、知らせを置いたとき・つながったとき・
// 5分ごとが重なっても、同じ知らせを答えを待つ間に2回送らない。送れなくても依頼の結果は変えない。
type NotificationWorker struct {
	notifications PendingNotificationRepository
	relay         NotificationRelayClient
	notifier      NotificationNotifier
	now           func() time.Time
	after         func(d time.Duration) <-chan time.Time
	wake          chan struct{}
}

// NewNotificationWorker は NotificationWorker を作る。
func NewNotificationWorker(
	notifications PendingNotificationRepository,
	relay NotificationRelayClient,
	notifier NotificationNotifier,
) *NotificationWorker {
	return &NotificationWorker{
		notifications: notifications,
		relay:         relay,
		notifier:      notifier,
		now:           time.Now,
		after:         time.After,
		wake:          make(chan struct{}, 1),
	}
}

// SendPending は、残っている知らせを送るよう処理役を起こして、すぐ戻る。もう起こしてあれば何もしない。
func (w *NotificationWorker) SendPending() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run は、起こされるたびと、notificationResendInterval ごとに、残っている知らせを古い順に送る。ctx が止まったら戻る。
// つながっていないときも5分ごとに回し、24時間たった行を消す（送る前に、つながっていないと分かって止まる）。
func (w *NotificationWorker) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-w.wake:
		case <-w.after(notificationResendInterval):
		}

		w.send(ctx)
	}
}

// send は、残っている知らせを古い順に1件ずつ送る（sendOne）。つながっていないときと、答えが来ないとき（notify を知らない
// 前の版の取り次ぎ役を含む）と、記録を書けないときは、残りを送らずに終える（行は残り、次に起こされたときにまた古い順に送る）。
func (w *NotificationWorker) send(ctx context.Context) {
	pending, err := w.notifications.List(ctx)
	if err != nil {
		w.fail(ctx, fmt.Errorf("list pending notifications: %w", err))

		return
	}

	now := w.now()

	for _, n := range pending {
		if ctx.Err() != nil || !w.sendOne(ctx, n, now) {
			return
		}
	}
}

// sendOne は、24時間たった行なら消してログに残し、ほかは取り次ぎ役へ送って、sent か skipped を受けたら行を消す。failed と、
// 答えの形が違うときは行を残す。続けて次の行を送ってよいかを返す。
func (w *NotificationWorker) sendOne(
	ctx context.Context,
	n *pendingnotification.PendingNotification,
	now time.Time,
) bool {
	if n.Expired(now) {
		if !w.forget(ctx, n.ID()) {
			return false
		}

		w.notifier.NotificationExpired(ctx, n.ID().String(), n.RequestID().String())

		return true
	}

	outcome, err := w.relay.Notify(ctx, n)
	if err != nil {
		// つながっていない・答えが来ない・接続が切れたときは、ほかの行も送れないので止める。答えの形が違うときは、
		// この行だけを残して次へ進む
		return !errors.Is(err, ErrRelayOffline) && !errors.Is(err, ErrRelayNoAnswer) && ctx.Err() == nil
	}

	if !outcome.Settles() {
		return true
	}

	return w.forget(ctx, n.ID())
}

// forget は id の行を消し、消せたか（もう無かったときも）を返す。消せなければログに残して false を返す。
func (w *NotificationWorker) forget(ctx context.Context, id pendingnotification.ID) bool {
	err := w.notifications.Delete(ctx, id)
	if err == nil || errors.Is(err, pendingnotification.ErrNotFound) {
		return true
	}

	w.fail(ctx, fmt.Errorf("delete pending notification: %w", err))

	return false
}

// fail は、記録を読み書きできなかったことをログに残す。止められて失敗したときは、読み書きの誤りではないので残さない。
func (w *NotificationWorker) fail(ctx context.Context, err error) {
	if ctx.Err() != nil {
		return
	}

	w.notifier.NotificationFailed(ctx, err)
}
