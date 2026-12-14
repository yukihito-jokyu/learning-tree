// Package usecase は、画面とスマホから呼ぶ処理の手順を書く。外とのやりとりは port.go の interface を通す。
package usecase

import (
	"context"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pairingcode"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/queuecontrol"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relayconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// AppSettingRepository はアプリの設定の記録。
type AppSettingRepository interface {
	List(ctx context.Context) ([]*appsetting.AppSetting, error)
	Save(ctx context.Context, s *appsetting.AppSetting) error
}

// MachineClient は、この PC の性能を OS の命令で読む（設計書の「PCの性能を調べてエンジンを勧める」の1）。
type MachineClient interface {
	// Spec は、OS・中央処理装置・メモリ・NVIDIA の GPU とそのメモリを読む。読めなかったときはエラーを返す。
	// 答えを待つ上限（5秒）は adapter が守る。
	Spec(ctx context.Context) (*MachineSpec, error)
}

// MachineSpec は、読んだ PC の性能。OS と Arch は Go の GOOS と GOARCH の値。読めなかった項目と、無い GPU は空か 0 にする。
type MachineSpec struct {
	OS          string
	Arch        string
	CPU         string
	MemoryBytes int64
	GPU         string
	VRAMBytes   int64
}

// FolderClient は OS のフォルダを調べ、作り、消す。
type FolderClient interface {
	// CheckWritable は、path が既存のフォルダで書き込めるかを調べ、そうでなければエラーを返す。
	CheckWritable(ctx context.Context, path string) error
	// Create は、path のフォルダを新しく作る。親のフォルダが無いときと、path がもうあるときはエラーを返す。
	Create(ctx context.Context, path string) error
	// Remove は、Create で作った空のフォルダを消す。中身があるときは消さずに、fs.ErrExist を包んだエラーを返す。
	Remove(ctx context.Context, path string) error
	// RemoveAll は、path のフォルダを中身ごと消す。path が無いときは何もせず、エラーも返さない。
	RemoveAll(ctx context.Context, path string) error
	// ResolveInside は、folder の中の相対パス rel を、シンボリックリンクを解いた実体の絶対パスにして返す。まだ無いパスは、
	// 今ある一番深い親を解いて残りをつなぐ。rel が絶対パスか .. を含むか、実体が folder の外なら ErrOutsideFolder を返す。
	ResolveInside(ctx context.Context, folder, rel string) (string, error)
}

// FolderDeletionRepository は、記録を消した後にまだ消していないフォルダの記録。
type FolderDeletionRepository interface {
	Create(ctx context.Context, d *folderdeletion.FolderDeletion) error
	// List は、すべての行を記録した順に返す。パスは検証せずに戻すので、消す前に CheckRemovable で確かめる。
	List(ctx context.Context) ([]*folderdeletion.FolderDeletion, error)
	// Update は、消そうとした回数を書き換える。行が無ければ folderdeletion.ErrNotFound を返す。
	Update(ctx context.Context, d *folderdeletion.FolderDeletion) error
	// Delete は、path の行を消す。行が無ければ folderdeletion.ErrNotFound を返す。
	Delete(ctx context.Context, path string) error
}

// TxManager は書き込みを1つのトランザクションにまとめる。
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// ProjectRepository はプロジェクトの記録。
type ProjectRepository interface {
	Create(ctx context.Context, p *project.Project) error
	// FindByID は ID でプロジェクトを取る。なければ project.ErrNotFound を返す。
	FindByID(ctx context.Context, id project.ID) (*project.Project, error)
	// Update は、保存した版が p.Revision() - 1 のときだけ名前・説明・既定のテンプレート・版・最後に変えた時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	Update(ctx context.Context, p *project.Project) error
	// List は、削除中でないすべてのプロジェクトを最近開いた順に返す。
	List(ctx context.Context) ([]*project.Project, error)
	// UpdateOpenedAt は、ID のプロジェクトの最後に開いた時刻だけを書き換える（版と最後に変えた時刻は変えない）。
	// 行が無いか削除中なら project.ErrNotFound を返す。
	UpdateOpenedAt(ctx context.Context, id project.ID, openedAt time.Time) error
	// Delete は、ID のプロジェクトの行を消す。行が無ければ project.ErrNotFound を返す。
	Delete(ctx context.Context, id project.ID) error
	// UpdateDeletingAt は、p の削除中にした時刻だけを書き換える。行が無ければ project.ErrNotFound を返す。
	UpdateDeletingAt(ctx context.Context, p *project.Project) error
	// ListNamesByDefaultTemplate は、ID のテンプレートを既定にしているプロジェクトの名前を、名前の順に返す。
	// どれの既定でもなければ空を返す。
	ListNamesByDefaultTemplate(ctx context.Context, id template.ID) ([]string, error)
}

// TemplateRepository はテンプレートの記録。
type TemplateRepository interface {
	Create(ctx context.Context, t *template.Template) error
	// FindByID は ID でテンプレートを取る。なければ template.ErrNotFound を返す。
	FindByID(ctx context.Context, id template.ID) (*template.Template, error)
	// Update は、保存した版が t.Revision() - 1 のときだけ中身・状態・版・最後に保存した時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	Update(ctx context.Context, t *template.Template) error
	// List は、すべてのテンプレートを最後に保存した順（新しいものから）に返す。
	List(ctx context.Context) ([]*template.Template, error)
	// Delete は、ID のテンプレートの行を消す。行が無ければ template.ErrNotFound を返す。
	Delete(ctx context.Context, id template.ID) error
	// ListUsages は、すべてのテンプレートの、どれかのプロジェクトの既定か・使った回数を、id の順に返す。
	// 使った回数は、テンプレートを使った作成の依頼のうち、取り消し中（canceling）でも取り消し済み（canceled）でもないものの数。
	ListUsages(ctx context.Context) ([]TemplateUsage, error)
}

// TemplateUsage は、1つのテンプレートが既定にされているか・使われたか（ui.md のテンプレートの一覧の「既定・使った回数」）。
type TemplateUsage struct {
	TemplateID template.ID
	// IsDefault は、どれかのプロジェクトの既定（元の動画用か派生用）になっているか
	IsDefault bool
	// UseCount は、このテンプレートを使った作成の依頼のうち、取り消し中でも取り消し済みでもないものの数
	UseCount int64
}

// VideoRepository は動画の記録。
type VideoRepository interface {
	// ListFailedIDs は、プロジェクトの、作成の依頼（元の動画と派生）が失敗している動画の ID を返す。
	ListFailedIDs(ctx context.Context, projectID project.ID) ([]video.ID, error)
	Create(ctx context.Context, v *video.Video) error
	// FindByID は ID で動画を取る。なければ video.ErrNotFound を返す。
	FindByID(ctx context.Context, id video.ID) (*video.Video, error)
	// MarkReady は、保存した版が v.Revision() - 1 のときだけ、状態・長さ・題・内容の版・版・最後に変えた時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	MarkReady(ctx context.Context, v *video.Video) error
	// Rename は、保存した版が v.Revision() - 1 のときだけ、題・題を変えた印・版・最後に変えた時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	Rename(ctx context.Context, v *video.Video) error
	// ListByProject は、プロジェクトの削除していない動画を、作った順に返す。
	ListByProject(ctx context.Context, projectID project.ID) ([]*video.Video, error)
	// LatestRootTitle は、プロジェクトで最後に作った、削除していない元の動画の題を返す。無ければ空を返す。
	LatestRootTitle(ctx context.Context, projectID project.ID) (string, error)
	// CountByProject は、プロジェクトの削除していない元の動画と派生の本数を、この順に返す。
	CountByProject(ctx context.Context, projectID project.ID) (int64, int64, error)
	// DeleteMaking は、作成中（making）の動画の行を消す。作成中の行が無ければ video.ErrNotFound を返す。
	DeleteMaking(ctx context.Context, id video.ID) error
	// UpdateMP4Revision は、完了の動画の、最後に MP4 を書き出したときの内容の版だけを書き換える（版は上げない）。
	// 完了の行が無ければ video.ErrNotFound を返す。
	UpdateMP4Revision(ctx context.Context, v *video.Video) error
}

// VideoDeletionRepository は、動画を削除する・元に戻すときに使う動画の記録（設計書の「動画を削除する」「削除した動画を元に戻す」）。
type VideoDeletionRepository interface {
	// ListDescendants は、id の動画から切り出した派生と、その先の派生のうち、削除していないものを作った順に返す。
	ListDescendants(ctx context.Context, id video.ID) ([]*video.Video, error)
	// Delete は、保存した版が v.Revision() - 1 のときだけ、状態・削除した時刻・削除のまとまり・版・最後に変えた時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	Delete(ctx context.Context, v *video.Video) error
	// ListDeleted は、プロジェクトの削除済みの動画を、削除した時刻の新しい順（同じなら作った順）に返す。
	ListDeleted(ctx context.Context, projectID project.ID) ([]*video.Video, error)
	// ListGroup は、削除のまとまりの動画を作った順に返す。無ければ空を返す。
	ListGroup(ctx context.Context, group video.DeleteGroupID) ([]*video.Video, error)
	// Restore は、保存した版が v.Revision() - 1 のときだけ、状態・版・最後に変えた時刻を書き換え、削除した時刻と削除のまとまりを空にする。
	// 版が違えば ErrRevisionConflict を返す。
	Restore(ctx context.Context, v *video.Video) error
}

// VideoCleanupRepository は、30日後の掃除で使う動画の記録（設計書の「題を変える・削除する・元に戻す・30日後に消す」の5）。
type VideoCleanupRepository interface {
	// ListExpiredGroups は、削除した時刻が cutoff 以下の削除のまとまりを、削除した順（同じ時刻ならまとまりの ID の順）に返す。
	ListExpiredGroups(ctx context.Context, cutoff time.Time) ([]video.DeleteGroupID, error)
	// ListGroupWithDescendants は、まとまりの動画と、それらから切り出した派生とその先の派生（状態を問わない）を作った順に返す。
	// まとまりの行を消すと、子孫の行も表の ON DELETE CASCADE で消えるので、そのフォルダも先に消すのに使う。
	ListGroupWithDescendants(ctx context.Context, group video.DeleteGroupID) ([]*video.Video, error)
	// DeleteGroup は、まとまりの、削除済みで削除した時刻が cutoff 以下の行を消す。消す行が無ければ video.ErrNotFound を返す。
	DeleteGroup(ctx context.Context, group video.DeleteGroupID, cutoff time.Time) error
}

// VideoReparentRepository は、派生の切り出し元を付け替えるときに使う動画の記録（設計書の「切り出し元を付け替える」）。
type VideoReparentRepository interface {
	// Reparent は、保存した版が v.Revision() - 1 のときだけ、切り出し元・切り出し点・切り出し点を確かめてほしい印・版・
	// 最後に変えた時刻を書き換える。版が違えば ErrRevisionConflict を返す。
	Reparent(ctx context.Context, v *video.Video) error
}

// VideoFixRepository は、動画の中身を手直ししたときに使う動画の記録（設計書の「動画の中身を手直しする」）。
type VideoFixRepository interface {
	// UpdateContent は、保存した版が v.Revision() - 1 のときだけ、内容の版・長さ・版・最後に変えた時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	UpdateContent(ctx context.Context, v *video.Video) error
	// MarkCutCheckNeeded は、parentID の動画の子の派生（削除した動画を含む）に、切り出し点を確かめてほしい印を付け、
	// 印を付けた行の版を上げて最後に変えた時刻を now にする。もう印のある行と、子の無いときは何もしない。
	MarkCutCheckNeeded(ctx context.Context, parentID video.ID, now time.Time) error
}

// FixJournal は、画面での手直しの保存の記録のファイルに書く、置き換えた後の内容の版と、ナレーションを直したか
// （直したなら、起動の回復で版を上げるときに声の作り直しの依頼も作る）。
type FixJournal struct {
	ContentRevision int64
	RemakesVoice    bool
}

// VideoFileClient は、動画のフォルダの中のファイルを読み書きする（設計書の「動画の中身を手直しする」と、
// 回復「画面での手直しの保存で、ファイルを書いている途中に止まった」）。名前は動画のフォルダからの相対パス。
type VideoFileClient interface {
	// ReadFile は、folder の中のファイル name を読む。
	ReadFile(ctx context.Context, folder, name string) ([]byte, error)
	// StatFile は、ファイル path の大きさと最後に書いた時刻を返す。無ければ ErrFileMissing を包んで返す。
	StatFile(ctx context.Context, path string) (FileStat, error)
	// WriteFix は、files の全てを一時ファイルに書き終えてから、置き換える組と j を記録のファイル（folder/.fix-journal）に
	// 書き、一時ファイルで元のファイルを置き換える。記録のファイルは残す（FinishFix で消す）。
	WriteFix(ctx context.Context, folder string, files map[string][]byte, j FixJournal) error
	// FinishFix は、folder の記録のファイルを消す。無ければ何もしない。
	FinishFix(ctx context.Context, folder string) error
	// RecoverFix は、起動の回復で、folder に記録のファイルがあれば残っている一時ファイルの置き換えを終え、記録の中身と
	// true を返す（記録のファイルは消さない）。無ければ残っている一時ファイルを消し、false を返す。
	RecoverFix(ctx context.Context, folder string) (FixJournal, bool, error)
	// Backup は、folder を中身ごと backup に写す。backup がもうあれば先に消す。
	Backup(ctx context.Context, folder, backup string) error
	// RestoreBackup は、backup があれば folder を消して backup を folder に置き換え（写しは無くなる）、true を返す。
	// backup が無ければ何もせず false を返す。
	RestoreBackup(ctx context.Context, backup, folder string) (bool, error)
	// ListBackups は、root の中のフォルダの名前を返す。root が無ければ空を返す。
	ListBackups(ctx context.Context, root string) ([]string, error)
}

// WatchedRangeRepository は、PC アプリで再生した範囲の記録。
type WatchedRangeRepository interface {
	// ListByVideo は、動画の再生した範囲を始まりの順に返す。
	ListByVideo(ctx context.Context, videoID video.ID) ([]*watchedrange.WatchedRange, error)
	// ListByProject は、プロジェクトの削除していない動画の再生した範囲を、動画ごとに始まりの順に返す。
	ListByProject(ctx context.Context, projectID project.ID) ([]*watchedrange.WatchedRange, error)
	// Replace は、同じ動画の r に含まれる範囲の行を消してから、r の行を足す。重なりをまとめた範囲（WatchedRange.Merge）を渡す。
	Replace(ctx context.Context, r *watchedrange.WatchedRange) error
}

// CollapsedBranchRepository は、マップで折りたたんでいる枝の記録。
type CollapsedBranchRepository interface {
	// ListByProject は、プロジェクトの削除していない動画へ出る、閉じている枝を返す。
	ListByProject(ctx context.Context, projectID project.ID) ([]*collapsedbranch.CollapsedBranch, error)
	// Add は枝の行を足す。もう閉じていれば何も変えない。
	Add(ctx context.Context, b *collapsedbranch.CollapsedBranch) error
	// Remove は枝の行を消す。行が無ければ collapsedbranch.ErrNotFound を返す。
	Remove(ctx context.Context, b *collapsedbranch.CollapsedBranch) error
}

// RequestRepository は作成の依頼の記録。
type RequestRepository interface {
	Create(ctx context.Context, r *request.Request) error
	// MaxQueuePosition は、すべての依頼の待ちの並びの最大を返す。依頼が無ければ 0 を返す。
	MaxQueuePosition(ctx context.Context) (int64, error)
	// ListStatesByProject は、プロジェクトの依頼の状態を、重ねずに名前の順で返す。
	ListStatesByProject(ctx context.Context, projectID project.ID) ([]request.State, error)
	// ListQueue は、取り消し済みを除くすべての依頼を、待ちの並びの順で返す。
	ListQueue(ctx context.Context) ([]QueuedRequest, error)
	// FindByID は ID で依頼を取る。なければ request.ErrNotFound を返す。
	FindByID(ctx context.Context, id request.ID) (*request.Request, error)
	// FindAdjacentWaiting は、待ちの並びが position の待ちの依頼の、direction の向きのすぐ隣の待ちの依頼を取る。
	// 待ちでない依頼は飛ばす。隣に待ちの依頼が無ければ request.ErrNotFound を返す。
	FindAdjacentWaiting(ctx context.Context, position int64, direction request.Direction) (*request.Request, error)
	// UpdatePosition は、待ちのままで保存した版が r.Revision() - 1 のときだけ、待ちの並びと版を書き換える。
	// 待ちでないか版が違えば ErrRevisionConflict を返す。
	UpdatePosition(ctx context.Context, r *request.Request) error
	// UpdateInstruction は、待ちのままで保存した版が r.Revision() - 1 のときだけ、指示文と版を書き換える。
	// 待ちでないか版が違えば ErrRevisionConflict を返す。
	UpdateInstruction(ctx context.Context, r *request.Request) error
	// UpdateAgent は、待ちのままで保存した版が r.Revision() - 1 のときだけ、作成の AI・モデル・版を書き換える。
	// 待ちでないか版が違えば ErrRevisionConflict を返す。
	UpdateAgent(ctx context.Context, r *request.Request) error
	// UpdateState は、保存した版が r.Revision() - 1 のときだけ、状態・失敗の要約・始めた時刻・終えた時刻・待ちの並び・版を書き換える。
	// 待ちの並びを変えるのは、もう一度試す（待ちの最後に戻す）ときだけ。版が違えば ErrRevisionConflict を返す。
	UpdateState(ctx context.Context, r *request.Request) error
}

// RequestSourceReader は、スマホが頼んだ依頼を、スマホと client_request_id の組で探す（設計書の「作成キューに入れる依頼を作る」の
// 再送・重複）。
type RequestSourceReader interface {
	// FindBySource は、source のスマホが同じ client_request_id で頼んだ依頼を取る。なければ request.ErrNotFound を返す。
	FindBySource(ctx context.Context, source request.Source) (*request.Request, error)
}

// OpenRequestReader は、動画の進行中か失敗の依頼を読む。指示での手直しを頼むときに、対象の動画の進行中の依頼を確かめるのに使う。
type OpenRequestReader interface {
	// ListOpenByVideos は、videoIDs の動画の依頼のうち、待ち・作成中・取り消し中・失敗のものを、待ちの並びの順で返す。
	ListOpenByVideos(ctx context.Context, videoIDs []video.ID) ([]*request.Request, error)
}

// RequestDeletionRepository は、動画を削除するときに使う依頼の記録。動画と子孫の依頼を読み、作成に失敗した子孫の依頼を取り消し済みにする。
// 画面での手直しでも、進行中の依頼と、残った写しの依頼を読むのに使う。
type RequestDeletionRepository interface {
	// FindByID は ID で依頼を取る。なければ request.ErrNotFound を返す。
	FindByID(ctx context.Context, id request.ID) (*request.Request, error)
	// ListOpenByVideos は、videoIDs の動画の依頼のうち、待ち・作成中・取り消し中・失敗のものを、待ちの並びの順で返す。
	ListOpenByVideos(ctx context.Context, videoIDs []video.ID) ([]*request.Request, error)
	// UpdateState は、保存した版が r.Revision() - 1 のときだけ、状態・失敗の要約・始めた時刻・終えた時刻・待ちの並び・版を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	UpdateState(ctx context.Context, r *request.Request) error
}

// RequestEnqueueRepository は、待ちの最後に依頼を入れるときに使う依頼の記録。書き出しを頼む動画の usecase と、YouTube の
// 設定を変える依頼を入れる30日後の掃除と処理役が使う。
type RequestEnqueueRepository interface {
	// MaxQueuePosition は、すべての依頼の待ちの並びの最大を返す。依頼が無ければ 0 を返す。
	MaxQueuePosition(ctx context.Context) (int64, error)
	Create(ctx context.Context, r *request.Request) error
}

// RunRequestCreator は、依頼を、ほかの依頼と同じ公開の処理の run の依頼として足す（YouTube で消えた動画を上げ直す依頼）。
type RunRequestCreator interface {
	// MaxQueuePosition は、すべての依頼の待ちの並びの最大を返す。依頼が無ければ 0 を返す。
	MaxQueuePosition(ctx context.Context) (int64, error)
	// CreateInRunOf は、依頼 of と同じ run の依頼として r を足す。of が run に入っていなければ run に入れない。
	CreateInRunOf(ctx context.Context, r *request.Request, of request.ID) error
}

// QueuedRequest は、作成キューに出す依頼と、その依頼で作る動画の題。動画が無いときは題を空にする。
type QueuedRequest struct {
	Request *request.Request
	Title   string
}

// AgentClient は、作成の AI（Claude Code・Codex）の接続の部品を起動してつなぐ。
type AgentClient interface {
	// Connect は、agent の接続の部品を起動し、初めのやり取りとログインの確かめをする。
	// つながったら、部品のプロセスが終わると、つながらなくなった理由を1つ送るチャネルを返す（ふつうは ReasonExited、
	// セッションでログインが要ると分かったときは ReasonLoginRequired）。ctx を止めると部品を止める。
	// つなげなかったときは、理由を持つ *agentconnection.ConnectError を返す。
	Connect(ctx context.Context, agent agentconnection.Agent) (<-chan agentconnection.Reason, error)
	// Models は、つながった agent の接続で使い捨てのセッションを開き、答えの configOptions のモデルの項目の選択肢を読む
	// （設計書の判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。指示文は送らない。
	// つながっていない、セッションを開けない、15秒で答えない、モデルの項目が無いときはエラーを返す。
	Models(ctx context.Context, agent agentconnection.Agent) ([]agentconnection.Model, error)
}

// AgentStateReader は、作成の AI と今つながっているかを読む。スマホからの作成の依頼を、判定に使う AI とつながっていなければ
// 断るのに使う（設計書の「スマホの操作を取り次ぐ」の AGENT_OFFLINE）。
type AgentStateReader interface {
	// Connected は agent と今つながっている（connected）かを返す。
	Connected(agent agentconnection.Agent) bool
}

// AgentModelReader は、作成の AI ごとの今のモデルの一覧（つないだときに読んだもの）を読む。頼むときと既定のモデルを保存するときに、
// 選んだ値が一覧にあるかを確かめるのに使う。
type AgentModelReader interface {
	// Models は agent の今のモデルの一覧を返す。つながっていないときと、一覧を読めなかったときは空。
	Models(agent agentconnection.Agent) []agentconnection.Model
}

// Notifier は中核の変化を画面へ知らせる（設計書の「中核から画面への知らせ」）。中身は対象の ID だけにし、画面は受けたら取り直す。
// 記録を変える操作では、確定した後に呼ぶ。知らせは送りっぱなしで、失敗しても操作の答えは変えない。
type Notifier interface {
	// QueueChanged は作成キューが変わったことを知らせる。requestID は変わった依頼の ID で、依頼ごとでない変化（キューの運転の状態）は空にする。
	QueueChanged(ctx context.Context, requestID string)
	// MapChanged はプロジェクトのマップが変わったことを知らせる。
	MapChanged(ctx context.Context, projectID string)
	// ConnectionChanged は、作成の AI とのつながりが変わったことを知らせる。agent は claude_code か codex、state は変わった後の状態。
	ConnectionChanged(ctx context.Context, agent, state string)
	// Notice は、学習者に伝える1文を知らせる（足りない道具と入れ方など）。cause は知らせのもとになった誤りで、無ければ nil。
	// 学習者には message だけを見せ、cause はログにだけ残す。
	Notice(ctx context.Context, message string, cause error)
}

// QueueProgress は、作成の処理役がメモリにだけ持つ様子。作成中の依頼が無ければ RequestID は空。
// Limits は、いま利用の上限に当たっている作成の AI と、上限が戻る時刻。
type QueueProgress struct {
	RequestID request.ID
	Stage     request.Stage
	LastLine  string
	Limits    map[agentconnection.Agent]time.Time
}

// QueueProgressReader は、作成の処理役の様子を読む。依頼の一覧（設計書の op=queue）の stage と、PC の画面の作成の AI の最後の1行・
// 上限の戻る時刻に使う。
type QueueProgressReader interface {
	Progress() QueueProgress
}

// QueueWaker は、作成の処理役を起こす（依頼の追加・作成の AI とのつながりの変化のとき）。処理役を直接持たずにこれで呼ぶ。
type QueueWaker interface {
	Wake()
}

// QueueCanceler は、作成の処理役に、取り消し中にした依頼の実行を止めるよう伝える（設計書の「依頼を取り消す」の「処理役へ停止を伝える」）。
type QueueCanceler interface {
	// Cancel は、id の依頼を実行していれば止め始めて、すぐ戻る。実行していなければ何もしない。2回呼んでも1回と同じ。
	Cancel(id request.ID)
}

// RequestQueueRepository は、作成の処理役が依頼を取り出し、終えるのに使う依頼の記録。
type RequestQueueRepository interface {
	// FindByID は ID で依頼を取る。なければ request.ErrNotFound を返す。
	FindByID(ctx context.Context, id request.ID) (*request.Request, error)
	// ListByState は、state の依頼を待ちの並びの順で返す。
	ListByState(ctx context.Context, state request.State) ([]*request.Request, error)
	// CountActive は、待ち・作成中・取り消し中の依頼の数を返す。
	CountActive(ctx context.Context) (int64, error)
	// UpdateState は、保存した版が r.Revision() - 1 のときだけ、状態・失敗の要約・始めた時刻・終えた時刻・待ちの並び・版を書き換える。
	// 待ちの並びを変えるのは、もう一度試す（待ちの最後に戻す）ときだけ。版が違えば ErrRevisionConflict を返す。
	UpdateState(ctx context.Context, r *request.Request) error
}

// RequestParamsRepository は、作成の処理役が作成中の依頼の種類ごとの引数（params_json）を書く記録。
type RequestParamsRepository interface {
	// UpdateParams は、作成中の依頼の種類ごとの引数を書き換える。YouTube に上げる依頼の送信先の場所を、本体を送る前に残すのに使う
	// （公開の設計の「YouTubeに上げる・YouTubeの設定を変える」の2）。版は変えない（作成中の依頼の引数は処理役だけが書くため）。
	// 依頼が無ければ request.ErrNotFound を返す。
	UpdateParams(ctx context.Context, r *request.Request) error
}

// QueueControlRepository は、作成キューの運転の状態と実行枠の記録。
type QueueControlRepository interface {
	// Find は1行を取る。
	Find(ctx context.Context) (*queuecontrol.QueueControl, error)
	// Claim は、記録の実行枠が空で動いているときだけ、q の実行枠と運転の状態を書く。
	// 書けなかった（同時に別の取り出しが勝った）ときは queuecontrol.ErrSlotTaken を返す。
	Claim(ctx context.Context, q *queuecontrol.QueueControl) error
	// Release は、記録の実行枠が released の依頼のときだけ、q の実行枠と運転の状態を書く。
	// 実行枠が別の依頼なら queuecontrol.ErrSlotEmpty を返す。
	Release(ctx context.Context, q *queuecontrol.QueueControl, released request.ID) error
	// UpdateRunState は、記録の運転の状態が from で実行枠が q と同じときだけ、q の運転の状態を書く（止める・再開する）。
	// 記録が変わっていれば queuecontrol.ErrRunStateChanged を返す。
	UpdateRunState(ctx context.Context, q *queuecontrol.QueueControl, from queuecontrol.RunState) error
}

// RequestLogRepository は依頼ごとのログの記録。追記だけを行う。
type RequestLogRepository interface {
	// Append は、依頼の次の順番でログの1行を足す。
	Append(ctx context.Context, l *requestlog.RequestLog) error
	// ListByRequest は、依頼のログを順番に返す。
	ListByRequest(ctx context.Context, id request.ID) ([]*requestlog.RequestLog, error)
}

// AgentPrompt は、作成の AI のセッションで送る指示文（設計書の「作成のAIのセッションで指示文を送る」の要求）。
type AgentPrompt struct {
	Agent agentconnection.Agent
	// Cwd は作業の場所の絶対パス。
	Cwd string
	// OutputFolder は出力先のフォルダの絶対パス。許可の要求では、この中の読み取り・検索・書き込みだけを許す
	// （設計書の「作成のAIの許可の要求に答える」）。
	OutputFolder string
	// Text は指示文の写しと、出力先のフォルダを書いた決まった文をつなげたもの。
	Text string
	// Model は依頼の作成の AI のモデル。空でなければ、指示文の前にセッションのモデルをこの値に変える。空は「指定しない」で、変えない。
	Model string
	// Shutdown は PC アプリの終了で閉じる。依頼の取り消しで止めた後の10秒の待ちの間に閉じたら、取り消しを始めた時から
	// 終了の手順8の5秒で打ち切る。nil なら見ない。
	Shutdown <-chan struct{}
	// RequestID と ToolKey は、アプリの道具のサーバーに渡す依頼の ID と一度だけの鍵（設計書の「作成のAIにアプリの道具を提供する」）。
	RequestID string
	ToolKey   string
}

// AgentUpdateKind は、セッションの進み具合の知らせの種類。
type AgentUpdateKind string

// セッションの進み具合の知らせの種類。
const (
	// AgentUpdateMessage は、作成の AI の文の1行。
	AgentUpdateMessage AgentUpdateKind = "message"
	// AgentUpdateTool は、作成の AI が道具を呼んだ。Text は道具の名前か題。
	AgentUpdateTool AgentUpdateKind = "tool"
	// AgentUpdatePermission は、許可の要求に答えた。Text は求められた操作と答え。
	AgentUpdatePermission AgentUpdateKind = "permission"
)

// AgentUpdate は、セッションの進み具合の知らせ1つ。
type AgentUpdate struct {
	Kind AgentUpdateKind
	Text string
}

// AgentResult は、session/prompt の答え。Rejected は、許可の要求を断ったときの、求められた操作と断った理由で、断っていなければ空。
type AgentResult struct {
	StopReason string
	Rejected   string
}

// AgentSessionClient は、作成の AI とつながった接続の上で、依頼ごとのセッションを開いて指示文を送る。
type AgentSessionClient interface {
	// Connected は、agent の接続がつながっていて、セッションを開けるかを返す。
	Connected(agent agentconnection.Agent) bool
	// Prompt は、新しいセッションを開いてモードを決め、in.Model があればモデルを変え、指示文を送り、答えが返るまで待つ。
	// 進み具合は onUpdate で渡す。モデルを変えられなければ、指示文を送らずに FailureModelUnavailable の *agentconnection.SessionError を返す。
	// ctx を止めると session/cancel を送り、待ってから部品を止める。待つのは、ctx を止めた理由（context.Cause）が
	// ErrRequestCanceled なら依頼の取り消しの10秒、ほかは PC アプリの終了の手順8の5秒（設計書の「作成のAIに取り消しを送る」）。
	// 10秒の待ちの間に in.Shutdown が閉じたら、取り消しを始めた時から5秒で打ち切る。
	// 答えを返せなかったときは *agentconnection.SessionError を返す。
	Prompt(ctx context.Context, in AgentPrompt, onUpdate func(AgentUpdate)) (*AgentResult, error)
}

// VideoInspection は、作り終えた動画のフォルダを motion-deck で確かめた結果。
// Title はデッキの script.json の title で、無いか読めなければ空（派生の題に使う。設計書の「作成のAIのセッションで指示文を送る」の title）。
type VideoInspection struct {
	DurationMs int64
	Title      string
}

// DeckCueReader は、完了した動画のデッキの字幕を読む（設計書の「用語と時刻から派生の作成を頼む」の2の {字幕}・{前後の字幕}）。
type DeckCueReader interface {
	// Cues は、deck（デッキのフォルダの絶対パス）の timeline.js の scenes[].cues を、動画の始まりからのミリ秒にして並びの順に返す。
	Cues(ctx context.Context, deck string) ([]request.Cue, error)
}

// CommandRunner は、motion-deck・local-tts の命令を実行し、このPCに要る道具を確かめる。
type CommandRunner interface {
	// MissingTools は、このPCに足りない道具の名前と入れ方を返す。足りていれば空を返す。
	MissingTools(ctx context.Context) ([]string, error)
	// InspectVideo は、folder に motion-deck の動画がそろっているかを確かめ、長さを返す。
	InspectVideo(ctx context.Context, folder string) (*VideoInspection, error)
	// StopVoiceServer は、local-tts の音声のサーバーを止める。動いていなければ何もしない。
	StopVoiceServer(ctx context.Context) error
	// RenderMP4 は、folder の動画を motion-deck の render で out に MP4 として書き出し、命令の出力の末尾を返す
	// （設計書の「motion-deck・local-ttsの命令を実行する」の render）。0以外で終わったか起動できなかったか止められたときは、
	// 理由と出力の末尾を持つ *StepError を返す。ctx を止めると命令を子のプロセスごと止める。
	RenderMP4(ctx context.Context, folder, out string) (string, error)
	// RenderPPTX は、folder の動画を motion-deck の pptx で out に PowerPoint として書き出し、命令の出力の末尾を返す
	// （設計書の「motion-deck・local-ttsの命令を実行する」の pptx）。誤りと止め方は RenderMP4 と同じ。
	RenderPPTX(ctx context.Context, folder, out string) (string, error)
}

// LocalTTSClient は、同梱した local-tts の状態と、学習者が登録した声を読む。
type LocalTTSClient interface {
	// Status は、doctor のエンジンの一覧と、local-tts のデータのフォルダにある登録した声を返す。
	// local-tts を使えないときは、理由の分かるエラーを返す。
	Status(ctx context.Context) (*LocalTTSStatus, error)
	// Speak は、speech の文を1つの SSML にして local-tts の speak で読ませ、できた WAV のバイト列を返す。
	// 一時のファイルは返す前に消す。local-tts を使えないときは、Status と同じ理由の分かるエラーを返す。
	Speak(ctx context.Context, speech TTSSpeech) ([]byte, error)
	// SpeakFile は、Speak と同じく speech の文を読ませ、できた WAV を path（足りない親のフォルダは作る）に置いて、
	// 長さ（秒）を返す。一時のファイルは返す前に消す。local-tts を使えないときは Status と同じ理由の分かるエラーを、
	// speak が失敗したか止められたときは、理由と出力の末尾を持つ *StepError を返す。
	SpeakFile(ctx context.Context, speech TTSSpeech, path string) (float64, error)
	// Plan は、SSML を local-tts の plan にかけ、声を作らずに発話の区間・間・印の JSON を返す。一時のファイルは返す前に消す。
	// plan が失敗したときは、理由と出力の末尾を持つ *StepError を返す。
	Plan(ctx context.Context, ssml string) (string, error)
	// SpeakSSML は、ssml を speech の声（Text は使わない）で local-tts の speak にかけ、一時のフォルダにできた WAV と時刻の
	// JSON を use に渡す。一時のフォルダは use が戻った後に消す。local-tts を使えないときは Status と同じ理由の分かるエラーを、
	// speak が失敗したか止められたときは、理由と出力の末尾を持つ *StepError を返す。use の誤りはそのまま返す。
	SpeakSSML(ctx context.Context, speech TTSSpeech, ssml string, use func(TTSSpeechResult) error) error
	// AddVoice は、WAV にした録音と話した内容で local-tts の voice add を呼び、確認の文の WAV のバイト列を返す。
	// 一時のフォルダは返す前に消す。local-tts を使えないときは Status と同じ理由の分かるエラーを、voice add が失敗したか、
	// 打ち切ったか、確認の文が無いときは *VoiceAddError を返す。
	AddVoice(ctx context.Context, addition TTSVoiceAddition) ([]byte, error)
}

// TTSVoiceAddition は、local-tts に作らせる声。WAV は 24kHz・モノラル・16ビットにした録音、Engine は確認の文を作るエンジン
// （voxcpm2 か omnivoice）。
type TTSVoiceAddition struct {
	Name       string
	Transcript string
	Engine     string
	WAV        []byte
}

// TTSSpeech は、local-tts に読ませる文と声。Voice は voxcpm2 と omnivoice の録音から作った声の名前で、空ならモデルの声。
// Speaker と VoicevoxURL は voicevox のときだけ使う。
type TTSSpeech struct {
	Text        string
	Engine      string
	Voice       string
	Speaker     int64
	VoicevoxURL string
}

// TTSSpeechResult は、local-tts の speak が一時のフォルダに作ったもの。WAV は WAV の場所、Result は WAV と同じ名前の時刻の
// JSON（audio_seconds・sample_rate・marks）の中身、Marks はそこに記録した印の名前。
type TTSSpeechResult struct {
	WAV    string
	Result []byte
	Marks  []string
}

// LocalTTSStatus は、local-tts のエンジンの一覧と登録した声。
type LocalTTSStatus struct {
	Engines []TTSEngine
	Voices  []TTSVoice
}

// TTSEngine は、doctor の engines の1つ。Installed と Model は、local-tts が入れるエンジン（voxcpm2・omnivoice など）だけで意味を持つ。
type TTSEngine struct {
	Engine    string
	Label     string
	Installed bool
	Model     bool
	Listening bool
}

// TTSVoice は、録音から作った声の1つ（local-tts の voices の名前.json と名前.wav の組）。
type TTSVoice struct {
	Name       string
	Seconds    float64
	CreatedAt  time.Time
	Transcript string
}

// VoicevoxClient は、学習者がこの PC で起動した VOICEVOX ENGINE に話者を聞く。
type VoicevoxClient interface {
	// Speakers は、baseURL の VOICEVOX ENGINE の話し声の話者を返す。答えないときはエラーを返す。
	Speakers(ctx context.Context, baseURL string) ([]VoicevoxSpeaker, error)
	// Version は、baseURL の VOICEVOX ENGINE の版の文字列を返す。答えないときはエラーを返す。
	Version(ctx context.Context, baseURL string) (string, error)
}

// VoicevoxSpeaker は、VOICEVOX の話者の1つの声の型（キャラクターとスタイルの組）。ID は合成に使う話者の ID。
type VoicevoxSpeaker struct {
	ID    int64
	Name  string
	Style string
}

// AppToolSession は、アプリの道具を使える今のセッション。作成中の依頼が無ければ Key は空。
type AppToolSession struct {
	RequestID request.ID
	// Key は、この依頼のセッションに渡した一度だけの鍵。
	Key string
	// Folder は、出力先のフォルダの絶対パス。
	Folder string
	// Done は、この依頼の実行が終わるか取り消されると閉じる。voice_speak と deck_voice が中核で続ける合成を止め、結果を捨てるのに使う。
	Done <-chan struct{}
	// Work は、このセッションで中核が続けている作業を数える。nil なら数えない。
	Work *AppToolWork
	// Voice は、このセッションで声を作れないまま（TTS_NOT_READY のまま）かを持つ。nil なら持たない。
	Voice *AppToolVoice
}

// AppToolSessionReader は、作成の処理役が今のセッションに渡した鍵と出力先を読む。
type AppToolSessionReader interface {
	AppToolSession() AppToolSession
}

// DeckStills は、deck_still の1回分の静止画。Images は、各文の終わりの静止画を6枚ずつ並べた JPEG。
// Labels は、Images に並べた順の静止画の名前（シーンの ID と文の番号）。Total は、絞ったシーンの静止画の数。
type DeckStills struct {
	Total  int
	Labels []string
	Images [][]byte
}

// DeckSSML は、motion-deck の ssml がデッキの build/ssml に書いた、シーン1つの SSML。Scene はシーンの ID、SSML はファイルの全文。
type DeckSSML struct {
	Scene string
	SSML  string
}

// DeckNarration は、デッキの narration/scenes に置くシーン1つの声。WAV は local-tts の speak が一時のフォルダに作った WAV の
// 場所、Result は speak が WAV と同じ名前で書いた時刻の JSON、Motion はその JSON に足す motion の欄。
type DeckNarration struct {
	Scene  string
	WAV    string
	Result []byte
	Motion NarrationMotion
}

// NarrationMotion は、印の .json に足す motion の欄（docs/detailed/voice/common.md の判断「デッキのナレーションは…」）。
// Voice は声の参照（例 voicevox:3）、Engine はエンジンの名前、Created は声を作った時刻。
type NarrationMotion struct {
	Hash    string
	TTS     string
	Voice   string
	Engine  string
	Created time.Time
}

// MotionDeckClient は、同梱した motion-deck の説明を読み、デッキに命令を実行する。deck はデッキのフォルダの絶対パス。
// 命令が0以外で終わったか起動できなかったときは *StepError を返す。
type MotionDeckClient interface {
	// Guide は、作り方の説明の節を返す。
	Guide(ctx context.Context, section agentconnection.GuideSection) (string, error)
	// InitDeck は、deck に題 title の雛形を作り、命令の出力を返す。既にデッキがあれば作らずに、そのことを返す。
	InitDeck(ctx context.Context, deck, title string) (string, error)
	// CheckDeck は、deck を検査し、命令の出力を返す。
	CheckDeck(ctx context.Context, deck string) (string, error)
	// StillDeck は、scenes（空ならすべて）の各文の終わりの静止画のうち、page 回目の24枚を返す。
	StillDeck(ctx context.Context, deck string, scenes []string, page int) (*DeckStills, error)
	// SSMLDeck は、deck の build/ssml を消してから ssml を動かし、できたシーンごとの SSML をシーンの ID の順に、命令の出力と
	// 一緒に返す。ssml がうまくいった後に SSML を読めないときも、命令の出力を誤りと一緒に返す。
	SSMLDeck(ctx context.Context, deck string) ([]DeckSSML, string, error)
	// NarrationHash は、deck の narration/scenes/<scene>.json の motion.hash を返す。.json か同じ名前の .wav が無いか、
	// hash を読めなければ空を返す。
	NarrationHash(ctx context.Context, deck, scene string) (string, error)
	// NarrationVoices は、deck の timeline.js のシーンの順に、各シーンの narration/scenes/<scene>.json の motion.voice
	// （声を作った声の参照）を返す。.json か同じ名前の .wav が無いか、voice を読めないシーンは空にする。
	NarrationVoices(ctx context.Context, deck string) ([]string, error)
	// PlaceNarration は、n の WAV を deck の narration/scenes/<シーンのID>.wav に写し、最後に speak の JSON に motion の欄を
	// 足した .json を書く。どちらも一時のファイルに書いてから名前を変え、デッキの外には書かない。
	PlaceNarration(ctx context.Context, deck string, n DeckNarration) error
	// TimelineDeck は、deck の timeline で時間軸を作り、命令の出力を返す。
	TimelineDeck(ctx context.Context, deck string) (string, error)
}

// ImageShot は、デッキの AtMs ミリ秒の画面を撮って Out（絶対パス）に置く1枚。Folder は画像を持つ動画のフォルダ（絶対パス）で、
// Out はその中にある。撮っている間に動画やプロジェクトが削除されて Folder が無くなったときは、作り直さずに置くのをやめる。
type ImageShot struct {
	AtMs   int64
	Folder string
	Out    string
}

// ImageClient は、帯に重ねる画面の画像を撮り、読む（設計書の「帯のマップを示し、枝を折りたたむ」の5と「記録を読み取る」の op=image）。
// 画像は幅480ピクセルの JPEG（204800バイト以下）。
type ImageClient interface {
	// TakeImages は、deck（デッキのフォルダの絶対パス）の各 shot の時刻の画面を motion-deck の still --frames で撮り、JPEG にして
	// Out に置く。Out の名前は「<種類>-<印>.jpg」とし、置いた後に同じフォルダの同じ種類の古い画像を消す。時刻が動画の長さを
	// 超えるときは終わりの画面を撮る。撮れなかったときは *StepError を返し、置けなかった画像の書きかけは残さない。
	TakeImages(ctx context.Context, deck string, shots []ImageShot) error
	// HasImage は、path に画像があるかを返す。
	HasImage(ctx context.Context, path string) (bool, error)
	// ReadImage は、path の画像を返す。無ければ false を返す。
	ReadImage(ctx context.Context, path string) ([]byte, bool, error)
}

// ImageWaker は、画面の画像の処理役に、プロジェクトの足りない画像を撮るよう頼む。処理役を直接持たずにこれで呼ぶ。
type ImageWaker interface {
	// WantImages は、projectID のプロジェクトの足りない画像を後で撮るよう頼んで、すぐ戻る。
	WantImages(projectID string)
}

// RecordingConverter は、声を作るために受けた録音を、学習者が入れた FFmpeg で WAV にする。
type RecordingConverter interface {
	// Measure は、録音を一時のフォルダで 24kHz・モノラル・16ビットの WAV にし、WAV の data の大きさから求めた長さ（秒）と
	// WAV のバイト列を返す。先にディスクに書かずに全体の長さを測り、maxSeconds を超えるときは WAV を作らずにその長さだけを返す。
	// WAV は maxSeconds で切る。
	// 一時のフォルダは返す前に消す。FFmpeg が無ければ ErrFFmpegMissing を、シェルが答えなければ ErrShellNoAnswer を、
	// 変換できなければ ErrRecordingUnreadable を包んで返す。
	Measure(ctx context.Context, data []byte, ext string, maxSeconds float64) (*MeasuredRecording, error)
}

// MeasuredRecording は、WAV にした録音の長さ（秒）と WAV のバイト列。長さが上限を超えたときは WAV を nil にする。
type MeasuredRecording struct {
	Seconds float64
	WAV     []byte
}

// VoiceRegistrationRepository は声の登録の記録。
type VoiceRegistrationRepository interface {
	// Create は登録中の行を足す。
	Create(ctx context.Context, r *voiceregistration.VoiceRegistration) error
	// FindByName は名前の行を返す。無ければ voiceregistration.ErrNotFound を返す。
	FindByName(ctx context.Context, name string) (*voiceregistration.VoiceRegistration, error)
	// ListRegistering は登録中の行を返す。
	ListRegistering(ctx context.Context) ([]*voiceregistration.VoiceRegistration, error)
	// Update は、登録中の行の状態・理由・更新の日時を書き換える。登録中の行が無ければ voiceregistration.ErrNotFound を返す。
	Update(ctx context.Context, r *voiceregistration.VoiceRegistration) error
	// Delete は行を消す。無ければ voiceregistration.ErrNotFound を返す。
	Delete(ctx context.Context, id voiceregistration.ID) error
}

// CredentialStore は、OS の資格情報の保管（表 os_credentials。サービスの名前は learning-tree）。
type CredentialStore interface {
	// FindYouTubeClient は、youtube_client の OAuth クライアントを読む。無ければ youtubeaccount.ErrClientMissing を返す。
	FindYouTubeClient(ctx context.Context) (*youtubeaccount.Client, error)
	// SaveYouTubeClient は、youtube_client を置き換える。
	SaveYouTubeClient(ctx context.Context, client *youtubeaccount.Client) error
	// FindYouTubeAccount は、youtube の更新用の鍵とチャンネルの ID と名前を読む。無ければ youtubeaccount.ErrNotFound を返す。
	FindYouTubeAccount(ctx context.Context) (*youtubeaccount.Account, error)
	// SaveYouTubeAccount は、youtube を置き換える。
	SaveYouTubeAccount(ctx context.Context, account *youtubeaccount.Account) error
	// DeleteYouTubeAccount は、youtube を消す。無くても成功とする。
	DeleteYouTubeAccount(ctx context.Context) error
}

// YouTubeClient は、Google の OAuth 2.0 と YouTube Data API とのつなぎ。
type YouTubeClient interface {
	// ReadClientFile は、学習者が選んだ OAuth クライアントの JSON（デスクトップアプリの種類）を読む。
	// 無いか形が違えば youtubeaccount.ErrClientMissing を返す。
	ReadClientFile(ctx context.Context, path string) (*youtubeaccount.Client, error)
	// Authorize は、ブラウザーで学習者に許可を求め、PC の中のループバックの受け口で答えを受けて鍵に換える。
	// 学習者がやめたら ErrYouTubeCanceled、拒否したら ErrYouTubeDenied、ほかは *YouTubeError を返す。
	Authorize(ctx context.Context, client *youtubeaccount.Client) (*YouTubeGrant, error)
	// FindChannel は、許可を得たアカウントのチャンネルの ID と名前を読む。チャンネルが無ければ ErrYouTubeNoChannel を返す。
	FindChannel(ctx context.Context, accessToken string) (*YouTubeChannel, error)
	// Revoke は、Google の取り消しの窓口に更新用の鍵を送る。
	Revoke(ctx context.Context, refreshToken string) error
}

// YouTubeCredentialFinder は、作成の処理役が YouTube に上げるときに読む、OS の資格情報の保管の OAuth クライアントと更新用の鍵。
type YouTubeCredentialFinder interface {
	// FindYouTubeClient は、youtube_client の OAuth クライアントを読む。無ければ youtubeaccount.ErrClientMissing を返す。
	FindYouTubeClient(ctx context.Context) (*youtubeaccount.Client, error)
	// FindYouTubeAccount は、youtube の更新用の鍵とチャンネルの ID と名前を読む。無ければ youtubeaccount.ErrNotFound を返す。
	FindYouTubeAccount(ctx context.Context) (*youtubeaccount.Account, error)
}

// YouTubeUploadClient は、YouTube Data API の videos.insert の再開できる送信で動画を上げる（公開の設計の「YouTubeに動画を上げる」）。
// 失敗は、許可の失効を ErrYouTubeAuthRequired、1日の上限を ErrYouTubeQuotaExceeded、題か説明文の誤りを
// ErrYouTubeInvalidMetadata、送信先の場所の失効を ErrYouTubeUploadExpired、送った後に答えが届かないことを
// ErrYouTubeResultUnknown で返し、ほかは *YouTubeError で返す。
type YouTubeUploadClient interface {
	// Refresh は、更新用の鍵でアクセスの鍵を得る。
	Refresh(ctx context.Context, client *youtubeaccount.Client, refreshToken string) (string, error)
	// StartUpload は、再開できる送信を限定公開・子ども向けではない設定で始め、送信先の場所を返す。
	StartUpload(ctx context.Context, accessToken string, upload YouTubeUploadStart) (string, error)
	// SendUpload は、送信先の場所 uploadURL に送信がどこまで届いたかを問い合わせ、続きから MP4 の file を送って、
	// YouTube が返した動画の ID を返す。もう届き終えていれば送らずに ID を返す。
	SendUpload(ctx context.Context, accessToken, uploadURL, file string) (string, error)
	// UploadStatus は、送信先の場所 uploadURL に、大きさ size の MP4 の送信が届き終えたかを1回だけ問い合わせ、終えていれば
	// YouTube が返した動画の ID を、まだなら空を返す。本体は送らない（場所を捨てる前と、取り消した後に確かめる）。
	UploadStatus(ctx context.Context, accessToken, uploadURL string, size int64) (string, error)
}

// FileStat は、ファイルの大きさと最後に書いた時刻。
type FileStat struct {
	Size       int64
	ModifiedAt time.Time
}

// YouTubeUploadStart は、再開できる送信を始めるときに送る MP4 のファイルと、題と説明文。
type YouTubeUploadStart struct {
	File     string
	Metadata youtubeupload.Metadata
}

// YouTubeUploadRepository は、YouTube に上げた動画の記録（表 youtube_uploads）。
type YouTubeUploadRepository interface {
	// Create は、上げた動画の行を今の行として加え、同じ動画の前の行を今の行でなくす（公開の設計の
	// 「YouTubeに上げる・YouTubeの設定を変える」の3）。同じ ID の行がもうあれば、加えずにその行を今の行にする。
	Create(ctx context.Context, u *youtubeupload.YouTubeUpload) error
	// ListCurrentByProject は、プロジェクトの動画ごとの今の行を返す。
	ListCurrentByProject(ctx context.Context, projectID project.ID) ([]*youtubeupload.YouTubeUpload, error)
	// FindByID は、YouTube の動画の ID の行を取る。無ければ youtubeupload.ErrNotFound を返す。
	FindByID(ctx context.Context, id youtubeupload.ID) (*youtubeupload.YouTubeUpload, error)
	// UpdatePrivacy は、u の行の公開の設定と、それを変えた時刻を書き換える（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」の4）。
	// 行が無ければ youtubeupload.ErrNotFound を返す。
	UpdatePrivacy(ctx context.Context, u *youtubeupload.YouTubeUpload) error
	// UpdateTitle は、u の行の YouTube に送った題を書き換える。行が無ければ youtubeupload.ErrNotFound を返す。
	UpdateTitle(ctx context.Context, u *youtubeupload.YouTubeUpload) error
	// ListUnlistedByVideos は、videoIDs の動画の、限定公開のままの行（今の行でないものを含む）を、YouTube の動画の ID の順に返す
	// （30日後の掃除で非公開にする動画を選ぶ）。
	ListUnlistedByVideos(ctx context.Context, videoIDs []video.ID) ([]*youtubeupload.YouTubeUpload, error)
	// ListUnlistedByProject は、プロジェクトの、限定公開のままの行（今の行でないものと、動画の行が消えたものを含む）を、YouTube の
	// 動画の ID の順に返す（公開をやめるときに非公開にするアップロードを選ぶ）。
	ListUnlistedByProject(ctx context.Context, projectID project.ID) ([]*youtubeupload.YouTubeUpload, error)
}

// YouTubeUpdateClient は、YouTube Data API の videos.list と videos.update で、上げた動画の公開の設定か題を変える
// （公開の設計の「YouTubeの設定を変える」）。失敗は、許可の失効を ErrYouTubeAuthRequired、1日の上限を ErrYouTubeQuotaExceeded、
// 動画が無いことを ErrYouTubeVideoNotFound、題の誤りを ErrYouTubeInvalidMetadata、送った後に答えが届かないことを
// ErrYouTubeResultUnknown で返し、ほかは *YouTubeError で返す。
type YouTubeUpdateClient interface {
	// UpdateVideo は、先に videos.list で今の値を読み、変える部分の全ての項目をそろえて videos.update で送り、変えた後の公開の設定を
	// 返す（題だけを変えたときは空）。
	UpdateVideo(ctx context.Context, accessToken string, change YouTubeVideoChange) (string, error)
}

// YouTubeVideoChange は、YouTube の設定を変えるときに送る値。Privacy と Title は、変えないものを空にする。
type YouTubeVideoChange struct {
	ID      string
	Privacy string
	Title   string
}

// PublicationRepository は、プロジェクトの公開の記録（公開の設計の publications・publication_roots・published_videos）。
type PublicationRepository interface {
	// FindByProject は、プロジェクトの公開を取る。無ければ publication.ErrNotFound を返す。
	FindByProject(ctx context.Context, id project.ID) (*publication.Publication, error)
	// List は、全てのプロジェクトの公開を返す。
	List(ctx context.Context) ([]*publication.Publication, error)
	// Create は、公開の行と範囲の元の動画を加える。
	Create(ctx context.Context, p *publication.Publication) error
	// Update は、保存した版が p.Revision() - 1 のときだけ書き換える。版が違えば ErrRevisionConflict を返す。
	Update(ctx context.Context, p *publication.Publication) error
	// ListPublishedVideos は、最後に反映した動画の一覧を返す。
	ListPublishedVideos(ctx context.Context, id project.ID) ([]publication.PublishedVideo, error)
	// ReplacePublishedVideos は、最後に反映した動画の一覧を videos に置き換える。
	ReplacePublishedVideos(ctx context.Context, id project.ID, videos []publication.PublishedVideo) error
}

// PublishRequestRepository は、公開の処理の依頼（requests.publish_run_id）の記録。
type PublishRequestRepository interface {
	// MaxQueuePosition は、すべての依頼の待ちの並びの最大を返す。依頼が無ければ 0 を返す。
	MaxQueuePosition(ctx context.Context) (int64, error)
	// CreateInRun は、公開の処理 run の依頼として、依頼の行を1つ足す。
	CreateInRun(ctx context.Context, r *request.Request, run publication.RunID) error
	// ListStatesByRun は、公開の処理 run の依頼の状態を返す。
	ListStatesByRun(ctx context.Context, run publication.RunID) ([]request.State, error)
	// AdoptOpenYouTubeRequests は、プロジェクトの videoIDs の動画の、YouTube に上げる依頼と run の YouTube の設定を変える依頼のうち、
	// 待ち・作成中・取り消し中・失敗のものを run の依頼にし、その動画の ID を返す（載せる範囲の外の動画の依頼と、run の外の
	// 非公開にする依頼は移さない）。
	AdoptOpenYouTubeRequests(
		ctx context.Context, projectID project.ID, run publication.RunID, videoIDs []video.ID,
	) ([]video.ID, error)
	// ListOpenByVideos は、videoIDs の動画の依頼のうち、待ち・作成中・取り消し中・失敗のものを、待ちの並びの順で返す
	// （範囲に戻した動画に、非公開にする依頼が待っているかを見る）。
	ListOpenByVideos(ctx context.Context, videoIDs []video.ID) ([]*request.Request, error)
	// UpdateState は、保存した版が r.Revision() - 1 のときだけ、状態・失敗の要約・始めた時刻・終えた時刻・待ちの並び・版を書き換える
	// （範囲に戻した動画の、待ちか失敗の非公開にする依頼を取り消す）。版が違えば ErrRevisionConflict を返す。
	UpdateState(ctx context.Context, r *request.Request) error
	// ListOpenYouTubeByProject は、プロジェクトの YouTube に上げる依頼と YouTube の設定を変える依頼のうち、待ち・作成中・取り消し中・
	// 失敗のものを、run に入っているかを問わず、待ちの並びの順で返す（公開をやめるときに、取り消す依頼と run に移す依頼を選ぶ）。
	ListOpenYouTubeByProject(ctx context.Context, projectID project.ID) ([]*request.Request, error)
	// ListByRun は、公開の処理 run の依頼を、状態を問わず待ちの並びの順で返す（公開をやめている run が、どのアップロードを
	// 非公開にする依頼をもう持っているかを見る）。
	ListByRun(ctx context.Context, run publication.RunID) ([]*request.Request, error)
	// AdoptRequests は、ids の依頼を公開の処理 run の依頼にする（公開をやめるときに、続けて動く依頼を新しい run で待つ）。
	AdoptRequests(ctx context.Context, run publication.RunID, ids []request.ID) error
	// ListFailedByProject は、プロジェクトの依頼のうち、種類を問わず失敗のものを待ちの並びの順で返す（公開中のプロジェクトを
	// 削除中にするときに、もう一度試されないよう取り消す）。
	ListFailedByProject(ctx context.Context, projectID project.ID) ([]*request.Request, error)
}

// RequestStateRepository は、プロジェクトの依頼の状態の記録（公開の処理役が、削除中のプロジェクトの行を消す前に、進行中の依頼が
// 無いかを見る）。
type RequestStateRepository interface {
	// ListStatesByProject は、プロジェクトの依頼の状態を、重ねずに名前の順で返す。
	ListStatesByProject(ctx context.Context, projectID project.ID) ([]request.State, error)
}

// PublicMap は、取り次ぎ役に置く公開の情報（公開の設計の「公開の情報を置く・消す」の revision・viewer・passphrase・map）。
// Passphrase は見られる人が link なら nil。
type PublicMap struct {
	Revision   int64
	Viewer     publication.Viewer
	Passphrase *publication.Passphrase
	Name       string
	Videos     []PublicMapVideo
}

// PublicMapVideo は、公開の情報の動画1本。元の動画は ParentVideoID が空で、CutTimeMs と Term を持たない。
// 画像のハッシュは、先に PutImage で置いた画像の SHA-256 の16進で、画像が無ければ空。
type PublicMapVideo struct {
	ID             video.ID
	Title          string
	ParentVideoID  video.ID
	CutTimeMs      int64
	Term           string
	DurationMs     int64
	YouTubeVideoID youtubeupload.ID
	StartImageHash string
	CutImageHash   string
}

// PublicMapClient は、取り次ぎ役に公開の情報と画像を置き、消す（公開の設計の「公開の情報を置く・消す」）。
// cred は取り次ぎ役の住所と PC の鍵。より新しい revision があれば ErrPublicMapStale で包んで返す。
type PublicMapClient interface {
	// PutImage は、公開ページの画像（JPEG）を1枚置く。同じ画像の再送も成功にする。
	PutImage(ctx context.Context, cred *relaycredential.Credential, slug publication.Slug, jpeg []byte) error
	// PutMap は、公開の情報の全体を置き換える。
	PutMap(ctx context.Context, cred *relaycredential.Credential, slug publication.Slug, m PublicMap) error
	// DeleteMap は、公開の情報と画像を消す。無くても成功にする。
	DeleteMap(ctx context.Context, cred *relaycredential.Credential, slug publication.Slug, revision int64) error
}

// PublicMapCredentials は、公開の情報を置くときと、公開ページの住所を作るときに読む資格情報の保管。
type PublicMapCredentials interface {
	// FindRelay は relay を読む。無いか形が違えば relaycredential.ErrNotFound を返す。
	FindRelay(ctx context.Context) (*relaycredential.Credential, error)
}

// PublicationWaker は、公開の処理役に、公開の処理を進めるよう頼む（公開の処理の依頼が終わったときなど）。処理役を直接持たずにこれで呼ぶ。
type PublicationWaker interface {
	// Advance は、公開の処理を後で進めるよう頼んで、すぐ戻る。
	Advance()
}

// PublicationNotifier は、プロジェクトの公開が変わったことを画面へ知らせる（publication_changed）。
type PublicationNotifier interface {
	PublicationChanged(ctx context.Context, projectID string)
	// QueueChanged は作成キューが変わったことを知らせる（反映で非公開にする依頼を入れたとき）。requestID は空にする。
	QueueChanged(ctx context.Context, requestID string)
	// Notice は、学習者に伝える1文を知らせる（公開の処理役が進めなかった理由など）。cause は知らせのもとになった誤りで、
	// 実装はこれを記録に残す（ログを出すのは adapter/wails だけのため）。無ければ nil。
	Notice(ctx context.Context, message string, cause error)
}

// YouTubeChannel は、許可を得たアカウントの YouTube のチャンネル。
type YouTubeChannel struct {
	ID    string
	Title string
}

// YouTubeGrant は、許可の答えを鍵に換えた結果。Scopes は学習者が実際に許可した範囲。
type YouTubeGrant struct {
	RefreshToken string
	AccessToken  string
	Scopes       []string
}

// RelayCredentialStore は、OS の資格情報の保管（表 os_credentials）の relay と relay_next。
type RelayCredentialStore interface {
	// FindRelay は relay を読む。無いか形が違えば relaycredential.ErrNotFound を返す。
	FindRelay(ctx context.Context) (*relaycredential.Credential, error)
	// FindRelayNext は relay_next を読む。無いか形が違えば relaycredential.ErrNotFound を返す。
	FindRelayNext(ctx context.Context) (*relaycredential.Credential, error)
	// SaveRelayNext は relay_next を置き換える。
	SaveRelayNext(ctx context.Context, cred *relaycredential.Credential) error
	// DeleteRelayNext は relay_next を消す。無くても成功とする。
	DeleteRelayNext(ctx context.Context) error
	// FindUnpairMark は、スマホをまだ外していない pc_id の印（relay_unpair）を読む。無ければ空の文字列を返す。
	FindUnpairMark(ctx context.Context) (string, error)
	// SaveUnpairMark は、pc_id のスマホをまだ外していない印を置き換える。
	SaveUnpairMark(ctx context.Context, pcID string) error
	// DeleteUnpairMark は印を消す。無くても成功とする。
	DeleteUnpairMark(ctx context.Context) error
}

// RelayConnectionCredentials は、取り次ぎ役につなぐときに読む資格情報の保管（表 os_credentials）の relay と relay_next。
type RelayConnectionCredentials interface {
	// FindRelay は relay を読む。無いか形が違えば relaycredential.ErrNotFound を返す。
	FindRelay(ctx context.Context) (*relaycredential.Credential, error)
	// FindRelayNext は relay_next を読む。無いか形が違えば relaycredential.ErrNotFound を返す。
	FindRelayNext(ctx context.Context) (*relaycredential.Credential, error)
	// PromoteRelayNext は、cred を relay へ移し、relay_next が cred と同じときだけ消す（relay_next の鍵で hello_ok を受けたとき）。
	PromoteRelayNext(ctx context.Context, cred *relaycredential.Credential) error
}

// RelayClient は、取り次ぎ役との常時の接続（設計書の「取り次ぎ役との常時の接続（PC）」）。
type RelayClient interface {
	// Connect は、cred の住所の /pc/connect に cred の鍵でつなぎ、hello を送って hello_ok を待つ。
	// つながったら、接続が終わると、終わった理由を1つ送るチャネルを返す（取り次ぎ役が 1012 で閉じたら ReasonReplaced、
	// ほかは ReasonFailed、ctx を止めたら ReasonNone）。ctx を止めると接続を閉じる。
	// つなげなかったときは、理由を持つ *relayconnection.ConnectError を返す。
	Connect(ctx context.Context, cred *relaycredential.Credential) (<-chan relayconnection.Reason, error)
}

// RelayConnectionNotifier は、取り次ぎ役とのつながりが変わったことを画面へ知らせる（知らせ connection_changed）。
type RelayConnectionNotifier interface {
	// RelayConnectionChanged は、取り次ぎ役とのつながりが変わったことを知らせる。state は変わった後の状態。
	RelayConnectionChanged(ctx context.Context, state string)
}

// PairingCodeClient は、取り次ぎ役につなぎ込みのコードを作らせる（設計書の「つなぎ込みのコードを作る」。常時の接続の issue_code）。
type PairingCodeClient interface {
	// IssueCode は、今の接続で issue_code を送り、取り次ぎ役が作ったコードと期限を返す。
	// つながっていなければ ErrRelayOffline、paired のスマホが5台なら ErrDeviceLimit、
	// 待つ上限までに答えが来ないか、待つ間に接続が切れたら ErrRelayNoAnswer を返す。
	IssueCode(ctx context.Context) (*pairingcode.PairingCode, error)
}

// DeviceRepository は、つないだスマホの記録（表 devices）。
type DeviceRepository interface {
	// Add は d の行を加え、加えたら true を返す。同じ id の行がもうあれば（外した行も）変えずに false を返す
	// （同じスマホを2回受けても1行にし、PC で外したスマホを取り次ぎ役の一覧で戻さないため）。
	Add(ctx context.Context, d *device.Device) (bool, error)
	// Find は id の行を返す（外した行も）。無ければ device.ErrNotFound を返す。
	Find(ctx context.Context, id device.ID) (*device.Device, error)
	// ListPaired は、つないでいる（paired の）行を、つないだ順（同じ時刻なら id の順）に返す。
	ListPaired(ctx context.Context) ([]*device.Device, error)
	// ListRevoked は、外した（revoked の）行を、つないだ順（同じ時刻なら id の順）に返す。
	ListRevoked(ctx context.Context) ([]*device.Device, error)
	// Update は d の名前・状態・relay_synced・外した時刻を書き換える。行が無ければ device.ErrNotFound を返す。
	Update(ctx context.Context, d *device.Device) error
	// UpdateLastSeen は d の最後に操作を受けた時刻だけを書き換える。行が無ければ device.ErrNotFound を返す。
	UpdateLastSeen(ctx context.Context, d *device.Device) error
}

// DeviceRequestReader は、スマホが作った作成の依頼の時刻を読む（端末の一覧の「最後の依頼」。人が決めた（2026-12-14、#341 の質問で答えた））。
type DeviceRequestReader interface {
	// LastCreatedAtByDevice は、スマホごとに、そのスマホが作った依頼（requests の device_id が合う行）の created_at の最大を返す。
	// 依頼が1つも無いスマホは含めない。
	LastCreatedAtByDevice(ctx context.Context) (map[device.ID]time.Time, error)
}

// DeviceRelayClient は、外したスマホを取り次ぎ役でも外させる（常時の接続の revoke_device と device_revoked。
// 設計書の「スマホを外す・名前を変える（PCから）」）。
type DeviceRelayClient interface {
	// RevokeDevice は、今の接続で revoke_device を送り、同じ id の device_revoked を待つ。つながっていなければ
	// ErrRelayOffline、待つ上限までに答えが来ないか、待つ間に接続が切れたら ErrRelayNoAnswer を返す。
	RevokeDevice(ctx context.Context, deviceID string) error
}

// DeviceNotifier は、スマホをつないだことと、記録できなかったことを画面へ知らせる。
type DeviceNotifier interface {
	// DevicePaired は、PC の記録に新しくスマホを加えたことを知らせる（知らせ device_paired。人が決めた（2026-12-09、PR #254 の質問で答えた））。
	DevicePaired(ctx context.Context, deviceID, name string)
	// DeviceUnpaired は、スマホが自分を外し、PC の記録でも外したことを知らせる（知らせ device_unpaired。人が決めた（2026-12-12、#261 の質問で答えた））。
	DeviceUnpaired(ctx context.Context, deviceID string)
	// Notice は、学習者に伝える1文を知らせる。cause は知らせのもとになった誤りで、ログにだけ残す。
	Notice(ctx context.Context, message string, cause error)
}

// RequestNotificationRepository は、作成の処理役が、スマホから頼んだ依頼が終わったときに、取り次ぎ役へ送る知らせを置く記録
// （表 requests と pending_notifications。設計書の「完了と失敗をスマホに知らせる」）。依頼の状態を変えるのと同じトランザクションで呼ぶ。
type RequestNotificationRepository interface {
	// FindNotificationTarget は、依頼 id を頼んだスマホの ID と依頼の題（動画の題。キューの一覧と同じ）を返す。PC から頼んだ依頼なら
	// スマホの ID は空、動画が無ければ題は空にする。依頼が無ければ request.ErrNotFound を返す。
	FindNotificationTarget(ctx context.Context, id request.ID) (NotificationTarget, error)
	// Add は知らせの1行を加える。
	Add(ctx context.Context, n *pendingnotification.PendingNotification) error
}

// NotificationTarget は、知らせを送る相手のスマホと、知らせに入れる依頼の題。DeviceID が空なら PC から頼んだ依頼。
type NotificationTarget struct {
	DeviceID device.ID
	Title    string
}

// PendingNotificationRepository は、取り次ぎ役へまだ送れていない知らせの記録（表 pending_notifications）。
type PendingNotificationRepository interface {
	// List は、全ての行を古い順（置いた時刻の順、同じなら id の順）に返す。
	List(ctx context.Context) ([]*pendingnotification.PendingNotification, error)
	// Delete は id の行を消す。行が無ければ pendingnotification.ErrNotFound を返す。
	Delete(ctx context.Context, id pendingnotification.ID) error
}

// NotificationRelayClient は、取り次ぎ役に知らせを送らせる（常時の接続の notify と notify_result。設計書の
// 「知らせを送る（PCから取り次ぎ役へ）」）。
type NotificationRelayClient interface {
	// Notify は、今の接続で n の id の notify を送り、同じ id の notify_result を待って、その答えを返す。つながっていなければ
	// ErrRelayOffline、待つ上限までに答えが来ないか（notify を知らない前の版の取り次ぎ役を含む）、待つ間に接続が切れたら
	// ErrRelayNoAnswer を返す。
	Notify(ctx context.Context, n *pendingnotification.PendingNotification) (pendingnotification.Outcome, error)
}

// NotificationWaker は、知らせを送る処理役に、残っている知らせを送るよう頼む（知らせを置いたときと、取り次ぎ役につながったとき）。
// 処理役を直接持たずにこれで呼ぶ。
type NotificationWaker interface {
	// SendPending は、残っている知らせを後で送るよう頼んで、すぐ戻る。
	SendPending()
}

// NotificationNotifier は、知らせを送る処理役が、学習者に見せずにログにだけ残すことを渡す（adapter/wails の Notifier が
// ログに出す。設計書の「24時間たっても送れない行は消してログに残す」）。
type NotificationNotifier interface {
	// NotificationExpired は、24時間たっても送れなかった知らせ id（依頼 requestID のもの）を消したこと。
	NotificationExpired(ctx context.Context, id, requestID string)
	// NotificationFailed は、記録を読み書きできずに送るのをやめたこと。次に起こされたときに、また古い順に送る。
	NotificationFailed(ctx context.Context, err error)
}

// WranglerClient は、学習者の Cloudflare のアカウントに取り次ぎ役と公開ページを配備する wrangler とのつなぎ。
type WranglerClient interface {
	// CheckLogin は、wrangler にログインしているかを確かめる。していなければ ErrWranglerLogin を返す。
	CheckLogin(ctx context.Context) error
	// HasZone は、公開の住所を含むゾーンが、ログインしたアカウントにあるかを返す。
	HasZone(ctx context.Context, host relaycredential.Host) (bool, error)
	// HasSecret は、取り次ぎ役の Worker に name の秘密の値があるかを、値を読まずに名前だけで返す。Worker がまだ無ければ false。
	// ほかの理由で確かめられなければ誤りを返す。
	HasSecret(ctx context.Context, name string) (bool, error)
	// Deploy は、取り次ぎ役のまとめた中身と公開ページを、host を custom domain にして1つの版として配備し、版の ID を返す。
	// Secrets が空でなければ、同じ版に秘密の値として入れる。DryRun なら上げずに確かめ、版の ID は空を返す。
	// wrangler の配備が失敗したら *DeployError を返す。
	Deploy(ctx context.Context, d WranglerDeployment) (string, error)
}

// WranglerDeployment は、1回の配備の中身。
type WranglerDeployment struct {
	Host    relaycredential.Host
	Secrets map[string]string
	DryRun  bool
}
