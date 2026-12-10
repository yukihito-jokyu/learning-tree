package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// CreateRequestInput は、作成キューに入れる依頼を作るときの入力（設計書の「作成キューに入れる依頼を作る」）。
// 今受ける kind は root（元の動画）・derive（派生）・instruct_fix（指示での手直し）。Title・Description は root だけ、
// ParentVideoID・CutTimeMs・Term は derive だけ、VideoID・Instruction は instruct_fix だけで使い、ほかの kind では見ない。
// CutTimeMs は nil なら切り出し点が無いとして断る。
// Agent は nil なら設定の既定にする。Model は nil なら「指定しない」にする。
// DeviceID・ClientRequestID は、スマホから「スマホの操作を取り次ぐ」で頼んだときだけ入れ、PC の画面からは空にする。
// スマホからは Model を送らず、PC の設定のそのAIの既定にする。
type CreateRequestInput struct {
	Kind          string
	ProjectID     string
	TemplateID    string
	Title         string
	Description   string
	ParentVideoID string
	CutTimeMs     *int64
	Term          string
	VideoID       string
	Instruction   string
	Agent         *string
	Model         *string
	// DeviceID は取り次ぎ役が付けたスマホの ID、ClientRequestID はスマホが作った依頼の UUID
	DeviceID        string
	ClientRequestID string

	// source は、Create が DeviceID・ClientRequestID から決めた頼み手。依頼を作るときに使う
	source request.Source
}

// CreateRequestOutput は、作った依頼と動画の ID。Duplicate は、同じスマホが同じ client_request_id で前に頼んだ依頼を
// 返し、新しく作らなかったこと（設計書の「作成キューに入れる依頼を作る」の duplicate）。
type CreateRequestOutput struct {
	RequestID string
	VideoID   string
	Duplicate bool
}

// RequestOutput は、作成キューの一覧の1件（設計書の「記録を読み取る」の op=queue の依頼）。
// Agent・Model・Instruction・ErrorSummary は、無いときは空。Model の空は「指定しない」。
type RequestOutput struct {
	ID            string
	Kind          string
	State         string
	Title         string
	QueuePosition int64
	Revision      int64
	Origin        string
	Agent         string
	Model         string
	Instruction   string
	ErrorSummary  string
	CreatedAt     time.Time
	// Stage・StartedAt・LastLine は作成中の依頼だけに入れる（設計書の op=queue の stage・started_at と、PC の画面の作成の AI の最後の1行）。
	Stage     string
	StartedAt time.Time
	LastLine  string
	// ResetAt は、待ちの依頼の作成の AI が利用の上限に当たっているときの、上限が戻る時刻。当たっていなければゼロの値。
	ResetAt time.Time
}

// RequestListOutput は、作成キューの依頼の一覧。
type RequestListOutput struct {
	Items []RequestOutput
}

// ReorderRequestInput は、待ちの依頼の順番を隣の待ちの依頼と入れ替えるときの入力
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=move）。ExpectedRevision は画面が持っている版、Direction は up か down。
type ReorderRequestInput struct {
	RequestID        string
	ExpectedRevision int64
	Direction        string
}

// ReorderRequestOutput は、並べ替えた依頼の版と新しい待ちの並び。
type ReorderRequestOutput struct {
	Revision      int64
	QueuePosition int64
}

// UpdateRequestInput は、待ちの依頼の指示文の写しを置き換えるときの入力
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=edit_instruction）。ExpectedRevision は画面が持っている版。
type UpdateRequestInput struct {
	RequestID        string
	ExpectedRevision int64
	Instruction      string
}

// UpdateRequestOutput は、指示文を直した依頼の版と待ちの並び。
type UpdateRequestOutput struct {
	Revision      int64
	QueuePosition int64
}

// SwitchAgentRequestInput は、待ちの依頼の作成の AI を変えるときの入力
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=set_agent）。ExpectedRevision は画面が持っている版。
type SwitchAgentRequestInput struct {
	RequestID        string
	ExpectedRevision int64
	Agent            string
}

// SwitchAgentRequestOutput は、作成の AI を変えた依頼の版と待ちの並び。
type SwitchAgentRequestOutput struct {
	Revision      int64
	QueuePosition int64
}

// CancelRequestInput は、依頼を取り消すときの入力（設計書の「依頼を取り消す」）。
type CancelRequestInput struct {
	RequestID string
}

// CancelRequestOutput は、取り消した後の依頼の状態。すぐ取り消したら canceled、作成中を止め始めたら canceling。
type CancelRequestOutput struct {
	State string
}

// RetryRequestInput は、失敗した依頼をもう一度試すときの入力（設計書の「失敗した依頼をもう一度試す」）。
// DeviceID は、スマホから「スマホの操作を取り次ぐ」で頼んだときだけ入れ、PC の画面からは空にする。
type RetryRequestInput struct {
	RequestID string
	DeviceID  string
}

