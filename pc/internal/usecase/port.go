// Package usecase は、画面とスマホから呼ぶ処理の手順を書く。外とのやりとりは port.go の interface を通す。
package usecase

import (
	"context"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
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
	// List は、すべてのプロジェクトを最近開いた順に返す。
	List(ctx context.Context) ([]*project.Project, error)
	// Delete は、ID のプロジェクトの行を消す。行が無ければ project.ErrNotFound を返す。
	Delete(ctx context.Context, id project.ID) error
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
}

// VideoRepository は動画の記録。
type VideoRepository interface {
	Create(ctx context.Context, v *video.Video) error
	// LatestRootTitle は、プロジェクトで最後に作った、削除していない元の動画の題を返す。無ければ空を返す。
	LatestRootTitle(ctx context.Context, projectID project.ID) (string, error)
	// CountByProject は、プロジェクトの削除していない元の動画と派生の本数を、この順に返す。
	CountByProject(ctx context.Context, projectID project.ID) (int64, int64, error)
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
}

// QueuedRequest は、作成キューに出す依頼と、その依頼で作る動画の題。動画が無いときは題を空にする。
type QueuedRequest struct {
	Request *request.Request
	Title   string
}

// AgentClient は、作成の AI（Claude Code・Codex）の接続の部品を起動してつなぐ。
type AgentClient interface {
	// Connect は、agent の接続の部品を起動し、初めのやり取りとログインの確かめをする。
	// つながったら、部品のプロセスが終わると閉じるチャネルを返す。ctx を止めると部品を止める。
	// つなげなかったときは、理由を持つ *agentconnection.ConnectError を返す。
	Connect(ctx context.Context, agent agentconnection.Agent) (<-chan struct{}, error)
}

// Notifier は中核の変化を画面へ知らせる（設計書の「中核から画面への知らせ」）。中身は対象の ID だけにし、画面は受けたら取り直す。
// 記録を変える操作では、確定した後に呼ぶ。知らせは送りっぱなしで、失敗しても操作の答えは変えない。
type Notifier interface {
	// QueueChanged は作成キューの依頼が変わったことを知らせる。
	QueueChanged(ctx context.Context, requestID string)
	// MapChanged はプロジェクトのマップが変わったことを知らせる。
	MapChanged(ctx context.Context, projectID string)
	// ConnectionChanged は、作成の AI とのつながりが変わったことを知らせる。agent は claude_code か codex、state は変わった後の状態。
	ConnectionChanged(ctx context.Context, agent, state string)
}

// LocalTTSClient は、同梱した local-tts の状態と、学習者が登録した声を読む。
type LocalTTSClient interface {
	// Status は、doctor のエンジンの一覧と、local-tts のデータのフォルダにある登録した声を返す。
	// local-tts を使えないときは、理由の分かるエラーを返す。
	Status(ctx context.Context) (*LocalTTSStatus, error)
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
