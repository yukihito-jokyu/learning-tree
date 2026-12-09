package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

// SaveClientYouTubeAccountInput は、学習者が設定の画面で選んだ OAuth クライアントの JSON の絶対パス。
type SaveClientYouTubeAccountInput struct {
	Path string
}

// YouTubeAccountOutput は、YouTube のアカウントの今の状態。ClientSaved は OAuth クライアントを保管に置いたか、
// Connected は更新用の鍵があるか（設計書の「許可があるかは資格情報の保管に鍵があるかで判断する」）。
// ChannelTitle はつないだチャンネルの名前で、つないでいなければ空。
type YouTubeAccountOutput struct {
	ClientSaved  bool
	Connected    bool
	ChannelTitle string
}

// ConnectYouTubeAccountOutput は、つないだ結果。PreviousRevokeFailed は、別のチャンネルにつなぎ直したときに、
// 前のチャンネルの更新用の鍵を Google の取り消しの窓口に送れなかったか（送れなくても新しい鍵は置く）。
type ConnectYouTubeAccountOutput struct {
	ClientSaved          bool
	Connected            bool
	ChannelTitle         string
	PreviousRevokeFailed bool
}

// DisconnectYouTubeAccountOutput は、アカウントを外した結果。Revoked は Google の取り消しの窓口に鍵を送れたか。
// 送れなくても手元の鍵は消す（設計書の「YouTubeのアカウントをつなぐ」の切断後の扱い）。
type DisconnectYouTubeAccountOutput struct {
	Revoked bool
}

// YouTubeAccountUsecase は、YouTube のアカウントをつなぐ・外す（設計書の「YouTubeのアカウントをつなぐ」）。
// 状態は持たず、OS の資格情報の保管に置いたものだけで決める。
type YouTubeAccountUsecase struct {
	credentials CredentialStore
	youtube     YouTubeClient
}

// NewYouTubeAccountUsecase は YouTubeAccountUsecase を作る。
func NewYouTubeAccountUsecase(credentials CredentialStore, youtube YouTubeClient) *YouTubeAccountUsecase {
	return &YouTubeAccountUsecase{credentials: credentials, youtube: youtube}
}

// Get は、OAuth クライアントを置いたかと、つないだアカウントを返す。
func (uc *YouTubeAccountUsecase) Get(ctx context.Context) (*YouTubeAccountOutput, error) {
	clientSaved, err := uc.clientSaved(ctx)
	if err != nil {
		return nil, err
	}

	return uc.output(ctx, clientSaved)
}

// SaveClient は、学習者が選んだ OAuth クライアントの JSON を読み、ID と秘密の値を資格情報の保管の youtube_client に置く。
// 無いか形が違えば youtubeaccount.ErrClientMissing を返し、前に置いたものを残す。
func (uc *YouTubeAccountUsecase) SaveClient(
	ctx context.Context,
	in SaveClientYouTubeAccountInput,
) (*YouTubeAccountOutput, error) {
	client, err := uc.youtube.ReadClientFile(ctx, in.Path)
	if err != nil {
		return nil, fmt.Errorf("read youtube client file: %w", err)
	}

	if err := uc.credentials.SaveYouTubeClient(ctx, client); err != nil {
		return nil, fmt.Errorf("save youtube client: %w", err)
	}

	return uc.output(ctx, true)
}

