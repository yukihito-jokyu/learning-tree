package relay

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// selfUnpairer は、スマホが自分を外す usecase（設計書「スマホの操作を取り次ぐ」の op=unpair_self）。
type selfUnpairer interface {
	UnpairSelf(ctx context.Context, in usecase.UnpairSelfDeviceInput) error
}

// unpairSelf は、op を送ったスマホを PC の記録で外し、空の result で答える（設計書の応答 unpaired_self は項目が無い。
// スマホは result が無い答えを読めないものとするので、空のオブジェクトにする。作業役の案（人の確認待ち、#261））。
// payload は空のオブジェクトだけを受ける。取り次ぎ役はこの success を見て、自分でもそのスマホを外す。
func unpairSelf(ctx context.Context, ops Ops, m opMessage) (any, error) {
	if _, err := readPayload(m.Payload); err != nil {
		return nil, err
	}

	if err := ops.SelfUnpair.UnpairSelf(ctx, usecase.UnpairSelfDeviceInput{DeviceID: m.DeviceID}); err != nil {
		return nil, fmt.Errorf("unpair self: %w", err)
	}

	return struct{}{}, nil
}
