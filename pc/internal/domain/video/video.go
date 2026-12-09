// Package video は、元の動画と派生（表 videos の1行）を表す。
package video

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const maxTitleLength = 100

// maxDurationMs は動画の長さの上限（24 時間）。解説の動画がこれを超えることは無いので、読み違いとして断る。
const maxDurationMs = 24 * 60 * 60 * 1000

// folderPrefix は、動画のフォルダの、プロジェクトのフォルダからの相対パスの頭（設計書の videos.folder_name の videos/<id>）。
const folderPrefix = "videos/"

// keepDeleted は、削除した動画を元に戻せる期間（設計書の「削除の30日は2592000000ミリ秒」）。
const keepDeleted = 2592000000 * time.Millisecond

// CleanupCutoff は、今が now のときに30日後の掃除の対象になる、削除した時刻の上限を返す。削除した時刻がこれ以下
// （deleted_at+2592000000 が now 以下）のまとまりが掃除の対象で、これより後なら元に戻せる（設計書の「時刻と等号」）。
func CleanupCutoff(now time.Time) time.Time {
	return now.Add(-keepDeleted)
}

// State は動画の状態。値は設計書の「動画の状態」の状態名と同じ文字列。
type State string

// 動画の状態。
const (
	// StateMaking は作成中。作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す。
	StateMaking State = "making"
	// StateReady は完了。再生・切り出し・書き出し・公開ができる。
	StateReady State = "ready"
	// StateDeleted は削除済み。30日の間はマップから隠して残す。
	StateDeleted State = "deleted"
)

// Cut は、派生の切り出し元（設計書の videos の parent_video_id・cut_time_ms・term）。
// 親の動画の TimeMs ミリ秒に出てくる用語 Term から切り出したことを表す。
type Cut struct {
	ParentID ID
	TimeMs   int64
	Term     string
}

// Video は、プロジェクトの中の1本の動画。元の動画は切り出し元を持たない。
type Video struct {
	id            ID
	projectID     project.ID
	cut           *Cut
	title         string
	folderName    string
	state         State
	durationMs    int64
	needsCutCheck bool
	titleEdited   bool
	// contentRevision は内容の版（手直しで上がる）。mp4Revision は最後に MP4 を書き出したときの内容の版で、まだなら nil。
	contentRevision int64
	mp4Revision     *int64
	// voice は、最後にナレーションを作ったときの声の参照（設計書の videos.voice）。まだなら空
	voice         string
	deletedAt     time.Time
	deleteGroupID DeleteGroupID
	revision      int64
	createdAt     time.Time
	updatedAt     time.Time
}

