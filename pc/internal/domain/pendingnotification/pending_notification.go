// Package pendingnotification は、スマホから頼んだ依頼が終わったことを、取り次ぎ役へまだ送れていない知らせ
// （表 pending_notifications の1行）を表す（設計書の「完了と失敗をスマホに知らせる」）。
package pendingnotification

import (
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

const (
	// maxTitleLength は、送る依頼の題の文字数の上限（設計書の「知らせを送る（PCから取り次ぎ役へ）」の最大サイズ。題は100文字で切る）。
	maxTitleLength = 100
	// maxAge は、送れないまま残す長さ。これを過ぎた行は消す（設計書の pending_notifications の更新の単位）。
	maxAge = 24 * time.Hour
)

// Kind は知らせの種類（設計書の「知らせを送る（PCから取り次ぎ役へ）」の kind）。
type Kind string

// 知らせの種類。
const (
	// KindDone は、依頼が完了したこと。
	KindDone Kind = "done"
	// KindFailed は、依頼が失敗したこと。
	KindFailed Kind = "failed"
)

// Outcome は、取り次ぎ役の答え（notify_result の outcome）。
type Outcome string

// 取り次ぎ役の答え。
const (
	// OutcomeSent は、FCM で送ったこと。
	OutcomeSent Outcome = "sent"
	// OutcomeSkipped は、外してある・その種類の知らせが無効・届け先が無い、のどれかで送らなかったこと。
	OutcomeSkipped Outcome = "skipped"
	// OutcomeFailed は、FCM への送信か OAuth が失敗したこと。行を残して送り直す。
	OutcomeFailed Outcome = "failed"
)

// PendingNotification は、取り次ぎ役へまだ送れていない1件の知らせ。送れたら（sent か skipped を受けたら）消す。
type PendingNotification struct {
	id        ID
	deviceID  device.ID
	kind      Kind
	title     string
	requestID request.ID
	createdAt time.Time
}

// Record は、保存した1行の値。Reconstruct に渡す。
type Record struct {
	ID        ID
	DeviceID  device.ID
	Kind      Kind
	Title     string
	RequestID request.ID
	CreatedAt time.Time
}

// New は、依頼 requestID が状態 state になったことを、頼んだスマホ deviceID へ送る知らせを作る。title は依頼の題で、
// 100文字より長ければ切る。now は中核の時計で取った今（設計書の pending_notifications.created_at）。
// deviceID が空なら ErrInvalidDeviceID（PC から頼んだ依頼では知らせない）、state が done か failed でなければ ErrInvalidKind を返す。
func New(
	requestID request.ID,
	deviceID device.ID,
	state request.State,
	title string,
	now time.Time,
) (*PendingNotification, error) {
	if deviceID == "" {
		return nil, ErrInvalidDeviceID
	}

	kind, err := kindOf(state)
	if err != nil {
		return nil, err
	}

	if utf8.RuneCountInString(title) > maxTitleLength {
		title = string([]rune(title)[:maxTitleLength])
	}

	return &PendingNotification{
		id: NewID(), deviceID: deviceID, kind: kind, title: title, requestID: requestID, createdAt: now,
	}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *PendingNotification {
	return &PendingNotification{
		id:        r.ID,
		deviceID:  r.DeviceID,
		kind:      r.Kind,
		title:     r.Title,
		requestID: r.RequestID,
		createdAt: r.CreatedAt,
	}
}

// ParseOutcome は、取り次ぎ役の答えの outcome を読む。sent・skipped・failed のどれでもなければ ErrInvalidOutcome を返す。
func ParseOutcome(s string) (Outcome, error) {
	switch o := Outcome(s); o {
	case OutcomeSent, OutcomeSkipped, OutcomeFailed:
		return o, nil
	}

	return "", ErrInvalidOutcome
}

// kindOf は、終わった依頼の状態から知らせの種類を決める。ほかの状態（取り消し・利用の上限で待ちに戻した）では知らせないので、
// ErrInvalidKind を返す。
func kindOf(state request.State) (Kind, error) {
	switch state {
	case request.StateDone:
		return KindDone, nil
	case request.StateFailed:
		return KindFailed, nil
	default:
		return "", ErrInvalidKind
	}
}

// Settles は、この答えを受けたら行を消すか（sent と skipped）を返す。failed なら残して送り直す。
func (o Outcome) Settles() bool {
	return o == OutcomeSent || o == OutcomeSkipped
}

// ID は識別子を返す。
func (n *PendingNotification) ID() ID { return n.id }

// DeviceID は、頼んだスマホの ID を返す。
func (n *PendingNotification) DeviceID() device.ID { return n.deviceID }

// Kind は、知らせの種類を返す。
func (n *PendingNotification) Kind() Kind { return n.kind }

// Title は、依頼の題（100文字まで）を返す。
func (n *PendingNotification) Title() string { return n.title }

// RequestID は、終わった依頼の ID を返す。スマホで知らせを押すと、キューのその依頼を開く。
func (n *PendingNotification) RequestID() request.ID { return n.requestID }

// CreatedAt は、知らせを置いた時刻を返す。
func (n *PendingNotification) CreatedAt() time.Time { return n.createdAt }

// Expired は、置いてから24時間たったか（送らずに消すか）を返す。ちょうど24時間のときも、たったとする（設計書の期限の決まり）。
func (n *PendingNotification) Expired(now time.Time) bool {
	return !now.Before(n.createdAt.Add(maxAge))
}
