package usecase

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// appToolTimeout は、道具が答えるまでの上限（設計書の「どの道具も40秒までに答える」。Codex の道具の呼出しの既定の待ち時間は60秒）。
const appToolTimeout = 40 * time.Second

// 声の道具（docs/detailed/voice の「声の道具：この依頼の声と使える声を返す（voice_list）」「声の道具：SSMLの区切りを確かめる（voice_plan）」）。
const (
	// maxAppToolText は、声の道具が返す文の上限（設計書の「返す文字は64KiBまで」）。
	maxAppToolText = 64 << 10
	// transcriptHeadLength は、voice_list で返す文字起こしの先頭の文字数。
	transcriptHeadLength = 40
)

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
	{err: agentconnection.ErrInvalidSSML, code: AppToolCodeInvalidArgument},
	{err: ErrOutsideFolder, code: AppToolCodeOutsideFolder},
	{err: ErrAppToolTTSNotReady, code: codeTTSNotReady},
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
	SSML      *string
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

// voiceList は、voice_list の答えの JSON。名前は設計書の項目のまま camelCase にする。
type voiceList struct {
	Current          string               `json:"current"`
	Recommended      voiceListRecommended `json:"recommended"`
	Engines          []voiceListEngine    `json:"engines"`
	Voices           []voiceListVoice     `json:"voices"`
	VoicevoxSpeakers *[]voiceListSpeaker  `json:"voicevoxSpeakers,omitempty"`
	Notes            []string             `json:"notes,omitempty"`
}

type voiceListRecommended struct {
	Engine string `json:"engine"`
	Clone  bool   `json:"clone"`
	Reason string `json:"reason"`
}

type voiceListEngine struct {
	Name  string `json:"name"`
	Ready bool   `json:"ready"`
	Clone bool   `json:"clone"`
}

type voiceListVoice struct {
	Name       string  `json:"name"`
	Seconds    float64 `json:"seconds"`
	CreatedAt  string  `json:"createdAt,omitempty"`
	Transcript string  `json:"transcript"`
}

type voiceListSpeaker struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Style  string `json:"style"`
	Credit string `json:"credit"`
}

// AppToolRecords は、AppToolUsecase が読み書きするアプリの記録。
type AppToolRecords struct {
	Requests RequestQueueRepository
	Projects ProjectRepository
	Settings AppSettingRepository
	Logs     RequestLogRepository
}

// AppToolClients は、AppToolUsecase が呼ぶ外とのつなぎ。TTS・Voicevox・Machine は声の道具が、VoiceUsecase と同じ部品を使う。
type AppToolClients struct {
	Folders  FolderClient
	Decks    MotionDeckClient
	TTS      LocalTTSClient
	Voicevox VoicevoxClient
	Machine  MachineClient
}

// AppToolUsecase は、作成の AI に渡したアプリの道具の呼出しに答える（設計書の「作成のAIにアプリの道具を提供する」）。
type AppToolUsecase struct {
	sessions AppToolSessionReader
	records  AppToolRecords
	clients  AppToolClients
	now      func() time.Time
}

// NewAppToolUsecase は AppToolUsecase を作る。sessions は、作成の処理役が今のセッションに渡した鍵と出力先を読む。
func NewAppToolUsecase(sessions AppToolSessionReader, records AppToolRecords, clients AppToolClients) *AppToolUsecase {
	return &AppToolUsecase{sessions: sessions, records: records, clients: clients, now: time.Now}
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
	r, err := uc.records.Requests.FindByID(ctx, sess.RequestID)
	if err != nil {
		return nil, fmt.Errorf("find request: %w", err)
	}

	if r.State() != request.StateRunning {
		return nil, ErrAppToolNotRunning
	}

	call, err := agentconnection.NewAppToolCall(in.Tool, agentconnection.AppToolArguments{
		Section: in.Section, Deck: in.Deck, Title: in.Title, Scenes: in.Scenes, Page: in.Page, SSML: in.SSML,
	})
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, appToolTimeout)
	defer cancel()

	switch call.Tool() {
	case agentconnection.AppToolGuide:
		return uc.guide(ctx, call)
	case agentconnection.AppToolVoiceList:
		return uc.voiceList(ctx, r)
	case agentconnection.AppToolVoicePlan:
		return uc.voicePlan(ctx, call)
	case agentconnection.AppToolDeckInit, agentconnection.AppToolDeckCheck, agentconnection.AppToolDeckStill:
	}

	// deck_ の道具は、フォルダが出力先の中か（シンボリックリンクを解いた実体）を確かめてから動かす
	deck, err := uc.clients.Folders.ResolveInside(ctx, sess.Folder, call.Deck())
	if err != nil {
		return nil, fmt.Errorf("resolve deck: %w", err)
	}

	return uc.runDeck(ctx, call, deck)
}

