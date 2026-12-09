package relay

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// maxPairBytes は、/api/pair の1通の上限（設計書の「コードでスマホをつなぐ」の最大サイズ 1KiB）。
const maxPairBytes = 1024

// pairEndpoint は「コードでスマホをつなぐ」の窓口。
var pairEndpoint = endpoint{method: http.MethodPost, path: "/api/pair", maxBytes: maxPairBytes}

// pairRequest は /api/pair の要求。取り次ぎ役は未知のキーを断るので、設計書の2つの項目だけを持つ。
type pairRequest struct {
	Code       string `json:"code"`
	DeviceName string `json:"device_name"`
}

// pairResponse は /api/pair の paired の答え。
type pairResponse struct {
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
}

// Pair は、コードとスマホの名前を取り次ぎ役に送ってつなぎ、受けたスマホの ID と鍵を返す。
func (c *Client) Pair(ctx context.Context, code device.Code, deviceName string) (*device.Device, error) {
	var res pairResponse

	req := pairRequest{Code: code.String(), DeviceName: deviceName}
	if err := c.do(ctx, pairEndpoint, "", req, &res); err != nil {
		return nil, fmt.Errorf("pair: %w", err)
	}

	// 答えの形が設計書と違うときは、取り次ぎ役が正しく答えなかったものとして扱う。人が決めた（2026-12-09、PR #254 の質問で答えた）
	d, err := device.New(res.DeviceID, res.DeviceToken)
	if err != nil {
		return nil, fmt.Errorf("pair: %w: %w", err, usecase.ErrRelayUnavailable)
	}

	return d, nil
}