// RetryRequestOutput は、待ちに戻した依頼の新しい待ちの並び（今の最大 + 1）。
type RetryRequestOutput struct {
	QueuePosition int64
}

// RequestUsecase は作成の依頼の操作。
type RequestUsecase struct {
	requests  RequestRepository
	sources   RequestSourceReader
	agents    AgentStateReader
	open      OpenRequestReader
	videos    VideoRepository
	projects  ProjectRepository
	templates TemplateRepository
	settings  AppSettingRepository
	tx        TxManager
	notifier  Notifier
	waker     QueueWaker
	progress  QueueProgressReader
	canceler  QueueCanceler
	folders   FolderClient
	models    AgentModelReader
	cues      DeckCueReader
	files     VideoFileClient
	now       func() time.Time
}

// RequestClients は、RequestUsecase が頼む作成の処理役と OS のフォルダ。
type RequestClients struct {
	// Waker は、依頼を足した後に作成の処理役を起こす。
	Waker QueueWaker
	// Progress は、一覧に入れる作成の処理役の様子を読む。
	Progress QueueProgressReader
	// Canceler は、取り消し中にした依頼の実行を止めるよう処理役に伝える。
	Canceler QueueCanceler
	// Folders は、取り消し済みにした依頼の作りかけのフォルダを消す。
	Folders FolderClient
	// Models は、頼むときに、選んだモデルが作成の AI の今の一覧にあるかを確かめるのに読む。
	Models AgentModelReader
	// Agents は、スマホから頼むときに、判定に使う作成の AI とつながっているかを読む。
	Agents AgentStateReader
	// Cues は、派生を頼むときに、切り出し元の字幕を読む。
	Cues DeckCueReader
	// Files は、指示での手直しを頼むときに、対象の動画の完了していない依頼の写しが残っていないかを読む。
	Files VideoFileClient
}

// RequestRecords は、RequestUsecase が読み書きする記録。
// 依頼を作るときは、動画・プロジェクト・テンプレート・設定の記録も使うので、引数を1つにまとめる。
type RequestRecords struct {
	Requests RequestRepository
	// Sources は、スマホから頼むときに、同じスマホの同じ client_request_id の依頼を探す。
	Sources RequestSourceReader
	// Open は、指示での手直しを頼むときに、対象の動画の進行中の依頼を読む。
	Open      OpenRequestReader
	Videos    VideoRepository
	Projects  ProjectRepository
	Templates TemplateRepository
	Settings  AppSettingRepository
}

// NewRequestUsecase は RequestUsecase を作る。
func NewRequestUsecase(
	records RequestRecords,
	tx TxManager,
	notifier Notifier,
	clients RequestClients,
) *RequestUsecase {
	return &RequestUsecase{
		requests:  records.Requests,
		sources:   records.Sources,
		open:      records.Open,
		videos:    records.Videos,
		projects:  records.Projects,
		templates: records.Templates,
		settings:  records.Settings,
		tx:        tx,
		notifier:  notifier,
		waker:     clients.Waker,
		agents:    clients.Agents,
		progress:  clients.Progress,
		canceler:  clients.Canceler,
		folders:   clients.Folders,
		models:    clients.Models,
		cues:      clients.Cues,
		files:     clients.Files,
		now:       time.Now,
	}
}

// Create は、依頼を作って作成キューに入れる（設計書の「作成キューに入れる依頼を作る」）。kind ごとに作り方を分ける。
// 作った後は、どの kind でも、確定の後に作成キューとマップが変わったことを知らせ、処理役を起こす。
// スマホから頼んだときも PC の画面が取り直せるようにするため。
// スマホから頼んだとき（DeviceID がある）は、先に同じスマホの同じ client_request_id の依頼を探し、あればそれを返して作らない。
// 続けて判定に使う作成の AI とつながっているかを確かめ、つながっていなければ ErrAgentOffline を返す（設計書の「スマホの操作を
// 取り次ぐ」の検査順で、AI の接続は境界の検査より先）。重複を AI の接続より先に見るのは、答えを受け取れなかったスマホの送り直しを、
// その間に AI が切れても前の依頼で答えるため（人が決めた（2026-12-10、PR #270 の質問で答えた））。
func (uc *RequestUsecase) Create(ctx context.Context, in CreateRequestInput) (*CreateRequestOutput, error) {
	kind, err := request.ParseKind(in.Kind)
	if err != nil {
		return nil, err
	}

	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	if in.DeviceID != "" {
		duplicate, phoneIn, phoneErr := uc.preparePhone(ctx, in)
		if phoneErr != nil {
			return nil, phoneErr
		}

		if duplicate != nil {
			return duplicate, nil
		}

		in = phoneIn
	}

	var out *CreateRequestOutput

	switch kind {
	case request.KindDeriveCreate:
		out, err = uc.createDerive(ctx, projectID, in)
	case request.KindInstructFix:
		out, err = uc.createInstructFix(ctx, projectID, in)
	default:
		out, err = uc.createRoot(ctx, projectID, in)
	}

	if err != nil {
		return nil, err
	}

	// トランザクションの中で同じ組の依頼が見つかったときは、何も足していないので知らせない
	if out.Duplicate {
		return out, nil
	}

	uc.notifier.QueueChanged(ctx, out.RequestID)
	uc.notifier.MapChanged(ctx, projectID.String())
	uc.waker.Wake()

	return out, nil
}