func (uc *AppToolUsecase) guide(ctx context.Context, call *agentconnection.AppToolCall) (*AppToolOutput, error) {
	text, err := uc.clients.Decks.Guide(ctx, call.Section())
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
		text, err = uc.clients.Decks.InitDeck(ctx, deck, call.Title())
	case agentconnection.AppToolDeckCheck:
		text, err = uc.clients.Decks.CheckDeck(ctx, deck)
	case agentconnection.AppToolDeckStill:
		stills, stillErr := uc.clients.Decks.StillDeck(ctx, deck, call.Scenes(), call.Page())
		if stillErr != nil {
			return nil, fmt.Errorf("%s: %w", call.Tool(), stillErr)
		}

		return stillOutput(stills, call.Page()), nil

	case agentconnection.AppToolGuide:
		return uc.guide(ctx, call)
	case agentconnection.AppToolVoiceList, agentconnection.AppToolVoicePlan:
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
	_ = uc.records.Logs.Append(context.WithoutCancel(ctx), l)
}

// commandOutput は、ログに残す命令の出力を返す。deck_ の道具は答えの文（deck_still は静止画の並び）で、
// guide は命令ではなく説明の文なので、voice_list は今の声の一覧で長く、録音の文字起こしを含むので残さない。
func commandOutput(tool string, out *AppToolOutput) string {
	if out == nil || len(out.Content) == 0 || tool == string(agentconnection.AppToolGuide) ||
		tool == string(agentconnection.AppToolVoiceList) {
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

// voiceList は、依頼のプロジェクトの声の参照と、勧めるエンジン・エンジンの準備・登録した声・VOICEVOX の話者を JSON の文で返す。
// 値は声の画面（VoiceUsecase.Page）と同じ部品から同じ形で読む。local-tts の doctor が失敗したら ErrAppToolTTSNotReady、
// VOICEVOX ENGINE が答えなければ話者を省いて notes に書く。性能を読めなければ声を作れない PC として勧める。
func (uc *AppToolUsecase) voiceList(ctx context.Context, r *request.Request) (*AppToolOutput, error) {
	p, err := uc.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	settings, err := uc.records.Settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	status, err := uc.clients.TTS.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAppToolTTSNotReady, err)
	}

	rec := uc.recommend(ctx)
	sel := voice.FromSettings(p.Voice(), findSetting(settings, appsetting.KeyVoicevoxURL))

	l := voiceList{
		Current:     p.Voice(),
		Recommended: voiceListRecommended{Engine: string(rec.Engine()), Clone: rec.Clone(), Reason: rec.Reason()},
		Voices:      make([]voiceListVoice, 0, len(status.Voices)),
	}

	for _, v := range status.Voices {
		l.Voices = append(l.Voices, newVoiceListVoice(v))
	}

	speakers, speakersErr := uc.clients.Voicevox.Speakers(ctx, sel.VoicevoxURL())
	if speakersErr != nil {
		l.Notes = append(l.Notes, "VOICEVOX ENGINE（"+sel.VoicevoxURL()+"）が答えないため、話者を省いた。")
	} else {
		list := make([]voiceListSpeaker, 0, len(speakers))
		for _, s := range speakers {
			list = append(list, voiceListSpeaker{ID: s.ID, Name: s.Name, Style: s.Style, Credit: voice.Credit(s.Name)})
		}

		l.VoicevoxSpeakers = &list
	}

	for _, e := range voice.Engines() {
		l.Engines = append(l.Engines, voiceListEngine{
			Name: string(e), Ready: engineReady(e, status.Engines, speakersErr == nil), Clone: e.Clones(),
		})
	}

	text, err := fitVoiceList(l)
	if err != nil {
		return nil, err
	}

	return textOutput(text), nil
}

