package usecase

import (
	"context"
	"fmt"
)

// CreateRequestInput は、スマホから頼む依頼（ui.md の「スマホアプリ 頼む」）。ClientRequestID は画面が作った UUID で、答えが
// 分からなかった送り直しでは同じ値を送る。項目は CreateRequestParams と同じ。
type CreateRequestInput struct {
	ClientRequestID string
	Kind            string
	ProjectID       string
	TemplateID      string
	Title           string
	Description     string
	ParentVideoID   string
	CutTimeMs       int64
	Term            string
	VideoID         string
	Instruction     string
	Agent           string
}

// CreateRequestOutput は、PC の作成キューに入った依頼と動画の ID。Duplicate は、前に送った同じ依頼が返ったこと。
type CreateRequestOutput struct {
	RequestID string
	VideoID   string
	Duplicate bool
}

// RequestUsecase は、PC へ作成を頼む操作（設計書の「スマホから頼む・キューを見る・操作する」）。
type RequestUsecase struct {
	store DeviceStore
	pc    PCClient
}

// NewRequestUsecase は RequestUsecase を作る。
func NewRequestUsecase(store DeviceStore, pc PCClient) *RequestUsecase {
	return &RequestUsecase{store: store, pc: pc}
}

// Create は、create_request で PC の作成キューに依頼を入れる。つないでいなければ device.ErrNotPaired を返し、送らない。
// 鍵を断られたら保管から鍵を消す。PC の断りは RejectedError のまま返す。
func (uc *RequestUsecase) Create(ctx context.Context, in CreateRequestInput) (*CreateRequestOutput, error) {
	d, err := uc.store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}

	res, err := uc.pc.CreateRequest(ctx, d, CreateRequestParams(in))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", forgetIfUnauthorized(ctx, uc.store, err))
	}

	return &CreateRequestOutput{RequestID: res.RequestID, VideoID: res.VideoID, Duplicate: res.Duplicate}, nil
}
