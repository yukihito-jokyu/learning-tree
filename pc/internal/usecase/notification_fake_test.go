package usecase

import (
	"context"
	"slices"
	"sync"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// fakeNotificationWaker は、知らせを送る処理役を起こした回数を残す。
type fakeNotificationWaker struct {
	mu    sync.Mutex
	wakes int
}

func (w *fakeNotificationWaker) SendPending() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.wakes++
}

func (w *fakeNotificationWaker) count() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.wakes
}

// fakeRequestNotificationRepository は、依頼ごとの送る相手を targets から返し、置いた知らせを added に残す。
// targets に無い依頼は PC から頼んだもの（スマホの ID が空）にする。findErr と addErr は、それぞれのメソッドが返す。
// addedOutsideTx は、recordingTxManager のトランザクションの外で Add を呼んだ回数。
type fakeRequestNotificationRepository struct {
	targets        map[request.ID]NotificationTarget
	added          []*pendingnotification.PendingNotification
	addedOutsideTx int
	findErr        error
	addErr         error
}

func (r *fakeRequestNotificationRepository) FindNotificationTarget(
	_ context.Context,
	id request.ID,
) (NotificationTarget, error) {
	if r.findErr != nil {
		return NotificationTarget{}, r.findErr
	}

	return r.targets[id], nil
}

func (r *fakeRequestNotificationRepository) Add(ctx context.Context, n *pendingnotification.PendingNotification) error {
	if !inTx(ctx) {
		r.addedOutsideTx++
	}

	if r.addErr != nil {
		return r.addErr
	}

	r.added = append(r.added, n)

	return nil
}

// fakePendingNotificationRepository は、残っている知らせを rows に古い順に持つ。listErr と deleteErr は、それぞれのメソッドが返す。
type fakePendingNotificationRepository struct {
	rows      []*pendingnotification.PendingNotification
	listErr   error
	deleteErr error
}

func (r *fakePendingNotificationRepository) List(
	_ context.Context,
) ([]*pendingnotification.PendingNotification, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}

	return slices.Clone(r.rows), nil
}

func (r *fakePendingNotificationRepository) Delete(_ context.Context, id pendingnotification.ID) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}

	i := slices.IndexFunc(r.rows, func(n *pendingnotification.PendingNotification) bool { return n.ID() == id })
	if i < 0 {
		return pendingnotification.ErrNotFound
	}

	r.rows = slices.Delete(r.rows, i, i+1)

	return nil
}

// ids は、残っている行の ID を古い順に返す。
func (r *fakePendingNotificationRepository) ids() []pendingnotification.ID {
	out := make([]pendingnotification.ID, 0, len(r.rows))
	for _, n := range r.rows {
		out = append(out, n.ID())
	}

	return out
}

// fakeNotificationAnswer は、取り次ぎ役の1件の答え。err があれば outcome より先に返す。
type fakeNotificationAnswer struct {
	outcome pendingnotification.Outcome
	err     error
}

// fakeNotificationRelayClient は、知らせの ID ごとの答えを answers から返し（無ければ sent）、送った ID を順に sent に残す。
// inFlight は、答えを待っている間に同じ ID をもう一度送った回数。
type fakeNotificationRelayClient struct {
	mu       sync.Mutex
	answers  map[pendingnotification.ID]fakeNotificationAnswer
	sent     []pendingnotification.ID
	waiting  map[pendingnotification.ID]bool
	inFlight int
	// during は、答える前に呼ぶ（答えを待っている間に起こるできごとを作る）。
	during func()
}

func (c *fakeNotificationRelayClient) Notify(
	_ context.Context,
	n *pendingnotification.PendingNotification,
) (pendingnotification.Outcome, error) {
	c.mu.Lock()
	if c.waiting == nil {
		c.waiting = map[pendingnotification.ID]bool{}
	}

	if c.waiting[n.ID()] {
		c.inFlight++
	}

	c.waiting[n.ID()] = true
	c.sent = append(c.sent, n.ID())
	during := c.during
	c.mu.Unlock()

	if during != nil {
		during()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.waiting, n.ID())

	a, ok := c.answers[n.ID()]
	if !ok {
		return pendingnotification.OutcomeSent, nil
	}

	if a.err != nil {
		return "", a.err
	}

	return a.outcome, nil
}

func (c *fakeNotificationRelayClient) sentIDs() []pendingnotification.ID {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.sent)
}

// fakeNotificationNotifier は、24時間たって消した知らせの ID と、読み書きの誤りを残す。
type fakeNotificationNotifier struct {
	mu      sync.Mutex
	expired []string
	failed  []error
}

func (n *fakeNotificationNotifier) NotificationExpired(_ context.Context, id, _ string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.expired = append(n.expired, id)
}

func (n *fakeNotificationNotifier) NotificationFailed(_ context.Context, err error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.failed = append(n.failed, err)
}
