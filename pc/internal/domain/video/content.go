package video

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxEditValueLength は、手直しで直した1つの文の文字数の上限（設計書の文字数の上限の指示文 4000）。
const maxEditValueLength = 4000

// hashLength は、要素のIDに入れる元のバイトの SHA-256 の桁数（設計書の「SHA-256の先頭12桁」）。
const hashLength = 12

// Target は、手直しで直すものの種類。値は設計書の「手直しを保存する（画面で直す）」の target と同じ文字列。
type Target string

// 直すものの種類。
const (
	// TargetText は場面の文字（index.html の section[data-scene] の中の文字のトークン）。
	TargetText Target = "text"
	// TargetNarration はナレーションの文（script.json の scenes[場面].lines[番号]）。
	TargetNarration Target = "narration"
)

// ElementKind は、手直しの中身の1つの要素の種類（設計書の「動画の中身を手直しする」の1。pre の中は code、ほかは text）。
type ElementKind string

// 要素の種類。
const (
	// ElementKindText は場面の文字のうち pre の外のもの。
	ElementKindText ElementKind = "text"
	// ElementKindCode は場面の文字のうち pre の中のもの（コードの行）。
	ElementKindCode ElementKind = "code"
	// ElementKindNarration はナレーションの文。
	ElementKindNarration ElementKind = "narration"
)

// Element は、手直しの中身の1つの要素（場面の文字のトークンかナレーションの文）。
// ElementID は「場面の中の順番:元のバイトの SHA-256 の先頭12桁」、Value は画面に出す今の文
// （場面の文字は文字参照を戻したもの）。start と end は、ファイルの中の置き換える範囲のバイトの位置。
type Element struct {
	SceneID   string
	Target    Target
	Kind      ElementKind
	ElementID string
	Value     string
	index     int
	hash      string
	start     int
	end       int
}

// Scene は、手直しの中身の1つの場面。Texts は場面の文字のトークン、Narrations はナレーションの文を、ファイルの順に持つ。
type Scene struct {
	ID         string
	Texts      []Element
	Narrations []Element
}

// Content は、1本の動画の手直しの中身（index.html と script.json）。ParseContent で作る。
type Content struct {
	html   []byte
	script []byte
	texts  []Element
	lines  []Element
	order  []string
}

// Edit は、画面で直した1つの要素。NewEdit で作る。
type Edit struct {
	sceneID string
	target  Target
	index   int
	hash    string
	value   string
}

// ParseContent は、動画のフォルダの index.html と script.json から手直しの中身を取り出す（設計書の「動画の中身を手直しする」の1）。
// script.json が JSON として読めないか、scenes の形が違えば error を返す。
func ParseContent(html, script []byte) (*Content, error) {
	texts := parseHTMLTexts(html)

	lines, order, err := parseScriptLines(script)
	if err != nil {
		return nil, err
	}

	for _, t := range texts {
		if !slices.Contains(order, t.SceneID) {
			order = append(order, t.SceneID)
		}
	}

	return &Content{html: html, script: script, texts: texts, lines: lines, order: order}, nil
}

// Scenes は、場面を script.json の順に（index.html にだけある場面はその後に）返す。
func (c *Content) Scenes() []Scene {
	out := make([]Scene, 0, len(c.order))

	for _, id := range c.order {
		s := Scene{ID: id, Texts: []Element{}, Narrations: []Element{}}

		for _, t := range c.texts {
			if t.SceneID == id {
				s.Texts = append(s.Texts, t)
			}
		}

		for _, l := range c.lines {
			if l.SceneID == id {
				s.Narrations = append(s.Narrations, l)
			}
		}

		out = append(out, s)
	}

	return out
}

// NewEdit は、境界の直し（scene_id・target・element_id・value）を読む。target が text か narration でない、
// element_id が「0以上の番号:12桁の16進」でない、value が空白だけか 4000 文字を超える、のどれかなら ErrInvalidEdits を返す。
func NewEdit(sceneID, target, elementID, value string) (Edit, error) {
	t := Target(target)
	if sceneID == "" || (t != TargetText && t != TargetNarration) {
		return Edit{}, ErrInvalidEdits
	}

	num, hash, ok := strings.Cut(elementID, ":")
	if !ok || len(hash) != hashLength || strings.ToLower(hash) != hash {
		return Edit{}, ErrInvalidEdits
	}

	if _, err := hex.DecodeString(hash); err != nil {
		return Edit{}, ErrInvalidEdits
	}

	index, err := strconv.Atoi(num)
	if err != nil || index < 0 || strconv.Itoa(index) != num {
		return Edit{}, ErrInvalidEdits
	}

	if strings.TrimSpace(value) == "" || utf8.RuneCountInString(value) > maxEditValueLength {
		return Edit{}, ErrInvalidEdits
	}

	return Edit{sceneID: sceneID, target: t, index: index, hash: hash, value: value}, nil
}

// Target は直すものの種類を返す。
func (e Edit) Target() Target { return e.target }

// Stale は、edits のどれかが指す要素のハッシュが今のファイルと違うかを返す（設計書の「ハッシュが今のファイルと違えば
// REVISION_CONFLICT」）。場面か要素が無いものは見ない（Apply が ErrInvalidEdits にする）。
func (c *Content) Stale(edits []Edit) bool {
	for _, e := range edits {
		if el, ok := c.find(e); ok && el.hash != e.hash {
			return true
		}
	}

	return false
}