// Record は、保存した動画の1行の値。Reconstruct に渡す。長さは作成中のときは 0 にする。
// Cut は元の動画なら nil。NeedsCutCheck は、長さが変わって切り出し点を確かめてほしい派生か。
// TitleEdited は、学習者が題を変えたか（設計書の videos.title_edited）。
// DeletedAt と DeleteGroupID は削除済みのときだけ値を持ち、ほかはゼロの値と空にする。
// ContentRevision は内容の版、MP4Revision は最後に MP4 を書き出したときの内容の版で、まだ書き出していなければ nil
// （設計書の videos.content_revision・mp4_revision）。
type Record struct {
	ID            ID
	ProjectID     project.ID
	Cut           *Cut
	Title         string
	FolderName    string
	State         State
	DurationMs    int64
	NeedsCutCheck bool
	TitleEdited   bool
	// ContentRevision と MP4Revision は、上の説明のとおり。
	ContentRevision int64
	MP4Revision     *int64
	// Voice は、最後にナレーションを作ったときの声の参照で、まだなら空（設計書の videos.voice の NULL）。
	Voice         string
	DeletedAt     time.Time
	DeleteGroupID DeleteGroupID
	Revision      int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewRoot は、作成を頼んだばかりの元の動画を作る（設計書の「元の動画の作成を頼む」）。
// 題は前後の空白を除いて1〜100文字でなければならない。状態は作成中、版は 0 にする。
func NewRoot(projectID project.ID, title string, now time.Time) (*Video, error) {
	title = strings.TrimSpace(title)
	if err := checkTitle(title); err != nil {
		return nil, err
	}

	id := NewID()

	return &Video{
		id:         id,
		projectID:  projectID,
		title:      title,
		folderName: folderPrefix + id.String(),
		state:      StateMaking,
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *Video {
	v := &Video{
		id:              r.ID,
		projectID:       r.ProjectID,
		title:           r.Title,
		folderName:      r.FolderName,
		state:           r.State,
		durationMs:      r.DurationMs,
		needsCutCheck:   r.NeedsCutCheck,
		titleEdited:     r.TitleEdited,
		contentRevision: r.ContentRevision,
		voice:           r.Voice,
		deletedAt:       r.DeletedAt,
		deleteGroupID:   r.DeleteGroupID,
		revision:        r.Revision,
		createdAt:       r.CreatedAt,
		updatedAt:       r.UpdatedAt,
	}

	if r.Cut != nil {
		c := *r.Cut
		v.cut = &c
	}

	if r.MP4Revision != nil {
		m := *r.MP4Revision
		v.mp4Revision = &m
	}

	return v
}

// MarkReady は、作り終えた動画を完了にする（設計書の「作成の処理役が依頼を1本ずつ処理する」の8）。
// 長さは 1 ミリ秒から 24 時間まで。外れれば ErrInvalidDurationMs、作成中でなければ ErrInvalidTransition を返す。
// 内容の版を1にし（設計書の遷移「running → done（実行が終わる）」の content_revision=1。data.md の「完了時に1」）、
// 版を1つ上げ、最後に変えた時刻を now にする。作成中の動画はまだ手直しされないので、内容の版はいつも1から始まる。
func (v *Video) MarkReady(durationMs int64, now time.Time) error {
	if durationMs < 1 || durationMs > maxDurationMs {
		return ErrInvalidDurationMs
	}

	if v.state != StateMaking {
		return ErrInvalidTransition
	}

	v.state = StateReady
	v.durationMs = durationMs
	v.contentRevision = 1
	v.revision++
	v.updatedAt = now

	return nil
}

// NarrateWith は、ナレーションを声 sel で作ったことを記録する（設計書の videos.voice。YouTube の説明文の VOICEVOX の表記に使う）。
// 完了にするとき（MarkReady）、声を作り直したとき（MarkVoiceRemade）、指示で手直ししたとき（MarkInstructFixed）に、同じ書き込みで保存する。版と最後に変えた時刻は、
// その操作が変える。sel は検証済みの選び方なので、誤りは起きない。
func (v *Video) NarrateWith(sel voice.Selection) {
	v.voice = sel.Ref()
}

// Voice は、最後にナレーションを作ったときの声の参照を返す。まだなら空。
func (v *Video) Voice() string { return v.voice }

// Rename は題を変える（設計書の「動画の題を変える」）。題は NewRoot と同じ規則で、外れれば ErrInvalidTitle を返す。
// 削除済みの動画は対象にせず ErrNotFound を返す。作成中と完了の動画は変えられる。
// 学習者が変えた印（title_edited）を付け、作成の AI の題で上書きしないようにする。版を1つ上げ、最後に変えた時刻を now にする。
func (v *Video) Rename(title string, now time.Time) error {
	title = strings.TrimSpace(title)
	if err := checkTitle(title); err != nil {
		return err
	}

	if v.state == StateDeleted {
		return ErrNotFound
	}

	v.title = title
	v.titleEdited = true
	v.revision++
	v.updatedAt = now

	return nil
}

// Delete は、削除の印を付けてマップから隠す（遷移「ready → deleted（削除する）」）。group は一緒に消す動画に同じ値を付ける
// 削除のまとまりの ID で、削除した時刻と一緒に残し、元に戻すときにまとまりを選ぶのに使う。
// 削除済みの動画は対象にせず ErrNotFound を、完了でなければ ErrInvalidTransition を返す（作成中の動画は依頼の取り消しで消す）。
// 版を1つ上げ、最後に変えた時刻を now にする。
func (v *Video) Delete(group DeleteGroupID, now time.Time) error {
	if v.state == StateDeleted {
		return ErrNotFound
	}

	if v.state != StateReady {
		return ErrInvalidTransition
	}

	v.state = StateDeleted
	v.deletedAt = now
	v.deleteGroupID = group
	v.revision++
	v.updatedAt = now

	return nil
}

// Restore は、削除の印を外して完了に戻す（遷移「deleted → ready（元に戻す）」）。関係と位置（切り出し元と時刻）はそのまま残る。
// 削除済みでなければ ErrInvalidTransition を、今が元に戻せる期限（RestoreDeadline）と等しいかその後なら ErrExpired を返す。
// 版を1つ上げ、最後に変えた時刻を now にする。最上位の動画の親が削除されていないかは、親を読む使う側が確かめる。
func (v *Video) Restore(now time.Time) error {
	if v.state != StateDeleted {
		return ErrInvalidTransition
	}

	if !now.Before(v.RestoreDeadline()) {
		return ErrExpired
	}

	v.state = StateReady
	v.deletedAt = time.Time{}
	v.deleteGroupID = ""
	v.revision++
	v.updatedAt = now

	return nil
}

// MarkMP4Exported は、MP4 を書き出し終えたので、最後に MP4 を書き出したときの内容の版を今の内容の版にする
// （設計書の「MP4とPowerPointに書き出す」の3）。完了でなければ ErrInvalidTransition を返し、変えない。
// 書き出しは学習者が直す操作ではないので、版（revision）と最後に変えた時刻は変えない（題を変える画面の版を古くしない）。
func (v *Video) MarkMP4Exported() error {
	if v.state != StateReady {
		return ErrInvalidTransition
	}

	r := v.contentRevision
	v.mp4Revision = &r

	return nil
}

// RestoreDeadline は、元に戻せる期限（削除した時刻の30日後）を返す。今がこれより前なら元に戻せる（設計書の「時刻と等号」）。
// 削除済みでなければ意味を持たない。
func (v *Video) RestoreDeadline() time.Time { return v.deletedAt.Add(keepDeleted) }

// ID は識別子を返す。
func (v *Video) ID() ID { return v.id }

// ProjectID は所属するプロジェクトの ID を返す。
func (v *Video) ProjectID() project.ID { return v.projectID }

// Cut は、派生の切り出し元を返す。元の動画なら false を返す。
func (v *Video) Cut() (Cut, bool) {
	if v.cut == nil {
		return Cut{}, false
	}

	return *v.cut, true
}

// NeedsCutCheck は、切り出し点を確かめてほしい派生か（設計書の videos.needs_cut_check）を返す。
func (v *Video) NeedsCutCheck() bool { return v.needsCutCheck }

// Title は題を返す。
func (v *Video) Title() string { return v.title }

// TitleEdited は、学習者が題を変えたか（設計書の videos.title_edited）を返す。true なら作成の AI の題で上書きしない。
func (v *Video) TitleEdited() bool { return v.titleEdited }

// DeletedAt は削除した時刻を返す。削除済みでなければゼロの値。
func (v *Video) DeletedAt() time.Time { return v.deletedAt }

// DeleteGroupID は削除のまとまりの ID を返す。削除済みでなければ空。
func (v *Video) DeleteGroupID() DeleteGroupID { return v.deleteGroupID }

// FolderName は、プロジェクトのフォルダからの相対パス（videos/<id>）を返す。
func (v *Video) FolderName() string { return v.folderName }

// State は状態を返す。
func (v *Video) State() State { return v.state }

// DurationMs は長さ（ミリ秒）を返す。作成中は 0。
func (v *Video) DurationMs() int64 { return v.durationMs }

// Revision は同時に直したときの検査に使う版を返す。作ったときは 0。
func (v *Video) Revision() int64 { return v.revision }

// CreatedAt は作った時刻を返す。
func (v *Video) CreatedAt() time.Time { return v.createdAt }

// UpdatedAt は最後に変えた時刻を返す。
func (v *Video) UpdatedAt() time.Time { return v.updatedAt }

// ContentRevision は内容の版を返す。
func (v *Video) ContentRevision() int64 { return v.contentRevision }

// MP4Revision は、最後に MP4 を書き出したときの内容の版を返す。まだ書き出していなければ false を返す。
func (v *Video) MP4Revision() (int64, bool) {
	if v.mp4Revision == nil {
		return 0, false
	}

	return *v.mp4Revision, true
}

// Playable は、再生できるかを返す。再生できるのは完了（ready）の動画だけ（設計書の「動画の状態」）。
// 作成中はフォルダが作りかけで、削除済みはマップから隠すため。
func (v *Video) Playable() bool { return v.state == StateReady }

// ValidateTitle は、題が NewRoot・Rename と同じ規則に合うかを確かめる。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、文字数がテンプレートの有無より先）。
func ValidateTitle(title string) error {
	return checkTitle(strings.TrimSpace(title))
}

func checkTitle(title string) error {
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		return ErrInvalidTitle
	}

	return nil
}
