package voice

import "strings"

// creditPrefix は、表記の表に無いキャラクターの表記の頭（「VOICEVOX:キャラクター名」）。
const creditPrefix = "VOICEVOX:"

// credits は、VOICEVOX の公式ページ（2026-11-16 に読んだもの）が名前と違う表記を求めるキャラクターと、その表記
// （設計書の機能「VOICEVOXの話者でナレーションを作り、表記を入れる」）。キーは VOICEVOX ENGINE の /speakers の name。
var credits = map[string]string{
	"もち子さん":   "VOICEVOX:もち子(cv 明日葉よもぎ)",
	"Voidoll": "VOICEVOX:Voidoll(CV:丹下桜)",
	"ユーレイちゃん": "VOICEVOX:ユーレイちゃん(CV:神崎零)",
	"里石ユカ":    "VOICEVOX:里石ユカ（つぼみ）",
}

// nonCommercialOnly は、非営利の目的だけで使えるキャラクター（設計書の「VOICEVOX ENGINEの版と話者を読む」）。
var nonCommercialOnly = map[string]bool{
	"No.7":    true,
	"ユーレイちゃん": true,
}

// Credit は、VOICEVOX のキャラクターの表記を、表記の表から作る。表に無いキャラクターは「VOICEVOX:キャラクター名」にする。
func Credit(character string) string {
	if c, ok := credits[character]; ok {
		return c
	}

	return creditPrefix + character
}

// NonCommercialOnly は、キャラクターが非営利の目的だけで使えるかを返す。
// 動画は限定公開で収益を得ないので作成は止めず、話者を選ぶ画面で示すのに使う。
func NonCommercialOnly(character string) bool {
	return nonCommercialOnly[character]
}

// DescriptionWithCredits は、動画の説明の最後に、使ったキャラクターの表記を1行ずつ足す。
// 同じ表記は1回だけにし、説明に同じ行が既にあれば足さない（上げ直しても重ならないように）。
// 説明と表記の間は空行で分ける。足す表記が無ければ説明をそのまま返す。
func DescriptionWithCredits(description string, characters []string) string {
	have := map[string]bool{}
	for line := range strings.SplitSeq(description, "\n") {
		have[strings.TrimSpace(line)] = true
	}

	lines := []string{}

	for _, character := range characters {
		c := Credit(character)
		if have[c] {
			continue
		}

		have[c] = true
		lines = append(lines, c)
	}

	if len(lines) == 0 {
		return description
	}

	body := strings.TrimRight(description, "\n")
	if body == "" {
		return strings.Join(lines, "\n")
	}

	return body + "\n\n" + strings.Join(lines, "\n")
}
