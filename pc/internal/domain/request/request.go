// Package request は、作成の依頼（表 requests の1行）を表す。
package request

import (
	"slices"
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// maxDescriptionLength は解説する内容の文字数の上限（設計書の文字数の上限の指示文 4000）。
const maxDescriptionLength = 4000

// parseKinds は、境界「作成キューに入れる依頼を作る」の kind と、依頼の種類の対応。
var parseKinds = map[string]Kind{
	"root":         KindRootCreate,
	"derive":       KindDeriveCreate,
	"instruct_fix": KindInstructFix,
}

// Kind は依頼の種類。値は設計書の requests.kind と同じ文字列。
type Kind string

// 依頼の種類。設計書の requests.kind の7つ。
const (
	// KindRootCreate は元の動画を作る。
	KindRootCreate Kind = "root_create"
	// KindDeriveCreate は、用語と時刻から派生を作る。
	KindDeriveCreate Kind = "derive_create"
	// KindExport は、完了の動画を MP4 と PowerPoint の一方か両方に書き出す（設計書の「MP4とPowerPointに書き出す」）。作成の AI を通さない。
	KindExport Kind = "export"
	// KindYouTubeUpload は、完了の動画を MP4 にして YouTube に限定公開で上げる（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」）。
	// 作成の AI を通さない。依頼は公開の処理（「公開する・反映する・公開をやめる」）が作る。
	KindYouTubeUpload Kind = "youtube_upload"
	// KindYouTubeUpdate は、YouTube に上げた動画の公開の設定か題を変える（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」の4）。
	// 作成の AI を通さない。依頼は30日後の掃除と、取り消しより先に上げ終えた YouTube に上げる依頼と、公開の処理が作る。
	KindYouTubeUpdate Kind = "youtube_update"
	// KindApplyFix は、画面での手直しでナレーションの文を直した動画の、声と時間の情報を作り直す
	// （設計書の「動画の中身を手直しする」の4の「画面での手直しの反映の依頼」）。作成の AI を通さない。
	KindApplyFix Kind = "apply_fix"
	// KindInstructFix は、直したいことを書いて、完了の動画を作成の AI に手直ししてもらう
	// （設計書の「動画の中身を手直しする」の5）。動画は作らない。
	KindInstructFix Kind = "instruct_fix"
)

// State は依頼の状態。値は設計書の「作成の依頼の状態」の状態名と同じ文字列。
type State string

// 依頼の状態。
const (
	// StateWaiting は待ち。作成キューで順番を待っている。
	StateWaiting State = "waiting"
	// StateRunning は作成中。実行枠を持ち、処理役が実行している。
	StateRunning State = "running"
	// StateCanceling は取り消し中。作成中の取り消しが決まり、実行の停止を待っている。
	StateCanceling State = "canceling"
	// StateDone は完了。結果を保存した。
	StateDone State = "done"
	// StateFailed は失敗。ログを見て、もう一度試すか取り消せる。
	StateFailed State = "failed"
	// StateCanceled は取り消し済み。キューから外れ、元に戻せない。
	StateCanceled State = "canceled"
)

// Agent は依頼を作る作成の AI。値は設計書の requests.agent と同じ文字列。
type Agent string

// 作成の AI。
const (
	// AgentClaudeCode は Claude Code。既定の AI を保存していないときにも使う（設計書の app_settings.default_agent）。
	AgentClaudeCode Agent = "claude_code"
	// AgentCodex は Codex。
	AgentCodex Agent = "codex"
)

// Origin は依頼を頼んだ端末。値は設計書の requests.origin と同じ文字列。
type Origin string

// 頼んだ端末。
const (
	// OriginPC は PC の画面から頼んだことを表す。
	OriginPC Origin = "pc"
	// OriginPhone はスマホから「スマホの操作を取り次ぐ」で頼んだことを表す。
	OriginPhone Origin = "phone"
)

// Request は作成の依頼。指示文は作った時点の写しで、テンプレートを直しても変わらない。
type Request struct {
	id        ID
	projectID project.ID
	videoID   video.ID
	kind      Kind
	origin    Origin
	// source は作るときに頼んだ端末（スマホの ID と client_request_id）。保存したものから復元した依頼では、origin だけを持つ
	source        Source
	templateID    template.ID
	agent         Agent
	model         string
	instruction   string
	formats       []Format
	outputs       []string
	state         State
	queuePosition int64
	revision      int64
	errorSummary  string
	createdAt     time.Time
	startedAt     time.Time
	finishedAt    time.Time
	// upload は YouTube に上げる依頼の送信先の場所と上げた動画の ID（Record の Upload）
	upload Upload
	// youtubeChange は YouTube の設定を変える依頼で送る値（Record の YouTubeChange）
	youtubeChange YouTubeChange
}

// Record は、保存した依頼の1行の値。Reconstruct に渡す。
// 作成の AI・モデル・テンプレート・動画・指示文・失敗の要約・始めた時刻・終えた時刻は、無いときは空（ゼロの値）にする。
// モデルの空は「指定しない」（requests.model の NULL）。
// Formats は書き出しの形式（requests.params_json の formats）、Outputs は書き出したファイルの場所（requests.result_json の outputs）で、
// 書き出しでない依頼は空にする。Upload は YouTube に上げる依頼の送信先の場所と上げた動画の ID で、ほかの依頼は空にする。
// YouTubeChange は YouTube の設定を変える依頼で送る値で、ほかの依頼は空にする。
type Record struct {
	ID            ID
	ProjectID     project.ID
	VideoID       video.ID
	Kind          Kind
	Origin        Origin
	TemplateID    template.ID
	Agent         Agent
	Model         string
	Instruction   string
	Formats       []Format
	Outputs       []string
	Upload        Upload
	YouTubeChange YouTubeChange
	State         State
	QueuePosition int64
	Revision      int64
	ErrorSummary  string
	CreatedAt     time.Time
	StartedAt     time.Time
	FinishedAt    time.Time
}

// RootCreate は、元の動画の作成の依頼を作るのに使う値。
type RootCreate struct {
	// Project は動画を入れるプロジェクト。
	Project *project.Project
	// Video は一緒に作る作成中の元の動画。
	Video *video.Video
	// Template は選んだテンプレート。元の動画用の保存済みでなければならない。
	Template *template.Template
	// Description は解説する内容。
	Description string
	// PreviousTitle はプロジェクトで1つ前の元の動画の題。無いときは空。
	PreviousTitle string
	// Agent は依頼を作る作成の AI。ResolveAgent で決めたもの。
	Agent Agent
	// Model は作成の AI のモデル。ResolveModel で決めたもので、空は「指定しない」。
	Model string
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
	// Source は頼んだ端末。ゼロの値は PC の画面。
	Source Source
}

// ParseKind は、境界の kind を依頼の種類に変える。root・derive・instruct_fix のどれでもなければ ErrInvalidKind を返す。
func ParseKind(s string) (Kind, error) {
	k, ok := parseKinds[s]
	if !ok {
		return "", ErrInvalidKind
	}

	return k, nil
}

// ResolveAgent は依頼の作成の AI を決める。requested があればそれを、無ければ defaultAgent（設定の既定）にする。
// requested が claude_code か codex でなければ ErrInvalidAgent を返す。
// 既定を保存していないか、読めない値のときは Claude Code にする（設計書の app_settings.default_agent）。
func ResolveAgent(requested *string, defaultAgent string) (Agent, error) {
	if requested != nil {
		a := Agent(*requested)
		if !a.valid() {
			return "", ErrInvalidAgent
		}

		return a, nil
	}

	if a := Agent(defaultAgent); a.valid() {
		return a, nil
	}

	return AgentClaudeCode, nil
}

// NewRootCreate は、元の動画の作成の依頼を、待ちの状態で作る（設計書の「元の動画の作成を頼む」の1〜2）。
// 検査は、解説する内容の文字数、テンプレートが元の動画用の保存済みか、の順に行う。
// 指示文は、テンプレートの差し込む項目を値に置き換えて作る。
func NewRootCreate(in RootCreate, now time.Time) (*Request, error) {
	if err := ValidateDescription(in.Description); err != nil {
		return nil, err
	}

	t := in.Template
	if t.Kind() != template.KindRoot || t.State() != template.StateSaved {
		return nil, ErrInvalidTemplateID
	}

	instruction := t.FillRoot(template.RootValues{
		Title:         in.Video.Title(),
		Description:   in.Description,
		PreviousTitle: in.PreviousTitle,
		ProjectName:   in.Project.Name(),
		Voice:         in.Project.Voice(),
	})

	return &Request{
		id:            NewID(),
		projectID:     in.Project.ID(),
		videoID:       in.Video.ID(),
		kind:          KindRootCreate,
		origin:        in.Source.Origin(),
		source:        in.Source,
		templateID:    t.ID(),
		agent:         in.Agent,
		model:         in.Model,
		instruction:   instruction,
		state:         StateWaiting,
		queuePosition: in.QueuePosition,
		createdAt:     now,
	}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *Request {
	return &Request{
		id:            r.ID,
		projectID:     r.ProjectID,
		videoID:       r.VideoID,
		kind:          r.Kind,
		origin:        r.Origin,
		templateID:    r.TemplateID,
		agent:         r.Agent,
		model:         r.Model,
		instruction:   r.Instruction,
		formats:       slices.Clone(r.Formats),
		outputs:       slices.Clone(r.Outputs),
		upload:        r.Upload,
		youtubeChange: r.YouTubeChange,
		state:         r.State,
		queuePosition: r.QueuePosition,
		revision:      r.Revision,
		errorSummary:  r.ErrorSummary,
		createdAt:     r.CreatedAt,
		startedAt:     r.StartedAt,
		finishedAt:    r.FinishedAt,
	}
}

// ID は識別子を返す。
func (r *Request) ID() ID { return r.id }

// ProjectID は依頼の対象のプロジェクトの ID を返す。
func (r *Request) ProjectID() project.ID { return r.projectID }

// VideoID は作る動画の ID を返す。
func (r *Request) VideoID() video.ID { return r.videoID }

// Kind は種類を返す。
func (r *Request) Kind() Kind { return r.kind }

// Origin は頼んだ端末を返す。
func (r *Request) Origin() Origin { return r.origin }

// Source は作るときに頼んだ端末を返す。保存したものから復元した依頼ではゼロの値。
func (r *Request) Source() Source { return r.source }

// TemplateID は使ったテンプレートの ID を返す。
func (r *Request) TemplateID() template.ID { return r.templateID }

// Agent は作成の AI を返す。
func (r *Request) Agent() Agent { return r.agent }

// Model は作成の AI のモデルを返す。空は「指定しない」（作成の AI の既定のモデルで作る）。
func (r *Request) Model() string { return r.model }

// Instruction は作成の AI に送る指示文の写しを返す。
func (r *Request) Instruction() string { return r.instruction }

// State は状態を返す。
func (r *Request) State() State { return r.state }

// QueuePosition は待ちの並びを返す。小さいほど先。
func (r *Request) QueuePosition() int64 { return r.queuePosition }

// Revision は同時に直したときの検査に使う版を返す。作ったときは 0。
func (r *Request) Revision() int64 { return r.revision }

// ErrorSummary は失敗の要約を返す。失敗していなければ空。
func (r *Request) ErrorSummary() string { return r.errorSummary }

// CreatedAt は作った時刻を返す。
func (r *Request) CreatedAt() time.Time { return r.createdAt }

// IsActive は、待ち・作成中・取り消し中のどれかかを返す。進行中の依頼があるプロジェクトは削除を断る
// （設計書の「プロジェクトを削除する」）。
func (s State) IsActive() bool {
	return s == StateWaiting || s == StateRunning || s == StateCanceling
}

// ValidateDescription は、解説する内容が 4000 文字以下かを確かめる。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、文字数がテンプレートの有無より先）。
func ValidateDescription(description string) error {
	if utf8.RuneCountInString(description) > maxDescriptionLength {
		return ErrInvalidDescription
	}

	return nil
}

func (a Agent) valid() bool {
	return a == AgentClaudeCode || a == AgentCodex
}
