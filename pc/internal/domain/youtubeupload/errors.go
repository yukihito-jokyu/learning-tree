package youtubeupload

import "errors"

// YouTube に上げた動画の集約のエラー。ErrInvalidYouTubeVideoID は、YouTube の動画の ID が空か、長すぎるか、
// 英数字・「-」・「_」でない文字を含むこと。ErrInvalidContentRevision は、上げた内容の版が1から上限までにないこと。
var (
	ErrInvalidYouTubeVideoID  = errors.New("youtubeupload: invalid youtube video id")
	ErrInvalidContentRevision = errors.New("youtubeupload: invalid content revision")
)