// List は、作成キューの依頼を、取り消し済みを除いて待ちの並びの順で返す（設計書の「記録を読み取る」の op=queue）。記録は変えない。
func (uc *RequestUsecase) List(ctx context.Context) (*RequestListOutput, error) {
	queued, err := uc.requests.ListQueue(ctx)
	if err != nil {
		return nil, fmt.Errorf("list queue: %w", err)
	}

	progress := uc.progress.Progress()

	out := RequestListOutput{Items: make([]RequestOutput, 0, len(queued))}
	for _, q := range queued {
		r := q.Request
		out.Items = append(out.Items, withProgress(RequestOutput{
			ID:            r.ID().String(),
			Kind:          string(r.Kind()),
			State:         string(r.State()),
			Title:         q.Title,
			QueuePosition: r.QueuePosition(),
			Revision:      r.Revision(),
			Origin:        string(r.Origin()),
			Agent:         string(r.Agent()),
			Model:         r.Model(),
			Instruction:   r.Instruction(),
			ErrorSummary:  r.ErrorSummary(),
			CreatedAt:     r.CreatedAt(),
		}, r, progress))
	}

	return &out, nil
}

// withProgress は、一覧の1件に作成の処理役の様子を入れる。作成中なら段階・始めた時刻・最後の1行を、待ちで作成の AI が
// 上限に当たっていれば戻る時刻を入れる。処理役がまだその依頼を始めていなければ、段階は台本にする。
func withProgress(out RequestOutput, r *request.Request, p QueueProgress) RequestOutput {
	switch r.State() {
	case request.StateRunning:
		out.Stage = string(request.StageScript)
		out.StartedAt = r.StartedAt()

		if p.RequestID == r.ID() {
			out.Stage = string(p.Stage)
			out.LastLine = p.LastLine
		}

	case request.StateWaiting:
		out.ResetAt = p.Limits[agentconnection.Agent(r.Agent())]
	case request.StateCanceling, request.StateDone, request.StateFailed, request.StateCanceled:
	}

	return out
}

// Reorder は、待ちの依頼の順番を、隣の待ちの依頼と入れ替える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=move）。
// 入力だけで決まる検査（ID の形・向き）を先にし、1つのトランザクションの中で、依頼の有無、待ちか、版の一致、隣の待ちの有無の順に確かめて、
// 2件の待ちの並びを入れ替える。2件は ID の小さい行から先に書く（設計書の並行制御「待ちの依頼の順番・指示文・状態」の取得順序）。
// 待ちでないときと隣に待ちが無いときは今の状態を付けた *StateConflictError、版が違うときは ErrRevisionConflict を返す。
// 処理役が同時に取り出したときは、先にコミットした方の状態から判定する（取り出された依頼は待ちでなくなり、隣にも数えない）。
// 確定の後に、作成キューが変わったことを知らせる。スマホから並べ替えたときも PC の画面が取り直せるようにするため。
func (uc *RequestUsecase) Reorder(ctx context.Context, in ReorderRequestInput) (*ReorderRequestOutput, error) {
	id, err := request.ParseID(in.RequestID)
	if err != nil {
		return nil, err
	}

	direction, err := request.ParseDirection(in.Direction)
	if err != nil {
		return nil, err
	}

	return editWaiting(ctx, uc, id, func(ctx context.Context) (*ReorderRequestOutput, error) {
		return uc.swapWithNeighbor(ctx, id, in.ExpectedRevision, direction)
	})
}

// Update は、待ちの依頼の指示文の写しを置き換える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=edit_instruction）。
// 入力だけで決まる検査（ID の形・指示文の文字数）を先にし、1つのトランザクションの中で、依頼の有無、待ちか、版の一致の順に確かめて書く。
// 待ちでないときは今の状態を付けた *StateConflictError、版が違うときは ErrRevisionConflict を返す。
// 処理役が同時に取り出したときは、先にコミットした方の状態から判定する。書き込みは待ちのままのときだけ行うので、
// 読んだ後に取り出されても、作成中の依頼の指示文は変わらない。
// 確定の後に、作成キューが変わったことを知らせる。スマホから直したときも PC の画面が取り直せるようにするため。
func (uc *RequestUsecase) Update(ctx context.Context, in UpdateRequestInput) (*UpdateRequestOutput, error) {
	id, err := request.ParseID(in.RequestID)
	if err != nil {
		return nil, err
	}

	if err = request.ValidateInstruction(in.Instruction); err != nil {
		return nil, err
	}

	return editWaiting(ctx, uc, id, func(ctx context.Context) (*UpdateRequestOutput, error) {
		return uc.editInstruction(ctx, id, in.ExpectedRevision, in.Instruction)
	})
}

