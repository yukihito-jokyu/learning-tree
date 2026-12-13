package agentconnection

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// opAnd と opPipe は、命令の文の中で許すつなぎ（&& と |）。ほかのつなぎ（; || & リダイレクトなど）は許さない。
const (
	opAnd  = "&&"
	opPipe = "|"
)

// readOnlyCommands は、sed の書き換えと同じ命令の中で、確かめのために続けてよい読むだけの命令。
// リダイレクトは許さないので、これらは標準出力にしか書かない。
var readOnlyCommands = []string{"grep", "head", "tail", "wc", "cat", "ls"}

// substFlags は、sed の s の式の後ろに付けてよい印。w（ファイルへ書く）と e（命令を実行する）は含めない。
const substFlags = "gIi0123456789"

// substDelims は、s の式の区切りに使ってよい文字。\・空白・英数字・[ と、ASCII の外の文字は含めない。
const substDelims = "/|#:,@!%+_-=~^"

// word は、命令の文を区切った1語。op は、引用符の外の && か |。
type word struct {
	text string
	op   bool
}

// EditTargets は、作成の AI が求めた命令の文が、許す形のファイルの書き換えの命令なら、書き換える先の絶対パス
// （cd の先を含む）を返す（設計書の判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）。
// 許す形は、&& でつないだ次の部分だけからなり、sed -i ” を1つ以上含む命令である。
//
//   - cd <絶対パス>：以後の相対パスの起点にする
//   - sed -i ” [-E|-r] (-e <式>)... <ファイル>...、または sed -i ” [-E|-r] <式> <ファイル>...：式は s の置き換えだけ
//   - 読むだけの命令（grep・head・tail・wc・cat・ls）を | でつないだもの
//
// 変数・命令の置換・ワイルドカード・リダイレクト・ほかのつなぎ・.. を含むパス・cd の前の相対パスがあれば、形に合わないとする。
// パスがフォルダの中かは見ない（シンボリックリンクを解いてから、呼び手が確かめる）。
func EditTargets(command string) ([]string, bool) {
	words, ok := splitWords(command)
	if !ok {
		return nil, false
	}

	st := &editState{targets: []string{}}
	for _, part := range splitOn(words, opAnd) {
		if !st.add(part) {
			return nil, false
		}
	}

	if st.edits == 0 {
		return nil, false
	}

	return st.targets, true
}

// editState は、&& でつないだ部分を前から読むときの、相対パスの起点（cd の先）と、集めた書き換える先。
type editState struct {
	base    string
	targets []string
	edits   int
}

// add は、&& でつないだ1つの部分を読む。許す形でなければ偽を返す。
func (st *editState) add(part []word) bool {
	cmds := [][]string{}
	for _, c := range splitOn(part, opPipe) {
		cmds = append(cmds, texts(c))
	}

	if len(cmds) == 1 && len(cmds[0]) > 0 {
		switch cmds[0][0] {
		case "cd":
			return st.cd(cmds[0][1:])
		case "sed":
			return st.sed(cmds[0][1:])
		}
	}

	for _, argv := range cmds {
		if len(argv) == 0 || !slices.Contains(readOnlyCommands, argv[0]) {
			return false
		}
	}

	return true
}

// cd は、cd の引数（絶対パス1つ）を相対パスの起点にし、書き換える先にも足す。
func (st *editState) cd(args []string) bool {
	if len(args) != 1 || !filepath.IsAbs(args[0]) || hasParent(args[0]) {
		return false
	}

	st.base = args[0]
	st.targets = append(st.targets, st.base)

	return true
}

// sed は、sed の引数が許す形なら、書き換えるファイルを絶対パスにして足す。
func (st *editState) sed(args []string) bool {
	files, ok := sedFiles(args)
	if !ok {
		return false
	}

	for _, f := range files {
		p, ok := absPath(f, st.base)
		if !ok {
			return false
		}

		st.targets = append(st.targets, p)
	}

	st.edits++

	return true
}

// lexer は、命令の文を前から語に区切る。
type lexer struct {
	rs     []rune
	i      int
	words  []word
	cur    strings.Builder
	inWord bool
}

