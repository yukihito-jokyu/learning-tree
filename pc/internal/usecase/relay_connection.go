package usecase

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
)

// 取り次ぎ役へのつなぎ直しの間隔（設計書の「取り次ぎ役との常時の接続（PC）」の再送・重複）。
// 1秒から始めて2倍ずつ、最大60秒にする。つながったら1秒に戻す。
const (
	relayFirstRetryDelay = time.Second
	relayMaxRetryDelay   = 60 * time.Second
	relayRetryBackoff    = 2
)

// RelayConnectionOutput は、取り次ぎ役とのつながり。Reason はつながっていない理由で、つながっているときは空。
// つなぎ直している間（connecting）は、前の理由を残す。
type RelayConnectionOutput struct {
	State  string
	Reason string
}

// RelayConnectionUsecase は、取り次ぎ役との常時の接続を保ち、今の状態を返す。
// 状態はメモリにだけ持つ。変わるたびに画面へ知らせ、画面は Get で読み直す。
type RelayConnectionUsecase struct {
	credentials RelayConnectionCredentials
	relay       RelayClient
	notifier    RelayConnectionNotifier
	// notifications は、つながったとき（hello_ok の後）に、残っている知らせを古い順に送るよう頼む（回復「PCアプリと取り次ぎ役の
	// 接続が切れた」）
	notifications NotificationWaker
	after         func(d time.Duration) <-chan time.Time

	mu   sync.Mutex
	conn *relayconnection.RelayConnection
}

// relayCandidate は、1回の試しで使う資格情報。next は relay_next から読んだもの。
type relayCandidate struct {
	cred *relaycredential.Credential
	next bool
}

// NewRelayConnectionUsecase は RelayConnectionUsecase を作る。つながっていない状態で始まる。notifications は、つながるたびに
// 残っている知らせを送るよう頼む相手。
func NewRelayConnectionUsecase(
	credentials RelayConnectionCredentials,
	relay RelayClient,
	notifier RelayConnectionNotifier,
	notifications NotificationWaker,
) *RelayConnectionUsecase {
	return &RelayConnectionUsecase{
		credentials:   credentials,
		relay:         relay,
		notifier:      notifier,
		notifications: notifications,
		after:         time.After,
		conn:          relayconnection.New(),
	}
}

// Get は、取り次ぎ役との今のつながりを返す。
func (uc *RelayConnectionUsecase) Get(_ context.Context) (*RelayConnectionOutput, error) {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	return &RelayConnectionOutput{State: string(uc.conn.State()), Reason: string(uc.conn.Reason())}, nil
}

// Run は、取り次ぎ役につないで、切れたらつなぎ直す。ctx が止まったら、接続を閉じて disconnected にして戻る
// （つないでいる間に止めたときは理由なし、間隔を空けている間に止めたときは前の理由のまま）。
// 試すたびに資格情報の保管を読み直す（配備の命令がアプリの外で鍵を変えても移れるように）。
func (uc *RelayConnectionUsecase) Run(ctx context.Context) error {
	uc.keep(ctx)

	return nil
}

// keep は Run の中身。ctx が止まるまで、つないでは間隔を空けてつなぎ直す。
func (uc *RelayConnectionUsecase) keep(ctx context.Context) {
	delay := relayFirstRetryDelay

	for {
		reason, connected := uc.connectOnce(ctx)
		if ctx.Err() != nil {
			uc.change(ctx, func(c *relayconnection.RelayConnection) error {
				return c.Disconnect(relayconnection.ReasonNone)
			})

			return
		}

		uc.change(ctx, func(c *relayconnection.RelayConnection) error { return c.Disconnect(reason) })

		if connected {
			delay = relayFirstRetryDelay
		}

		wait := delay
		if reason.WaitsLongest() {
			wait = relayMaxRetryDelay
		} else {
			delay = min(delay*relayRetryBackoff, relayMaxRetryDelay)
		}

		select {
		case <-ctx.Done():
			// もう disconnected なので、理由を残したまま戻る
			return
		case <-uc.after(wait):
		}
	}
}