// SwitchAgent は、待ちの依頼の作成の AI を Claude Code か Codex に変える
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=set_agent）。
// 入力だけで決まる検査（ID の形・AI の値）を先にし、1つのトランザクションの中で、依頼の有無、作成の AI が要る種類か、
// 待ちか、版の一致の順に確かめて書く。作成の AI が要らない種類は request.ErrInvalidAgent、待ちでないときは今の状態を付けた
// *StateConflictError、版が違うときは ErrRevisionConflict を返す。書き込みは待ちのままのときだけ行うので、
// 読んだ後に処理役が取り出しても、作成中の依頼の AI は変わらない。選んだ AI とつながっているかは見ない
// （つながらなければ待ちのまま残す。設計書の判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
// 同じ更新で、モデルを新しい AI の設定の既定（保存していないか空の文字列なら「指定しない」）に戻す。
// 確定の後に、作成キューが変わったことを知らせる。
func (uc *RequestUsecase) SwitchAgent(
	ctx context.Context,
	in SwitchAgentRequestInput,
) (*SwitchAgentRequestOutput, error) {
	// ID の誤りを先に返す（設計書の検査順は、項目の並びどおり）
	id, idErr := request.ParseID(in.RequestID)
	agent, agentErr := request.ParseAgent(in.Agent)

	switch {
	case idErr != nil:
		return nil, idErr
	case agentErr != nil:
		return nil, agentErr
	}

	return editWaiting(ctx, uc, id, func(ctx context.Context) (*SwitchAgentRequestOutput, error) {
		return uc.replaceAgent(ctx, id, in.ExpectedRevision, agent)
	})
}

// Cancel は、依頼を取り消す（設計書の「依頼を取り消す」）。ID の形を先に確かめ、1つのトランザクションの中で、依頼の有無、状態の順に
// 確かめる。待ちと失敗は取り消し済みにし、同じトランザクションで作成中の動画の行を消して、確定の後に作りかけのフォルダを消し、
// 作成キューとマップが変わったことを知らせる。作成中は取り消し中にし（実行枠は持ったまま）、確定の後に作成キューが変わったことを
// 知らせて、処理役へ止めるよう伝える。取り消し済みにするのは処理役が止まった後（QueueWorker）。
// 取り消し中への送り直しは、記録を変えず、知らせも止める指示も送らずに canceling を返す（二重に止めない）。
// 完了と取り消し済みは、今の状態を付けた *StateConflictError を返す。
// 状態は版を見た条件付きの更新で書くので、読んだ後に処理役が先に状態を変えていたら ErrRevisionConflict を返し、記録を変えない。
func (uc *RequestUsecase) Cancel(ctx context.Context, in CancelRequestInput) (*CancelRequestOutput, error) {
	id, err := request.ParseID(in.RequestID)
	if err != nil {
		return nil, err
	}

	var (
		r       *request.Request
		changed bool
		folder  string
	)

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		var txErr error

		r, txErr = uc.requests.FindByID(ctx, id)
		if txErr != nil {
			return fmt.Errorf("find request: %w", txErr)
		}

		if r.State() == request.StateCanceling {
			return nil
		}

		if txErr = r.Cancel(uc.now()); txErr != nil {
			return &StateConflictError{CurrentState: string(r.State())}
		}

		if txErr = uc.requests.UpdateState(ctx, r); txErr != nil {
			return fmt.Errorf("cancel request: %w", txErr)
		}

		changed = true

		if r.State() != request.StateCanceled {
			return nil
		}

		folder, txErr = discardMakingVideo(ctx, uc.projects, uc.videos, r)

		return txErr
	})
	if err != nil {
		return nil, err
	}

	if changed {
		uc.notifier.QueueChanged(ctx, id.String())
	}

	switch {
	case changed && r.State() == request.StateCanceling:
		uc.canceler.Cancel(id)
	case r.State() == request.StateCanceled:
		uc.notifier.MapChanged(ctx, r.ProjectID().String())
		removeLeftFolder(ctx, uc.folders, folder)
	}

	return &CancelRequestOutput{State: string(r.State())}, nil
}

