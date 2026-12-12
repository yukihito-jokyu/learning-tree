package usecase

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// appToolTimeout は、道具が答えるまでの上限（設計書の「どの道具も40秒までに答える」。Codex の道具の呼出しの既定の待ち時間は60秒）。
const appToolTimeout = 40 * time.Second

// 声の道具（docs/detailed/voice の「声の道具：この依頼の声と使える声を返す（voice_list）」「声の道具：SSMLの区切りを確かめる（voice_plan）」
// 「声の道具：短い文をこの依頼の声でWAVにする（voice_speak）」）。
const (
	// maxAppToolText は、声の道具が返す文の上限（設計書の「返す文字は64KiBまで」）。
	maxAppToolText = 64 << 10
	// transcriptHeadLength は、voice_list で返す文字起こしの先頭の文字数。
	transcriptHeadLength = 40
)

// voice_speak と deck_voice が中核で続けていた合成を止めた理由。
var (
	// errAppToolSessionEnded は、依頼の実行が終わるか取り消されたこと。
	errAppToolSessionEnded = errors.New("usecase: app tool session ended")
	// errSpeakReplaced は、同じ場所に違う文の voice_speak が来たこと。
	errSpeakReplaced = errors.New("usecase: voice_speak replaced by another text for the same out")
	// errAppToolShutdown は、アプリを終了すること。
	errAppToolShutdown = errors.New("usecase: app shutting down")
)

