package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"uuid"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// typeRevokeDevice は、PC から取り次ぎ役へスマホを外させる1通（設計書の「取り次ぎ役との常時の接続（PC）」）。
	typeRevokeDevice = "revoke_device"
	// typeDeviceRevoked は、revoke_device への答え（同じ表の device_revoked。id・device_id）。
	typeDeviceRevoked = "device_revoked"
)

// revokeDevice は、取り次ぎ役にスマホを外させる1通（設計書の revoke_device の id・device_id）。
type revokeDevice struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	DeviceID string `json:"device_id"`
}

// RevokeDevice は、今の接続で revoke_device を送り、同じ id の device_revoked を answerTimeout まで待つ（設計書の
// 「スマホを外す・名前を変える（PCから）」）。つないでいなければ usecase.ErrRelayOffline、答えが来ないか待つ間に
// 接続が終わったら usecase.ErrRelayNoAnswer を返す。
func (c *Client) RevokeDevice(ctx context.Context, deviceID string) error {
	s := c.current()
	if s == nil {
		return usecase.ErrRelayOffline
	}

	id := uuid.NewV4().String()

	data, err := json.Marshal(revokeDevice{Type: typeRevokeDevice, ID: id, DeviceID: deviceID})
	if err != nil {
		return fmt.Errorf("encode revoke_device: %w", err)
	}

	if _, err := s.request(ctx, id, data, c.answerTimeout); err != nil {
		return err
	}

	return nil
}