// Retry は、失敗した依頼を待ちに戻し、待ちの並びを今の最大 + 1 にする（設計書の「失敗した依頼をもう一度試す」）。
// ID の形を先に確かめ、1つのトランザクションの中で、依頼の有無、失敗か、の順に確かめて、待ちの並びの最大を読み、状態を書く。
// 失敗でなければ今の状態を付けた *StateConflictError を返す（送り直しの2回目は、既に待ちなので二重に並ばない）。
// 状態は版を見た条件付きの更新で書くので、読んだ後にほかの操作（スマホからの取り消しなど）が先に状態を変えていたら
// ErrRevisionConflict を返し、記録を変えない。作成中の動画の行は失敗の間も残しているので、動画の行は変えない。
// 確定の後に、作成キューと、マップ（帯の「失敗」が外れる）が変わったことを知らせ、取り出せるように処理役を起こす。
// 失敗かを確かめた後に、対象の動画が要る種類（request.NeedsTargetVideo）の対象の動画か、派生の作成の切り出し元が
// 無いか削除済みなら ErrParentDeleted を返し、記録を変えない（断って待ちの依頼を残さないことは、人が決めた（2026-12-08、#215））。
// スマホからのもう一度試す（DeviceID がある）は、依頼があることを確かめた後、状態より先に、その依頼の作成の AI とつながっているかを
// 確かめ、つながっていなければ ErrAgentOffline を返す（設計書の「スマホの操作を取り次ぐ」の許可状態と検査順。依頼の AI は依頼を
// 読まないと分からないので、依頼の有無だけは先に見る。AI を使わない依頼は確かめない。人が決めた（2026-12-10、PR #276 の質問で答えた））。
func (uc *RequestUsecase) Retry(ctx context.Context, in RetryRequestInput) (*RetryRequestOutput, error) {
	id, err := request.ParseID(in.RequestID)
	if err != nil {
		return nil, err
	}

	var (
		position  int64
		projectID string
	)

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		r, txErr := uc.requests.FindByID(ctx, id)
		if txErr != nil {
			return fmt.Errorf("find request: %w", txErr)
		}

		if txErr = uc.checkRetryable(ctx, r, in); txErr != nil {
			return txErr
		}

		maxPosition, txErr := uc.requests.MaxQueuePosition(ctx)
		if txErr != nil {
			return fmt.Errorf("find max queue position: %w", txErr)
		}

		if txErr = r.Retry(maxPosition + 1); txErr != nil {
			return &StateConflictError{CurrentState: string(r.State())}
		}

		if txErr = uc.requests.UpdateState(ctx, r); txErr != nil {
			return fmt.Errorf("retry request: %w", txErr)
		}

		position = r.QueuePosition()
		projectID = r.ProjectID().String()

		return nil
	})
	if err != nil {
		return nil, err
	}

	uc.notifier.QueueChanged(ctx, id.String())
	uc.notifier.MapChanged(ctx, projectID)
	uc.waker.Wake()

	return &RetryRequestOutput{QueuePosition: position}, nil
}

// checkRetryable は、もう一度試せるかを、スマホからなら作成の AI の接続、失敗か、対象の動画が残っているか、の順に確かめる。
func (uc *RequestUsecase) checkRetryable(ctx context.Context, r *request.Request, in RetryRequestInput) error {
	if in.DeviceID != "" && r.NeedsAgent() && !uc.agents.Connected(agentconnection.Agent(r.Agent())) {
		return ErrAgentOffline
	}

	if r.State() != request.StateFailed {
		return &StateConflictError{CurrentState: string(r.State())}
	}

	return uc.checkParentKept(ctx, r)
}

// preparePhone は、スマホからの依頼の頼み手を決め、同じ組の依頼があればそれを返す（duplicate）。無ければ、判定に使う作成の AI
// （頼んだ AI か設定の既定）とつながっているかを確かめ、AI とモデルを決めた入力を返す。モデルはスマホから受けず、PC の設定の
// そのAIの既定にし（無いか空なら指定しない）、PC の画面から送った値と同じ決まりで照らす（設計書の「作成キューに入れる依頼を作る」の
// model）。
func (uc *RequestUsecase) preparePhone(
	ctx context.Context,
	in CreateRequestInput,
) (*CreateRequestOutput, CreateRequestInput, error) {
	source, err := request.NewPhoneSource(in.DeviceID, in.ClientRequestID)
	if err != nil {
		return nil, in, err
	}

	duplicate, found, err := uc.findDuplicate(ctx, source)
	if err != nil {
		return nil, in, err
	}

	if found {
		return &duplicate, in, nil
	}

	if in.Model != nil {
		return nil, in, request.ErrInvalidModel
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, in, fmt.Errorf("list app settings: %w", err)
	}

	agent, err := request.ResolveAgent(in.Agent, findSetting(settings, appsetting.KeyDefaultAgent))
	if err != nil {
		return nil, in, err
	}

	if !uc.agents.Connected(agentconnection.Agent(agent)) {
		return nil, in, ErrAgentOffline
	}

	chosen := string(agent)
	in.Agent = &chosen

	if model := findSetting(settings, appsetting.DefaultModelKey(chosen)); model != "" {
		in.Model = &model
	}

	in.source = source

	return nil, in, nil
}

// findDuplicate は、source のスマホが同じ client_request_id で頼んだ依頼があれば、その依頼と動画の ID と true を返す。
func (uc *RequestUsecase) findDuplicate(ctx context.Context, source request.Source) (CreateRequestOutput, bool, error) {
	r, err := uc.sources.FindBySource(ctx, source)
	if errors.Is(err, request.ErrNotFound) {
		return CreateRequestOutput{}, false, nil
	}

	if err != nil {
		return CreateRequestOutput{}, false, fmt.Errorf("find request by source: %w", err)
	}

	return CreateRequestOutput{RequestID: r.ID().String(), VideoID: r.VideoID().String(), Duplicate: true}, true, nil
}

