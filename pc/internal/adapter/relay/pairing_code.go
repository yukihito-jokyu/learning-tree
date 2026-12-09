package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pairingcode"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	typeIssueCode = "issue_code"
	// codeDeviceLimit は、issue_code_result の code のうち、paired のスマホが5台あってコードを作らなかったこと（設計書）。
	codeDeviceLimit = "DEVICE_LIMIT"
	// codeInvalidInput は、issue_code_result の code のうち、取り次ぎ役が issue_code の形を誤りとしたこと
	// （人が決めた（2026-12-09、PR #251 の質問で答えた））。
	codeInvalidInput = "INVALID_INPUT"
)

// issueCode は、取り次ぎ役につなぎ込みのコードを作らせる1通（設計書の「つなぎ込みのコードを作る」の要求の項目）。
type issueCode struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// IssueCode は、今の接続で issue_code を送り、同じ id の issue_code_result を answerTimeout まで待つ
// （設計書の「つなぎ込みのコードを作る」）。答えの code が DEVICE_LIMIT なら usecase.ErrDeviceLimit を、
// INVALID_INPUT なら usecase.ErrRelayInvalidInput を、6けたの数字と期限ならコードを返す。つないでいなければ usecase.ErrRelayOffline、
// 答えが来ないか待つ間に接続が終わったら usecase.ErrRelayNoAnswer を返す。
func (c *Client) IssueCode(ctx context.Context) (*pairingcode.PairingCode, error) {
	s := c.current()
	if s == nil {
		return nil, usecase.ErrRelayOffline
	}

	id := uuid.NewV4().String()

	data, err := json.Marshal(issueCode{Type: typeIssueCode, ID: id})
	if err != nil {
		return nil, fmt.Errorf("encode issue_code: %w", err)
	}

	answer, err := s.request(ctx, id, data, c.answerTimeout)
	if err != nil {
		return nil, err
	}

	switch answer.Code {
	case codeDeviceLimit:
		return nil, usecase.ErrDeviceLimit
	case codeInvalidInput:
		return nil, usecase.ErrRelayInvalidInput
	}

	if answer.ExpiresAt == nil {
		return nil, fmt.Errorf("issue_code_result without expires_at: %w", errUnexpectedMessage)
	}

	code, err := pairingcode.New(answer.Code, *answer.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("issue_code_result: %w", err)
	}

	return code, nil
}

// request は、id の受け口を作ってから data を送り、同じ id の答えを timeout まで待つ。
// 受け口は答えが来ても来なくても外す。接続が終わっていたか、送れなかったか、待ちきれなかったら usecase.ErrRelayNoAnswer を返す。
func (s *session) request(ctx context.Context, id string, data []byte, timeout time.Duration) (message, error) {
	answer := make(chan message, 1)

	s.mu.Lock()
	if s.ended {
		s.mu.Unlock()

		return message{}, usecase.ErrRelayNoAnswer
	}

	s.pending[id] = answer
	s.mu.Unlock()

	defer s.forget(id)

	if err := s.conn.Write(ctx, websocket.MessageText, data); err != nil {
		// 送れなければ答えも来ない。画面は「作り直す」を示す
		return message{}, fmt.Errorf("write: %w: %w", usecase.ErrRelayNoAnswer, err)
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case m, ok := <-answer:
		if !ok {
			return message{}, usecase.ErrRelayNoAnswer
		}

		return m, nil

	case <-timer.C:
		return message{}, usecase.ErrRelayNoAnswer
	case <-ctx.Done():
		return message{}, fmt.Errorf("wait answer: %w", ctx.Err())
	}
}

// forget は、id の受け口を外す。答えを受けた後と、接続が終わって閉じた後は、もう無い。
func (s *session) forget(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.pending, id)
}
