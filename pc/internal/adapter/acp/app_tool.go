package acp

import (
	"encoding/json"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

// アプリの道具のサーバーに渡す環境変数（設計書の「作成のAIにアプリの道具を提供する」の通信経路）。
// 道具のサーバーとして起動したアプリは、infra/config で同じ名前を読む。
const (
	envToolURL       = "LEARNING_TREE_TOOLS_URL"
	envToolKeyFile   = "LEARNING_TREE_TOOLS_KEY_FILE"
	envToolRequestID = "LEARNING_TREE_REQUEST_ID"
)

const (
	// toolServerName は、session/new の mcpServers で渡す道具のサーバーの名前。作成の AI は
	// mcp__learning-tree__<道具>・mcp.learning-tree.<道具> の名前で呼ぶ。
	toolServerName = "learning-tree"
	// toolCallPath は、中核の道具の受け口の経路。
	toolCallPath = "/tools/call"
	// maxToolCall は、中核の受け口が受ける呼出しの本文の上限。voice_plan の ssml を本当に64KiBまで通すため、引数の文字列が
	// JSON で書き換わる分（"・\・改行・タブは2バイトになる）として ssml の上限の2倍に、包み（依頼の ID・道具の名前・キー）の
	// 分を足す。ssml そのものの大きさは domain（agentconnection.NewAppToolCall）が数える。作成の AI が JSON にしたとき ssml が
	// 2倍以内に収まる送り方である前提で、それを超える送り方（XML で使えない制御文字を \u00XX にする、非 ASCII を \u に
	// 書き換えるなど）では、ssml が64KiB以下でもこの上限で断られることがある（人が決めた、2026-12-07、PR #186）。
	maxToolCall = 2*agentconnection.MaxSSMLBytes + toolCallEnvelope
	// toolCallEnvelope は、呼出しの本文のうち、引数の文字列でない包みの分の余裕。
	toolCallEnvelope = 4 << 10

	// jsonNull は、JSON の null の文字。
	jsonNull = "null"

	// 引数の形（JSON Schema）の名前。
	schemaDescription = "description"
	schemaType        = "type"
	typeString        = "string"
	argDeck           = "deck"
	argText           = "text"
	argOut            = "out"
)

// toolDefs は、tools/list で返す道具の名前・説明・引数の形。
var toolDefs = []toolDef{
	{
		Name:        string(agentconnection.AppToolGuide),
		Description: "作り方の説明の節を返す。作り始める前に workflow・style・authoring・narration を読む。",
		InputSchema: objectSchema(map[string]any{
			"section": map[string]any{
				schemaType: typeString, "enum": agentconnection.GuideSections(), schemaDescription: "読む節",
			},
		}, "section"),
	},
	{
		Name:        string(agentconnection.AppToolDeckInit),
		Description: "出力先のフォルダに motion-deck のデッキの雛形を作る。既にデッキがあれば作らずに知らせる。",
		InputSchema: objectSchema(map[string]any{
			"deck": deckSchema,
			"title": map[string]any{
				schemaType:        typeString,
				"maxLength":       agentconnection.MaxDeckTitleLength,
				schemaDescription: "題",
			},
		}, argDeck, "title"),
	},
	{
		Name:        string(agentconnection.AppToolDeckCheck),
		Description: "デッキの原稿・HTML・配置（はみ出し）を検査し、エラーと注意を返す。",
		InputSchema: objectSchema(map[string]any{argDeck: deckSchema}, argDeck),
	},
	{
		Name: string(agentconnection.AppToolDeckStill),
		Description: "各文の終わりの静止画を、1枚に6枚（2列×3段）並べた JPEG で返す。1回24枚までで、続きは page で取る。" +
			"文字の重なりやはみ出しを見つけるのに使う。",
		InputSchema: objectSchema(map[string]any{
			argDeck:  deckSchema,
			"scenes": map[string]any{schemaType: typeString, schemaDescription: "絞るシーンの ID（カンマ区切り）。省くとすべて"},
			"page": map[string]any{
				schemaType: "integer", "minimum": 1, "maximum": agentconnection.MaxStillPage,
				schemaDescription: "何回目の24枚か。省くと1",
			},
		}, argDeck),
	},
	{
		Name: string(agentconnection.AppToolDeckVoice),
		Description: "この依頼の声で、デッキのシーンごとのナレーション（narration/scenes の WAV と各文の始めと終わりの印）を作り、" +
			"時間軸（timeline.js）を作る。原稿か声が変わったシーンだけを作り直す。作成中は、そのデッキのほかの deck_ の道具と " +
			"voice_speak は BUSY になる。40秒で終わらなければ「作成中」を返すので、同じ deck で呼び直す。",
		InputSchema: objectSchema(map[string]any{argDeck: deckSchema}, argDeck),
	},
	{
		Name: string(agentconnection.AppToolVoiceList),
		Description: "この依頼の声（current）と、勧めるエンジン・エンジンの準備・登録した声・VOICEVOX の話者を JSON で返す。" +
			"声を使う前に呼ぶ。",
		InputSchema: objectSchema(map[string]any{}),
	},
	{
		Name: string(agentconnection.AppToolVoicePlan),
		Description: "声を作らずに、SSML が分かれる発話の区間・間・印を JSON で返す。数秒で終わる。" +
			"ナレーションの区切りと間を、声を作る前に確かめるのに使う。",
		InputSchema: objectSchema(map[string]any{
			"ssml": map[string]any{schemaType: typeString, schemaDescription: "確かめる SSML（<speak> の文書）。64KiB まで"},
		}, "ssml"),
	},
	{
		Name: string(agentconnection.AppToolVoiceSpeak),
		Description: "短い文をこの依頼の声で読み、出力先のフォルダの中に WAV を作って、相対パス・長さ（秒）・エンジン・" +
			"声の名前か話者の ID を JSON で返す。読みや声を試すのに使う。40秒で終わらなければ「作成中」を返すので、" +
			"同じ text と out で呼び直す。",
		InputSchema: objectSchema(map[string]any{
			argText: map[string]any{
				schemaType: typeString, "minLength": 1, "maxLength": agentconnection.MaxSpeakTextLength,
				schemaDescription: "読む文。300文字まで。SSML ではなく、そのまま読む文",
			},
			argOut: map[string]any{
				schemaType:        typeString,
				schemaDescription: "WAV を作る、出力先のフォルダからの相対パス。.wav で終える",
			},
		}, argText, argOut),
	},
}

var deckSchema = map[string]any{
	schemaType:        typeString,
	schemaDescription: "出力先のフォルダからのデッキの相対パス。空文字は出力先のフォルダそのもの",
}

// toolDef は、tools/list の道具1つ。
type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// toolCallRequest は、道具のサーバーが中核の受け口に送る呼出し。鍵は Authorization の見出しで送る。
type toolCallRequest struct {
	RequestID string          `json:"requestId"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
}

// toolCallResult は、中核の受け口の答えで、MCP の tools/call の結果と同じ形。
type toolCallResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError"`
}

// toolContent は、MCP の内容1つ（text か image）。
type toolContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// objectSchema は、引数の形を返す。required が無ければ、null にならないよう空の配列にする。
func objectSchema(properties map[string]any, required ...string) map[string]any {
	return map[string]any{schemaType: "object", "properties": properties, "required": append([]string{}, required...)}
}

// errorResult は、誤りのコードと理由を1つの文にした isError の結果を返す。
func errorResult(code, message string) toolCallResult {
	return toolCallResult{Content: []toolContent{{Type: "text", Text: code + ": " + message}}, IsError: true}
}
