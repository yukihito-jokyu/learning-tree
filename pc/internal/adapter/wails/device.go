package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// deviceUsecase は DeviceService が使う、つないだスマホの操作。
type deviceUsecase interface {
	List(ctx context.Context) (*usecase.DeviceListOutput, error)
	Rename(ctx context.Context, in usecase.RenameDeviceInput) (*usecase.DeviceOutput, error)
	Unpair(ctx context.Context, in usecase.UnpairDeviceInput) (*usecase.UnpairDeviceOutput, error)
}

// DeviceService は、画面から呼ぶつないだスマホの操作（設定の「スマホから頼む」の一覧）。
type DeviceService struct {
	uc deviceUsecase
}

// NewDeviceService は DeviceService を作る。
func NewDeviceService(uc deviceUsecase) *DeviceService {
	return &DeviceService{uc: uc}
}

// List は、つないでいるスマホをつないだ順に返す（設計書の「記録を読み取る」の op=devices）。
func (s *DeviceService) List(ctx context.Context) (*DeviceListResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	items := make([]DeviceResponse, 0, len(out.Items))
	for _, d := range out.Items {
		items = append(items, DeviceResponse{
			ID:              d.ID,
			Name:            d.Name,
			PairedAt:        d.PairedAt.UnixMilli(),
			LastRequestedAt: millisOrNil(d.LastRequestedAt),
		})
	}

	return &DeviceListResponse{Items: items}, nil
}

// Rename は、PC での名前を変える（設計書の「スマホを外す・名前を変える（PCから）」の op=rename）。
func (s *DeviceService) Rename(ctx context.Context, req RenameDeviceRequest) (*RenameDeviceResponse, error) {
	out, err := s.uc.Rename(ctx, usecase.RenameDeviceInput{DeviceID: req.DeviceID, Name: req.Name})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &RenameDeviceResponse{Name: out.Name}, nil
}

// Unpair は、スマホを外す（設計書の「スマホを外す・名前を変える（PCから）」の op=unpair）。取り次ぎ役へ届いたかを
// relaySynced で分けて返す。
func (s *DeviceService) Unpair(ctx context.Context, req UnpairDeviceRequest) (*UnpairDeviceResponse, error) {
	out, err := s.uc.Unpair(ctx, usecase.UnpairDeviceInput{DeviceID: req.DeviceID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &UnpairDeviceResponse{Already: out.Already, RelaySynced: out.RelaySynced}, nil
}
