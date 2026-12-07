package usecase

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
)

// appToolTimeout は、道具が答えるまでの上限（設計書の「どの道具も40秒までに答える」。Codex の道具の呼出しの既定の待ち時間は60秒）。
const appToolTimeout = 40 * time.Second

// アプリの道具の誤りのコード（設計書の「作成のAIにアプリの道具を提供する」のエラーと終了値）。
const (
	AppToolCodeOutsideFolder   = "OUTSIDE_FOLDER"
	AppToolCodeNotRunning      = "NOT_RUNNING"
	AppToolCodeUnauthorized    = "UNAUTHORIZED"
	AppToolCodeInvalidArgument = "INVALID_ARGUMENT"
	AppToolCodeStepFailed      = "STEP_FAILED"
)

var appToolErrorCodes = []struct {
	err  error
	code string
}{
	{err: ErrAppToolUnauthorized, code: AppToolCodeUnauthorized},
	{err: ErrAppToolNotRunning, code: AppToolCodeNotRunning},
	{err: agentconnection.ErrInvalidTool, code: AppToolCodeInvalidArgument},
	{err: agentconnection.ErrInvalidSection, code: AppToolCodeInvalidArgument},
	{err: agentconnection.ErrInvalidDeck, code: AppToolCodeInvalidArgument},
	{err: agentconnection.ErrInvalidTitle, code: AppToolCodeInvalidArgument},
	{err: agentconnection.ErrInvalidScenes, code: AppToolCodeInvalidArgument},
	{err: agentconnection.ErrInvalidPage, code: AppToolCodeInvalidArgument},
	{err: ErrOutsideFolder, code: AppToolCodeOutsideFolder},
}

// CallAppToolInput は、作成の AI の道具の呼出し。引数はキーが無ければ nil。
type CallAppToolInput struct {
	Key       string
	RequestID string
	Tool      string
	Section   *string
	Deck      *string
	Title     *string
	Scenes    *string
	Page      *int64
}

// AppToolContent は、道具の答えの内容1つ。Image が空でなければ JPEG の画像、空なら Text の文。
type AppToolContent struct {
	Text  string
	Image []byte
}

// AppToolOutput は、道具の答え。
type AppToolOutput struct {
	Content []AppToolContent
}

// AppToolUsecase は、作成の AI に渡したアプリの道具の呼出しに答える（設計書の「作成のAIにアプリの道具を提供する」）。
type AppToolUsecase struct {
	sessions AppToolSessionReader
	requests RequestQueueRepository
	logs     RequestLogRepository
	folders  FolderClient
	decks    MotionDeckClient
	now      func() time.Time
}

// NewAppToolUsecase は AppToolUsecase を作る。sessions は、作成の処理役が今のセッションに渡した鍵と出力先を読む。
func NewAppToolUsecase(
	sessions AppToolSessionReader,
	requests RequestQueueRepository,
	logs RequestLogRepository,
	folders FolderClient,
	decks MotionDeckClient,
) *AppToolUsecase {
	return &AppToolUsecase{
		sessions: sessions, requests: requests, logs: logs, folders: folders, decks: decks, now: time.Now,
	}
}

// Call は、鍵・依頼が作成中か・道具の名前・引数の形・フォルダが出力先の中か、の順に確かめて道具を動かす。
// 鍵が合えば、結果と命令の出力をその依頼のログに残す。誤りのコードは AppToolErrorCode で決める。
func (uc *AppToolUsecase) Call(ctx context.Context, in CallAppToolInput) (*AppToolOutput, error) {
	sess := uc.sessions.AppToolSession()
	if sess.Key == "" || subtle.ConstantTimeCompare([]byte(in.Key), []byte(sess.Key)) != 1 ||
		in.RequestID != sess.RequestID.String() {
		return nil, ErrAppToolUnauthorized
	}

	out, err := uc.check(ctx, sess, in)

	uc.log(ctx, sess.RequestID, in.Tool, commandOutput(in.Tool, out), err)

	if err != nil {
		return nil, err
	}

	return out, nil
}

// AppToolErrorCode は、Call の誤りを、作成の AI に返すコードにする。表にない誤りは命令の失敗（STEP_FAILED）にする。
func AppToolErrorCode(err error) string {
	for _, m := range appToolErrorCodes {
		if errors.Is(err, m.err) {
			return m.code
		}
	}

	return AppToolCodeStepFailed
}

