package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// notificationNow は、知らせを送る処理役のテストの今の時刻。
var notificationNow = time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC)

func TestNotificationWorker_send(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// rows は古い順に置いた知らせの ID と経った時間
		rows      map[string]time.Duration
		answers   map[pendingnotification.ID]fakeNotificationAnswer
		listErr   error
		deleteErr error
		wantSent  []pendingnotification.ID
		wantLeft  []pendingnotification.ID
		// wantExpired は 24時間たって消したとログに残した ID、wantFailed は読み書きの誤りをログに残したか
		wantExpired []string
		wantFailed  bool
	}{
		{
			name:     "古い順に送り、sent を受けたら行を消す",
			rows:     map[string]time.Duration{"n1": 3 * time.Minute, "n2": time.Minute},
			wantSent: []pendingnotification.ID{"n1", "n2"},
			wantLeft: []pendingnotification.ID{},
		},
		{
			name: "skipped を受けても行を消す",
			rows: map[string]time.Duration{"n1": time.Minute},
			answers: map[pendingnotification.ID]fakeNotificationAnswer{
				"n1": {outcome: pendingnotification.OutcomeSkipped},
			},
			wantSent: []pendingnotification.ID{"n1"},
			wantLeft: []pendingnotification.ID{},
		},
		{
			name: "failed を受けたら行を残し、次の行は送る",
			rows: map[string]time.Duration{"n1": 2 * time.Minute, "n2": time.Minute},
			answers: map[pendingnotification.ID]fakeNotificationAnswer{
				"n1": {outcome: pendingnotification.OutcomeFailed},
			},
			wantSent: []pendingnotification.ID{"n1", "n2"},
			wantLeft: []pendingnotification.ID{"n1"},
		},
		{
			name:     "つながっていなければ行を残し、残りを送らない",
			rows:     map[string]time.Duration{"n1": 2 * time.Minute, "n2": time.Minute},
			answers:  map[pendingnotification.ID]fakeNotificationAnswer{"n1": {err: ErrRelayOffline}},
			wantSent: []pendingnotification.ID{"n1"},
			wantLeft: []pendingnotification.ID{"n1", "n2"},
		},
		{
			name:     "答えを待ち切れなければ（notify を知らない前の版の取り次ぎ役を含む）行を残し、残りを送らない",
			rows:     map[string]time.Duration{"n1": 2 * time.Minute, "n2": time.Minute},
			answers:  map[pendingnotification.ID]fakeNotificationAnswer{"n1": {err: ErrRelayNoAnswer}},
			wantSent: []pendingnotification.ID{"n1"},
			wantLeft: []pendingnotification.ID{"n1", "n2"},
		},
		{
			name: "答えの形が違えばその行だけを残し、次の行は送る",
			rows: map[string]time.Duration{"n1": 2 * time.Minute, "n2": time.Minute},
			answers: map[pendingnotification.ID]fakeNotificationAnswer{
				"n1": {err: pendingnotification.ErrInvalidOutcome},
			},
			wantSent: []pendingnotification.ID{"n1", "n2"},
			wantLeft: []pendingnotification.ID{"n1"},
		},
		{
			name:        "24時間たった行は送らずに消してログに残し、ほかは送る",
			rows:        map[string]time.Duration{"old": 24 * time.Hour, "n1": 24*time.Hour - time.Millisecond},
			wantSent:    []pendingnotification.ID{"n1"},
			wantLeft:    []pendingnotification.ID{},
			wantExpired: []string{"old"},
		},
		{
			name:        "つながっていなくても、24時間たった行は消す",
			rows:        map[string]time.Duration{"old": 25 * time.Hour, "n1": time.Minute},
			answers:     map[pendingnotification.ID]fakeNotificationAnswer{"n1": {err: ErrRelayOffline}},
			wantSent:    []pendingnotification.ID{"n1"},
			wantLeft:    []pendingnotification.ID{"n1"},
			wantExpired: []string{"old"},
		},
		{
			name:       "記録を読めなければ送らずにログに残す",
			rows:       map[string]time.Duration{"n1": time.Minute},
			listErr:    errFake,
			wantSent:   []pendingnotification.ID{},
			wantLeft:   []pendingnotification.ID{"n1"},
			wantFailed: true,
		},
		{
			name:       "行を消せなければログに残し、残りを送らない",
			rows:       map[string]time.Duration{"n1": 2 * time.Minute, "n2": time.Minute},
			deleteErr:  errFake,
			wantSent:   []pendingnotification.ID{"n1"},
			wantLeft:   []pendingnotification.ID{"n1", "n2"},
			wantFailed: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakePendingNotificationRepository{listErr: tt.listErr, deleteErr: tt.deleteErr}
			repo.rows = oldestFirst(tt.rows)
			relay := &fakeNotificationRelayClient{answers: tt.answers}
			notifier := &fakeNotificationNotifier{}
			w := NewNotificationWorker(repo, relay, notifier)
			w.now = func() time.Time { return notificationNow }

			w.send(t.Context())

			if got := relay.sentIDs(); !slices.Equal(got, tt.wantSent) {
				t.Errorf("送った = %v, want %v", got, tt.wantSent)
			}

			if got := repo.ids(); !slices.Equal(got, tt.wantLeft) {
				t.Errorf("残った = %v, want %v", got, tt.wantLeft)
			}

			if !slices.Equal(notifier.expired, tt.wantExpired) {
				t.Errorf("24時間たって消した = %v, want %v", notifier.expired, tt.wantExpired)
			}

			if failed := len(notifier.failed) > 0; failed != tt.wantFailed ||
				failed && !errors.Is(notifier.failed[0], errFake) {
				t.Errorf("ログに残した誤り = %v, want 残すか %v（errFake を包む）", notifier.failed, tt.wantFailed)
			}
		})
	}
}