// Connect は、保管の OAuth クライアントで学習者に許可を求め、許可を得たら更新用の鍵とチャンネルの ID と名前を youtube に置く。
// クライアントが無ければブラウザーを開かずに youtubeaccount.ErrClientMissing を返す。許可の範囲が足りなければ、
// チャンネルを読む前に、受け取った鍵を Google に取り消して youtubeaccount.ErrScopeMissing を返す（設計書の検査順）。
// どの失敗でも、前につないだアカウントは残す。別のチャンネルにつなぎ直したときは、新しい鍵を置いてから前の鍵を取り消す。
func (uc *YouTubeAccountUsecase) Connect(ctx context.Context) (*ConnectYouTubeAccountOutput, error) {
	client, err := uc.credentials.FindYouTubeClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("find youtube client: %w", err)
	}

	grant, err := uc.youtube.Authorize(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("authorize youtube: %w", err)
	}

	if scopeErr := youtubeaccount.CheckScopes(grant.Scopes); scopeErr != nil {
		// 使わない許可を Google に残さない。取り消せなくても、学習者に返すのは範囲が足りないこと
		revoked := uc.youtube.Revoke(ctx, grant.RefreshToken) == nil

		return nil, fmt.Errorf("check youtube scopes (revoked=%t): %w", revoked, scopeErr)
	}

	channel, err := uc.youtube.FindChannel(ctx, grant.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("find youtube channel: %w", err)
	}

	account, err := youtubeaccount.New(grant.RefreshToken, grant.Scopes, channel.ID, channel.Title)
	if err != nil {
		return nil, fmt.Errorf("new youtube account: %w", err)
	}

	// 今つないでいるアカウント。つないでいなければ nil のまま
	previous, err := uc.credentials.FindYouTubeAccount(ctx)
	if err != nil && !errors.Is(err, youtubeaccount.ErrNotFound) {
		return nil, fmt.Errorf("find youtube account: %w", err)
	}

	if err := uc.credentials.SaveYouTubeAccount(ctx, account); err != nil {
		return nil, fmt.Errorf("save youtube account: %w", err)
	}

	out := &ConnectYouTubeAccountOutput{ClientSaved: true, Connected: true, ChannelTitle: account.ChannelTitle()}

	// 同じチャンネル（同じ Google のアカウント）の前の鍵を取り消すと、Google はその許可ごと取り消し、新しい鍵も使えなくなる。
	// なので、取り消すのは別のチャンネルと分かったときだけにする（前のチャンネルの ID が分からなければ取り消さない）。
	// 新しい鍵を置いた後なので、画面が呼び出しを取り消していても取り消しは送り切る（HTTP の待ちの上限で止まる）
	if previous != nil && previous.ChannelID() != "" && previous.ChannelID() != account.ChannelID() {
		out.PreviousRevokeFailed = uc.youtube.Revoke(context.WithoutCancel(ctx), previous.RefreshToken()) != nil
	}

	return out, nil
}

// Disconnect は、Google の取り消しの窓口に更新用の鍵を送ってから、資格情報の保管の youtube を消す。
// 送れなくても手元の鍵は消し、Revoked を false で返す。つないでいなければ何もせず Revoked を true で返す。
func (uc *YouTubeAccountUsecase) Disconnect(ctx context.Context) (*DisconnectYouTubeAccountOutput, error) {
	account, err := uc.credentials.FindYouTubeAccount(ctx)
	if errors.Is(err, youtubeaccount.ErrNotFound) {
		return &DisconnectYouTubeAccountOutput{Revoked: true}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("find youtube account: %w", err)
	}

	revoked := uc.youtube.Revoke(ctx, account.RefreshToken()) == nil

	if err := uc.credentials.DeleteYouTubeAccount(ctx); err != nil {
		return nil, fmt.Errorf("delete youtube account: %w", err)
	}

	return &DisconnectYouTubeAccountOutput{Revoked: revoked}, nil
}

func (uc *YouTubeAccountUsecase) clientSaved(ctx context.Context) (bool, error) {
	_, err := uc.credentials.FindYouTubeClient(ctx)
	if errors.Is(err, youtubeaccount.ErrClientMissing) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("find youtube client: %w", err)
	}

	return true, nil
}

// output は、つないだアカウントを読んで今の状態にする。
func (uc *YouTubeAccountUsecase) output(ctx context.Context, clientSaved bool) (*YouTubeAccountOutput, error) {
	account, err := uc.credentials.FindYouTubeAccount(ctx)
	if errors.Is(err, youtubeaccount.ErrNotFound) {
		return &YouTubeAccountOutput{ClientSaved: clientSaved}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("find youtube account: %w", err)
	}

	return &YouTubeAccountOutput{ClientSaved: clientSaved, Connected: true, ChannelTitle: account.ChannelTitle()}, nil
}
