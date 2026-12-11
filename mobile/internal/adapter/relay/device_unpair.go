package relay

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// UnpairSelf は、PC にこのスマホを外すよう頼む（設計書「スマホの操作を取り次ぐ」の op=unpair_self）。payload は空で、
// 答えの result も空のオブジェクト。PC が答えると、取り次ぎ役も自分でこのスマホを外す。
func (c *Client) UnpairSelf(ctx context.Context, d *device.Device) error {
	var res struct{}

	return c.op(ctx, d, "unpair_self", struct{}{}, &res)
}
