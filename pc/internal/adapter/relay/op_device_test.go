package relay

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fakeSelfUnpairer は、スマホが自分を外す usecase の差し替え。受けた入力を残し、err を返す。
type fakeSelfUnpairer struct {
	mu     sync.Mutex
	inputs []usecase.UnpairSelfDeviceInput
	err    error
}

func (f *fakeSelfUnpairer) UnpairSelf(_ context.Context, in usecase.UnpairSelfDeviceInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.inputs = append(f.inputs, in)

	return f.err
}

// スマホの unpair_self は、op を送ったスマホを PC の記録で外し、空の result で答える（設計書「スマホとPCをつなぐ・外す」の4）。
// 取り次ぎ役はこの success を見て自分でも外す。
func TestClient_OpUnpairSelf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		authorizeErr error
		payload      string
		err          error
		want         string
		wantInputs   []usecase.UnpairSelfDeviceInput
	}{
		{
			name:       "送ったスマホを外し、空の result を返す",
			payload:    `{}`,
			want:       success(`{}`),
			wantInputs: []usecase.UnpairSelfDeviceInput{{DeviceID: testOpDeviceID}},
		},
		{
			name:       "保存できなければ境界のコードで断る",
			payload:    `{}`,
			err:        errors.New("disk full"),
			want:       rejected("INTERNAL", `null`),
			wantInputs: []usecase.UnpairSelfDeviceInput{{DeviceID: testOpDeviceID}},
		},
		{
			name:    "知らない項目は INVALID_INPUT で、usecase を呼ばない",
			payload: `{"device_id":"` + testOpDeviceID + `"}`,
			want:    rejected("INVALID_INPUT", `{"field":"device_id"}`),
		},
		{
			name:         "PC で既に外したスマホは unauthorized で、usecase を呼ばない",
			authorizeErr: device.ErrRevoked,
			payload:      `{}`,
			want:         `{"type":"op_result","id":"` + testOpID + `","outcome":"unauthorized"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			unpairer := &fakeSelfUnpairer{err: tt.err}
			ops := Ops{Devices: fakeDeviceAuthorizer{err: tt.authorizeErr}, SelfUnpair: unpairer}

			got := sendOp(t, ops, opMessageText("unpair_self", tt.payload))
			checkJSON(t, got, tt.want)

			if !reflect.DeepEqual(unpairer.inputs, tt.wantInputs) {
				t.Errorf("usecase への入力 = %+v, want %+v", unpairer.inputs, tt.wantInputs)
			}
		})
	}
}
