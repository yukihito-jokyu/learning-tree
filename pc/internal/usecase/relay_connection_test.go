package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

func TestRelayConnectionUsecase_Run(t *testing.T) {
	t.Parallel()

	current := relaycredential.Reconstruct("https://a.example.com", "pc", "old")
	sameHostNext := relaycredential.Reconstruct("https://a.example.com", "pc", "new")
	otherHostNext := relaycredential.Reconstruct("https://b.example.com", "pc", "new")

	tests := []struct {
		name    string
		current *relaycredential.Credential
		next    *relaycredential.Credential
		readErr error
		// relay_next を relay へ移すときに返すエラー
		promoteErr error
		steps      []fakeRelayStep
		// つないだ住所と鍵の順。最後の1つは steps を使い切って止めたときのもの
		wantDialed   []string
		wantDelays   []time.Duration
		wantPromoted []*relaycredential.Credential
		// 知らせた状態の順
		wantStates []string
		// 止めた後の Get の理由。つないでいる間に止めたときは空
		wantFinalReason string
	}{
		{
			name:            "資格情報が無ければ not_deployed にし、最も長い60秒を空ける",
			wantDelays:      []time.Duration{60 * time.Second},
			wantStates:      []string{"connecting", "disconnected"},
			wantFinalReason: "not_deployed",
		},
		{
			name:            "資格情報の保管を読めなければ failed にし、1秒から空ける",
			readErr:         errors.New("keyring locked"),
			wantDelays:      []time.Duration{time.Second},
			wantStates:      []string{"connecting", "disconnected"},
			wantFinalReason: "failed",
		},
		{
			name:       "relay で hello_ok を受けたら connected にし、切れたら1秒でつなぎ直す",
			current:    current,
			steps:      []fakeRelayStep{{ended: relayconnection.ReasonFailed}},
			wantDialed: []string{"https://a.example.com old", "https://a.example.com old"},
			wantDelays: []time.Duration{time.Second},
			wantStates: []string{"connecting", "connected", "disconnected", "connecting", "disconnected"},
		},
		{
			name:    "つながらない間は 1・2・4・…秒と倍にし、60秒で止める",
			current: current,
			steps: []fakeRelayStep{
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
			},
			wantDelays: []time.Duration{
				time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second,
				16 * time.Second, 32 * time.Second, 60 * time.Second, 60 * time.Second,
			},
		},
		{
			name:    "つながったら間隔を1秒に戻す",
			current: current,
			steps: []fakeRelayStep{
				{reason: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonFailed},
				{ended: relayconnection.ReasonFailed},
			},
			wantDelays: []time.Duration{time.Second, 2 * time.Second, time.Second},
		},
		{
			name:    "1012（replaced）で閉じられたら60秒空け、次につながったら1秒に戻す",
			current: current,
			steps: []fakeRelayStep{
				{ended: relayconnection.ReasonReplaced}, {ended: relayconnection.ReasonFailed},
			},
			wantDelays: []time.Duration{60 * time.Second, time.Second},
		},
		{
			name:       "鍵を断られたら60秒空ける",
			current:    current,
			steps:      []fakeRelayStep{{reason: relayconnection.ReasonUnauthorized}},
			wantDelays: []time.Duration{60 * time.Second},
		},
		{
			name:       "版の違いで断られたら60秒空ける",
			current:    current,
			steps:      []fakeRelayStep{{reason: relayconnection.ReasonVersionMismatch}},
			wantDelays: []time.Duration{60 * time.Second},
		},
		{
			name:    "同じ住所の relay の鍵を断られたら relay_next で試し、通ったら relay へ移す",
			current: current,
			next:    sameHostNext,
			steps: []fakeRelayStep{
				{reason: relayconnection.ReasonUnauthorized}, {ended: relayconnection.ReasonFailed},
			},
			wantDialed: []string{
				"https://a.example.com old", "https://a.example.com new", "https://a.example.com new",
			},
			wantDelays:   []time.Duration{time.Second},
			wantPromoted: []*relaycredential.Credential{sameHostNext},
		},
		{
			name:       "relay_next を relay へ移せなくても connected にし、次も relay・relay_next の順で試す",
			current:    current,
			next:       sameHostNext,
			promoteErr: errors.New("keyring locked"),
			steps: []fakeRelayStep{
				{reason: relayconnection.ReasonUnauthorized},
				{ended: relayconnection.ReasonFailed},
				{reason: relayconnection.ReasonUnauthorized},
			},
			wantDialed: []string{
				"https://a.example.com old", "https://a.example.com new",
				"https://a.example.com old", "https://a.example.com new",
			},
			wantDelays:   []time.Duration{time.Second},
			wantPromoted: []*relaycredential.Credential{sameHostNext},
			wantStates:   []string{"connecting", "connected", "disconnected", "connecting", "disconnected"},
		},
		{
			name:       "同じ住所の relay が届かないだけなら relay_next を試さない",
			current:    current,
			next:       sameHostNext,
			steps:      []fakeRelayStep{{reason: relayconnection.ReasonFailed}},
			wantDialed: []string{"https://a.example.com old", "https://a.example.com old"},
			wantDelays: []time.Duration{time.Second},
		},
		{
			name:    "relay_next の住所が違えば先に relay_next で試し、通らなければ relay で試す",
			current: current,
			next:    otherHostNext,
			steps: []fakeRelayStep{
				{reason: relayconnection.ReasonFailed}, {ended: relayconnection.ReasonFailed},
			},
			wantDialed: []string{
				"https://b.example.com new", "https://a.example.com old", "https://b.example.com new",
			},
			wantDelays: []time.Duration{time.Second},
		},
		{
			name:         "relay が無く relay_next だけなら relay_next で試し、通ったら relay へ移す",
			next:         otherHostNext,
			steps:        []fakeRelayStep{{ended: relayconnection.ReasonFailed}},
			wantDialed:   []string{"https://b.example.com new", "https://b.example.com new"},
			wantDelays:   []time.Duration{time.Second},
			wantPromoted: []*relaycredential.Credential{otherHostNext},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			creds := &fakeRelayCredentials{
				current: tt.current, next: tt.next, err: tt.readErr, promoteErr: tt.promoteErr,
			}
			client := &fakeRelayClient{steps: tt.steps, stop: cancel}
			notifier := &fakeRelayNotifier{}
			waker := &fakeNotificationWaker{}
			uc := NewRelayConnectionUsecase(creds, client, notifier, waker)

			// つながるたびに（hello_ok の後）、残っている知らせを送るよう1回頼む
			wantWakes := connectedSteps(tt.steps)

			var delays []time.Duration

			// 資格情報が無いときと読めないときは Connect を呼ばないので、間隔を空ける所で止める（空け終えない）
			stopAtWait := tt.current == nil && tt.next == nil || tt.readErr != nil
			uc.after = func(d time.Duration) <-chan time.Time {
				delays = append(delays, d)

				return elapsed(stopAtWait, cancel)
			}

			if err := uc.Run(ctx); err != nil {
				t.Fatalf("Run: %v", err)
			}

			// wantDialed と wantStates は、書いたケースだけ確かめる
			checkSlice(t, "dialed", client.dialed, tt.wantDialed, tt.wantDialed == nil)
			checkSlice(t, "delays", delays, tt.wantDelays, false)
			checkSlice(t, "promoted", creds.promoted, tt.wantPromoted, false)
			checkSlice(t, "states", notifier.states, tt.wantStates, tt.wantStates == nil)

			if got := waker.count(); got != wantWakes {
				t.Errorf("知らせを送るよう頼んだ回数 = %d, want %d", got, wantWakes)
			}

			checkRelayConnection(t, uc, RelayConnectionOutput{State: "disconnected", Reason: tt.wantFinalReason})
		})
	}
}

