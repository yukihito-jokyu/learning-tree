package request

import (
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// backupFolder は、プロジェクトのフォルダの中の、依頼の前の動画のフォルダの写しを置くフォルダ（設計書の .lt-backup/<依頼のID>/）。
const backupFolder = ".lt-backup"

// ApplyFix は、画面での手直しの反映の依頼を作るのに使う値。
type ApplyFix struct {
	// Video はナレーションの文を直した動画。完了でなければならない。
	Video *video.Video
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
}

// NewApplyFix は、画面での手直しの反映の依頼を、待ちの状態で作る（設計書の「動画の中身を手直しする」の4）。
// 作成の AI・テンプレート・指示文は持たない。動画が完了でなければ ErrInvalidTransition を返す。
func NewApplyFix(in ApplyFix, now time.Time) (*Request, error) {
	if in.Video.State() != video.StateReady {
		return nil, ErrInvalidTransition
	}

	return &Request{
		id:            NewID(),
		projectID:     in.Video.ProjectID(),
		videoID:       in.Video.ID(),
		kind:          KindApplyFix,
		origin:        OriginPC,
		state:         StateWaiting,
		queuePosition: in.QueuePosition,
		createdAt:     now,
	}, nil
}

// BackupPath は、プロジェクトのフォルダ projectFolder に対する、この依頼の前の動画のフォルダの写しの絶対パスを返す
// （設計書の「異常・競合・中断」の .lt-backup/<依頼のID>/）。
func (r *Request) BackupPath(projectFolder string) string {
	return filepath.Join(projectFolder, backupFolder, r.id.String())
}

// BackupRoot は、プロジェクトのフォルダ projectFolder に対する、写しを置くフォルダの絶対パスを返す。
func BackupRoot(projectFolder string) string {
	return filepath.Join(projectFolder, backupFolder)
}

// RemakesVoice は、声を作る依頼（作成の AI の依頼と、画面での手直しの反映）かを返す。終わったときに、待ちと実行中の依頼が
// 無ければ音声のサーバーを止める（設計書の「作成の処理役が依頼を1本ずつ処理する」の10）。
func (r *Request) RemakesVoice() bool {
	return r.NeedsAgent() || r.kind == KindApplyFix
}
