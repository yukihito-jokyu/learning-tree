package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// PairDeviceInput は、コードでスマホをつなぐときの入力。
type PairDeviceInput struct {
	Code string
}

// DeviceOutput は、このスマホのつなぎ込みの状態。鍵は画面に渡さない。
// 設計書に画面との境界の項目が無いので、つないであるかだけを返す。人が決めた（2026-12-09、PR #254 の質問で答えた）
type DeviceOutput struct {
	Paired bool
}

// DeviceUsecase は、このスマホのつなぎ込みの操作。
type DeviceUsecase struct {
	store      DeviceStore
	relay      RelayClient
	deviceName string
}

// NewDeviceUsecase は DeviceUsecase を作る。deviceName は取り次ぎ役に送るスマホの名前（Android では「Android（アプリ）」）。
func NewDeviceUsecase(store DeviceStore, relay RelayClient, deviceName string) *DeviceUsecase {
	return &DeviceUsecase{store: store, relay: relay, deviceName: deviceName}
}

// Get は、このスマホが今つないであるかを返す（設定の「PC」の区画の出し分け。名前は naming.md 1.3 の「取る」。人が決めた（2026-12-09、PR #254 の質問で答えた））。
func (uc *DeviceUsecase) Get(ctx context.Context) (*DeviceOutput, error) {
	if _, err := uc.store.Load(ctx); err != nil {
		if errors.Is(err, device.ErrNotPaired) {
			return &DeviceOutput{Paired: false}, nil
		}

		return nil, fmt.Errorf("load device: %w", err)
	}

	return &DeviceOutput{Paired: true}, nil
}

// Pair は、PC に出たコードで取り次ぎ役につなぎ、受けたスマホの鍵を保管に置く。
// コードが6けたの数字でなければ、取り次ぎ役へ送らない（設計書の C026）。
func (uc *DeviceUsecase) Pair(ctx context.Context, in PairDeviceInput) (*DeviceOutput, error) {
	code, err := device.ParseCode(in.Code)
	if err != nil {
		return nil, err
	}

	d, err := uc.relay.Pair(ctx, code, uc.deviceName)
	if err != nil {
		return nil, fmt.Errorf("pair device: %w", err)
	}

	if err := uc.store.Save(ctx, d); err != nil {
		return nil, fmt.Errorf("save device: %w", err)
	}

	return &DeviceOutput{Paired: true}, nil
}