func TestRelayConnectionUsecase_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		steps []fakeRelayStep
		want  RelayConnectionOutput
	}{
		{
			name:  "鍵を断られた後は、理由を持って disconnected",
			steps: []fakeRelayStep{{reason: relayconnection.ReasonUnauthorized}},
			want:  RelayConnectionOutput{State: "disconnected", Reason: "unauthorized"},
		},
		{
			name:  "つなぎ直している間は、前の理由を残して connecting",
			steps: []fakeRelayStep{{reason: relayconnection.ReasonVersionMismatch}},
			want:  RelayConnectionOutput{State: "connecting", Reason: "version_mismatch"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			creds := &fakeRelayCredentials{current: relaycredential.Reconstruct("https://a.example.com", "pc", "k")}
			uc := NewRelayConnectionUsecase(
				creds,
				&fakeRelayClient{steps: tt.steps, stop: cancel},
				&fakeRelayNotifier{},
				&fakeNotificationWaker{},
			)

			uc.after = func(time.Duration) <-chan time.Time {
				// 1回目の試しの後に読む。connecting を見るときは、2回目の試しを始めてから読む
				if tt.want.State == "connecting" {
					uc.change(ctx, (*relayconnection.RelayConnection).Start)
				}

				checkRelayConnection(t, uc, tt.want)

				return elapsed(true, cancel)
			}

			if err := uc.Run(ctx); err != nil {
				t.Fatalf("Run: %v", err)
			}
		})
	}
}

// checkRelayConnection は、Get が want を返すことを確かめる。
func checkRelayConnection(t *testing.T, uc *RelayConnectionUsecase, want RelayConnectionOutput) {
	t.Helper()

	got, err := uc.Get(t.Context())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if *got != want {
		t.Errorf("Get = %+v, want %+v", *got, want)
	}
}

// elapsed は、間隔を空け終えたことにするチャネルを返す。stop なら止めて、空け終えないチャネル（nil）を返す。
func elapsed(stop bool, cancel context.CancelFunc) <-chan time.Time {
	if stop {
		cancel()

		return nil
	}

	ch := make(chan time.Time, 1)
	ch <- time.Time{}

	return ch
}

// checkSlice は、got が want と同じ並びかを確かめる。skip なら確かめない。
func checkSlice[T comparable](t *testing.T, name string, got, want []T, skip bool) {
	t.Helper()

	if !skip && !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// connectedSteps は、steps のうち、つながった回の数を返す。
func connectedSteps(steps []fakeRelayStep) int {
	n := 0

	for _, s := range steps {
		if s.reason == relayconnection.ReasonNone {
			n++
		}
	}

	return n
}