// checkParentKept は、対象の動画が要る種類の依頼の対象の動画と、派生の作成ならその切り出し元が、残っているかを確かめる。
// どちらかが無いか削除済みなら ErrParentDeleted を返す。対象の動画が要らない種類なら何も確かめない。
func (uc *RequestUsecase) checkParentKept(ctx context.Context, r *request.Request) error {
	if !r.NeedsTargetVideo() {
		return nil
	}

	v, err := uc.findKept(ctx, r.VideoID())
	if err != nil {
		return err
	}

	if r.Kind() != request.KindDeriveCreate {
		return nil
	}

	cut, ok := v.Cut()
	if !ok {
		return nil
	}

	_, err = uc.findKept(ctx, cut.ParentID)

	return err
}

// findKept は、削除していない動画を取る。ID が空か、無いか、削除済みなら ErrParentDeleted を返す。
func (uc *RequestUsecase) findKept(ctx context.Context, id video.ID) (*video.Video, error) {
	if id == "" {
		return nil, ErrParentDeleted
	}

	v, err := uc.videos.FindByID(ctx, id)
	if errors.Is(err, video.ErrNotFound) {
		return nil, ErrParentDeleted
	}

	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	if v.State() == video.StateDeleted {
		return nil, ErrParentDeleted
	}

	return v, nil
}

// discardMakingVideo は、取り消し済みにした作成の依頼の、作成中の動画の行を消し、作りかけのフォルダの絶対パスを返す
// （遷移「waiting → canceled」「failed → canceled」「canceling → canceled」の後始末）。フォルダはトランザクションの外で消す。
// 動画を作らない依頼（書き出し。完了の動画の行とフォルダは消さない）と、動画を持たない依頼と、もう動画の行が無い依頼は、
// 何も消さずに空を返す。
func discardMakingVideo(
	ctx context.Context,
	projects ProjectRepository,
	videos VideoRepository,
	r *request.Request,
) (string, error) {
	if !r.MakesVideo() || r.VideoID() == "" {
		return "", nil
	}

	v, err := videos.FindByID(ctx, r.VideoID())
	if errors.Is(err, video.ErrNotFound) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("find video: %w", err)
	}

	p, err := projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return "", fmt.Errorf("find project: %w", err)
	}

	if err = videos.DeleteMaking(ctx, v.ID()); err != nil {
		return "", fmt.Errorf("delete making video: %w", err)
	}

	return filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName())), nil
}

// removeLeftFolder は、取り消し済みにした依頼の作りかけのフォルダを消す。folder が空なら何もしない。
// 記録は確定しているので、消せなくても取り消しは成り立つ。残ったフォルダは動画の行が無いので、ほかの依頼に使われない。
func removeLeftFolder(ctx context.Context, folders FolderClient, folder string) {
	if folder == "" {
		return
	}

	_ = folders.RemoveAll(ctx, folder) //nolint:errcheck // 確定の後の片付けで、失敗しても記録と答えは変わらない
}

// editWaiting は、待ちの依頼を変える edit を1つのトランザクションの中で流し、確定の後に、作成キューが変わったことを知らせる。
// 並べ替え・指示文の直し・AI の変更（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」）で共通の流れ。
// edit が失敗したら、ロールバックして知らせない。
func editWaiting[T any](
	ctx context.Context,
	uc *RequestUsecase,
	id request.ID,
	edit func(ctx context.Context) (*T, error),
) (*T, error) {
	var out *T

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		var txErr error

		out, txErr = edit(ctx)

		return txErr
	})
	if err != nil {
		return nil, err
	}

	uc.notifier.QueueChanged(ctx, id.String())

	return out, nil
}

// replaceAgent は、トランザクションの中で、依頼を取って確かめ、作成の AI を変えて保存する。
func (uc *RequestUsecase) replaceAgent(
	ctx context.Context,
	id request.ID,
	expectedRevision int64,
	agent request.Agent,
) (*SwitchAgentRequestOutput, error) {
	r, err := uc.requests.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find request: %w", err)
	}

	if err = r.CheckAgentSwitchable(); err != nil {
		if errors.Is(err, request.ErrInvalidTransition) {
			return nil, &StateConflictError{CurrentState: string(r.State())}
		}

		return nil, err
	}

	if r.Revision() != expectedRevision {
		return nil, ErrRevisionConflict
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	// モデルは新しい AI の設定の既定に戻す。保存していないか空の文字列なら「指定しない」（空）
	defaultModel := findSetting(settings, appsetting.DefaultModelKey(string(agent)))
	if err = r.SwitchAgent(agent, defaultModel); err != nil {
		return nil, err
	}

	if err = uc.requests.UpdateAgent(ctx, r); err != nil {
		return nil, fmt.Errorf("update request agent: %w", err)
	}

	return &SwitchAgentRequestOutput{Revision: r.Revision(), QueuePosition: r.QueuePosition()}, nil
}

