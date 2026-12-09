package youtubeupload

import "errors"

// ErrInvalidYouTubeVideoID は、YouTube の動画の ID が空か、長すぎるか、英数字・「-」・「_」でない文字を含むことを表す。
var ErrInvalidYouTubeVideoID = errors.New("youtubeupload: invalid youtube video id")
