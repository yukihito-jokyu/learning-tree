package relay

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// maxPushBytes は、/api/push の1通の上限（設計書の「知らせの受け取りを登録する」の最大サイズ 4KiB）。
const maxPushBytes = 4096

// pushEndpoint は「知らせの受け取りを登録する」の窓口。
var pushEndpoint = endpoint{method: http.MethodPut, path: "/api/push", maxBytes: maxPushBytes}

// registerPushRequest は /api/push の要求。取り次ぎ役は未知のキーを断るので、設計書の3つの項目だけを持つ。
type registerPushRequest struct {
	FCMToken     string `json:"fcm_token"`
	NotifyDone   bool   `json:"notify_done"`
	NotifyFailed bool   `json:"notify_failed"`
}

// RegisterPush は、FCM のトークンと知らせる種類を取り次ぎ役に置く。答えの saved は項目を持たない。
func (c *Client) RegisterPush(ctx context.Context, d *device.Device, p usecase.RegisterPushParams) error {
	var res struct{}

	req := registerPushRequest{FCMToken: p.PushToken, NotifyDone: p.NotifyDone, NotifyFailed: p.NotifyFailed}
	if err := c.do(ctx, pushEndpoint, d.Token(), req, &res); err != nil {
		return fmt.Errorf("register push: %w", err)
	}

	return nil
}
