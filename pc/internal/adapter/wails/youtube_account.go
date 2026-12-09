package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// youTubeAccountUsecase は YouTubeAccountService が使う、YouTube のアカウントの操作。
type youTubeAccountUsecase interface {
	Get(ctx context.Context) (*usecase.YouTubeAccountOutput, error)
	SaveClient(ctx context.Context, in usecase.SaveClientYouTubeAccountInput) (*usecase.YouTubeAccountOutput, error)
	Connect(ctx context.Context) (*usecase.ConnectYouTubeAccountOutput, error)
	Disconnect(ctx context.Context) (*usecase.DisconnectYouTubeAccountOutput, error)
}

// YouTubeAccountService は、画面（設定の YouTube の区画）から呼ぶ YouTube のアカウントの操作
// （設計書の「YouTubeのアカウントをつなぐ」）。
type YouTubeAccountService struct {
	uc youTubeAccountUsecase
}

// NewYouTubeAccountService は YouTubeAccountService を作る。
func NewYouTubeAccountService(uc youTubeAccountUsecase) *YouTubeAccountService {
	return &YouTubeAccountService{uc: uc}
}

// Get は、OAuth クライアントを置いたかと、つないだチャンネルを返す。
func (s *YouTubeAccountService) Get(ctx context.Context) (*YouTubeAccountResponse, error) {
	out, err := s.uc.Get(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return newYouTubeAccountResponse(out), nil
}

// SaveClient は、学習者が選んだ OAuth クライアントの JSON を読み、資格情報の保管に置く。形が違えば CLIENT_MISSING を返す。
func (s *YouTubeAccountService) SaveClient(
	ctx context.Context, req SaveClientYouTubeAccountRequest,
) (*YouTubeAccountResponse, error) {
	out, err := s.uc.SaveClient(ctx, usecase.SaveClientYouTubeAccountInput{Path: req.Path})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return newYouTubeAccountResponse(out), nil
}

// Connect は、ブラウザーで学習者に許可を求め、許可を得たらつないだチャンネルを返す。画面が呼び出しを取り消すと
// （ctx が止まると）YOUTUBE_CANCELED を返す。
func (s *YouTubeAccountService) Connect(ctx context.Context) (*ConnectYouTubeAccountResponse, error) {
	out, err := s.uc.Connect(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return &ConnectYouTubeAccountResponse{
		ClientSaved:          out.ClientSaved,
		Connected:            out.Connected,
		ChannelTitle:         out.ChannelTitle,
		PreviousRevokeFailed: out.PreviousRevokeFailed,
	}, nil
}

// Disconnect は、Google に鍵の取り消しを送ってから、手元の鍵を消す。送れたかを revoked で返す。
func (s *YouTubeAccountService) Disconnect(ctx context.Context) (*DisconnectYouTubeAccountResponse, error) {
	out, err := s.uc.Disconnect(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return &DisconnectYouTubeAccountResponse{Revoked: out.Revoked}, nil
}

func newYouTubeAccountResponse(out *usecase.YouTubeAccountOutput) *YouTubeAccountResponse {
	return &YouTubeAccountResponse{
		ClientSaved:  out.ClientSaved,
		Connected:    out.Connected,
		ChannelTitle: out.ChannelTitle,
	}
}
