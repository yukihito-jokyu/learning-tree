// Package publication は、プロジェクトの公開の設定と状態（設計書 publish/data.md の publications・publication_roots・
// published_videos）を持つ。
package publication

import (
	"slices"
	"time"
	"uuid"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// State はプロジェクトの公開の状態（設計書の状態「プロジェクトの公開の状態」）。
type State string

// プロジェクトの公開の状態。
const (
	// StateUnpublished は公開していない。
	StateUnpublished State = "unpublished"
	// StatePreparing は公開の準備中。動画を YouTube に上げている。
	StatePreparing State = "preparing"
	// StatePublished は公開中。公開ページで見られる。
	StatePublished State = "published"
	// StateUpdating は反映中。追加と変更を上げ、公開の情報を置き直している。
	StateUpdating State = "updating"
	// StateStopping は公開をやめている。
	StateStopping State = "stopping"
)

// Scope は載せる範囲（publications.scope）。
type Scope string

// 載せる範囲。
const (
	// ScopeAll はプロジェクトの全ての完了した動画。
	ScopeAll Scope = "all"
	// ScopeSelected は選んだ元の動画とその子孫。
	ScopeSelected Scope = "selected"
)

// Viewer は見られる人（publications.viewer）。
type Viewer string

// 見られる人。
const (
	// ViewerLink はリンクを知っている人なら誰でも。
	ViewerLink Viewer = "link"
	// ViewerPassphrase は合言葉を知っている人だけ。
	ViewerPassphrase Viewer = "passphrase"
)

// RunID は公開の処理（公開・反映）の1回の識別子（publications.run_id と requests.publish_run_id）。
type RunID string

// NewRunID は新しい RunID を作る（UUID の版4）。
func NewRunID() RunID { return RunID(uuid.NewV4().String()) }

func (id RunID) String() string { return string(id) }

// ParseScope は文字列を範囲に変える。
func ParseScope(s string) (Scope, error) {
	switch Scope(s) {
	case ScopeAll, ScopeSelected:
		return Scope(s), nil
	default:
		return "", ErrInvalidScope
	}
}

// ParseViewer は文字列を見られる人に変える。
func ParseViewer(s string) (Viewer, error) {
	switch Viewer(s) {
	case ViewerLink, ViewerPassphrase:
		return Viewer(s), nil
	default:
		return "", ErrInvalidViewer
	}
}

// Publication はプロジェクトごとの公開の設定と状態。
type Publication struct {
	projectID       project.ID
	state           State
	scope           Scope
	roots           []video.ID
	viewer          Viewer
	passphrase      *Passphrase
	slug            Slug
	runID           RunID
	mapRevision     int64
	lastReflectedAt time.Time
	revision        int64
}

// Record は、保存した公開の1行と、範囲の元の動画（publication_roots）の値。Reconstruct に渡す。
// Passphrase は合言葉がまだ無ければ nil、RunID は進んでいる公開の処理が無ければ空、LastReflectedAt は反映していなければゼロ。
type Record struct {
	ProjectID       project.ID
	State           State
	Scope           Scope
	Roots           []video.ID
	Viewer          Viewer
	Passphrase      *Passphrase
	Slug            Slug
	RunID           RunID
	MapRevision     int64
	LastReflectedAt time.Time
	Revision        int64
}

// New は、まだ公開していないプロジェクトの公開の設定を作る（表 publications の既定値と、新しい slug）。
func New(projectID project.ID) *Publication {
	return &Publication{
		projectID: projectID,
		state:     StateUnpublished,
		scope:     ScopeAll,
		viewer:    ViewerLink,
		slug:      NewSlug(),
	}
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *Publication {
	return &Publication{
		projectID:       r.ProjectID,
		state:           r.State,
		scope:           r.Scope,
		roots:           r.Roots,
		viewer:          r.Viewer,
		passphrase:      r.Passphrase,
		slug:            r.Slug,
		runID:           r.RunID,
		mapRevision:     r.MapRevision,
		lastReflectedAt: r.LastReflectedAt,
		revision:        r.Revision,
	}
}

// Start は、公開の処理を始めるための範囲と見られる人（設計書の「公開する・反映する」の入力）。
type Start struct {
	Scope Scope
	// Roots は scope=selected のときの元の動画。1つ以上要る。scope=all では見ない。
	Roots []video.ID
	// Viewer が passphrase のとき、NewPassphrase が true か合言葉がまだ無ければ、合言葉を新しく作る。
	Viewer        Viewer
	NewPassphrase bool
}

// ValidateStart は、範囲と見られる人の検査（設計書の検査順の「範囲と見る人」）。状態を見ないので、記録を読む前に呼べる。
func ValidateStart(in Start) error {
	if _, err := ParseScope(string(in.Scope)); err != nil {
		return err
	}

	if in.Scope == ScopeSelected && len(in.Roots) == 0 {
		return ErrInvalidRootVideoIDs
	}

	_, err := ParseViewer(string(in.Viewer))

	return err
}

// Start は公開の処理を始める。遷移「unpublished → preparing（公開する）」か「published → updating（反映する）」で進め、
// 新しい run_id を付ける。合言葉を作ったときはその合言葉を返す（作らなければ空）。合言葉は保存せず、呼び手が1度だけ示す。
// 合言葉は見られる人を link にしても消さない（もう一度 passphrase にしたとき、作り直さずに前の合言葉で見られる）。
func (p *Publication) Start(in Start) (string, error) {
	if err := ValidateStart(in); err != nil {
		return "", err
	}

	next, err := p.startedState()
	if err != nil {
		return "", err
	}

	plain := ""

	if in.Viewer == ViewerPassphrase && (in.NewPassphrase || p.passphrase == nil) {
		made, phrase, err := NewPassphrase()
		if err != nil {
			return "", err
		}

		plain, p.passphrase = made, &phrase
	}

	p.state = next
	p.scope = in.Scope
	p.roots = nil

	if in.Scope == ScopeSelected {
		p.roots = slices.Clone(in.Roots)
	}

	p.viewer = in.Viewer
	p.runID = NewRunID()
	p.revision++

	return plain, nil
}

// Rerun は、準備中か反映中で、今の run_id の依頼に取り消されたものがあるときに、新しい run_id で足りない依頼を作り直す
// （設計書の「公開する・反映する」の許可状態。状態は変えない）。準備中か反映中でなければ ErrInvalidTransition を返す。
func (p *Publication) Rerun() error {
	if !p.InProgress() {
		return ErrInvalidTransition
	}

	p.runID = NewRunID()
	p.revision++

	return nil
}

// SameSettings は、in が今の範囲・選んだ元の動画（順は見ない）・見られる人を変えず、合言葉の作り直しも頼まないかを返す。
// 準備中・反映中に送られた入力が設定を変えるなら、呼び手は始め直さずに断る（入力を黙って捨てないため。人が決めた（2026-12-09、PR #253 の質問で答えた））。
func (p *Publication) SameSettings(in Start) bool {
	if in.Scope != p.scope || in.Viewer != p.viewer || in.NewPassphrase {
		return false
	}

	if in.Scope != ScopeSelected {
		return true
	}

	return len(in.Roots) == len(p.roots) && !slices.ContainsFunc(in.Roots, func(id video.ID) bool {
		return !slices.Contains(p.roots, id)
	})
}

// Reflect は、run の公開の情報を mapRevision で置けたことを記録し、遷移「preparing → published（公開の情報を置けた）」か
// 「updating → published（公開の情報を置けた）」で公開中にする。run_id を外す。run が今の run_id でないか、準備中か反映中で
// なければ ErrInvalidTransition を返す（設計書の並行制御「公開の処理の各段階は、run_idが今のrun_idと等しいときだけ進める」）。
func (p *Publication) Reflect(run RunID, mapRevision int64, now time.Time) error {
	if !p.InProgress() || p.runID != run || mapRevision <= p.mapRevision {
		return ErrInvalidTransition
	}

	p.state = StatePublished
	p.runID = ""
	p.mapRevision = mapRevision
	p.lastReflectedAt = now
	p.revision++

	return nil
}

// ReplaceMap は、反映を待たずに公開の情報を mapRevision で置き直したことを記録する（30日後の掃除が公開中のプロジェクトの
// 動画を消すとき。設計書の「公開する・反映する・公開をやめる」の8）。状態と run_id は変えない。取り次ぎ役に公開の情報が
// あるとき（HasPublicMap）でなければ ErrInvalidTransition を返す。
func (p *Publication) ReplaceMap(mapRevision int64) error {
	if !p.HasPublicMap() || mapRevision <= p.mapRevision {
		return ErrInvalidTransition
	}

	p.mapRevision = mapRevision
	p.revision++

	return nil
}

// Unpublish は公開をやめる。遷移「published → stopping」「preparing → stopping」「updating → stopping」（公開をやめる）で
// 進め、新しい run_id を付ける（古い run の依頼が後で完了しても次の段階へ進まないように）。公開をやめている間に呼ぶと、状態を
// 変えずに新しい run_id にする（止まった依頼を作り直す。設計書の「公開をやめる」の許可状態）。公開していなければ
// ErrInvalidTransition を返す。
func (p *Publication) Unpublish() error {
	if p.state == StateUnpublished {
		return ErrInvalidTransition
	}

	p.state = StateStopping
	p.runID = NewRunID()
	p.revision++

	return nil
}

// FinishUnpublish は、run の公開の情報を mapRevision で消し、非公開にする依頼が全て完了したことを記録し、遷移
// 「stopping → unpublished（公開をやめ終えた）」で公開していないにする。run_id と最後に反映した時刻を外す（最後に反映した一覧も
// 消えるので、公開していない行に前の日時を出さない。次の公開でまだ置けていないことの目印にもする。人が決めた（2026-12-09、
// PR #257 の質問で答えた））。公開をやめていないか、run が今の run_id で
// ないか、mapRevision が置いた版より古ければ ErrInvalidTransition を返す。
func (p *Publication) FinishUnpublish(run RunID, mapRevision int64) error {
	if p.state != StateStopping || p.runID != run || mapRevision < p.mapRevision {
		return ErrInvalidTransition
	}

	p.state = StateUnpublished
	p.runID = ""
	p.mapRevision = mapRevision
	p.lastReflectedAt = time.Time{}
	p.revision++

	return nil
}

// Stopping は、公開をやめている途中かを返す。
func (p *Publication) Stopping() bool {
	return p.state == StateStopping
}

// InProgress は、公開の処理（準備中か反映中）が進んでいるかを返す。
func (p *Publication) InProgress() bool {
	return p.state == StatePreparing || p.state == StateUpdating
}

// HasPublicMap は、取り次ぎ役に置いた公開の情報があるか（公開中か反映中）を返す。
func (p *Publication) HasPublicMap() bool {
	return p.state == StatePublished || p.state == StateUpdating
}

// BlocksProjectDelete は、プロジェクトを削除できない状態（準備中・反映中・公開をやめている）かを返す
// （本体の設計書の「プロジェクトを削除する」の許可状態）。
func (p *Publication) BlocksProjectDelete() bool {
	return p.state == StatePreparing || p.state == StateUpdating || p.state == StateStopping
}

// NextMapRevision は、次に置く公開の情報の revision（公開の処理ごとに1増える）。答えが届かなかったときは同じ値で送り直す。
func (p *Publication) NextMapRevision() int64 { return p.mapRevision + 1 }

// ProjectID はプロジェクトの ID を返す。
func (p *Publication) ProjectID() project.ID { return p.projectID }

// State は公開の状態を返す。
func (p *Publication) State() State { return p.state }

// Scope は載せる範囲を返す。
func (p *Publication) Scope() Scope { return p.scope }

// Roots は scope=selected のときの元の動画を返す。
func (p *Publication) Roots() []video.ID { return slices.Clone(p.roots) }

// Viewer は見られる人を返す。
func (p *Publication) Viewer() Viewer { return p.viewer }

// Passphrase は合言葉の塩付きのハッシュを返す。まだ作っていなければ false を返す。
func (p *Publication) Passphrase() (Passphrase, bool) {
	if p.passphrase == nil {
		return Passphrase{}, false
	}

	return *p.passphrase, true
}

// Slug は公開ページの住所の一部を返す。
func (p *Publication) Slug() Slug { return p.slug }

// RunID は進んでいる公開の処理の ID を返す。無ければ空。
func (p *Publication) RunID() RunID { return p.runID }

// MapRevision は置いた公開の情報の版を返す。
func (p *Publication) MapRevision() int64 { return p.mapRevision }

// LastReflectedAt は最後に反映した時刻を返す。反映していなければゼロ。
func (p *Publication) LastReflectedAt() time.Time { return p.lastReflectedAt }

// Revision は版を返す。
func (p *Publication) Revision() int64 { return p.revision }

// Targets は、載せる動画を videos（プロジェクトの動画）から選ぶ（設計書の「公開する・反映する・公開をやめる」の2）。
// 載せるのは完了の動画で、範囲が選んだ元の動画のときは、その元の動画と子孫に限る。並びは videos の順のまま。
func (p *Publication) Targets(videos []*video.Video) []*video.Video {
	parents := make(map[video.ID]video.ID, len(videos))
	for _, v := range videos {
		if cut, ok := v.Cut(); ok {
			parents[v.ID()] = cut.ParentID
		}
	}

	var targets []*video.Video

	for _, v := range videos {
		if v.State() == video.StateReady && (p.scope == ScopeAll || p.descends(parents, v.ID())) {
			targets = append(targets, v)
		}
	}

	return targets
}

// startedState は、公開の処理を始めた後の状態を返す。始められない状態なら ErrInvalidTransition を返す。
func (p *Publication) startedState() (State, error) {
	switch p.state {
	case StateUnpublished:
		return StatePreparing, nil
	case StatePublished:
		return StateUpdating, nil
	case StatePreparing, StateUpdating, StateStopping:
	}

	return "", ErrInvalidTransition
}

// descends は、id の動画が選んだ元の動画か、その子孫かを返す。親をたどり、選んだ元の動画に着けば範囲に入る。
// 付け替えの検査が循環を防ぐが、循環があっても動画の本数で止まる。
func (p *Publication) descends(parents map[video.ID]video.ID, id video.ID) bool {
	for range len(parents) + 1 {
		if slices.Contains(p.roots, id) {
			return true
		}

		parent, ok := parents[id]
		if !ok {
			return false
		}

		id = parent
	}

	return false
}

// PublishedVideo は、最後に反映した動画の1本（表 published_videos の1行）。
type PublishedVideo struct {
	VideoID         video.ID
	YouTubeVideoID  youtubeupload.ID
	Title           string
	ContentRevision int64
	ReflectedAt     time.Time
}
