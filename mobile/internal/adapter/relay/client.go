package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

const (
	// maxResponseBytes は、読む答えの大きさの上限。窓口の1通の上限でいちばん大きい /api/op の 1MiB に合わせる。
	maxResponseBytes = 1 << 20

	// protocolHeader と protocolVersion は、全ての要求に付ける取り決めの版の見出しと、このアプリの版
	// （設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目。今は1）。
	protocolHeader  = "LT-Protocol"
	protocolVersion = "1"

	codeInvalidInput      = "INVALID_INPUT"
	codeCodeInvalid       = "CODE_INVALID"
	codeDeviceLimit       = "DEVICE_LIMIT"
	codeUnauthorized      = "UNAUTHORIZED"
	codePCOffline         = "PC_OFFLINE"
	codeResultUnknown     = "RESULT_UNKNOWN"
	codeAppUpdateRequired = "APP_UPDATE_REQUIRED"
)

var (
	_ usecase.RelayClient = (*Client)(nil)
	_ usecase.PCClient    = (*Client)(nil)

	errTooLarge = errors.New("relay: request too large")
)

// Client は、取り次ぎ役のスマホの窓口（/api/）と HTTPS で話す。
type Client struct {
	http *http.Client
	base string
}

// endpoint は、取り次ぎ役の窓口の1つ。maxBytes は送る1通の上限。pcRejects は、409 が PC の境界の断り（rejected）か。
type endpoint struct {
	method    string
	path      string
	maxBytes  int
	pcRejects bool
}

// errorBody は、取り次ぎ役が誤りのときに返す本文。code と、PC が断ったときの detail の field を読む。
type errorBody struct {
	Code   string       `json:"code"`
	Detail *errorDetail `json:"detail"`
}

// errorDetail は、PC が断ったときの detail。field と、STATE_CONFLICT の今の状態（current_state。null は空）を読む。
type errorDetail struct {
	Field        string  `json:"field"`
	CurrentState *string `json:"current_state"`
}

// New は Client を作る。base は取り次ぎ役の住所（https://<公開の住所>）で、APK を作るときに埋め込んだ main.relayBase を渡す。
func New(httpClient *http.Client, base string) *Client {
	return &Client{http: httpClient, base: strings.TrimRight(base, "/")}
}

// do は1通を送り、答えを読み、状態値と code を mobile-implement の rules 5.3 の表で誤りに変える。
// token が空でなければ、スマホの鍵を Authorization: Bearer で付ける。200 なら答えを out に読む。
func (c *Client) do(ctx context.Context, ep endpoint, token string, body, out any) error {
	if c.base == "" {
		return fmt.Errorf("relay base is empty: %w", usecase.ErrRelayUnavailable)
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	// 上限を超える1通は送らずに、形の誤り（INVALID_INPUT）として返す。人が決めた（2026-12-09、PR #254 の質問で答えた）
	if len(payload) > ep.maxBytes {
		return fmt.Errorf("%w: %d bytes: %w", errTooLarge, len(payload), usecase.ErrInvalidInput)
	}

	req, err := http.NewRequestWithContext(ctx, ep.method, c.base+ep.path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w: %w", err, usecase.ErrRelayUnavailable)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(protocolHeader, protocolVersion)

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w: %w", err, usecase.ErrRelayUnavailable)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read response: %w: %w", err, usecase.ErrRelayUnavailable)
	}

	if res.StatusCode == http.StatusOK {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response: %w: %w", err, usecase.ErrRelayUnavailable)
		}

		return nil
	}

	return responseError(ep, res.StatusCode, data)
}

// responseError は、200 でない答えを rules 5.3 の表で誤りに変える。表にない答えと JSON でない答えは、取り次ぎ役が答えないものとして扱う。
func responseError(ep endpoint, status int, data []byte) error {
	var e errorBody
	if err := json.Unmarshal(data, &e); err != nil {
		return fmt.Errorf("status %d: not json: %w", status, usecase.ErrRelayUnavailable)
	}

	switch {
	case status == http.StatusBadRequest && e.Code == codeInvalidInput:
		return usecase.ErrInvalidInput
	case status == http.StatusUnauthorized && e.Code == codeUnauthorized:
		return device.ErrUnauthorized
	case status == http.StatusConflict && e.Code == codeCodeInvalid:
		return device.ErrCodeInvalid
	case status == http.StatusConflict && e.Code == codeDeviceLimit:
		return device.ErrDeviceLimit
	case status == http.StatusConflict && ep.pcRejects && e.Code != "":
		rejected := &usecase.RejectedError{Code: e.Code}
		if e.Detail != nil {
			rejected.Detail = e.Detail.Field
			rejected.CurrentState = stringOf(e.Detail.CurrentState)
		}

		return rejected

	case status == http.StatusServiceUnavailable && e.Code == codePCOffline:
		return usecase.ErrPCOffline
	case status == http.StatusGatewayTimeout && e.Code == codeResultUnknown:
		return usecase.ErrResultUnknown
	case status == http.StatusUpgradeRequired && e.Code == codeAppUpdateRequired:
		return usecase.ErrAppUpdateRequired
	default:
		return fmt.Errorf("status %d: code %q: %w", status, e.Code, usecase.ErrRelayUnavailable)
	}
}