// check は、鍵の後の検査（依頼が作成中か・道具の名前・引数の形）をして、道具を動かす。
func (uc *AppToolUsecase) check(ctx context.Context, sess AppToolSession, in CallAppToolInput) (*AppToolOutput, error) {
	r, err := uc.requests.FindByID(ctx, sess.RequestID)
	if err != nil {
		return nil, fmt.Errorf("find request: %w", err)
	}

	if r.State() != request.StateRunning {
		return nil, ErrAppToolNotRunning
	}

	call, err := agentconnection.NewAppToolCall(in.Tool, agentconnection.AppToolArguments{
		Section: in.Section, Deck: in.Deck, Title: in.Title, Scenes: in.Scenes, Page: in.Page,
	})
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, appToolTimeout)
	defer cancel()

	if call.Tool() == agentconnection.AppToolGuide {
		return uc.guide(ctx, call)
	}

	// deck_ の道具は、フォルダが出力先の中か（シンボリックリンクを解いた実体）を確かめてから動かす
	deck, err := uc.folders.ResolveInside(ctx, sess.Folder, call.Deck())
	if err != nil {
		return nil, fmt.Errorf("resolve deck: %w", err)
	}

	return uc.runDeck(ctx, call, deck)
}

func (uc *AppToolUsecase) guide(ctx context.Context, call *agentconnection.AppToolCall) (*AppToolOutput, error) {
	text, err := uc.decks.Guide(ctx, call.Section())
	if err != nil {
		return nil, fmt.Errorf("read guide: %w", err)
	}

	return textOutput(text), nil
}

func (uc *AppToolUsecase) runDeck(
	ctx context.Context,
	call *agentconnection.AppToolCall,
	deck string,
) (*AppToolOutput, error) {
	var (
		text string
		err  error
	)

	switch call.Tool() {
	case agentconnection.AppToolDeckInit:
		text, err = uc.decks.InitDeck(ctx, deck, call.Title())
	case agentconnection.AppToolDeckCheck:
		text, err = uc.decks.CheckDeck(ctx, deck)
	case agentconnection.AppToolDeckStill:
		stills, stillErr := uc.decks.StillDeck(ctx, deck, call.Scenes(), call.Page())
		if stillErr != nil {
			return nil, fmt.Errorf("%s: %w", call.Tool(), stillErr)
		}

		return stillOutput(stills, call.Page()), nil

	case agentconnection.AppToolGuide:
		return uc.guide(ctx, call)
	}

	if err != nil {
		return nil, fmt.Errorf("%s: %w", call.Tool(), err)
	}

	return textOutput(text), nil
}

// log は、道具の呼出しの結果を依頼のログに1行残す（設計書の「命令の出力はrequest_logsに残す」）。
// 成功したら命令の出力を ok の後ろにつなげる。長さは requestlog.New が、ほかのログと同じ上限で切る。
// 書けなくても道具の答えは変えない。
func (uc *AppToolUsecase) log(ctx context.Context, id request.ID, tool, output string, callErr error) {
	level, message := requestlog.LevelInfo, "app_tool "+tool+": ok"
	if output != "" {
		message += ": " + output
	}

	if callErr != nil {
		level, message = requestlog.LevelWarn, "app_tool "+tool+": "+AppToolErrorCode(callErr)+": "+callErr.Error()
	}

	l, err := requestlog.New(id, level, message, uc.now())
	if err != nil {
		return
	}

	//nolint:errcheck // ログの1行で、書けなくても道具の答えは変わらないので返す
	_ = uc.logs.Append(context.WithoutCancel(ctx), l)
}

// commandOutput は、ログに残す命令の出力を返す。deck_ の道具は答えの文（deck_still は静止画の並び）で、
// guide は命令ではなく説明の文なので残さない。
func commandOutput(tool string, out *AppToolOutput) string {
	if out == nil || len(out.Content) == 0 || tool == string(agentconnection.AppToolGuide) {
		return ""
	}

	return out.Content[0].Text
}

func textOutput(text string) *AppToolOutput {
	return &AppToolOutput{Content: []AppToolContent{{Text: text}}}
}

// stillOutput は、静止画の並びと続きの取り方を書いた文と、並べた画像を返す。
func stillOutput(s *DeckStills, page int) *AppToolOutput {
	first := (page-1)*agentconnection.StillsPerPage + 1

	var b strings.Builder

	if len(s.Labels) == 0 {
		fmt.Fprintf(&b, "静止画は %d 枚で、page %d には無い。", s.Total, page)
	} else {
		fmt.Fprintf(&b, "静止画 %d〜%d 枚目（全 %d 枚）。1枚の画像に左上から右へ2列×3段で並べた。\n",
			first, first+len(s.Labels)-1, s.Total)

		for i, label := range s.Labels {
			fmt.Fprintf(&b, "%d: %s\n", first+i, label)
		}

		if first+len(s.Labels)-1 < s.Total {
			fmt.Fprintf(&b, "続きは page %d で取る。", page+1)
		}
	}

	out := &AppToolOutput{Content: []AppToolContent{{Text: strings.TrimSpace(b.String())}}}
	for _, img := range s.Images {
		out.Content = append(out.Content, AppToolContent{Image: img})
	}

	return out
}
