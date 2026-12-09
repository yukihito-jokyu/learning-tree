package request

import (
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// maxYouTubeTitleLength は、YouTube の題の文字数の上限（設計書の「YouTubeの設定を変える」の snippet.title の 100 文字）。
const maxYouTubeTitleLength = 100

// YouTubeChange は、YouTube の設定を変える依頼で送る値（requests.params_json の youTubeVideoId・privacy・title）。
// 公開の設定と題のうち、変えないものは空にする。
type YouTubeChange struct {
	// YouTubeVideoID は、設定を変える YouTube の動画の ID。youtube_uploads にある ID。
	YouTubeVideoID youtubeupload.ID
	// Privacy は、変えた後の公開の設定。空なら変えない。
	Privacy youtubeupload.Privacy
	// Title は、変えた後の YouTube の題（「<」と「>」を全角にしたもの）。空なら変えない。
	Title string
}

// YouTubeUpdate は、YouTube の設定を変える依頼を作るのに使う値。
type YouTubeUpdate struct {
	// ProjectID は、依頼の対象のプロジェクト。
	ProjectID project.ID
	// VideoID は、対象の動画。行が消えた後（30日後の掃除）は空にする。
	VideoID video.ID
	// Change は、送る値。
	Change YouTubeChange
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
}

// NewYouTubeUpdate は、YouTube の設定を変える依頼を、待ちの状態で作る（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」の4）。
// 作成の AI・テンプレート・指示文は持たない。対象の動画が削除済みか消えていても作る（30日後の掃除と反映が非公開にするため）。
// 題は「<」と「>」を全角にして持つ。YouTube の動画の ID が ParseID の形でない、公開の設定が限定公開でも非公開でもない、
// 題が 100 文字を超える、公開の設定と題がどちらも空、のどれかなら ErrInvalidYouTubeChange を返す。
func NewYouTubeUpdate(in YouTubeUpdate, now time.Time) (*Request, error) {
	change, err := in.Change.normalize()
	if err != nil {
		return nil, err
	}

	return &Request{
		id:            NewID(),
		projectID:     in.ProjectID,
		videoID:       in.VideoID,
		kind:          KindYouTubeUpdate,
		origin:        OriginPC,
		state:         StateWaiting,
		queuePosition: in.QueuePosition,
		createdAt:     now,
		youtubeChange: change,
	}, nil
}

// YouTubeChange は、YouTube の設定を変える依頼で送る値を返す。ほかの依頼はゼロの値。
func (r *Request) YouTubeChange() YouTubeChange { return r.youtubeChange }

// Hides は、公開の設定を非公開にする依頼かを返す。YouTube で動画が見つからないとき、非公開にする依頼は隠す動画が無いので
// 完了にする（設計書の「YouTubeの設定を変える」の failed の NOT_FOUND）。
func (c YouTubeChange) Hides() bool { return c.Privacy == youtubeupload.PrivacyPrivate }

// normalize は、c を確かめ、題の「<」と「>」を全角にした値を返す。
func (c YouTubeChange) normalize() (YouTubeChange, error) {
	if _, err := youtubeupload.ParseID(c.YouTubeVideoID.String()); err != nil {
		return YouTubeChange{}, ErrInvalidYouTubeChange
	}

	if c.Privacy == "" && c.Title == "" {
		return YouTubeChange{}, ErrInvalidYouTubeChange
	}

	if c.Privacy != "" {
		if _, err := youtubeupload.ParsePrivacy(string(c.Privacy)); err != nil {
			return YouTubeChange{}, ErrInvalidYouTubeChange
		}
	}

	c.Title = youtubeupload.NewTitle(c.Title)
	if utf8.RuneCountInString(c.Title) > maxYouTubeTitleLength {
		return YouTubeChange{}, ErrInvalidYouTubeChange
	}

	return c, nil
}
