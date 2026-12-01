// 開発フローの実装の設計書（design.py）が使う、Go の読み手。
//
// 引数に受けた領域のフォルダ（pc など）の .go のファイル（_test.go を除く）を読み、
// ファイルごとの import と公開の名前（型・関数・変数・定数。メソッドとインターフェースのメソッドは 型.メソッド）を JSON で出す。
// 埋め込みで持つ公開のメソッドも 型.メソッド で出す。Go の規則のとおり、浅いほうのフィールドやメソッドが隠し、
// 同じ深さに同じ名前が2つ以上あるときは上げない。埋め込んだ型が同じパッケージか領域の別のパッケージにあるときだけ展開し、
// 領域の外の型（sync.Mutex など）の埋め込みは展開しない。型の別名（type A = B）は、B のメソッドを A.メソッド でも出す。
// ビルドの条件（//go:build とファイル名の _windows など）は、決めた機械の組（platforms）のどれかで作られるファイルだけを読む。
// 独自のビルドの名前（//go:build production など）は、付けても付けなくてもよいとして、どれかの組み合わせで作られれば読む。
// 機械の組を決めておくので、どの機械で動かしても同じ結果になる。
// 標準ライブラリだけを使い、go.mod を置かずに `go run goapi.go <フォルダ>` で動かす。
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type fileAPI struct {
	Path    string   `json:"path"`
	Imports []string `json:"imports"`
	Names   []string `json:"names"`
}

// 型への参照（パッケージは領域からのフォルダ。直下は "."）
type typeRef struct {
	dir  string
	name string
}

// 書いたままの型の参照（qual はパッケージの名前。同じパッケージなら ""）
type rawRef struct {
	qual string
	name string
}

// 1つのファイルを読んだ結果。埋め込みの展開のために、型ごとのメソッド・フィールド・埋め込み・別名を持つ
type parsedFile struct {
	api     fileAPI
	dir     string
	pkg     string              // package の名前
	imports [][2]string         // [別名, 領域の中のフォルダ]
	types   []string            // このファイルで宣言した公開の型
	methods map[string][]string // 型（非公開も含む）→ 公開のメソッド
	fields  map[string][]string // 構造体の型 → フィールドの名前（埋め込みは型の名前）
	embeds  map[string][]rawRef // 型 → 埋め込んだ型
	aliases map[string]rawRef   // 別名の型 → もとの型
	ifaces  map[string]bool     // interface の型
	bases   map[string]rawRef   // 定義の型（type Admin User）→ 元の型
}

// 領域の直下で読まないフォルダ（画面と、作ったもの）
var skipTopDirs = map[string]bool{"frontend": true, "build": true}

// どの深さでも読まないフォルダ（外の部品と、go のツールも読まないもの）
var skipDirs = map[string]bool{"node_modules": true, "testdata": true, "vendor": true}

// 作る機械の組（PC アプリの darwin・windows・linux と、スマホアプリの android）
var platforms = [][2]string{
	{"darwin", "arm64"}, {"darwin", "amd64"},
	{"windows", "amd64"}, {"windows", "arm64"},
	{"linux", "amd64"}, {"linux", "arm64"},
	{"android", "arm64"},
}

// 独自のビルドの名前として試さない名前（OS・CPU・ツールの名前と ignore）。go1.N も試さない
var knownTags = map[string]bool{
	"ignore": true, "cgo": true, "gc": true, "gccgo": true, "unix": true,
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true, "illumos": true,
	"ios": true, "js": true, "linux": true, "nacl": true, "netbsd": true, "openbsd": true, "plan9": true,
	"solaris": true, "wasip1": true, "windows": true, "zos": true,
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "armbe": true, "arm64": true, "arm64be": true,
	"loong64": true, "mips": true, "mipsle": true, "mips64": true, "mips64le": true, "mips64p32": true,
	"mips64p32le": true, "ppc": true, "ppc64": true, "ppc64le": true, "riscv": true, "riscv64": true,
	"s390": true, "s390x": true, "sparc": true, "sparc64": true, "wasm": true,
}

// 独自のビルドの名前の組み合わせを試す上限（2 の maxCustomTags 乗）
const maxCustomTags = 8

