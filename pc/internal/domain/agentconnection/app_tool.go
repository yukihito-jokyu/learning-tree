package agentconnection

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// アプリの道具の名前（設計書の「作成のAIにアプリの道具を提供する」）。
const (
	// AppToolGuide は、作り方の説明の節を返す。
	AppToolGuide AppTool = "guide"
	// AppToolDeckInit は、雛形を作る。
	AppToolDeckInit AppTool = "deck_init"
	// AppToolDeckCheck は、デッキを検査する。
	AppToolDeckCheck AppTool = "deck_check"
	// AppToolDeckStill は、各文の終わりの静止画を返す。
	AppToolDeckStill AppTool = "deck_still"
	// AppToolDeckVoice は、依頼の声でシーンごとのナレーションを作り、時間軸を作る。
	AppToolDeckVoice AppTool = "deck_voice"
	// AppToolVoiceList は、この依頼の声と使える声を返す（docs/detailed/voice の声の道具）。引数は無い。
	AppToolVoiceList AppTool = "voice_list"
	// AppToolVoicePlan は、声を作らずに SSML の区切り・間・印を返す（docs/detailed/voice の声の道具）。
	AppToolVoicePlan AppTool = "voice_plan"
	// AppToolVoiceSpeak は、短い文をこの依頼の声で WAV にする（docs/detailed/voice の声の道具）。
	AppToolVoiceSpeak AppTool = "voice_speak"
)

// 作り方の説明の節。
const (
	GuideWorkflow  GuideSection = "workflow"
	GuideStyle     GuideSection = "style"
	GuideAuthoring GuideSection = "authoring"
	GuideNarration GuideSection = "narration"
)

const (
	// MaxDeckLength は、デッキの相対パスの文字数の上限。
	MaxDeckLength = 1000
	// MaxDeckTitleLength は、デッキの題の文字数の上限。
	MaxDeckTitleLength = 100
	// MaxStillScenes は、deck_still で絞るシーンの数の上限。
	MaxStillScenes = 200
	// MaxStillPage は、deck_still の page の上限。1回24枚なので、2万枚を超える静止画は取らない。
	MaxStillPage = 1000
	// StillsPerPage は、deck_still が1回に返す静止画の数（画像4枚）。
	StillsPerPage = 24
	// MaxSSMLBytes は、voice_plan の ssml の大きさの上限（設計書の「ssmlは64KiBまで」）。
	MaxSSMLBytes = 64 << 10
	// MaxSpeakTextLength は、voice_speak の text の文字数の上限（設計書の「textは300文字まで」）。Unicode の文字の数で数える。
	MaxSpeakTextLength = 300
	// MaxOutLength は、voice_speak の out の文字数の上限。同じ出力先のフォルダからの相対パスのデッキにそろえる。
	MaxOutLength = MaxDeckLength
	// wavExt は、voice_speak の out の終わり（設計書の「.wavで終える」）。
	wavExt = ".wav"
)

var (
	appTools = []AppTool{
		AppToolGuide,
		AppToolDeckInit,
		AppToolDeckCheck,
		AppToolDeckStill,
		AppToolDeckVoice,
		AppToolVoiceList,
		AppToolVoicePlan,
		AppToolVoiceSpeak,
	}
	guideSections = []GuideSection{GuideWorkflow, GuideStyle, GuideAuthoring, GuideNarration}

	// sceneID は、シーンの ID の形。命令の選択肢と取り違えないよう、- で始めない。
	sceneID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
)

// AppTool は、作成の AI に渡すアプリの道具の名前。
type AppTool string

// GuideSection は、作り方の説明の節の名前。
type GuideSection string

// AppToolArguments は、道具の呼出しで受けた引数。キーが無ければ nil。
type AppToolArguments struct {
	Section *string
	Deck    *string
	Title   *string
	Scenes  *string
	Page    *int64
	SSML    *string
	Text    *string
	Out     *string
}

// AppToolCall は、検査を通った道具の呼出し。使わない引数は空にする。
type AppToolCall struct {
	tool    AppTool
	section GuideSection
	deck    string
	title   string
	scenes  []string
	page    int
	ssml    string
	text    string
	out     string
}

// AppTools は、作成の AI に渡す道具を、一覧に並べる順で返す。
func AppTools() []AppTool {
	return append([]AppTool(nil), appTools...)
}

// GuideSections は、作り方の説明の節を、読む順で返す。
func GuideSections() []GuideSection {
	return append([]GuideSection(nil), guideSections...)
}

// NewAppToolCall は、道具の名前と引数を検査する（設計書の検査順の「道具の名前」「引数の形」）。
// 知らない道具は ErrInvalidTool、道具に要る引数が無いか形が違えば、その引数の ErrInvalid<項目> を返す。使わない引数は無視する。
func NewAppToolCall(tool string, args AppToolArguments) (*AppToolCall, error) {
	c := &AppToolCall{tool: AppTool(tool)}

	var err error

	switch c.tool {
	case AppToolGuide:
		err = c.withSection(args.Section)
	case AppToolDeckInit:
		err = errors.Join(c.withDeck(args.Deck), c.withTitle(args.Title))
	case AppToolDeckCheck, AppToolDeckVoice:
		err = c.withDeck(args.Deck)
	case AppToolDeckStill:
		err = errors.Join(c.withDeck(args.Deck), c.withScenes(args.Scenes), c.withPage(args.Page))
	case AppToolVoiceList:
		// 引数は無い。受けたキーは使わない引数として無視する
	case AppToolVoicePlan:
		err = c.withSSML(args.SSML)
	case AppToolVoiceSpeak:
		err = errors.Join(c.withText(args.Text), c.withOut(args.Out))
	default:
		err = ErrInvalidTool
	}

	if err != nil {
		return nil, err
	}

	return c, nil
}