// アプリの道具の誤りのコード（設計書の「作成のAIにアプリの道具を提供する」のエラーと終了値）。
const (
	AppToolCodeOutsideFolder   = "OUTSIDE_FOLDER"
	AppToolCodeNotRunning      = "NOT_RUNNING"
	AppToolCodeUnauthorized    = "UNAUTHORIZED"
	AppToolCodeInvalidArgument = "INVALID_ARGUMENT"
	AppToolCodeStepFailed      = "STEP_FAILED"
	AppToolCodeBusy            = "BUSY"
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
	{err: agentconnection.ErrInvalidText, code: AppToolCodeInvalidArgument},
	{err: agentconnection.ErrInvalidOut, code: AppToolCodeInvalidArgument},
	{err: ErrOutsideFolder, code: AppToolCodeOutsideFolder},
	{err: ErrAppToolTTSNotReady, code: codeTTSNotReady},
	{err: ErrAppToolBusy, code: AppToolCodeBusy},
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
	Text      *string
	Out       *string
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

// voiceSpeech は、voice_speak の答えの JSON。Voice は録音から作った声の名前（モデルの声なら省く）、Speaker は VOICEVOX の話者の ID。
type voiceSpeech struct {
	Out     string  `json:"out"`
	Seconds float64 `json:"seconds"`
	Engine  string  `json:"engine"`
	Voice   string  `json:"voice,omitempty"`
	Speaker *int64  `json:"speaker,omitempty"`
}

// jobKey は、中核で続ける声の作業を持つ場所（依頼と道具と、出力先の中の実体の絶対パス）。voice_speak は WAV の場所、
// deck_voice はデッキのフォルダ。1つの場所には作業を1つだけ持つ。
type jobKey struct {
	RequestID request.ID
	Tool      agentconnection.AppTool
	Path      string
}

// toolJob は、中核で続ける声の作業1つ（voice_speak の合成か deck_voice のナレーション）。args は呼出しの引数のうち場所の
// ほかのもの（voice_speak の読む文。deck_voice は空）で、同じ場所・同じ引数の呼出しはこの作業を待つ。
// cancel は作業を止める。done が閉じたら out と err が決まる（子のプロセスと一時のフォルダの片付けも終わっている）。
type toolJob struct {
	args    string
	started time.Time
	cancel  context.CancelCauseFunc
	done    chan struct{}
	out     *AppToolOutput
	err     error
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

	// jobs は、中核で続けている声の作業と、まだ返していない結果。closed は Shutdown の後で、新しい作業を始めない。
	// mu で守る。working は、作業の流れ（止めた後の片付けまで）を数える。
	mu      sync.Mutex
	jobs    map[jobKey]*toolJob
	closed  bool
	working sync.WaitGroup
}

// NewAppToolUsecase は AppToolUsecase を作る。sessions は、作成の処理役が今のセッションに渡した鍵と出力先を読む。
func NewAppToolUsecase(sessions AppToolSessionReader, records AppToolRecords, clients AppToolClients) *AppToolUsecase {
	return &AppToolUsecase{
		sessions: sessions, records: records, clients: clients, now: time.Now, jobs: map[jobKey]*toolJob{},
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

	ctx, release, err := sessionCall(ctx, sess)
	if err != nil {
		return nil, err
	}
	defer release()

	out, err := uc.check(ctx, sess, in)

	uc.log(ctx, sess.RequestID, in.Tool, commandOutput(in.Tool, out), err)

	if err != nil {
		if errors.Is(err, ErrAppToolTTSNotReady) {
			sess.Voice.markUnready()
		}

		return nil, err
	}

	return out, nil
}

// Shutdown は、続けている voice_speak と deck_voice の作業をすべて止め、子のプロセスと一時のフォルダの片付けが終わるまで待つ
// （終了の手順8）。この後は新しい作業を始めない。ctx が先に止まったら、待つのをやめてその理由を返す。
func (uc *AppToolUsecase) Shutdown(ctx context.Context) error {
	uc.mu.Lock()
	uc.closed = true

	for key, job := range uc.jobs {
		job.cancel(errAppToolShutdown)
		delete(uc.jobs, key)
	}
	uc.mu.Unlock()

	stopped := make(chan struct{})

	go func() {
		uc.working.Wait()
		close(stopped)
	}()

	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait voice jobs: %w", context.Cause(ctx))
	}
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

// sessionCall は、道具の呼出しそのものをセッションの作業（sess.Work）に数え、セッションが終わったら（sess.Done）止まる
// ctx を返す。deck_init・deck_still のような同期の呼出しも、処理役が写しで戻すか作りかけのフォルダを消す前に、戻りきるのを
// 待てるようにする。締め切った後なら ErrAppToolNotRunning を返す。release は呼出しの終わりに呼ぶ。
func sessionCall(ctx context.Context, sess AppToolSession) (context.Context, func(), error) {
	if sess.Work != nil && !sess.Work.Start() {
		return nil, nil, ErrAppToolNotRunning
	}

	ctx, cancel := context.WithCancelCause(ctx)

	if sess.Done != nil {
		// sess.Done が先に閉じたら呼出しを止める。呼出しが終わって ctx が止まれば待つのをやめる
		go func() {
			select {
			case <-sess.Done:
				cancel(errAppToolSessionEnded)
			case <-ctx.Done():
			}
		}()
	}

	return ctx, func() {
		cancel(nil)

		if sess.Work != nil {
			sess.Work.End()
		}
	}, nil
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
		Text: in.Text, Out: in.Out,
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
	case agentconnection.AppToolVoiceSpeak:
		return uc.voiceSpeak(ctx, sess, r, call)
	case agentconnection.AppToolDeckInit, agentconnection.AppToolDeckCheck, agentconnection.AppToolDeckStill,
		agentconnection.AppToolDeckVoice:
	}

	// deck_ の道具は、フォルダが出力先の中か（シンボリックリンクを解いた実体）を確かめてから動かす
	deck, err := uc.clients.Folders.ResolveInside(ctx, sess.Folder, call.Deck())
	if err != nil {
		return nil, fmt.Errorf("resolve deck: %w", err)
	}

	if call.Tool() == agentconnection.AppToolDeckVoice {
		return uc.deckVoice(ctx, sess, r, deck)
	}

	// その動画の声を deck_voice で作成中なら、ほかの deck_ の道具は動かさない（検査順の最後）
	if uc.voicing(sess.RequestID) {
		return nil, ErrAppToolBusy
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
	case agentconnection.AppToolVoiceList, agentconnection.AppToolVoicePlan, agentconnection.AppToolVoiceSpeak,
		agentconnection.AppToolDeckVoice:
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

// logStep は、deck_voice が動かした命令 name の、うまくいったときの出力を依頼のログに1行残す（設計書の「motion-deck・
// local-ttsの命令を実行する」の「標準出力と標準エラーはrequest_logsに残す」。命令ごとに1行。人が決めた、2026-12-07、
// PR #198）。答えの行より先に残すので、後の命令が失敗しても残る。書けなくても作業は続ける。
func (uc *AppToolUsecase) logStep(ctx context.Context, id request.ID, name, output string) {
	l, err := requestlog.New(id, requestlog.LevelInfo,
		"app_tool "+string(agentconnection.AppToolDeckVoice)+" "+name+": "+output, uc.now())
	if err != nil {
		return
	}

	//nolint:errcheck // ログの1行で、書けなくても声の作業は変わらないので返す
	_ = uc.records.Logs.Append(context.WithoutCancel(ctx), l)
}

// commandOutput は、ログに残す命令の出力を返す。deck_ の道具は答えの文（deck_still は静止画の並び）で、
// guide は命令ではなく説明の文なので、voice_list は今の声の一覧で長く、録音の文字起こしを含むので残さない。
func commandOutput(tool string, out *AppToolOutput) string {
	if out == nil || len(out.Content) == 0 || tool == string(agentconnection.AppToolGuide) ||
		tool == string(agentconnection.AppToolVoiceList) {
		return ""
	}

	// deck_voice の命令の出力は logStep が命令ごとの行に残したので、答えの1行目（要約）だけにする
	if tool == string(agentconnection.AppToolDeckVoice) {
		first, _, _ := strings.Cut(out.Content[0].Text, "\n")

		return first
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

// voiceSpeak は、out が出力先の中かを確かめてから、文を依頼のプロジェクトの声で WAV にして out に置き、
// 出力先からの相対パス・長さ・エンジン・声の名前か話者の ID を JSON の文で返す。合成は中核で続け、ctx（40秒）までに
// 終わらなければ、エラーではなく「作成中」の文を返す。同じ依頼・同じ場所・同じ文の呼出しは、続いている合成を待ち、
// 終わった結果を1回だけ返す。返した後に呼ぶと作り直す（設計書の再送・重複）。この依頼の声を deck_voice で
// 作成中なら ErrAppToolBusy を返す。
func (uc *AppToolUsecase) voiceSpeak(
	ctx context.Context,
	sess AppToolSession,
	r *request.Request,
	call *agentconnection.AppToolCall,
) (*AppToolOutput, error) {
	path, err := uc.clients.Folders.ResolveInside(ctx, sess.Folder, call.Out())
	if err != nil {
		return nil, fmt.Errorf("resolve out: %w", err)
	}

	if uc.voicing(sess.RequestID) {
		return nil, ErrAppToolBusy
	}

	sel, err := uc.projectVoice(ctx, r)
	if err != nil {
		return nil, err
	}

	key := jobKey{RequestID: sess.RequestID, Tool: agentconnection.AppToolVoiceSpeak, Path: path}
	job := uc.startJob(ctx, sess, key, call.Text(), func(ctx context.Context) (*AppToolOutput, error) {
		return uc.speak(ctx, sel, call, path)
	})

	return uc.await(ctx, key, job, "同じ text と out で voice_speak")
}

// deckVoice は、デッキのシーンごとのナレーションを依頼のプロジェクトの声で作り、時間軸を作って、作ったシーンと timeline の
// 出力を文で返す（設計書の deck_voice）。作業は voice_speak と同じく中核で続け、ctx（40秒）までに終わらなければ「作成中」の
// 文を返す。同じデッキの呼出しは続いている作業を待ち、終わった結果を1回だけ返す。返した後に呼ぶと、原稿が変わったシーン
// だけを作り直す。
func (uc *AppToolUsecase) deckVoice(
	ctx context.Context,
	sess AppToolSession,
	r *request.Request,
	deck string,
) (*AppToolOutput, error) {
	sel, err := uc.projectVoice(ctx, r)
	if err != nil {
		return nil, err
	}

	key := jobKey{RequestID: sess.RequestID, Tool: agentconnection.AppToolDeckVoice, Path: deck}
	job := uc.startJob(ctx, sess, key, "", func(ctx context.Context) (*AppToolOutput, error) {
		out, err := uc.narrate(ctx, sess.RequestID, sel, deck)
		// 「作成中」を返した後に、作成の AI が作り終える前に作業が終われば、呼び直されなくても声の結果が残るように、
		// 作業の終わりで残す
		if err != nil {
			if errors.Is(err, ErrAppToolTTSNotReady) {
				sess.Voice.markDeckUnready()
			}

			return nil, err
		}

		sess.Voice.markVoiced()

		return out, nil
	})

	return uc.await(ctx, key, job, "同じ deck で deck_voice")
}

// await は、作業が ctx までに終われば、作業を忘れて結果を返す。終わらなければ、again の呼び直しを頼む「作成中」の文を返す。
func (uc *AppToolUsecase) await(ctx context.Context, key jobKey, job *toolJob, again string) (*AppToolOutput, error) {
	select {
	case <-job.done:
		uc.forgetJob(key, job)

		if job.err != nil {
			return nil, job.err
		}

		return job.out, nil

	case <-ctx.Done():
		elapsed := int(uc.now().Sub(job.started).Seconds())

		return textOutput(fmt.Sprintf(
			"作成中：声を作り始めてから %d 秒たった。中核で続けているので、%sを呼び直すと、続きを待って結果を返す。",
			elapsed, again)), nil
	}
}

// narrate は、deck のナレーションと時間軸を作り（narrateDeck）、作ったシーンと命令の出力を文で返す。
func (uc *AppToolUsecase) narrate(
	ctx context.Context,
	id request.ID,
	sel voice.Selection,
	deck string,
) (*AppToolOutput, error) {
	n := deckNarrator{
		decks: uc.clients.Decks,
		tts:   uc.clients.TTS,
		now:   uc.now,
		logStep: func(name, output string) {
			uc.logStep(ctx, id, name, output)
		},
	}

	res, err := n.narrate(ctx, sel, deck)
	if err != nil {
		return nil, err
	}

	return textOutput(narrationText(res.made, res.scenes,
		"ssml の出力：\n"+res.ssml+"\ntimeline の出力：\n"+res.timeline)), nil
}

// narrationText は、声を作ったシーンと、前の声のままのシーンの数と、命令（ssml と timeline）の出力の末尾を、64KiB に
// 収めた文にする。
func narrationText(made []string, scenes int, outputs string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "ナレーションと時間軸を作った。声を作ったシーンは %d", len(made))

	if len(made) > 0 {
		fmt.Fprintf(&b, "（%s）", strings.Join(made, ", "))
	}

	fmt.Fprintf(&b, "、原稿が変わらず前の声のままのシーンは %d。\n", scenes-len(made))

	// 長ければ、出力の先頭から行ごとに捨てて末尾を残す
	for room := maxAppToolText - b.Len(); len(outputs) > room; {
		_, outputs, _ = strings.Cut(outputs, "\n")
	}

	return b.String() + outputs
}

// projectVoice は、依頼のプロジェクトの声の参照と VOICEVOX ENGINE の場所から、読ませる声を決める（voice_list の current と同じ）。
func (uc *AppToolUsecase) projectVoice(ctx context.Context, r *request.Request) (voice.Selection, error) {
	p, err := uc.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return voice.Selection{}, fmt.Errorf("find project: %w", err)
	}

	settings, err := uc.records.Settings.List(ctx)
	if err != nil {
		return voice.Selection{}, fmt.Errorf("list app settings: %w", err)
	}

	return voice.FromSettings(p.Voice(), findSetting(settings, appsetting.KeyVoicevoxURL)), nil
}

// startJob は、key の場所に同じ引数 args の作業があれば（結果をまだ返していなければ）その作業を、無ければ run を新しく始めた
// 作業を返す。違う引数の作業があれば、それを止めて忘れる。run は、その作業と、同じ依頼で場所が重なる（同じか、一方が他方の
// 中にある）ほかの作業の、子のプロセスと一時のフォルダの片付けが終わってから始める（同じ場所へ2つの作業を並べて書かない）。
// 作業は呼出しの ctx が止まっても（40秒・道具のサーバーとの接続が切れた）続け、依頼の実行が終わるか取り消されて done が
// 閉じたら止めて、結果を捨てる（設計書の切断後の扱い）。Shutdown の後か、セッションの作業（sess.Work）が締め切られた後は
// 始めずに ErrAppToolNotRunning の作業を返す。始めた作業は sess.Work に数え、止まりきったら外す（処理役が待つ）。
func (uc *AppToolUsecase) startJob(
	ctx context.Context,
	sess AppToolSession,
	key jobKey,
	args string,
	run func(context.Context) (*AppToolOutput, error),
) *toolJob {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	prev := uc.jobs[key]
	if prev != nil && prev.args == args {
		return prev
	}

	job := &toolJob{args: args, started: uc.now(), done: make(chan struct{})}
	if uc.closed || (sess.Work != nil && !sess.Work.Start()) {
		job.err = ErrAppToolNotRunning
		close(job.done)

		return job
	}

	jobCtx, cancel := context.WithCancelCause(context.WithoutCancel(ctx))
	job.cancel = cancel

	if prev != nil {
		prev.cancel(errSpeakReplaced)
	}

	waits := uc.overlapping(key)
	uc.jobs[key] = job

	uc.working.Go(func() {
		defer close(job.done)

		if sess.Work != nil {
			defer sess.Work.End()
		}

		for _, w := range waits {
			<-w.done
		}

		if jobCtx.Err() != nil {
			job.err = fmt.Errorf("%s: %w", key.Tool, context.Cause(jobCtx))

			return
		}

		job.out, job.err = run(jobCtx)
	})

	go func() {
		select {
		case <-sess.Done:
			cancel(errAppToolSessionEnded)
		case <-jobCtx.Done():
		}

		uc.forgetJob(key, job)
	}()

	return job
}

// overlapping は、key と同じ依頼で、場所が key と同じか、一方が他方の中にある作業を返す。mu を持って呼ぶ。
func (uc *AppToolUsecase) overlapping(key jobKey) []*toolJob {
	var out []*toolJob

	for k, job := range uc.jobs {
		if k.RequestID == key.RequestID && overlaps(k.Path, key.Path) {
			out = append(out, job)
		}
	}

	return out
}

// voicing は、依頼 id で deck_voice が声を作成中（終わっていない）かを返す（設計書の「その動画の声を作成中」。依頼の
// 動画は1つなので、デッキの場所は見ない）。
func (uc *AppToolUsecase) voicing(id request.ID) bool {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	for k, job := range uc.jobs {
		if k.RequestID != id || k.Tool != agentconnection.AppToolDeckVoice {
			continue
		}

		select {
		case <-job.done:
		default:
			return true
		}
	}

	return false
}

// forgetJob は、key の作業が job のままなら忘れる。次の同じ呼出しは作り直す。
func (uc *AppToolUsecase) forgetJob(key jobKey, job *toolJob) {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	if uc.jobs[key] == job {
		delete(uc.jobs, key)
	}
}

// overlaps は、絶対パス a と b が同じか、一方が他方の中にあるかを返す。
func overlaps(a, b string) bool {
	sep := string(filepath.Separator)

	return a == b || strings.HasPrefix(a, strings.TrimSuffix(b, sep)+sep) ||
		strings.HasPrefix(b, strings.TrimSuffix(a, sep)+sep)
}

// speak は、文を sel の声で local-tts の speak にかけて path に置き、答えの JSON を返す。local-tts を使えなければ
// ErrAppToolTTSNotReady、speak が失敗したか止められたら STEP_FAILED にする。
func (uc *AppToolUsecase) speak(
	ctx context.Context,
	sel voice.Selection,
	call *agentconnection.AppToolCall,
	path string,
) (*AppToolOutput, error) {
	seconds, err := uc.clients.TTS.SpeakFile(ctx, speechOf(sel, call.Text()), path)
	if err != nil {
		return nil, fmt.Errorf("speak: %w", ttsError(err))
	}

	out := voiceSpeech{
		Out:     filepath.ToSlash(filepath.Clean(call.Out())),
		Seconds: seconds,
		Engine:  string(sel.Engine()),
		Voice:   sel.Voice(),
	}
	if sel.Engine() == voice.EngineVoicevox {
		speaker := sel.Speaker()
		out.Speaker = &speaker
	}

	b, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("marshal voice speech: %w", err)
	}

	return textOutput(string(b)), nil
}

// speechOf は、sel の声で text を読ませる local-tts の指定を返す。
func speechOf(sel voice.Selection, text string) TTSSpeech {
	return TTSSpeech{
		Text:        text,
		Engine:      string(sel.Engine()),
		Voice:       sel.Voice(),
		Speaker:     sel.Speaker(),
		VoicevoxURL: sel.VoicevoxURL(),
	}
}

// ttsError は、local-tts を使えない誤り（展開していない・uv が無い・シェルが答えない）を ErrAppToolTTSNotReady で包む。
// ほかの誤りはそのまま返す。
func ttsError(err error) error {
	if errors.Is(err, ErrLocalTTSMissing) || errors.Is(err, ErrUVMissing) || errors.Is(err, ErrShellNoAnswer) {
		return fmt.Errorf("%w: %w", ErrAppToolTTSNotReady, err)
	}

	return err
}
