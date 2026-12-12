package relay

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// typeNotify は、PC から取り次ぎ役へスマホに知らせを送らせる1通（設計書の「知らせを送る（PCから取り次ぎ役へ）」）。
	typeNotify = "notify"
	// typeNotifyResult は、notify への答え（設計書の「取り次ぎ役との常時の接続（PC）」の notify_result。id・outcome・reason・status）。
	typeNotifyResult = "notify_result"
)

var _ usecase.NotificationRelayClient = (*Client)(nil)

// notify は、取り次ぎ役にスマホへ知らせを送らせる1通（設計書の id・device_id・kind・title・request_id）。id は知らせの ID で、
// 送り直しても変えない（取り次ぎ役は同じ id の知らせを2回送らない）。
type notify struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	DeviceID  string `json:"device_id"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	RequestID string `json:"request_id"`
}

// Notify は、今の接続で n の id の notify を送り、同じ id の notify_result を answerTimeout まで待って、その outcome を返す
// （reason と status は PC では使わない）。つないでいなければ usecase.ErrRelayOffline、答えが来ないか（notify を知らない前の版の
// 取り次ぎ役は答えない）待つ間に接続が終わったら usecase.ErrRelayNoAnswer を返す。outcome が sent・skipped・failed の
// どれでもなければ pendingnotification.ErrInvalidOutcome を返す。
func (c *Client) Notify(
	ctx context.Context,
	n *pendingnotification.PendingNotification,
) (pendingnotification.Outcome, error) {
	s := c.current()
	if s == nil {
		return "", usecase.ErrRelayOffline
	}

	id := n.ID().String()

	data, err := json.Marshal(notify{
		Type:      typeNotify,
		ID:        id,
		DeviceID:  n.DeviceID().String(),
		Kind:      string(n.Kind()),
		Title:     n.Title(),
		RequestID: n.RequestID().String(),
	})
	if err != nil {
		return "", fmt.Errorf("encode notify: %w", err)
	}

	answer, err := s.request(ctx, id, data, c.answerTimeout)
	if err != nil {
		return "", err
	}

	if answer.Type != typeNotifyResult {
		return "", fmt.Errorf("answer type %q: %w", answer.Type, errUnexpectedMessage)
	}

	outcome, err := pendingnotification.ParseOutcome(answer.Outcome)
	if err != nil {
		return "", fmt.Errorf("notify_result: %w", err)
	}

	return outcome, nil
}
