package youtubeupload

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// maxDescriptionBytes は、YouTube の説明文の大きさの上限（snippet.description は 5000 バイトまで）。
const maxDescriptionBytes = 5000

// halfToFull は、YouTube が題と説明文に受けない「<」と「>」を、全角の「＜」と「＞」に置き換える。
var halfToFull = strings.NewReplacer("<", "＜", ">", "＞")

// Metadata は、YouTube に上げる動画の題と説明文（設計書の「YouTubeに動画を上げる」の snippet.title と snippet.description）。
type Metadata struct {
	title       string
	description string
}

// NewMetadata は、上げる動画の題と説明文を作る（設計書の「YouTubeに上げる・YouTubeの設定を変える」の2）。
// 題は動画の題の「<」と「>」を全角にしたもの。説明文はプロジェクトの名前と改行と公開ページの住所 pageURL で、公開していない
// （pageURL が空の）ときは名前だけにする。VOICEVOX の話者の名前 characters があれば、最後に表記の行を足す。
// 「<」と「>」は全角にし、5000 バイトを超えるなら、表記の行を残したまま、その前の本文を文字の境で切る。
func NewMetadata(videoTitle, projectName, pageURL string, characters []string) Metadata {
	body := halfToFull.Replace(projectName)
	if pageURL != "" {
		body += "\n" + halfToFull.Replace(pageURL)
	}

	credits := creditLines(characters)
	if credits == "" {
		return Metadata{title: NewTitle(videoTitle), description: cutBytes(body, maxDescriptionBytes)}
	}

	tail := "\n\n" + credits

	return Metadata{
		title:       NewTitle(videoTitle),
		description: cutBytes(body, maxDescriptionBytes-len(tail)) + tail,
	}
}

// NewTitle は、動画の題から YouTube の題を作る。YouTube が受けない「<」と「>」を全角の「＜」と「＞」にする
// （設計書の「YouTubeの設定を変える」の snippet.title も同じ）。
func NewTitle(videoTitle string) string {
	return halfToFull.Replace(videoTitle)
}

// Title は題を返す。
func (m Metadata) Title() string { return m.title }

// Description は説明文を返す。
func (m Metadata) Description() string { return m.description }

// creditLines は、話者の表記を1行ずつ並べる。同じ表記は1回だけにする。
func creditLines(characters []string) string {
	lines := make([]string, 0, len(characters))

	for _, c := range characters {
		line := halfToFull.Replace(voice.Credit(c))
		if !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "\n")
}

// cutBytes は、s が limit バイトを超えるなら、文字の境で limit バイト以下に切る。limit が 0 以下なら空にする。
func cutBytes(s string, limit int) string {
	if len(s) <= limit {
		return s
	}

	if limit <= 0 {
		return ""
	}

	// limit の位置が文字の途中なら、その文字の頭まで戻る
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}

	return s[:limit]
}