// swapWithNeighbor は、トランザクションの中で、依頼を取って確かめ、隣の待ちの依頼と待ちの並びを入れ替えて保存する。
func (uc *RequestUsecase) swapWithNeighbor(
	ctx context.Context,
	id request.ID,
	expectedRevision int64,
	direction request.Direction,
) (*ReorderRequestOutput, error) {
	r, err := uc.requests.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find request: %w", err)
	}

	if err = r.CheckReorderable(); err != nil {
		return nil, &StateConflictError{CurrentState: string(r.State())}
	}

	if r.Revision() != expectedRevision {
		return nil, ErrRevisionConflict
	}

	neighbor, err := uc.requests.FindAdjacentWaiting(ctx, r.QueuePosition(), direction)
	if errors.Is(err, request.ErrNotFound) {
		return nil, &StateConflictError{CurrentState: string(r.State())}
	}

	if err != nil {
		return nil, fmt.Errorf("find adjacent waiting request: %w", err)
	}

	if err = r.SwapPosition(neighbor); err != nil {
		return nil, &StateConflictError{CurrentState: string(neighbor.State())}
	}

	first, second := r, neighbor
	if second.ID() < first.ID() {
		first, second = second, first
	}

	for _, changed := range []*request.Request{first, second} {
		if err = uc.requests.UpdatePosition(ctx, changed); err != nil {
			return nil, fmt.Errorf("update request position: %w", err)
		}
	}

	return &ReorderRequestOutput{Revision: r.Revision(), QueuePosition: r.QueuePosition()}, nil
}

// editInstruction は、トランザクションの中で、依頼を取って確かめ、指示文を置き換えて保存する。
func (uc *RequestUsecase) editInstruction(
	ctx context.Context,
	id request.ID,
	expectedRevision int64,
	instruction string,
) (*UpdateRequestOutput, error) {
	r, err := uc.requests.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find request: %w", err)
	}

	if err = r.CheckInstructionEditable(); err != nil {
		return nil, &StateConflictError{CurrentState: string(r.State())}
	}

	if r.Revision() != expectedRevision {
		return nil, ErrRevisionConflict
	}

	if err = r.EditInstruction(instruction); err != nil {
		return nil, err
	}

	if err = uc.requests.UpdateInstruction(ctx, r); err != nil {
		return nil, fmt.Errorf("update request instruction: %w", err)
	}

	return &UpdateRequestOutput{Revision: r.Revision(), QueuePosition: r.QueuePosition()}, nil
}

// findOpenProject は、依頼を入れるプロジェクトを読む。削除中なら、無いものとして project.ErrNotFound を返す（削除中は
// 一覧に出ず、開けない。依頼が入ると、公開の処理役が行を消せなくなるため。#259 からの引き継ぎ）。
func (uc *RequestUsecase) findOpenProject(ctx context.Context, projectID project.ID) (*project.Project, error) {
	p, err := uc.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	if p.Deleting() {
		return nil, fmt.Errorf("project %s is deleting: %w", projectID, project.ErrNotFound)
	}

	return p, nil
}

// newRootCreate は、記録を読んで、作成中の元の動画と待ちの依頼を作る（まだ保存しない）。
func (uc *RequestUsecase) newRootCreate(
	ctx context.Context,
	projectID project.ID,
	templateID template.ID,
	in CreateRequestInput,
) (*request.Request, *video.Video, error) {
	p, err := uc.findOpenProject(ctx, projectID)
	if err != nil {
		return nil, nil, err
	}

	t, err := uc.findTemplate(ctx, templateID)
	if err != nil {
		return nil, nil, err
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list app settings: %w", err)
	}

	agent, model, err := uc.resolveAgentModel(settings, in.Agent, in.Model)
	if err != nil {
		return nil, nil, err
	}

	previousTitle, err := uc.videos.LatestRootTitle(ctx, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("find latest root video: %w", err)
	}

	maxPosition, err := uc.requests.MaxQueuePosition(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("find max queue position: %w", err)
	}

	now := uc.now()

	v, err := video.NewRoot(projectID, in.Title, now)
	if err != nil {
		return nil, nil, err
	}

	r, err := request.NewRootCreate(request.RootCreate{
		Project:       p,
		Video:         v,
		Template:      t,
		Description:   in.Description,
		PreviousTitle: previousTitle,
		Agent:         agent,
		Model:         model,
		QueuePosition: maxPosition + 1,
		Source:        in.source,
	}, now)
	if err != nil {
		return nil, nil, err
	}

	return r, v, nil
}

// findTemplate は、id のテンプレートを取る。無いときは request.ErrInvalidTemplateID を返す。
func (uc *RequestUsecase) findTemplate(ctx context.Context, id template.ID) (*template.Template, error) {
	t, err := uc.templates.FindByID(ctx, id)
	if errors.Is(err, template.ErrNotFound) {
		return nil, request.ErrInvalidTemplateID
	}

	if err != nil {
		return nil, fmt.Errorf("find template: %w", err)
	}

	return t, nil
}

