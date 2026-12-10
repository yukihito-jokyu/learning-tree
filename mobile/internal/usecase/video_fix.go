package usecase

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// ListFixContentVideoInput は、手直しの中身を読む動画。
type ListFixContentVideoInput struct {
	VideoID string
}

// VideoFixContentOutput は、手直しの中身（場面の配列と内容の版）。
type VideoFixContentOutput struct {
	ContentRevision int64
	Scenes          []FixScene
}

// UpdateVideoInput は、スマホで直した文の保存。ClientRequestID は画面が作った UUID で、答えが分からなかった送り直しでは
// 同じ値を送る。ExpectedContentRevision は、読んだときの内容の版。
type UpdateVideoInput struct {
	ClientRequestID         string
	VideoID                 string
	ExpectedContentRevision int64
	Edits                   []FixEdit
}

// UpdateVideoOutput は、保存後の内容の版と、ナレーションを直したときの声の作り直しの依頼の ID（文字だけなら空）。
type UpdateVideoOutput struct {
	ContentRevision int64
	RequestID       string
}

// ListFixContent は、完了の動画の場面ごとの文字とナレーションの文と内容の版を get_fix_content で読む（ui.md の「スマホアプリ
// 手直し」）。つないでいなければ device.ErrNotPaired を返し、送らない。鍵を断られたら保管から鍵を消す。
func (uc *VideoUsecase) ListFixContent(
	ctx context.Context,
	in ListFixContentVideoInput,
) (*VideoFixContentOutput, error) {
	return sendWithDevice(ctx, uc.store, "get fix content", func(d *device.Device) (*VideoFixContentOutput, error) {
		res, err := uc.pc.GetFixContent(ctx, d, GetFixContentParams(in))

		return (*VideoFixContentOutput)(res), err
	})
}

// Update は、スマホで直した文を save_fix で保存する（設計書の「手直しを保存する（画面で直す）」）。つないでいなければ
// device.ErrNotPaired を返し、送らない。鍵を断られたら保管から鍵を消す。PC の断りは RejectedError のまま返す。
func (uc *VideoUsecase) Update(ctx context.Context, in UpdateVideoInput) (*UpdateVideoOutput, error) {
	return sendWithDevice(ctx, uc.store, "save fix", func(d *device.Device) (*UpdateVideoOutput, error) {
		res, err := uc.pc.SaveFix(ctx, d, SaveFixParams(in))

		return (*UpdateVideoOutput)(res), err
	})
}