// recommend は、PC の性能を読んで勧めるエンジンを決める。VoiceUsecase の起動のときの読み取りと同じ部品と規則を使う
// （main.go が、1回だけ読んで覚える同じ MachineClient を両方に渡す）。
// 読めなければ声を作れない PC として扱う（設計書の「PCの性能を調べてエンジンを勧める」の異常）。
func (uc *AppToolUsecase) recommend(ctx context.Context) voice.Recommendation {
	s, err := uc.clients.Machine.Spec(ctx)
	if err != nil {
		return voice.RecommendUnread()
	}

	spec, err := newSpec(s)
	if err != nil {
		return voice.RecommendUnread()
	}

	return voice.Recommend(spec)
}

// engineReady は、エンジンの準備ができているかを返す。VOICEVOX は ENGINE が話者を答えたか、ほかは local-tts が
// エンジンとモデルを入れたかで決める（声の画面の準備の表示と同じ）。
func engineReady(e voice.Engine, engines []TTSEngine, voicevoxAnswered bool) bool {
	if e == voice.EngineVoicevox {
		return voicevoxAnswered
	}

	i := slices.IndexFunc(engines, func(t TTSEngine) bool { return t.Engine == string(e) })

	return i >= 0 && engines[i].Installed && engines[i].Model
}

func newVoiceListVoice(v TTSVoice) voiceListVoice {
	out := voiceListVoice{Name: v.Name, Seconds: v.Seconds, Transcript: v.Transcript}
	if !v.CreatedAt.IsZero() {
		out.CreatedAt = v.CreatedAt.Format(time.RFC3339)
	}

	if runes := []rune(v.Transcript); len(runes) > transcriptHeadLength {
		out.Transcript = string(runes[:transcriptHeadLength])
	}

	return out
}

// fitVoiceList は、答えを JSON にする。64KiB を超えるときは、VOICEVOX の話者、登録した声の順に後ろから省き、notes に書く。
func fitVoiceList(l voiceList) (string, error) {
	b, err := json.Marshal(l)
	if err != nil {
		return "", fmt.Errorf("marshal voice list: %w", err)
	}

	if len(b) <= maxAppToolText {
		return string(b), nil
	}

	l.Notes = append(l.Notes, "")
	note := &l.Notes[len(l.Notes)-1]
	speakers, voices := 0, len(l.Voices)

	if l.VoicevoxSpeakers != nil {
		speakers = len(*l.VoicevoxSpeakers)
	}

	for len(b) > maxAppToolText && (speakers > 0 || voices > 0) {
		if speakers > 0 {
			speakers--
			*l.VoicevoxSpeakers = (*l.VoicevoxSpeakers)[:speakers]
		} else {
			voices--
			l.Voices = l.Voices[:voices]
		}

		*note = fmt.Sprintf("64KiB に収めるため、話者は先頭の %d 件、声は先頭の %d 件だけを返した。", speakers, voices)

		if b, err = json.Marshal(l); err != nil {
			return "", fmt.Errorf("marshal voice list: %w", err)
		}
	}

	return string(b), nil
}

// voicePlan は、SSML を local-tts の plan にかけ、発話の区間・間・印の JSON をそのまま返す。声を作らないので状態を変えない。
// plan が失敗したら STEP_FAILED、答えが64KiBを超えたら、SSML を分けて呼ぶよう書いた STEP_FAILED にする。
func (uc *AppToolUsecase) voicePlan(ctx context.Context, call *agentconnection.AppToolCall) (*AppToolOutput, error) {
	text, err := uc.clients.TTS.Plan(ctx, call.SSML())
	if err != nil {
		return nil, fmt.Errorf("plan ssml: %w", err)
	}

	if len(text) > maxAppToolText {
		return nil, &StepError{Output: fmt.Sprintf("区切りの JSON が %d バイトで、返せる64KiBを超えた。SSML を分けて呼ぶ。", len(text))}
	}

	return textOutput(text), nil
}