// splitWords は、命令の文を語に区切る。単一引用符の中はそのまま、二重引用符の中は展開の無い文字だけ、
// 引用符の外は展開の無い文字だけを受ける。空白で区切った && と | はつなぎの語にする。ほかの文字があれば受けない。
func splitWords(s string) ([]word, bool) {
	l := &lexer{rs: []rune(s)}

	for l.i < len(l.rs) {
		if !l.next() {
			return nil, false
		}
	}

	l.flush()

	return l.words, len(l.words) > 0
}

// next は、今の位置の1文字か、引用符の中身か、つなぎを読む。受けない文字なら偽を返す。
func (l *lexer) next() bool {
	r := l.rs[l.i]

	switch {
	case r == ' ' || r == '\t':
		l.flush()

		l.i++

		return true

	case r == '\'':
		return l.quoted('\'', "")
	case r == '"':
		return l.quoted('"', "$`\\!")
	case r == '&' || r == '|':
		return l.operator()
	case safeUnquoted(r):
		l.cur.WriteRune(r)

		l.inWord = true
		l.i++

		return true

	default:
		return false
	}
}

// quoted は、引用符 q で閉じる中身を今の語に足す。閉じていないか、中に banned の文字があれば偽を返す。
func (l *lexer) quoted(q rune, banned string) bool {
	end := slices.Index(l.rs[l.i+1:], q)
	if end < 0 {
		return false
	}

	body := string(l.rs[l.i+1 : l.i+1+end])
	if strings.ContainsAny(body, banned) {
		return false
	}

	l.cur.WriteString(body)

	l.inWord = true
	l.i += end + len("''") // 開きと閉じの引用符

	return true
}

// operator は、語の外にある、空白か終わりで閉じた && か | を、つなぎの語にする。ほかなら偽を返す。
func (l *lexer) operator() bool {
	op, n := operatorAt(l.rs, l.i)
	if l.inWord || op == "" {
		return false
	}

	l.words = append(l.words, word{text: op, op: true})
	l.i += n

	return true
}

// flush は、読みかけの語を語の並びに入れる。
func (l *lexer) flush() {
	if !l.inWord {
		return
	}

	l.words = append(l.words, word{text: l.cur.String()})
	l.cur.Reset()

	l.inWord = false
}

// operatorAt は、rs[i] から始まる、空白か終わりで閉じた && か | を返す。ほかなら空を返す。
func operatorAt(rs []rune, i int) (string, int) {
	for _, op := range []string{opAnd, opPipe} {
		n := len(op)
		if i+n <= len(rs) && string(rs[i:i+n]) == op && (i+n == len(rs) || rs[i+n] == ' ' || rs[i+n] == '\t') {
			return op, n
		}
	}

	return "", 0
}

// safeUnquoted は、引用符の外にあってもシェルが展開も解釈もしない文字かを返す。= は含めない
// （zsh は語の先頭の =名前 を、PATH にある命令の実体のパスに置き換えるため）。
func safeUnquoted(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_./-+,:@%", r)
}

// splitOn は、語の並びを、つなぎの語 op で分ける。op 以外のつなぎの語は残し、呼び手がさらに分ける。
func splitOn(words []word, op string) [][]word {
	parts := [][]word{{}}

	for _, w := range words {
		if w.op && w.text == op {
			parts = append(parts, []word{})

			continue
		}

		parts[len(parts)-1] = append(parts[len(parts)-1], w)
	}

	return parts
}

// texts は、語の並びの文字だけを返す。
func texts(ws []word) []string {
	out := make([]string, 0, len(ws))
	for _, w := range ws {
		out = append(out, w.text)
	}

	return out
}

// sedFiles は、sed の引数（sed の後ろ）が許す形なら、書き換えるファイルを返す。
// -i の後ろの ” は、macOS の sed の控えのファイルを作らない印として要る。
func sedFiles(args []string) ([]string, bool) {
	if len(args) < 2 || args[0] != "-i" || args[1] != "" {
		return nil, false
	}

	scripts, files, ok := sedScripts(args[2:])
	if !ok || len(files) == 0 {
		return nil, false
	}

	for _, f := range files {
		if f == "" || strings.HasPrefix(f, "-") {
			return nil, false
		}
	}

	for _, s := range scripts {
		if !substOnly(s) {
			return nil, false
		}
	}

	return files, true
}