// connectOnce は、資格情報を順に試してつなぎ、接続が終わるか ctx が止まるまで待つ。
// つながらなくなった理由と、一度つながったかを返す。relay_next の鍵で hello_ok を受けたら、relay_next を relay へ移す。
func (uc *RelayConnectionUsecase) connectOnce(ctx context.Context) (relayconnection.Reason, bool) {
	uc.change(ctx, (*relayconnection.RelayConnection).Start)

	candidates, err := uc.candidates(ctx)
	if err != nil {
		return relayconnection.ReasonFailed, false
	}

	if len(candidates) == 0 {
		return relayconnection.ReasonNotDeployed, false
	}

	reason := relayconnection.ReasonFailed

	for i, cand := range candidates {
		ended, connectErr := uc.relay.Connect(ctx, cand.cred)
		if connectErr == nil {
			if cand.next {
				// 移せなくても接続は使える。relay に書けなかったときは relay_next が残り、次につなぐときにまた試して移す。
				// relay に書けて relay_next を消せなかったときは、住所が同じなら次は relay（同じ鍵）が先に通るので、
				// relay_next は次の配備まで残る。次の配備の Plan が秘密の値を送り直して消すので、害は無い
				//nolint:errcheck // 上の2つの場合とも、接続を止める理由にならない
				uc.credentials.PromoteRelayNext(ctx, cand.cred)
			}

			uc.change(ctx, (*relayconnection.RelayConnection).Succeed)
			uc.notifications.SendPending()

			return <-ended, true
		}

		reason = relayReasonOf(connectErr)
		if ctx.Err() != nil || !shouldTryNext(candidates, i, reason) {
			return reason, false
		}
	}

	return reason, false
}

// candidates は、試す資格情報を試す順に返す（設計書の回復「配備の命令が、Cloudflareへの配備の後に終わり…」）。
//   - relay_next の住所が relay と違う（relay が無いを含む）なら、relay_next を先に、relay を後に試す
//   - 同じ住所なら relay を先に試し、鍵を断られたときだけ relay_next を試す（shouldTryNext）
//
// どちらも無ければ空を返す。保管を読めなければエラーを返す。
func (uc *RelayConnectionUsecase) candidates(ctx context.Context) ([]relayCandidate, error) {
	current, err := uc.credentials.FindRelay(ctx)
	if err != nil && !errors.Is(err, relaycredential.ErrNotFound) {
		return nil, err
	}

	next, err := uc.credentials.FindRelayNext(ctx)
	if err != nil && !errors.Is(err, relaycredential.ErrNotFound) {
		return nil, err
	}

	var out []relayCandidate

	switch {
	case next != nil && (current == nil || next.RelayURL() != current.RelayURL()):
		out = append(out, relayCandidate{cred: next, next: true})
		if current != nil {
			out = append(out, relayCandidate{cred: current})
		}

	case current != nil:
		out = append(out, relayCandidate{cred: current})
		if next != nil {
			out = append(out, relayCandidate{cred: next, next: true})
		}
	}

	return out, nil
}

// change は、つながりを fn で変え、変わったら画面へ知らせる。遷移の表にない変化は起きない順に呼ぶので、変えずに戻る。
// 止めるときの disconnected も知らせるので、ctx が止まっていても知らせる。
func (uc *RelayConnectionUsecase) change(ctx context.Context, fn func(c *relayconnection.RelayConnection) error) {
	uc.mu.Lock()
	err := fn(uc.conn)
	state := uc.conn.State()
	uc.mu.Unlock()

	if err != nil {
		return
	}

	uc.notifier.RelayConnectionChanged(context.WithoutCancel(ctx), string(state))
}

// shouldTryNext は、i 番目の資格情報が reason で断られた後に、次を試すかを返す。
// relay_next を先に試したときは、何で断られても relay を試す（配備が失敗して Worker が前の鍵のままのことがあるため）。
// relay を先に試したときは、鍵を断られたときだけ relay_next を試す。
func shouldTryNext(candidates []relayCandidate, i int, reason relayconnection.Reason) bool {
	if i+1 >= len(candidates) {
		return false
	}

	if candidates[i].next {
		return true
	}

	return reason == relayconnection.ReasonUnauthorized
}

// relayReasonOf は、つなげなかったエラーの理由を返す。理由の無いエラーは ReasonFailed とする。
func relayReasonOf(err error) relayconnection.Reason {
	if ce, ok := errors.AsType[*relayconnection.ConnectError](err); ok {
		return ce.Reason
	}

	return relayconnection.ReasonFailed
}
