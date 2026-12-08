// Package youtubeaccount は、学習者の YouTube のアカウントの許可（OS の資格情報の保管の youtube_client と youtube）を表す。
package youtubeaccount

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// 許可を求める範囲（設計書の「YouTubeのアカウントをつなぐ」の youtube.upload と youtube）。
const (
	// ScopeUpload は、動画を上げる許可。
	ScopeUpload = "https://www.googleapis.com/auth/youtube.upload"
	// ScopeManage は、上げた動画の公開の設定と題を変える許可。
	ScopeManage = "https://www.googleapis.com/auth/youtube"
)

// 値の上限。資格情報の保管に置く値が際限なく大きくならないようにする（Windows の資格情報マネージャーは1つの値が 2560 バイトまで）。
const (
	maxClientValueLength  = 512
	maxRefreshTokenLength = 1024
	maxChannelTitleLength = 100
)

// Client は、学習者が自分の Google Cloud のプロジェクトで作ったデスクトップアプリの OAuth クライアント。
type Client struct {
	id     string
	secret string
}

// Account は、つないだ YouTube のアカウントの更新用の鍵と、チャンネルの名前。
type Account struct {
	refreshToken string
	channelTitle string
}

// NewClient は、クライアントの ID と秘密の値を検査して Client を作る。どちらかが空か長すぎれば ErrClientMissing を返す。
func NewClient(id, secret string) (*Client, error) {
	id = strings.TrimSpace(id)
	secret = strings.TrimSpace(secret)

	if !validClientValue(id) || !validClientValue(secret) {
		return nil, ErrClientMissing
	}

	return &Client{id: id, secret: secret}, nil
}

// ReconstructClient は保存したものからの復元専用。検証済みのデータであることを前提とする。
func ReconstructClient(id, secret string) *Client {
	return &Client{id: id, secret: secret}
}

// ID はクライアントの ID を返す。
func (c *Client) ID() string { return c.id }

// Secret はクライアントの秘密の値を返す。
func (c *Client) Secret() string { return c.secret }

// New は、許可を得た結果から Account を作る。検査は設計書の検査順のとおり、許可の範囲を先に確かめる
// （受け口の state の一致は、許可を受け取るつなぎが確かめる）。
func New(refreshToken string, grantedScopes []string, channelTitle string) (*Account, error) {
	if !slices.Contains(grantedScopes, ScopeUpload) || !slices.Contains(grantedScopes, ScopeManage) {
		return nil, ErrScopeMissing
	}

	if refreshToken == "" || utf8.RuneCountInString(refreshToken) > maxRefreshTokenLength {
		return nil, ErrInvalidRefreshToken
	}

	channelTitle = strings.TrimSpace(channelTitle)
	if channelTitle == "" || utf8.RuneCountInString(channelTitle) > maxChannelTitleLength {
		return nil, ErrInvalidChannelTitle
	}

	return &Account{refreshToken: refreshToken, channelTitle: channelTitle}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(refreshToken, channelTitle string) *Account {
	return &Account{refreshToken: refreshToken, channelTitle: channelTitle}
}

// RefreshToken は更新用の鍵を返す。
func (a *Account) RefreshToken() string { return a.refreshToken }

// ChannelTitle はつないだチャンネルの名前を返す。
func (a *Account) ChannelTitle() string { return a.channelTitle }

func validClientValue(v string) bool {
	return v != "" && utf8.RuneCountInString(v) <= maxClientValueLength
}