// 起こされたら送り、答えを待つ間に重ねて起こされても同じ知らせを2回送らないことを確かめる。
func TestNotificationWorker_Run(t *testing.T) {
	t.Parallel()

	repo := &fakePendingNotificationRepository{rows: oldestFirst(map[string]time.Duration{"n1": time.Minute})}
	relay := &fakeNotificationRelayClient{}
	w := NewNotificationWorker(repo, relay, &fakeNotificationNotifier{})
	w.now = func() time.Time { return notificationNow }

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// 知らせを置いたとき・つながったとき・5分ごとが、答えを待っている間に重なったことにする
	relay.during = func() {
		w.SendPending()
		w.SendPending()
	}

	// 起こされた2回を回し終えたら止める（3回目の待ちで止める）
	waits := 0
	w.after = func(time.Duration) <-chan time.Time {
		waits++
		if waits == 3 {
			cancel()
		}

		return nil
	}

	w.SendPending()

	if err := w.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := relay.sentIDs(); !slices.Equal(got, []pendingnotification.ID{"n1"}) || relay.inFlight != 0 {
		t.Errorf("送った = %v（待つ間に重ねた %d 回）, want [n1]（0 回）", got, relay.inFlight)
	}
}

// 5分ごとに、残っている知らせを送り直すことを確かめる。
func TestNotificationWorker_Run_resend(t *testing.T) {
	t.Parallel()

	repo := &fakePendingNotificationRepository{rows: oldestFirst(map[string]time.Duration{"n1": time.Minute})}
	relay := &fakeNotificationRelayClient{answers: map[pendingnotification.ID]fakeNotificationAnswer{
		"n1": {outcome: pendingnotification.OutcomeFailed},
	}}
	w := NewNotificationWorker(repo, relay, &fakeNotificationNotifier{})
	w.now = func() time.Time { return notificationNow }

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var waited []time.Duration

	w.after = func(d time.Duration) <-chan time.Time {
		waited = append(waited, d)
		if len(waited) == 3 {
			cancel()

			return nil
		}

		fired := make(chan time.Time, 1)
		fired <- notificationNow

		return fired
	}

	if err := w.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	wantWaited := []time.Duration{5 * time.Minute, 5 * time.Minute, 5 * time.Minute}
	if got := relay.sentIDs(); !slices.Equal(got, []pendingnotification.ID{"n1", "n1"}) ||
		!slices.Equal(waited, wantWaited) {
		t.Errorf("送った = %v・待った間隔 %v, want [n1 n1]・%v", got, waited, wantWaited)
	}
}

// oldestFirst は、ID と経った時間から、古い順に並べた知らせを作る。
func oldestFirst(rows map[string]time.Duration) []*pendingnotification.PendingNotification {
	out := make([]*pendingnotification.PendingNotification, 0, len(rows))
	for id, age := range rows {
		out = append(out, pendingAt(id, age))
	}

	slices.SortFunc(out, func(a, b *pendingnotification.PendingNotification) int {
		return a.CreatedAt().Compare(b.CreatedAt())
	})

	return out
}

// pendingAt は、今から age 前に置いた知らせを作る。
func pendingAt(id string, age time.Duration) *pendingnotification.PendingNotification {
	return pendingnotification.Reconstruct(pendingnotification.Record{
		ID: pendingnotification.ID(id), DeviceID: testDeviceID1, Kind: pendingnotification.KindDone, Title: "行列",
		RequestID: request.NewID(), CreatedAt: notificationNow.Add(-age),
	})
}
