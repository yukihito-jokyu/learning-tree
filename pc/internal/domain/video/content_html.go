package video

import (
	"bytes"
	"html"
	"strings"
)

// htmlSpace は、文字のトークンの前後から除き、空白だけかを決めるのに使う空白（HTML の ASCII の空白）。
const htmlSpace = " \t\n\r\f"

// nbsp は改行しない空白（U+00A0）。書き戻しでは &nbsp; にする（設計書の「改行しない空白だけを文字参照にし」）。
const nbsp = "\u00a0"

// textEscaper は、場面の文字の書き戻しで文字参照にする文字（&・<・> と改行しない空白）。ほかの文字はそのまま書く。
var textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", nbsp, "&nbsp;")

// escapeText は、場面の文字の書き戻しの文を返す。
func escapeText(value string) string { return textEscaper.Replace(value) }

// htmlScanner は、index.html を頭から読み、section[data-scene] の中の文字のトークンを取り出す。
// 文字のトークンは、タグとタグの間の文字のうち、前後の空白を除いて空でないもの（script と style の中を除く）。
// 範囲は前後の空白を除いたバイトで、インデントや改行を書き戻しで変えない。
type htmlScanner struct {
	src     []byte
	pos     int
	scene   string
	depth   int
	pre     int
	counts  map[string]int
	results []Element
}

// parseHTMLTexts は、index.html の場面の文字のトークンを、ファイルの順に返す。
func parseHTMLTexts(src []byte) []Element {
	s := &htmlScanner{src: src, counts: map[string]int{}}

	for s.pos < len(s.src) {
		if s.src[s.pos] == '<' {
			s.tag()

			continue
		}

		next := bytes.IndexByte(s.src[s.pos:], '<')
		end := len(s.src)

		if next >= 0 {
			end = s.pos + next
		}

		s.text(s.pos, end)

		s.pos = end
	}

	return s.results
}

// text は、start から end の文字を、場面の中なら文字のトークンにする。
func (s *htmlScanner) text(start, end int) {
	if s.scene == "" {
		return
	}

	raw := s.src[start:end]
	trimmed := bytes.TrimLeft(raw, htmlSpace)

	if len(trimmed) == 0 {
		return
	}

	start += len(raw) - len(trimmed)
	end = start + len(bytes.TrimRight(trimmed, htmlSpace))
	token := s.src[start:end]

	kind := ElementKindText
	if s.pre > 0 {
		kind = ElementKindCode
	}

	index := s.counts[s.scene]
	s.counts[s.scene]++
	s.results = append(s.results, newElement(elementSource{
		sceneID: s.scene, target: TargetText, kind: kind, index: index,
		raw: token, value: html.UnescapeString(string(token)), start: start, end: end,
	}))
}

// tag は、pos の < から始まるタグかコメントを読み飛ばし、場面と pre の深さを数える。script と style は中身ごと飛ばす。
func (s *htmlScanner) tag() {
	rest := s.src[s.pos:]

	switch {
	case bytes.HasPrefix(rest, []byte("<!--")):
		s.skipPast("-->")

		return

	case bytes.HasPrefix(rest, []byte("<!")), bytes.HasPrefix(rest, []byte("<?")):
		s.skipPast(">")

		return
	}

	end := tagEnd(s.src, s.pos)
	body := string(s.src[s.pos+1 : end])
	s.pos = end + 1

	closing := strings.HasPrefix(body, "/")
	name := strings.ToLower(tagName(strings.TrimPrefix(body, "/")))

	if name == "" {
		return
	}

	if closing {
		s.close(name)

		return
	}

	s.open(name, body)
}

// open は、開くタグ name を数える。
func (s *htmlScanner) open(name, body string) {
	selfClosing := strings.HasSuffix(strings.TrimRight(body, htmlSpace), "/")

	switch name {
	case "script", "style":
		if !selfClosing {
			s.skipRaw(name)
		}

	case "section":
		if s.scene != "" {
			s.depth++
		} else if id, ok := attribute(body, "data-scene"); ok && id != "" {
			s.scene = id
			s.depth = 1
		}

	case "pre":
		if s.scene != "" && !selfClosing {
			s.pre++
		}
	}
}

// close は、閉じるタグ name を数える。
func (s *htmlScanner) close(name string) {
	switch name {
	case "section":
		if s.scene == "" {
			return
		}

		s.depth--
		if s.depth == 0 {
			s.scene = ""
			s.pre = 0
		}

	case "pre":
		if s.pre > 0 {
			s.pre--
		}
	}
}

// skipPast は、pos から marker の後ろまで飛ばす。無ければ最後まで飛ばす。
func (s *htmlScanner) skipPast(marker string) {
	i := bytes.Index(s.src[s.pos:], []byte(marker))
	if i < 0 {
		s.pos = len(s.src)

		return
	}

	s.pos += i + len(marker)
}

// skipRaw は、script か style の中身を、閉じるタグの手前まで飛ばす（大文字と小文字を区別しない）。
func (s *htmlScanner) skipRaw(name string) {
	i := bytes.Index(bytes.ToLower(s.src[s.pos:]), []byte("</"+name))
	if i < 0 {
		s.pos = len(s.src)

		return
	}

	s.pos += i
}

// tagEnd は、start の < から始まるタグの > の位置を返す。属性の引用符の中の > は飛ばす。無ければ最後の位置を返す。
func tagEnd(src []byte, start int) int {
	var quote byte

	for i := start + 1; i < len(src); i++ {
		c := src[i]

		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}

		case c == '"' || c == '\'':
			quote = c
		case c == '>':
			return i
		}
	}

	return len(src) - 1
}

// tagName は、タグの中身の頭の名前を返す。
func tagName(body string) string {
	end := strings.IndexAny(body, htmlSpace+"/>")
	if end < 0 {
		return body
	}

	return body[:end]
}

// attribute は、タグの中身から属性 name の値を返す（引用符で囲んだ値と囲まない値を読む）。
func attribute(body, name string) (string, bool) {
	rest := body

	for {
		i := strings.Index(strings.ToLower(rest), name)
		if i < 0 {
			return "", false
		}

		before := byte(' ')
		if i > 0 {
			before = rest[i-1]
		}

		after := strings.TrimLeft(rest[i+len(name):], htmlSpace)
		rest = rest[i+len(name):]

		if strings.ContainsRune(htmlSpace, rune(before)) && strings.HasPrefix(after, "=") {
			return attributeValue(strings.TrimLeft(after[1:], htmlSpace)), true
		}
	}
}

// attributeValue は、= の後ろから属性の値を読み、文字参照を戻して返す。
func attributeValue(value string) string {
	if value == "" {
		return ""
	}

	if q := value[0]; q == '"' || q == '\'' {
		end := strings.IndexByte(value[1:], q)
		if end < 0 {
			return html.UnescapeString(value[1:])
		}

		return html.UnescapeString(value[1 : end+1])
	}

	end := strings.IndexAny(value, htmlSpace+">")
	if end < 0 {
		end = len(value)
	}

	return html.UnescapeString(value[:end])
}
