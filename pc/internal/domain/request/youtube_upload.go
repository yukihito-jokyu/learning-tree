package request

import (
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// Upload は、YouTube に上げる依頼の、送信先の場所と上げた動画の ID。
type Upload struct {
	// URL は、再開できる送信の送信先の場所（requests.params_json の upload_url）。始める前と、場所が失効した後は空。
	URL string
	// Revision は、送信先の場所に送っている MP4 の内容の版。URL が空なら 0。動画の MP4 がこの版でなくなったら、場所は使わない
	Revision int64
	// YouTubeVideoID は、YouTube が返した動画の ID（requests.result_json の youtube_video_id）。上げ終えるまで空。
	YouTubeVideoID youtubeupload.ID
}

// YouTubeUpload は、YouTube に上げる依頼を作るのに使う値。
type YouTubeUpload struct {
	// Video は上げる動画。完了でなければならない。
	Video *video.Video
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
}

// NewYouTubeUpload は、YouTube に上げる依頼を、待ちの状態で作る（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」）。
// 作成の AI・テンプレート・指示文は持たない。動画が完了でなければ ErrInvalidTransition を返す。
func NewYouTubeUpload(in YouTubeUpload, now time.Time) (*Request, error) {
	return newReadyVideoRequest(KindYouTubeUpload, in.Video, in.QueuePosition, now)
}

// newReadyVideoRequest は、完了の動画 v に対する、作成の AI・テンプレート・指示文・引数を持たない kind の依頼を、待ちの状態で作る
// （画面での手直しの反映と YouTube に上げる依頼）。動画が完了でなければ ErrInvalidTransition を返す。
func newReadyVideoRequest(kind Kind, v *video.Video, position int64, now time.Time) (*Request, error) {
	if v.State() != video.StateReady {
		return nil, ErrInvalidTransition
	}

	return &Request{
		id:            NewID(),
		projectID:     v.ProjectID(),
		videoID:       v.ID(),
		kind:          kind,
		origin:        OriginPC,
		state:         StateWaiting,
		queuePosition: position,
		createdAt:     now,
	}, nil
}

// Upload は、YouTube に上げる依頼の送信先の場所と上げた動画の ID を返す。ほかの依頼は空。
func (r *Request) Upload() Upload { return r.upload }

// KeepUploadURL は、始めた再開できる送信の送信先の場所を持つ（設計書の手順2「送信先の場所をrequests.params_jsonに保存してから
// 本体を送る」）。revision は、その場所に送る MP4 の内容の版で、1以上でなければ ErrInvalidUploadRevision を返す。
// 空の url は、場所が失効したので次は新しく始めることを表し、revision は見ずに 0 にする。YouTube に上げる依頼でなければ
// ErrInvalidKind、作成中でなければ ErrInvalidTransition を返し、変えない。
func (r *Request) KeepUploadURL(url string, revision int64) error {
	if r.kind != KindYouTubeUpload {
		return ErrInvalidKind
	}

	if r.state != StateRunning {
		return ErrInvalidTransition
	}

	if url == "" {
		revision = 0
	} else if revision < 1 {
		return ErrInvalidUploadRevision
	}

	r.upload.URL = url
	r.upload.Revision = revision

	return nil
}

// CompleteYouTubeUpload は、上げ終えた依頼を完了にし、YouTube が返した動画の ID を持つ（設計書の手順3。
// 遷移「running → done（実行が終わる）」）。YouTube に上げる依頼でなければ ErrInvalidKind、作成中でなければ
// ErrInvalidTransition を返し、変えない。
func (r *Request) CompleteYouTubeUpload(id youtubeupload.ID, now time.Time) error {
	if r.kind != KindYouTubeUpload {
		return ErrInvalidKind
	}

	if err := r.Complete(now); err != nil {
		return err
	}

	r.upload.YouTubeVideoID = id

	return nil
}