// checkRequestedAgent は、頼んだ作成の AI があれば、決まった値かを確かめる。無ければ（設定の既定にする）確かめない。
func checkRequestedAgent(agent *string) error {
	if agent == nil {
		return nil
	}

	_, err := request.ResolveAgent(agent, "")

	return err
}

// resolveAgentModel は、依頼の作成の AI とモデルを決める（設計書の「元の動画の作成を頼む」の2。派生も同じ決め方）。
// AI は頼んだものか設定の既定、モデルは頼んだものを、その AI の今の一覧か設定の既定と照らして決める。
func (uc *RequestUsecase) resolveAgentModel(
	settings []*appsetting.AppSetting,
	requestedAgent, requestedModel *string,
) (request.Agent, string, error) {
	agent, err := request.ResolveAgent(requestedAgent, findSetting(settings, appsetting.KeyDefaultAgent))
	if err != nil {
		return "", "", err
	}

	model, err := request.ResolveModel(
		requestedModel,
		modelValues(uc.models.Models(agentconnection.Agent(agent))),
		findSetting(settings, appsetting.DefaultModelKey(string(agent))),
	)
	if err != nil {
		return "", "", err
	}

	return agent, model, nil
}

// modelValues は、モデルの一覧の値を並べて返す。
func modelValues(models []agentconnection.Model) []string {
	values := make([]string, 0, len(models))
	for _, m := range models {
		values = append(values, m.Value())
	}

	return values
}

// createRoot は、元の動画の作成の依頼を作る（設計書の「元の動画の作成を頼む」）。
// 設計書の検査順（題 → 解説する内容 → テンプレート）のとおり、テンプレートは ID の形も題と内容の後に確かめる。入力だけで決まる検査を先にし、
// その後に1つのトランザクションの中で、プロジェクトとテンプレートを確かめ、作成中の動画と待ちの依頼を足す。
// テンプレートの ID の形が違うときと、テンプレートが無いときは、選べないものを選んだとして request.ErrInvalidTemplateID を返す。
func (uc *RequestUsecase) createRoot(
	ctx context.Context,
	projectID project.ID,
	in CreateRequestInput,
) (*CreateRequestOutput, error) {
	if err := video.ValidateTitle(in.Title); err != nil {
		return nil, err
	}

	if err := request.ValidateDescription(in.Description); err != nil {
		return nil, err
	}

	templateID, err := template.ParseID(in.TemplateID)
	if err != nil {
		return nil, request.ErrInvalidTemplateID
	}

	if err = checkRequestedAgent(in.Agent); err != nil {
		return nil, err
	}

	return uc.saveCreated(ctx, in.source, func(ctx context.Context) (*request.Request, *video.Video, error) {
		return uc.newRootCreate(ctx, projectID, templateID, in)
	})
}

// saveCreated は、1つのトランザクションの中で、build で作成中の動画と待ちの依頼を作って足す。
// 指示での手直しは動画を作らないので、build は動画に nil を返し、答えの動画の ID は依頼の対象の動画にする。
// スマホからの依頼は、トランザクションの中でも同じ組の依頼を探し、あれば足さずにそれを返す（前に探した後に、並んで届いた
// 送り直しが先に足したとき。一意の制約に当てて誤りにしないため）。
func (uc *RequestUsecase) saveCreated(
	ctx context.Context,
	source request.Source,
	build func(ctx context.Context) (*request.Request, *video.Video, error),
) (*CreateRequestOutput, error) {
	var out CreateRequestOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		if source.Origin() == request.OriginPhone {
			duplicate, found, findErr := uc.findDuplicate(ctx, source)
			if findErr != nil || found {
				out = duplicate

				return findErr
			}
		}

		created, txErr := uc.insertCreated(ctx, build)
		out = created

		return txErr
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// insertCreated は、build で作った作成中の動画と待ちの依頼を足し、その ID を返す。トランザクションの中で呼ぶ。
func (uc *RequestUsecase) insertCreated(
	ctx context.Context,
	build func(ctx context.Context) (*request.Request, *video.Video, error),
) (CreateRequestOutput, error) {
	r, v, err := build(ctx)
	if err != nil {
		return CreateRequestOutput{}, err
	}

	// 指示での手直しは動画を作らない（v は nil。完了の動画を直す）
	if v != nil {
		if err = uc.videos.Create(ctx, v); err != nil {
			return CreateRequestOutput{}, fmt.Errorf("create video: %w", err)
		}
	}

	if err = uc.requests.Create(ctx, r); err != nil {
		return CreateRequestOutput{}, fmt.Errorf("create request: %w", err)
	}

	return CreateRequestOutput{RequestID: r.ID().String(), VideoID: r.VideoID().String()}, nil
}
