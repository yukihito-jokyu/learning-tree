package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// maxOpBytes は、/api/op の1通の上限（設計書の「スマホの操作を取り次ぐ」の最大サイズ 1MiB）。
const maxOpBytes = 1 << 20

// opEndpoint は「スマホの操作を取り次ぐ」の窓口。409 は PC の境界の断り。
var opEndpoint = endpoint{method: http.MethodPost, path: "/api/op", maxBytes: maxOpBytes, pcRejects: true}

var errNoResult = errors.New("relay: op answer without result")

// opRequest は /api/op の要求（設計書の op・payload・client_request_id）。client_request_id は作成の op だけが送る。
type opRequest struct {
	Op              string `json:"op"`
	Payload         any    `json:"payload"`
	ClientRequestID string `json:"client_request_id,omitempty"`
}

// opResponse は /api/op の success の答え。result は PC の境界の答え（人が決めた（2026-12-09、PR #260 の質問で答えた））。
type opResponse struct {
	Result json.RawMessage `json:"result"`
}

// op は、スマホの鍵を付けて /api/op に op と payload を送り、答えの result を out に読む。
func (c *Client) op(ctx context.Context, d *device.Device, name string, payload, out any) error {
	return c.send(ctx, d, opRequest{Op: name, Payload: payload}, out)
}

// send は、スマホの鍵を付けて /api/op に req を送り、答えの result を out に読む。
func (c *Client) send(ctx context.Context, d *device.Device, req opRequest, out any) error {
	name := req.Op

	var res opResponse
	if err := c.do(ctx, opEndpoint, d.Token(), req, &res); err != nil {
		return fmt.Errorf("op %s: %w", name, err)
	}

	if len(res.Result) == 0 || string(res.Result) == "null" {
		return fmt.Errorf("op %s: %w: %w", name, errNoResult, usecase.ErrRelayUnavailable)
	}

	if err := json.Unmarshal(res.Result, out); err != nil {
		return fmt.Errorf("op %s: decode result: %w: %w", name, err, usecase.ErrRelayUnavailable)
	}

	return nil
}

// stringOf は、null のありうる文字列の項目を、null なら空の文字列にする。
func stringOf(p *string) string {
	if p == nil {
		return ""
	}

	return *p
}

// int64Of は、null のありうる整数の項目を、null なら0にする。
func int64Of(p *int64) int64 {
	if p == nil {
		return 0
	}

	return *p
}