// Apply は、edits を書き戻した index.html と script.json を返す（設計書の「手直しを保存する（画面で直す）」）。
// edits が空、同じ要素を2回直す、場面か要素が無い、ハッシュが違う、場面の文字を書き戻した後に文字のトークンの数が変わる、
// ナレーションを書き戻した後に指した文のほかが変わる、のどれかなら ErrInvalidEdits を返す（ハッシュの違いは、
// 使う側が先に Stale で REVISION_CONFLICT にする）。直さなかったファイルは元のバイトのまま返す。
func (c *Content) Apply(edits []Edit) ([]byte, []byte, error) {
	if len(edits) == 0 {
		return nil, nil, ErrInvalidEdits
	}

	var texts, lines []replacement

	for i, e := range edits {
		if repeated(edits[:i], e) {
			return nil, nil, ErrInvalidEdits
		}

		r, err := c.replacementFor(e)
		if err != nil {
			return nil, nil, err
		}

		if e.target == TargetText {
			texts = append(texts, r)
		} else {
			lines = append(lines, r)
		}
	}

	html, err := c.applyTexts(texts)
	if err != nil {
		return nil, nil, err
	}

	script, err := c.applyLines(lines)
	if err != nil {
		return nil, nil, err
	}

	return html, script, nil
}

// repeated は、e と同じ要素を直す直しが prev にあるかを返す。
func repeated(prev []Edit, e Edit) bool {
	for _, p := range prev {
		if p.sceneID == e.sceneID && p.target == e.target && p.index == e.index {
			return true
		}
	}

	return false
}

// replacementFor は、e の書き戻しを返す。場面か要素が無いかハッシュが違えば ErrInvalidEdits を返す。
func (c *Content) replacementFor(e Edit) (replacement, error) {
	el, ok := c.find(e)
	if !ok || el.hash != e.hash {
		return replacement{}, ErrInvalidEdits
	}

	if e.target == TargetText {
		return replacement{start: el.start, end: el.end, data: []byte(escapeText(e.value))}, nil
	}

	data, err := encodeJSONString(e.value)
	if err != nil {
		return replacement{}, err
	}

	return replacement{start: el.start, end: el.end, data: data, value: e.value, el: el}, nil
}

// replacement は、ファイルの start から end のバイトを data に置き換えること。ナレーションでは直した文と元の要素も持つ。
type replacement struct {
	start int
	end   int
	data  []byte
	value string
	el    Element
}

// applyTexts は、場面の文字を書き戻し、書き戻した後の文字のトークンの数が変わらないかを確かめる。直しが無ければ元のまま返す。
func (c *Content) applyTexts(rs []replacement) ([]byte, error) {
	if len(rs) == 0 {
		return c.html, nil
	}

	out := replaceRanges(c.html, rs)
	if len(parseHTMLTexts(out)) != len(c.texts) {
		return nil, ErrInvalidEdits
	}

	return out, nil
}

// applyLines は、ナレーションの文を書き戻し、読み直して、直した文が直したとおりで、ほかの文が変わらないかを確かめる。
// 直しが無ければ元のまま返す。
func (c *Content) applyLines(rs []replacement) ([]byte, error) {
	if len(rs) == 0 {
		return c.script, nil
	}

	out := replaceRanges(c.script, rs)

	lines, _, err := parseScriptLines(out)
	if err != nil || len(lines) != len(c.lines) {
		return nil, ErrInvalidEdits
	}

	for i, l := range lines {
		want := c.lines[i].Value

		for _, r := range rs {
			if r.el.SceneID == l.SceneID && r.el.index == l.index {
				want = r.value
			}
		}

		if l.SceneID != c.lines[i].SceneID || l.Value != want {
			return nil, ErrInvalidEdits
		}
	}

	return out, nil
}

// find は、e が指す要素を返す。
func (c *Content) find(e Edit) (Element, bool) {
	all := c.texts
	if e.target == TargetNarration {
		all = c.lines
	}

	for _, el := range all {
		if el.SceneID == e.sceneID && el.index == e.index {
			return el, true
		}
	}

	return Element{}, false
}

// replaceRanges は、src の範囲を rs で置き換えたものを返す。範囲は重ならない（要素は重ならない）。
func replaceRanges(src []byte, rs []replacement) []byte {
	sorted := slices.Clone(rs)
	slices.SortFunc(sorted, func(a, b replacement) int { return a.start - b.start })

	out := make([]byte, 0, len(src))
	prev := 0

	for _, r := range sorted {
		out = append(out, src[prev:r.start]...)
		out = append(out, r.data...)
		prev = r.end
	}

	return append(out, src[prev:]...)
}

// elementSource は、要素を作るのに使う値。raw はハッシュを取る元のバイト、start と end はファイルの中の範囲。
type elementSource struct {
	sceneID    string
	target     Target
	kind       ElementKind
	index      int
	raw        []byte
	value      string
	start, end int
}

// newElement は、場面の中の index 番目の要素を、元のバイト raw のハッシュで作る。
func newElement(src elementSource) Element {
	sum := sha256.Sum256(src.raw)
	hash := hex.EncodeToString(sum[:])[:hashLength]

	return Element{
		SceneID:   src.sceneID,
		Target:    src.target,
		Kind:      src.kind,
		ElementID: fmt.Sprintf("%d:%s", src.index, hash),
		Value:     src.value,
		index:     src.index,
		hash:      hash,
		start:     src.start,
		end:       src.end,
	}
}