// sedScripts は、-i ” の後ろの印（-E・-r・-e <式>）を読み、式と残り（ファイル）を返す。-e が無ければ最初の語を式とする。
// ほかの印（-f・-n など）があれば ok が偽。
func sedScripts(args []string) ([]string, []string, bool) {
	scripts := []string{}
	i := 0

	for ; i < len(args) && strings.HasPrefix(args[i], "-"); i++ {
		switch {
		case args[i] == "-E" || args[i] == "-r":
		case args[i] == "-e" && i+1 < len(args):
			i++
			scripts = append(scripts, args[i])
		default:
			return nil, nil, false
		}
	}

	if len(scripts) > 0 {
		return scripts, args[i:], true
	}

	if i >= len(args) {
		return nil, nil, false
	}

	return []string{args[i]}, args[i+1:], true
}

// substOnly は、sed の式が、; か改行で区切った s の置き換え（印は substFlags だけ）だけからなるかを返す。
// 番地・ほかの命令（w・r・e など）・s の w と e の印があれば外す。
func substOnly(script string) bool {
	rs := []rune(script)
	count := 0

	for i := skipSeparators(rs, 0); i < len(rs); i = skipSeparators(rs, i) {
		next, ok := substAt(rs, i)
		if !ok {
			return false
		}

		i = next
		count++
	}

	return count > 0
}

// skipSeparators は、式の区切り（空白・改行・;）を読み飛ばした位置を返す。
func skipSeparators(rs []rune, i int) int {
	for i < len(rs) && strings.ContainsRune(" \t\n;", rs[i]) {
		i++
	}

	return i
}

// substAt は、rs[i] から始まる1つの s の置き換えを読み、その次の位置を返す。s の形でなければ ok が偽。
func substAt(rs []rune, i int) (int, bool) {
	if rs[i] != 's' || i+1 >= len(rs) {
		return 0, false
	}

	delim := rs[i+1]
	if !strings.ContainsRune(substDelims, delim) {
		return 0, false
	}

	// 型（1つ目の部分）に [ があれば外す。sed は [...] の中の区切りの文字で型を閉じないので、読み方がずれると、
	// 後ろに w や e の印を隠せる
	start := i + len("s/") // s と区切りの次

	end, ok := skipPart(rs, start, delim)
	if !ok || slices.Contains(rs[start:end], '[') {
		return 0, false
	}

	if i, ok = skipPart(rs, end, delim); !ok {
		return 0, false
	}

	for i < len(rs) && strings.ContainsRune(substFlags, rs[i]) {
		i++
	}

	if i < len(rs) && !strings.ContainsRune(" \t\n;", rs[i]) {
		return 0, false
	}

	return i, true
}

// skipPart は、s の式の、delim で閉じる1つの部分（型か置き換え）を読み飛ばし、閉じた delim の次の位置を返す。
// \ は次の1文字を文字のままにする。閉じないか、\ の無い改行があれば ok が偽。
func skipPart(rs []rune, i int, delim rune) (int, bool) {
	for i < len(rs) {
		switch rs[i] {
		case '\\':
			i += 2
		case delim:
			return i + 1, true
		case '\n':
			return 0, false
		default:
			i++
		}
	}

	return 0, false
}

// absPath は、命令の中のパスを絶対パスにする。相対パスは、同じ命令の前の cd の先（base）からとし、
// cd が無ければ外す（作成の AI のシェルの今のフォルダは、許可を聞かない cd で変わりうるため分からない）。
func absPath(p, base string) (string, bool) {
	if hasParent(p) {
		return "", false
	}

	if filepath.IsAbs(p) {
		return p, true
	}

	if base == "" {
		return "", false
	}

	return filepath.Join(base, p), true
}

// hasParent は、パスの要素に .. があるかを返す。
func hasParent(p string) bool {
	return slices.Contains(strings.Split(filepath.ToSlash(p), "/"), "..")
}
