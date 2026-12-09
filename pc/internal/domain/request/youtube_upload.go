package request

import (
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// maxUploadBytes は、YouTube に送れる MP4 の大きさの上限（設計書の「YouTubeに動画を上げる」の 256GB）。
const maxUploadBytes = 256 << 30

// Upload は、YouTube に上げる依頼の、送信先の場所と、そこへ送っている MP4 と、上げた動画の ID。
type Upload struct {
	// URL は、再開できる送信の送信先の場所（requests.params_json の uploadUrl）。始める前と、場所が失効した後は空。
	URL string
	// File は、送信先の場所に送っている MP4。URL が空ならゼロの値。今の MP4 がこれと違えば、場所は使い直さない
	File UploadFile
	// YouTubeVideoID は、YouTube が返した動画の ID（requests.result_json の youTubeVideoId）。上げ終えるまで空。
	YouTubeVideoID youtubeupload.ID
}

// UploadFile は、送る MP4 の見分け。内容の版と、ファイルの大きさと、最後に書いた時刻（ミリ秒）。同じ内容の版で描き直した
// MP4 も、大きさか時刻で見分ける（requests.params_json の uploadRevision・uploadSize・uploadModifiedAt）。
type UploadFile struct {
	Revision   int64
	Size       int64
	ModifiedAt time.Time
}

// Same は、f と o が同じ MP4 を指すかを返す。時刻はミリ秒までで比べる。
func (f UploadFile) Same(o UploadFile) bool {
	return f.Revision == o.Revision && f.Size == o.Size && f.ModifiedAt.UnixMilli() == o.ModifiedAt.UnixMilli()
}

// valid は、f が送る MP4 として正しいかを返す。版は1から、大きさは1バイトから 256GB まで、時刻はゼロでない。
func (f UploadFile) valid() bool {
	return f.Revision >= 1 && f.Revision <= youtubeupload.MaxContentRevision &&
		f.Size >= 1 && f.Size <= maxUploadBytes && !f.ModifiedAt.IsZero()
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
// 本体を送る」）。file は、その場所に送る MP4 で、正しくなければ（UploadFile の valid）ErrInvalidUploadFile を返す。
// 空の url は、場所を捨てて次は新しく始めることを表し、file は見ずにゼロの値にする。YouTube に上げる依頼でなければ
// ErrInvalidKind、作成中でなければ ErrInvalidTransition を返し、変えない。
func (r *Request) KeepUploadURL(url string, file UploadFile) error {
	if r.kind != KindYouTubeUpload {
		return ErrInvalidKind
	}

	if r.state != StateRunning {
		return ErrInvalidTransition
	}

	if url == "" {
		file = UploadFile{}
	} else if !file.valid() {
		return ErrInvalidUploadFile
	}

	r.upload.URL = url
	r.upload.File = UploadFile{
		Revision:   file.Revision,
		Size:       file.Size,
		ModifiedAt: time.UnixMilli(file.ModifiedAt.UnixMilli()),
	}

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