// Tool は道具の名前を返す。
func (c *AppToolCall) Tool() AppTool { return c.tool }

// Section は guide の節を返す。
func (c *AppToolCall) Section() GuideSection { return c.section }

// Deck は、出力先のフォルダからのデッキの相対パスを返す。空なら出力先のフォルダそのもの。
func (c *AppToolCall) Deck() string { return c.deck }

// Title は deck_init の題を返す。
func (c *AppToolCall) Title() string { return c.title }

// Scenes は deck_still で絞るシーンの ID を返す。空ならすべてのシーン。
func (c *AppToolCall) Scenes() []string { return append([]string(nil), c.scenes...) }

// Page は deck_still の何回目の24枚かを返す。1 から始まる。
func (c *AppToolCall) Page() int { return c.page }

// SSML は voice_plan の SSML を返す。
func (c *AppToolCall) SSML() string { return c.ssml }

// Text は voice_speak で読む文を返す。
func (c *AppToolCall) Text() string { return c.text }

// Out は、voice_speak の WAV の、出力先のフォルダからの相対パスを返す。
func (c *AppToolCall) Out() string { return c.out }

func (c *AppToolCall) withSection(section *string) error {
	if section == nil {
		return ErrInvalidSection
	}

	for _, s := range guideSections {
		if string(s) == *section {
			c.section = s

			return nil
		}
	}

	return ErrInvalidSection
}

// withDeck は、デッキの相対パスを受ける。出力先のフォルダの中かは、シンボリックリンクを解いてから確かめる（検査順の次の段）。
func (c *AppToolCall) withDeck(deck *string) error {
	if deck == nil || strings.ContainsRune(*deck, 0) || utf8.RuneCountInString(*deck) > MaxDeckLength {
		return ErrInvalidDeck
	}

	c.deck = *deck

	return nil
}

// withTitle は、題を受ける。motion-deck は -- で始まる値を選択肢として読むので、- で始まる題は断る。
func (c *AppToolCall) withTitle(title *string) error {
	if title == nil {
		return ErrInvalidTitle
	}

	t := strings.TrimSpace(*title)
	if t == "" || strings.HasPrefix(t, "-") || utf8.RuneCountInString(t) > MaxDeckTitleLength ||
		strings.ContainsFunc(t, unicode.IsControl) {
		return ErrInvalidTitle
	}

	c.title = t

	return nil
}

// withScenes は、カンマ区切りのシーンの ID を受ける。無ければすべてのシーンにする。
func (c *AppToolCall) withScenes(scenes *string) error {
	if scenes == nil {
		return nil
	}

	ids := strings.Split(*scenes, ",")
	if len(ids) > MaxStillScenes {
		return ErrInvalidScenes
	}

	for i, id := range ids {
		ids[i] = strings.TrimSpace(id)
		if !sceneID.MatchString(ids[i]) {
			return ErrInvalidScenes
		}
	}

	c.scenes = ids

	return nil
}

func (c *AppToolCall) withPage(page *int64) error {
	if page == nil {
		c.page = 1

		return nil
	}

	if *page < 1 || *page > MaxStillPage {
		return ErrInvalidPage
	}

	c.page = int(*page)

	return nil
}

// withSSML は、voice_plan の SSML を受ける。中身は変えずに local-tts の plan に渡すので、形は plan が確かめる。
func (c *AppToolCall) withSSML(ssml *string) error {
	if ssml == nil || *ssml == "" || len(*ssml) > MaxSSMLBytes {
		return ErrInvalidSSML
	}

	c.ssml = *ssml

	return nil
}

// withText は、voice_speak の文を受ける。空白だけの文は読むものが無いので、空として断る。
func (c *AppToolCall) withText(text *string) error {
	if text == nil || strings.TrimSpace(*text) == "" || utf8.RuneCountInString(*text) > MaxSpeakTextLength {
		return ErrInvalidText
	}

	c.text = *text

	return nil
}

// withOut は、voice_speak の WAV の相対パスを受ける。出力先のフォルダの中か（絶対パス・..・外へのリンク）は、
// シンボリックリンクを解いてから確かめる（検査順の次の段）。
func (c *AppToolCall) withOut(out *string) error {
	if out == nil || strings.ContainsRune(*out, 0) || utf8.RuneCountInString(*out) > MaxOutLength ||
		!strings.HasSuffix(*out, wavExt) || strings.TrimSuffix(filepath.Base(*out), wavExt) == "" {
		return ErrInvalidOut
	}

	c.out = *out

	return nil
}
