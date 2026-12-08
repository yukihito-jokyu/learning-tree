package video

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// errScriptShape は、script.json の形が scenes の配列（各場面は id と lines を持つ）でないことを表す。
var errScriptShape = errors.New("video: script.json has no scenes array")

// jsonGap は、JSON のトークンの間に入る、トークンでない文字（空白と区切り）。
const jsonGap = " \t\r\n:,"

// scriptWalker は、script.json を JSON のトークンで辿り、トークンのバイトの範囲を返す。
type scriptWalker struct {
	src []byte
	dec *json.Decoder
}

// jsonToken は、JSON のトークン1つと、そのバイトの範囲。
type jsonToken struct {
	value      json.Token
	start, end int
}

// scriptLine は、1つの場面の中のナレーションの文と、その JSON の文字列のバイトの範囲（引用符を含む）。
type scriptLine struct {
	value      string
	start, end int
}

// parseScriptLines は、script.json の scenes[場面].lines[番号] の文（オブジェクトならその text）を、ファイルの順に返す。
// 場面の id の並びも返す。読めなければ error を返す。
func parseScriptLines(src []byte) ([]Element, []string, error) {
	w := &scriptWalker{src: src, dec: json.NewDecoder(bytes.NewReader(src))}
	w.dec.UseNumber()

	if err := w.expectDelim('{'); err != nil {
		return nil, nil, err
	}

	var (
		out   []Element
		order []string
		found bool
	)

	for w.dec.More() {
		key, err := w.key()
		if err != nil {
			return nil, nil, err
		}

		if key != "scenes" {
			if err = w.skip(); err != nil {
				return nil, nil, err
			}

			continue
		}

		found = true

		out, order, err = w.scenes()
		if err != nil {
			return nil, nil, err
		}
	}

	if !found {
		return nil, nil, errScriptShape
	}

	return out, order, nil
}

// scenes は、scenes の配列を読み、各場面の文と id の並びを返す。
func (w *scriptWalker) scenes() ([]Element, []string, error) {
	if err := w.expectDelim('['); err != nil {
		return nil, nil, err
	}

	var (
		out   []Element
		order []string
	)

	for w.dec.More() {
		id, lines, err := w.scene()
		if err != nil {
			return nil, nil, err
		}

		order = append(order, id)

		for i, l := range lines {
			out = append(out, newElement(elementSource{
				sceneID: id, target: TargetNarration, kind: ElementKindNarration, index: i,
				raw: []byte(l.value), value: l.value, start: l.start, end: l.end,
			}))
		}
	}

	if err := w.end(); err != nil {
		return nil, nil, err
	}

	return out, order, nil
}

// scene は、1つの場面のオブジェクトを読み、id と lines の文を返す。
func (w *scriptWalker) scene() (string, []scriptLine, error) {
	if err := w.expectDelim('{'); err != nil {
		return "", nil, err
	}

	var (
		id    string
		lines []scriptLine
	)

	for w.dec.More() {
		if err := w.sceneField(&id, &lines); err != nil {
			return "", nil, err
		}
	}

	if err := w.end(); err != nil {
		return "", nil, err
	}

	if id == "" {
		return "", nil, errScriptShape
	}

	return id, lines, nil
}

// sceneField は、場面のオブジェクトの次のキーと値を読み、id か lines なら写す。ほかの値は読み飛ばす。
func (w *scriptWalker) sceneField(id *string, lines *[]scriptLine) error {
	key, err := w.key()
	if err != nil {
		return err
	}

	switch key {
	case "id":
		_, *id, err = w.str()
	case "lines":
		*lines, err = w.lines()
	default:
		err = w.skip()
	}

	return err
}

// lines は、lines の配列を読み、各文（文字列か、オブジェクトの text）を返す。text の無いオブジェクトは空の文にする。
func (w *scriptWalker) lines() ([]scriptLine, error) {
	if err := w.expectDelim('['); err != nil {
		return nil, err
	}

	var out []scriptLine

	for w.dec.More() {
		t, err := w.token()
		if err != nil {
			return nil, err
		}

		switch v := t.value.(type) {
		case string:
			out = append(out, scriptLine{value: v, start: t.start, end: t.end})
		case json.Delim:
			if v != '{' {
				return nil, errScriptShape
			}

			l, lineErr := w.lineObject()
			if lineErr != nil {
				return nil, lineErr
			}

			out = append(out, l)

		default:
			return nil, errScriptShape
		}
	}

	if err := w.end(); err != nil {
		return nil, err
	}

	return out, nil
}

// lineObject は、開いた後の文のオブジェクトを読み、text の文字列と範囲を返す。
func (w *scriptWalker) lineObject() (scriptLine, error) {
	var l scriptLine

	for w.dec.More() {
		key, err := w.key()
		if err != nil {
			return l, err
		}

		if key != "text" {
			if err = w.skip(); err != nil {
				return l, err
			}

			continue
		}

		t, s, err := w.str()
		if err != nil {
			return l, err
		}

		l = scriptLine{value: s, start: t.start, end: t.end}
	}

	if err := w.end(); err != nil {
		return l, err
	}

	return l, nil
}

// token は、次のトークンと、そのバイトの範囲を返す。
func (w *scriptWalker) token() (jsonToken, error) {
	start := int(w.dec.InputOffset())

	t, err := w.dec.Token()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return jsonToken{}, errScriptShape
		}

		return jsonToken{}, fmt.Errorf("read script.json: %w", err)
	}

	end := int(w.dec.InputOffset())
	for start < end && strings.IndexByte(jsonGap, w.src[start]) >= 0 {
		start++
	}

	return jsonToken{value: t, start: start, end: end}, nil
}

// str は、次のトークンの文字列を返す。文字列でなければ errScriptShape を返す。
func (w *scriptWalker) str() (jsonToken, string, error) {
	t, err := w.token()
	if err != nil {
		return jsonToken{}, "", err
	}

	s, ok := t.value.(string)
	if !ok {
		return jsonToken{}, "", errScriptShape
	}

	return t, s, nil
}

// end は、配列かオブジェクトの閉じるトークンを読む。
func (w *scriptWalker) end() error {
	_, err := w.token()

	return err
}

// key は、オブジェクトの次のキーを返す。
func (w *scriptWalker) key() (string, error) {
	_, s, err := w.str()

	return s, err
}

// expectDelim は、次のトークンが d であることを確かめる。
func (w *scriptWalker) expectDelim(d json.Delim) error {
	t, err := w.token()
	if err != nil {
		return err
	}

	if t.value != d {
		return errScriptShape
	}

	return nil
}

// skip は、次の値を1つ（配列とオブジェクトは中身ごと）読み飛ばす。
func (w *scriptWalker) skip() error {
	depth := 0

	for {
		t, err := w.token()
		if err != nil {
			return err
		}

		if d, ok := t.value.(json.Delim); ok {
			if d == '{' || d == '[' {
				depth++
			} else {
				depth--
			}
		}

		if depth == 0 {
			return nil
		}
	}
}

// encodeJSONString は、value を JSON の文字列にする。<・>・& を文字参照（< など）にしない（設計書の narration の書き戻し）。
func encodeJSONString(value string) ([]byte, error) {
	var b bytes.Buffer

	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(value); err != nil {
		return nil, fmt.Errorf("encode narration: %w", err)
	}

	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
