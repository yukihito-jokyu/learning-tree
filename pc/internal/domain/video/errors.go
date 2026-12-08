package video

import "errors"

// 動画の集約のエラー。
var (
	ErrInvalidVideoID       = errors.New("video: invalid video id")
	ErrInvalidTitle         = errors.New("video: invalid title")
	ErrInvalidDurationMs    = errors.New("video: invalid duration ms")
	ErrInvalidTransition    = errors.New("video: invalid transition")
	ErrNotFound             = errors.New("video: not found")
	ErrInvalidParentVideoID = errors.New("video: invalid parent video id")
	ErrInvalidCutTimeMs     = errors.New("video: invalid cut time ms")
	ErrInvalidTerm          = errors.New("video: invalid term")
	ErrInvalidDeleteGroupID = errors.New("video: invalid delete group id")
	ErrInvalidImageKind     = errors.New("video: invalid image kind")
	// ErrInvalidExpectedContentRevision は、手直しを保存するときに画面が送った内容の版が1以上でないことを表す。
	ErrInvalidExpectedContentRevision = errors.New("video: invalid expected content revision")
	// ErrInvalidEdits は、手直しの直しの形が違うか、場面と要素が無いか、直した文で文字のトークンの数が変わることを表す
	// （設計書の「手直しを保存する（画面で直す）」の edits）。
	ErrInvalidEdits = errors.New("video: invalid edits")
	// ErrExpired は、削除から30日を過ぎて元に戻せないことを表す（設計書の「削除した動画を元に戻す」の EXPIRED）。
	ErrExpired = errors.New("video: expired")
)
