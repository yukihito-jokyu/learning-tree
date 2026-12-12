package usecase

import (
	"context"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// wantNotification は、置いた知らせの中身（ID と時刻のほか）。
type wantNotification struct {
	kind  pendingnotification.Kind
	title string
}

func TestQueueWorker_drain_notification(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// phone は、依頼をスマホから頼んだことにするか
		phone   bool
		prepare func(run *workerRun)
		// wantState は依頼の状態（空なら確かめない）、want は置いた知らせ（置かないなら nil）
		wantState  request.State
		want       *wantNotification
		wantNotice string
	}{
		{
			name: "スマホから頼んだ依頼が完了したら、done の知らせを置き、送る処理役を起こす", phone: true,
			wantState: request.StateDone, want: &wantNotification{kind: pendingnotification.KindDone, title: "行列"},
		},
		{
			name: "スマホから頼んだ依頼が失敗したら、failed の知らせを置く", phone: true,
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{Failure: agentconnection.FailureLoginRequired}
			},
			wantState: request.StateFailed, want: &wantNotification{kind: pendingnotification.KindFailed, title: "行列"},
		},
		{
			name:      "PC から頼んだ依頼では置かない",
			wantState: request.StateDone,
		},
		{
			name: "利用の上限で待ちに戻した依頼は失敗ではないので置かない", phone: true,
			prepare: func(run *workerRun) {
				run.agents.err = &agentconnection.SessionError{
					Failure: agentconnection.FailureUsageLimited, ResetAt: workerNow.Add(usageLimitRetry),
				}
			},
			wantState: request.StateWaiting,
		},
		{
			// 状態を変えるのと同じトランザクションなので、本物の記録では依頼の結果も戻る（fake の記録は戻さない）
			name: "知らせを置けなければ、送る処理役を起こさず、記録を読み書きできないことを知らせる", phone: true,
			prepare: func(run *workerRun) {
				run.notifications.addErr = errFake
			},
			wantNotice: "notice:" + noticeWorkerFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode)
			r := waiting[0].request

			if tt.phone {
				run.notifications.targets = map[request.ID]NotificationTarget{
					r.ID(): {DeviceID: testDeviceID1, Title: waiting[0].video.Title()},
				}
			}

			if tt.prepare != nil {
				tt.prepare(run)
			}

			run.w.drain(t.Context())

			if got := run.requests.get(r.ID()).State(); tt.wantState != "" && got != tt.wantState {
				t.Fatalf("依頼の状態 = %s, want %s", got, tt.wantState)
			}

			checkPlacedNotification(t, run, r.ID(), tt.want)

			if tt.wantNotice != "" && !slices.Contains(run.notifier.calls, tt.wantNotice) {
				t.Errorf("知らせ = %v, want %s を含む", run.notifier.calls, tt.wantNotice)
			}
		})
	}
}

func TestQueueWorker_finish_cancelingNotification(t *testing.T) {
	t.Parallel()

	run, waiting := newWorkerRun(t, request.AgentClaudeCode)
	r := waiting[0].request
	run.notifications.targets = map[request.ID]NotificationTarget{r.ID(): {DeviceID: testDeviceID1, Title: "行列"}}

	startRunning(t, run, r)
	markCanceling(t, run, r.ID())

	err := run.w.finish(t.Context(), run.requests.get(r.ID()), outcome{kind: outcomeDone, durationMs: 1})
	if err != nil {
		t.Fatalf("finish() error = %v", err)
	}

	// 取り消し中なら作り終えていても取り消し済みにするので、完了の知らせは置かない
	checkPlacedNotification(t, run, r.ID(), nil)
}

func TestQueueWorker_Run_recoverNotification(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		phone bool
		want  *wantNotification
	}{
		{
			name:  "前に止まったときに作成中だったスマホの依頼は、失敗にして failed の知らせを置く",
			phone: true,
			want:  &wantNotification{kind: pendingnotification.KindFailed, title: "行列"},
		},
		{name: "PC の依頼は失敗にしても置かない"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, waiting := newWorkerRun(t, request.AgentClaudeCode)
			r := waiting[0].request

			if tt.phone {
				run.notifications.targets = map[request.ID]NotificationTarget{
					r.ID(): {DeviceID: testDeviceID1, Title: "行列"},
				}
			}

			startRunning(t, run, r)

			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			if err := run.w.Run(ctx); err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			checkPlacedNotification(t, run, r.ID(), tt.want)
		})
	}
}

// checkPlacedNotification は、依頼 id の知らせを want のとおり1つ置いて送る処理役を1回起こしたか、want が nil なら置かず
// 起こしていないことを確かめる。
func checkPlacedNotification(t *testing.T, run *workerRun, id request.ID, want *wantNotification) {
	t.Helper()

	added := run.notifications.added
	wakes := run.notificationWaker.count()

	if want == nil {
		if len(added) != 0 || wakes != 0 {
			t.Errorf("置いた知らせ %d 件・起こした回数 %d, want 0・0", len(added), wakes)
		}

		return
	}

	if len(added) != 1 || wakes != 1 || run.notifications.addedOutsideTx != 0 {
		t.Fatalf("置いた知らせ %d 件・起こした回数 %d・トランザクションの外で置いた回数 %d, want 1・1・0",
			len(added), wakes, run.notifications.addedOutsideTx)
	}

	n := added[0]
	if n.Kind() != want.kind || n.Title() != want.title || n.DeviceID() != device.ID(testDeviceID1) ||
		n.RequestID() != id || !n.CreatedAt().Equal(workerNow) {
		t.Errorf("知らせ = {%s %q %s %s %v}, want {%s %q %s %s %v}",
			n.Kind(), n.Title(), n.DeviceID(), n.RequestID(), n.CreatedAt(),
			want.kind, want.title, testDeviceID1, id, workerNow)
	}
}
