// Package youtubeupload は、YouTube に上げた動画（表 youtube_uploads の1行）を表す。
package youtubeupload

import (
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// maxIDLength は、YouTube の動画の ID の長さの上限。今の ID は 11 文字だが、YouTube は長さを約束していないので、
// 埋め込みのページの住所に入れても困らない長さで切る。
const maxIDLength = 64

// MaxContentRevision は、上げた内容の版の上限。手直しで1ずつ上がる版がここまで届くことは無いので、読み違いとして断る。
const MaxContentRevision = 1_000_000_000

// maxTitleLength は、YouTube の題の文字数の上限（設計書の「YouTubeの設定を変える」の snippet.title の 100 文字）。
const maxTitleLength = 100

// ID は、YouTube が返した動画の ID（設計書の youtube_uploads.youtube_video_id）。
type ID string

// Privacy は、YouTube に上げた動画1本の公開の設定。値は設計書の「YouTubeに上げた動画1本の公開の設定」の状態名と同じ文字列。
type Privacy string

// 公開の設定。
const (
	// PrivacyUnlisted は限定公開。リンクを知っている人が見られる。
	PrivacyUnlisted Privacy = "unlisted"
	// PrivacyPrivate は非公開。持ち主のほかは見られない。
	PrivacyPrivate Privacy = "private"
)

// YouTubeUpload は、YouTube に上げた動画1本。動画の行が消えても残す。
type YouTubeUpload struct {
	id               ID
	videoID          video.ID
	projectID        project.ID
	contentRevision  int64
	privacy          Privacy
	current          bool
	uploadedAt       time.Time
	privacyChangedAt time.Time
	title            string
}

// Record は、保存した1行の値。Reconstruct に渡す。PrivacyChangedAt は、変えていなければゼロの値にする。
type Record struct {
	ID               ID
	VideoID          video.ID
	ProjectID        project.ID
	ContentRevision  int64
	Privacy          Privacy
	Current          bool
	UploadedAt       time.Time
	PrivacyChangedAt time.Time
	// Title は YouTube に最後に送った題（「<」と「>」を全角にしたもの）。記録していなければ空。
	Title string
}

// New は、プロジェクト projectID の動画 videoID の、内容の版 contentRevision の MP4 を上げ終えたことを、限定公開で今の行
// （current）として作る（設計書の「YouTubeに上げる・YouTubeの設定を変える」の3）。同じ動画の前の行を今の行でなくすのは、
// 記録が同じトランザクションで行う。id が ParseID の形でなければ ErrInvalidYouTubeVideoID、contentRevision が1から
// MaxContentRevision までになければ ErrInvalidContentRevision を返す。
func New(
	id ID, videoID video.ID, projectID project.ID, contentRevision int64, now time.Time,
) (*YouTubeUpload, error) {
	if _, err := ParseID(string(id)); err != nil {
		return nil, err
	}

	if contentRevision < 1 || contentRevision > MaxContentRevision {
		return nil, ErrInvalidContentRevision
	}

	return &YouTubeUpload{
		id:              id,
		videoID:         videoID,
		projectID:       projectID,
		contentRevision: contentRevision,
		privacy:         PrivacyUnlisted,
		current:         true,
		uploadedAt:      now,
	}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *YouTubeUpload {
	return &YouTubeUpload{
		id:               r.ID,
		videoID:          r.VideoID,
		projectID:        r.ProjectID,
		contentRevision:  r.ContentRevision,
		privacy:          r.Privacy,
		current:          r.Current,
		uploadedAt:       r.UploadedAt,
		privacyChangedAt: r.PrivacyChangedAt,
		title:            r.Title,
	}
}

// ParseID は、YouTube が返した動画の ID を確かめる。空か、長すぎるか、英数字・「-」・「_」でない文字を含めば
// ErrInvalidYouTubeVideoID を返す（埋め込みのページの住所と HTML に、そのまま入れられる文字だけにする）。
func ParseID(s string) (ID, error) {
	if s == "" || len(s) > maxIDLength {
		return "", ErrInvalidYouTubeVideoID
	}

	for _, c := range s {
		if !isIDChar(c) {
			return "", ErrInvalidYouTubeVideoID
		}
	}

	return ID(s), nil
}

// ParsePrivacy は、公開の設定の文字列を確かめる。限定公開（unlisted）でも非公開（private）でもなければ ErrInvalidPrivacy を返す。
func ParsePrivacy(s string) (Privacy, error) {
	p := Privacy(s)
	if p != PrivacyUnlisted && p != PrivacyPrivate {
		return "", ErrInvalidPrivacy
	}

	return p, nil
}

// ChangePrivacy は、「YouTubeの設定を変える」が公開の設定を to に変えたことを写す（遷移「unlisted → private（非公開にする）」と
// 「private → unlisted（限定公開に戻す）」）。変えた時刻を now にする。もう to なら何も変えない（同じ値を送り直した）。
// to が限定公開でも非公開でもなければ ErrInvalidPrivacy を返し、変えない。
func (u *YouTubeUpload) ChangePrivacy(to Privacy, now time.Time) error {
	if _, err := ParsePrivacy(string(to)); err != nil {
		return err
	}

	if u.privacy == to {
		return nil
	}

	u.privacy = to
	u.privacyChangedAt = now

	return nil
}

// ChangeTitle は、YouTube に送った題 title（「<」と「>」を全角にしたもの）を記録する（上げたときと、題を変える依頼が
// 変え終えたとき）。反映で、今の題と YouTube の題を比べて、題を変える依頼を作るのに使う（記録する所を含めて人が決めた（2026-12-09、
// PR #253 の質問で答えた））。空か 100 文字を超えれば ErrInvalidTitle を返し、変えない。
func (u *YouTubeUpload) ChangeTitle(title string) error {
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		return ErrInvalidTitle
	}

	u.title = title

	return nil
}

// ID は YouTube の動画の ID を返す。
func (u *YouTubeUpload) ID() ID { return u.id }

// VideoID は上げた動画の ID を返す。
func (u *YouTubeUpload) VideoID() video.ID { return u.videoID }

// ProjectID は上げた時のプロジェクトの ID を返す。
func (u *YouTubeUpload) ProjectID() project.ID { return u.projectID }

// ContentRevision は上げた内容の版を返す。
func (u *YouTubeUpload) ContentRevision() int64 { return u.contentRevision }

// Privacy は公開の設定を返す。
func (u *YouTubeUpload) Privacy() Privacy { return u.privacy }

// Current は、動画ごとの最新の行かを返す。
func (u *YouTubeUpload) Current() bool { return u.current }

// UploadedAt は上げ終えた時刻を返す。
func (u *YouTubeUpload) UploadedAt() time.Time { return u.uploadedAt }

// Title は、YouTube に最後に送った題を返す。記録していなければ空。
func (u *YouTubeUpload) Title() string { return u.title }

// PrivacyChangedAt は公開の設定を最後に変えた時刻を返す。変えていなければゼロの値。
func (u *YouTubeUpload) PrivacyChangedAt() time.Time { return u.privacyChangedAt }

// Embeddable は、PC アプリが動画 v をこの YouTube の動画の埋め込みで再生するかを返す。今の行で、限定公開で、
// 上げた内容の版が動画の今の内容の版と等しいときだけ埋め込む（設計書の「動画を再生し再生した範囲を記録する」の1）。
func (u *YouTubeUpload) Embeddable(v *video.Video) bool {
	return u.videoID == v.ID() && u.current && u.privacy == PrivacyUnlisted &&
		u.contentRevision == v.ContentRevision()
}

// Outdated は、動画 v の前の内容の版だけが YouTube に上がっているかを返す。今の行で、限定公開で、上げた内容の版が動画の
// 今の内容の版より古いとき（公開中に手直しして、次の反映を待っているとき）に true にする。スマホはこのとき反映を促す（#306）。
func (u *YouTubeUpload) Outdated(v *video.Video) bool {
	return u.videoID == v.ID() && u.current && u.privacy == PrivacyUnlisted &&
		u.contentRevision < v.ContentRevision()
}

func (id ID) String() string { return string(id) }

func isIDChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_'
}
