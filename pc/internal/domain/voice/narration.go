package voice

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
)

const (
	// NarrationTTS は、デッキのナレーションの印の .json の motion の欄の tts（docs/detailed/voice/common.md の判断
	// 「デッキのナレーションは、アプリの道具deck_voiceの中で中…」の「motionのttsはlocal」）。
	NarrationTTS = "local"
	// narrationHashLength は、motion.hash の長さ（SHA-256 の16進の先頭16文字）。
	narrationHashLength = 16
)

// markPattern は、SSML の印（<mark name="cN"/>）。名前を取り出す。
var markPattern = regexp.MustCompile(`<mark\s+name\s*=\s*["']([^"']*)["']\s*/?>`)

// NarrationHash は、シーンの SSML の全文と、sel で作る声の motion の欄（tts・voice・engine）から、motion-deck の timeline が
// 比べる motion.hash を返す（SSML・tts・voice・engine をこの順に改行でつなぎ、UTF-8 の SHA-256 の16進の先頭16文字）。
// voice は声の参照（例 voicevox:3）、engine はエンジンの名前。
func NarrationHash(ssml string, sel Selection) string {
	sum := sha256.Sum256([]byte(ssml + "\n" + NarrationTTS + "\n" + sel.Ref() + "\n" + string(sel.Engine())))

	return hex.EncodeToString(sum[:])[:narrationHashLength]
}

// MissingMarks は、SSML の印のうち、speak が記録した印の名前 marks に無いものを、SSML の順に返す。
// 全てそろっていれば空を返す。
func MissingMarks(ssml string, marks []string) []string {
	var missing []string

	for _, m := range markPattern.FindAllStringSubmatch(ssml, -1) {
		if !slices.Contains(marks, m[1]) {
			missing = append(missing, m[1])
		}
	}

	return missing
}
