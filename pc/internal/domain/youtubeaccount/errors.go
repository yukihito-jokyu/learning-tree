package youtubeaccount

import "errors"

// YouTube のアカウントの集約のエラー。
var (
	// ErrClientMissing は、OAuth クライアントの JSON が無いか形が違うことを表す（設計書の「YouTubeのアカウントをつなぐ」の CLIENT_MISSING）。
	ErrClientMissing = errors.New("youtubeaccount: client missing")
	// ErrScopeMissing は、学習者が許可した範囲に youtube.upload か youtube が無いことを表す（設計書の検査順の「許可の範囲」）。
	ErrScopeMissing = errors.New("youtubeaccount: scope missing")
	// ErrInvalidRefreshToken は、更新用の鍵が空か長すぎることを表す。
	ErrInvalidRefreshToken = errors.New("youtubeaccount: invalid refresh token")
	// ErrInvalidChannelID は、チャンネルの ID が空か長すぎることを表す。
	ErrInvalidChannelID = errors.New("youtubeaccount: invalid channel id")
	// ErrInvalidChannelTitle は、チャンネルの名前が空か長すぎることを表す。
	ErrInvalidChannelTitle = errors.New("youtubeaccount: invalid channel title")
	// ErrNotFound は、資格情報の保管に YouTube の更新用の鍵が無い（つないでいない）ことを表す。
	ErrNotFound = errors.New("youtubeaccount: not found")
)
