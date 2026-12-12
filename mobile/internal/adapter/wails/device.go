package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// deviceUsecase は DeviceService が使う、このスマホのつなぎ込みの操作。
type deviceUsecase interface {
	Get(ctx context.Context) (*usecase.DeviceOutput, error)
	Pair(ctx context.Context, in usecase.PairDeviceInput) (*usecase.DeviceOutput, error)
	Unpair(ctx context.Context) (*usecase.UnpairDeviceOutput, error)
	GetPushState(ctx context.Context) *usecase.DevicePushStateOutput
}

// DeviceService は、画面から呼ぶこのスマホのつなぎ込みの操作（設定の「PC」の区画）。
type DeviceService struct {
	uc deviceUsecase
}

// NewDeviceService は DeviceService を作る。
func NewDeviceService(uc deviceUsecase) *DeviceService {
	return &DeviceService{uc: uc}
}

// Get は、このスマホが今 PC とつないであるかを返す。
func (s *DeviceService) Get(ctx context.Context) (*DeviceResponse, error) {
	out, err := s.uc.Get(ctx)
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	res := newDeviceResponse(out)

	return &res, nil
}

// Pair は、PC に出たコードで取り次ぎ役につなぐ（設計書の「コードでスマホをつなぐ」）。
// つなげなければ DEVICE_INVALID_CODE・CODE_INVALID・DEVICE_LIMIT・INVALID_INPUT・RELAY_UNAVAILABLE を返す。
func (s *DeviceService) Pair(ctx context.Context, req PairDeviceRequest) (*DeviceResponse, error) {
	out, err := s.uc.Pair(ctx, usecase.PairDeviceInput{Code: req.Code})
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	res := newDeviceResponse(out)

	return &res, nil
}

// Unpair は、このスマホを外す（設計書「スマホとPCをつなぐ・外す」の4）。PC で外せなくても端末の鍵は消し、pcUnpaired を false で返す。
// つないでいなければ DEVICE_NOT_PAIRED、鍵を消せなければ INTERNAL を返す。
func (s *DeviceService) Unpair(ctx context.Context) (*UnpairDeviceResponse, error) {
	out, err := s.uc.Unpair(ctx)
	if err != nil {
		return nil, toAppError(ctx, err)
	}

	return &UnpairDeviceResponse{PCUnpaired: out.PCUnpaired}, nil
}

// GetPushState は、この端末で知らせを受けられるか（Android の知らせの許可と、FCM のトークンを取れたか）を返す。
// 設定の「お知らせ」の区画（#293）が、状態と理由を示すのに使う。
func (s *DeviceService) GetPushState(ctx context.Context) *PushStateResponse {
	out := s.uc.GetPushState(ctx)

	return &PushStateResponse{Reported: out.Reported, Permitted: out.Permitted, TokenFailed: out.TokenFailed}
}