// 埋め込みをたどる深さの上限（ポインタの埋め込みの輪で止まらないように）
const maxDepth = 32

var moduleLine = regexp.MustCompile(`(?m)^module\s+(\S+)`)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "使い方: go run goapi.go <領域のフォルダ>")
		os.Exit(2)
	}
	out, err := readRegion(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func readRegion(root string) ([]fileAPI, error) {
	module := ""
	if b, err := os.ReadFile(filepath.Join(root, "go.mod")); err == nil {
		if m := moduleLine.FindSubmatch(b); m != nil {
			module = string(m[1])
		}
	}
	var files []*parsedFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == root {
				return nil
			}
			top := filepath.Dir(p) == filepath.Clean(root)
			if skipDirs[d.Name()] || (top && skipTopDirs[d.Name()]) || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		ok, err := built(p)
		if err != nil || !ok {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		x, err := readFile(p, filepath.ToSlash(rel), module)
		if err != nil {
			return err
		}
		files = append(files, x)
		return nil
	})
	if err != nil {
		return nil, err
	}
	addPromoted(files)
	out := []fileAPI{}
	for _, f := range files {
		sort.Strings(f.api.Names)
		out = append(out, f.api)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// built は、決めた機械の組のどれかで（cgo はあり・なしの両方、独自のビルドの名前はどれかの組み合わせで）そのファイルが作られるかを返す。
func built(p string) (bool, error) {
	custom, err := customTags(p)
	if err != nil {
		return false, err
	}
	for _, pl := range platforms {
		for _, cgo := range []bool{true, false} {
			for mask := 0; mask < 1<<len(custom); mask++ {
				ctx := build.Default
				ctx.GOOS, ctx.GOARCH = pl[0], pl[1]
				ctx.CgoEnabled = cgo
				ctx.BuildTags = nil
				for i, t := range custom {
					if mask&(1<<i) != 0 {
						ctx.BuildTags = append(ctx.BuildTags, t)
					}
				}
				ok, err := ctx.MatchFile(filepath.Dir(p), filepath.Base(p))
				if err != nil {
					return false, err
				}
				if ok {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

// customTags は、ファイルの //go:build（と古い形の // +build）の式にある独自のビルドの名前を返す（多すぎるときは先頭の maxCustomTags 個）。
func customTags(p string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.PackageClauseOnly|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, g := range f.Comments {
		if g.Pos() > f.Package {
			break
		}
		for _, c := range g.List {
			if !constraint.IsGoBuild(c.Text) && !constraint.IsPlusBuild(c.Text) {
				continue
			}
			expr, err := constraint.Parse(c.Text)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			expr.Eval(func(tag string) bool {
				if !knownTags[tag] && !strings.HasPrefix(tag, "go1.") && !seen[tag] && len(out) < maxCustomTags {
					seen[tag] = true
					out = append(out, tag)
				}
				return false
			})
		}
	}
	sort.Strings(out)
	return out, nil
}

func readFile(p, rel, module string) (*parsedFile, error) {
	f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	x := &parsedFile{
		api:     fileAPI{Path: rel, Imports: []string{}, Names: []string{}},
		dir:     path.Dir(rel),
		pkg:     f.Name.Name,
		methods: map[string][]string{},
		fields:  map[string][]string{},
		embeds:  map[string][]rawRef{},
		aliases: map[string]rawRef{},
		ifaces:  map[string]bool{},
		bases:   map[string]rawRef{},
	}
	for _, im := range f.Imports {
		v, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			return nil, err
		}
		x.api.Imports = append(x.api.Imports, v)
		if module == "" || !strings.HasPrefix(v, module+"/") {
			continue
		}
		alias := ""
		if im.Name != nil {
			alias = im.Name.Name
		}
		x.imports = append(x.imports, [2]string{alias, strings.TrimPrefix(v, module+"/")})
	}
	sort.Strings(x.api.Imports)
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			x.readFunc(d)
		case *ast.GenDecl:
			x.readGen(d)
		}
	}
	return x, nil
}

func (x *parsedFile) readFunc(d *ast.FuncDecl) {
	if !d.Name.IsExported() {
		return
	}
	if d.Recv == nil || len(d.Recv.List) == 0 {
		x.api.Names = append(x.api.Names, d.Name.Name)
		return
	}
	recv := receiver(d.Recv.List[0].Type)
	if recv == "" {
		return
	}
	x.methods[recv] = append(x.methods[recv], d.Name.Name)
	if ast.IsExported(recv) {
		x.api.Names = append(x.api.Names, recv+"."+d.Name.Name)
	}
}

func (x *parsedFile) readGen(d *ast.GenDecl) {
	for _, s := range d.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			x.readType(s)
		case *ast.ValueSpec:
			for _, n := range s.Names {
				if n.IsExported() {
					x.api.Names = append(x.api.Names, n.Name)
				}
			}
		}
	}
}

func (x *parsedFile) readType(s *ast.TypeSpec) {
	name := s.Name.Name
	if s.Name.IsExported() {
		x.api.Names = append(x.api.Names, name)
		x.types = append(x.types, name)
	}
	if s.Assign.IsValid() {
		if ref, ok := written(s.Type); ok {
			x.aliases[name] = ref
			return
		}
		// struct や interface の型を書いた別名（type Lit = struct{ Base }）は、その型として読む
	}
	switch t := s.Type.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		// 定義の型（type Admin User）は、元の型のフィールド・埋め込み・interface のメソッドを持つ
		if ref, ok := written(t); ok && !s.Assign.IsValid() {
			x.bases[name] = ref
		}
	case *ast.StructType:
		for _, f := range t.Fields.List {
			for _, n := range f.Names {
				x.fields[name] = append(x.fields[name], n.Name)
			}
			if len(f.Names) != 0 {
				continue
			}
			if ref, ok := written(f.Type); ok {
				x.fields[name] = append(x.fields[name], ref.name)
				x.embeds[name] = append(x.embeds[name], ref)
			}
		}
	case *ast.InterfaceType:
		x.ifaces[name] = true
		for _, f := range t.Methods.List {
			if _, isFunc := f.Type.(*ast.FuncType); !isFunc {
				if ref, ok := written(f.Type); ok {
					x.embeds[name] = append(x.embeds[name], ref)
				}
				continue
			}
			for _, n := range f.Names {
				if n.IsExported() {
					x.methods[name] = append(x.methods[name], n.Name)
					if s.Name.IsExported() {
						x.api.Names = append(x.api.Names, name+"."+n.Name)
					}
				}
			}
		}
	}
}

// written は、書いたままの型の参照を返す（*T・T[P] も T にする）。型でないもの（~int などの制約）は false。
func written(t ast.Expr) (rawRef, bool) {
	for {
		switch v := t.(type) {
		case *ast.StarExpr:
			t = v.X
		case *ast.IndexExpr:
			t = v.X
		case *ast.IndexListExpr:
			t = v.X
		case *ast.Ident:
			return rawRef{name: v.Name}, true
		case *ast.SelectorExpr:
			pkg, ok := v.X.(*ast.Ident)
			if !ok {
				return rawRef{}, false
			}
			return rawRef{qual: pkg.Name, name: v.Sel.Name}, true
		default:
			return rawRef{}, false
		}
	}
}

// region は、領域の全体の型の表（メソッド・フィールド・埋め込み・別名・interface）。
// 同じ型を機械ごとのファイルに書いたときに2回数えないよう、型ごとに名前を重ねずに持つ。
type region struct {
	methods map[typeRef][]string
	fields  map[typeRef][]string
	embeds  map[typeRef][]typeRef
	aliases map[typeRef]typeRef
	ifaces  map[typeRef]bool
	bases   map[typeRef]typeRef
	// 機械ごとのファイルに同じ型を書いたときの、ファイルごとのフィールドと埋め込み
	variants map[typeRef][]variant
}

// variant は、1つのファイルに書いた struct の型のフィールドと埋め込み。
type variant struct {
	fields []string
	embeds []typeRef
}

// addUnique は、list にまだない値だけを足す。
func addUnique[T comparable](list []T, values ...T) []T {
	for _, v := range values {
		found := false
		for _, have := range list {
			if have == v {
				found = true
				break
			}
		}
		if !found {
			list = append(list, v)
		}
	}
	return list
}

// addPromoted は、公開の型が埋め込みや別名で持つ公開のメソッドを、その型を宣言したファイルの名前に足す。
func addPromoted(files []*parsedFile) {
	r := newRegion(files)
	for _, f := range files {
		for _, t := range f.types {
			key := typeRef{dir: f.dir, name: t}
			var extra []string
			if target, ok := r.aliases[key]; ok {
				extra = r.methodSet(r.unalias(target))
			} else {
				extra = r.methodSet(key)
			}
			for _, m := range extra {
				f.api.Names = addUnique(f.api.Names, t+"."+m)
			}
		}
	}
}

func newRegion(files []*parsedFile) region {
	pkgOf := map[string]string{}
	for _, f := range files {
		pkgOf[f.dir] = f.pkg
	}
	r := region{
		methods:  map[typeRef][]string{},
		fields:   map[typeRef][]string{},
		embeds:   map[typeRef][]typeRef{},
		aliases:  map[typeRef]typeRef{},
		ifaces:   map[typeRef]bool{},
		bases:    map[typeRef]typeRef{},
		variants: map[typeRef][]variant{},
	}
	for _, f := range files {
		local := map[string]string{}
		for _, im := range f.imports {
			name := im[0]
			if name == "" {
				name = pkgOf[im[1]]
			}
			if name == "" {
				name = path.Base(im[1])
			}
			local[name] = im[1]
		}
		resolve := func(ref rawRef) (typeRef, bool) {
			if ref.qual == "" {
				return typeRef{dir: f.dir, name: ref.name}, true
			}
			dir, ok := local[ref.qual]
			return typeRef{dir: dir, name: ref.name}, ok
		}
		for t, ms := range f.methods {
			key := typeRef{dir: f.dir, name: t}
			r.methods[key] = addUnique(r.methods[key], ms...)
		}
		for t, fs := range f.fields {
			key := typeRef{dir: f.dir, name: t}
			r.fields[key] = addUnique(r.fields[key], fs...)
		}
		for t, es := range f.embeds {
			key := typeRef{dir: f.dir, name: t}
			for _, e := range es {
				if ref, ok := resolve(e); ok {
					r.embeds[key] = addUnique(r.embeds[key], ref)
				}
			}
		}
		for t := range f.fields {
			key := typeRef{dir: f.dir, name: t}
			v := variant{fields: f.fields[t]}
			for _, e := range f.embeds[t] {
				if ref, ok := resolve(e); ok {
					v.embeds = append(v.embeds, ref)
				}
			}
			r.variants[key] = append(r.variants[key], v)
		}
		for t, b := range f.bases {
			if ref, ok := resolve(b); ok {
				r.bases[typeRef{dir: f.dir, name: t}] = ref
			}
		}
		for t, a := range f.aliases {
			if ref, ok := resolve(a); ok {
				r.aliases[typeRef{dir: f.dir, name: t}] = ref
			}
		}
		for t := range f.ifaces {
			r.ifaces[typeRef{dir: f.dir, name: t}] = true
		}
	}
	for d := range r.bases {
		r.inherit(d, 0)
	}
	// 別名を受け手にして書いたメソッドは、もとの型のメソッドとして持つ（埋め込んだ型にも上がる）
	for a := range r.aliases {
		if ms, ok := r.methods[a]; ok {
			target := r.unalias(a)
			r.methods[target] = addUnique(r.methods[target], ms...)
		}
	}
	return r
}

// inherit は、定義の型に元の型のフィールド・埋め込み（interface なら元の interface の埋め込み）を写す。
// 元の型も定義の型なら、先にそちらを写す。元の型のメソッドは写さない（Go の規則）。
func (r region) inherit(d typeRef, depth int) {
	base, ok := r.bases[d]
	if !ok || depth >= maxDepth {
		return
	}
	base = r.unalias(base)
	r.inherit(base, depth+1)
	if r.ifaces[base] {
		r.ifaces[d] = true
		r.embeds[d] = addUnique(r.embeds[d], base)
		return
	}
	r.fields[d] = addUnique(r.fields[d], r.fields[base]...)
	r.embeds[d] = addUnique(r.embeds[d], r.embeds[base]...)
	if len(r.variants[d]) == 0 {
		r.variants[d] = r.variants[base]
	}
}

// unalias は、別名をもとの型までたどる。
func (r region) unalias(t typeRef) typeRef {
	for i := 0; i < maxDepth; i++ {
		next, ok := r.aliases[t]
		if !ok {
			return t
		}
		t = next
	}
	return t
}

// methodSet は、型が持つ公開のメソッド（自分のものと埋め込みで上がるもの）を返す。
func (r region) methodSet(t typeRef) []string {
	return addUnique(append([]string{}, r.methods[t]...), r.promoted(t)...)
}

// promoted は、埋め込みで上がる公開のメソッドを返す。
// interface は埋め込んだ interface のメソッドを合わせる。struct は Go の規則（浅いほうが隠す・同じ深さに2つ以上なら上げない）で上げる。
func (r region) promoted(t typeRef) []string {
	if r.ifaces[t] {
		return r.ifaceMethods(t, map[typeRef]bool{t: true})
	}
	vs := r.variants[t]
	if len(vs) <= 1 {
		return r.promotedWith(t, r.fields[t], r.embeds[t])
	}
	// 機械ごとのファイルに書いた同じ型は、ファイルごとに上げてから合わせる
	var out []string
	for _, v := range vs {
		out = addUnique(out, r.promotedWith(t, v.fields, v.embeds)...)
	}
	return out
}

// promotedWith は、struct の型のフィールドと埋め込みから、Go の規則で上がる公開のメソッドを返す。
func (r region) promotedWith(t typeRef, fields []string, embeds []typeRef) []string {
	hidden := map[string]bool{}
	for _, n := range r.methods[t] {
		hidden[n] = true
	}
	for _, n := range fields {
		hidden[n] = true
	}
	var out []string
	// 前の深さで見た型は、名前も埋め込みももう数えたので、もう一度たどらない（輪になる埋め込みでも終わる）
	visited := map[typeRef]bool{t: true}
	level := map[typeRef]int{}
	for _, e := range embeds {
		level[r.unalias(e)]++
	}
	for depth := 0; depth < maxDepth && len(level) > 0; depth++ {
		count := map[string]int{}
		isMethod := map[string]bool{}
		next := map[typeRef]int{}
		for e, times := range level {
			visited[e] = true
			for _, m := range r.ownMethods(e) {
				count[m] += times
				isMethod[m] = true
			}
			for _, fl := range r.fields[e] {
				count[fl] += times
			}
			if r.ifaces[e] {
				continue
			}
			for _, n := range r.embeds[e] {
				n = r.unalias(n)
				if !visited[n] && level[n] == 0 {
					next[n] += times
				}
			}
		}
		names := make([]string, 0, len(count))
		for n := range count {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if hidden[n] {
				continue
			}
			hidden[n] = true
			if count[n] == 1 && isMethod[n] && ast.IsExported(n) {
				out = append(out, n)
			}
		}
		level = next
	}
	return out
}

// ownMethods は、型が自分で持つ公開のメソッドを返す（interface は埋め込んだ interface の分も合わせる）。
func (r region) ownMethods(t typeRef) []string {
	if !r.ifaces[t] {
		return r.methods[t]
	}
	return addUnique(append([]string{}, r.methods[t]...), r.ifaceMethods(t, map[typeRef]bool{t: true})...)
}

// ifaceMethods は、interface が埋め込んだ interface から持つ公開のメソッドを、重ねずに合わせて返す。
func (r region) ifaceMethods(t typeRef, seen map[typeRef]bool) []string {
	var out []string
	for _, e := range r.embeds[t] {
		e = r.unalias(e)
		if seen[e] {
			continue
		}
		seen[e] = true
		out = addUnique(out, r.methods[e]...)
		out = addUnique(out, r.ifaceMethods(e, seen)...)
	}
	return out
}

// receiver は、メソッドの受け手の型の名前を返す（*T・T[P] も T にする）。
func receiver(t ast.Expr) string {
	for {
		switch v := t.(type) {
		case *ast.StarExpr:
			t = v.X
		case *ast.IndexExpr:
			t = v.X
		case *ast.IndexListExpr:
			t = v.X
		case *ast.Ident:
			return v.Name
		default:
			return ""
		}
	}
}
