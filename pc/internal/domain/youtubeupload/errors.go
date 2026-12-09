package youtubeupload

import "errors"

// YouTube に上げた動画の集約のエラー。ErrInvalidYouTubeVideoID は、YouTube の動画の ID が空か、長すぎるか、
// 英数字・「-」・「_」でない文字を含むこと。ErrInvalidContentRevision は、上げた内容の版が1から上限までにないこと。
// ErrInvalidPrivacy は、公開の設定が限定公開でも非公開でもないこと。ErrInvalidTitle は、YouTube に送った題が空か 100 文字を
// 超えること。ErrNotFound は、その ID の行が無いこと。
var (
	ErrInvalidYouTubeVideoID  = errors.New("youtubeupload: invalid youtube video id")
	ErrInvalidContentRevision = errors.New("youtubeupload: invalid content revision")
	ErrInvalidPrivacy         = errors.New("youtubeupload: invalid privacy")
	ErrInvalidTitle           = errors.New("youtubeupload: invalid title")
	ErrNotFound               = errors.New("youtubeupload: not found")
)
