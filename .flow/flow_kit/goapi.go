// 開発フローの実装の設計書（design.py）が使う、Go の読み手。
//
// 引数に受けた領域のフォルダ（pc など）の .go のファイル（_test.go を除く）を読み、
// ファイルごとの import と公開の名前（型・関数・変数・定数。メソッドとインターフェースのメソッドは 型.メソッド）を JSON で出す。
// 埋め込みで持つ公開のメソッドも 型.メソッド で出す。埋め込んだ型が同じパッケージか領域の別のパッケージにあるときだけ展開し、
// 領域の外の型（sync.Mutex など）の埋め込みは展開しない。
// ビルドの条件（//go:build とファイル名の _windows など）は、決めた機械の組（platforms）のどれかで作られるファイルだけを読む。
// 機械の組を決めておくので、どの機械で動かしても同じ結果になる。
// 標準ライブラリだけを使い、go.mod を置かずに `go run goapi.go <フォルダ>` で動かす。
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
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

// 1つのファイルを読んだ結果。埋め込みの展開のために、型ごとの自分のメソッドと埋め込みを持つ
type parsedFile struct {
	api     fileAPI
	dir     string
	types   []string             // このファイルで宣言した公開の型
	methods map[string][]string  // 受け手の型（非公開も含む）→ 公開のメソッド
	embeds  map[string][]typeRef // 型 → 埋め込んだ型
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

// built は、決めた機械の組のどれかでそのファイルが作られるか（ビルドの条件とファイル名を見る）を返す。
func built(p string) (bool, error) {
	for _, pl := range platforms {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH = pl[0], pl[1]
		ctx.CgoEnabled = true
		ok, err := ctx.MatchFile(filepath.Dir(p), filepath.Base(p))
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

func readFile(p, rel, module string) (*parsedFile, error) {
	f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	dir := path.Dir(rel)
	x := &parsedFile{
		api:     fileAPI{Path: rel, Imports: []string{}, Names: []string{}},
		dir:     dir,
		methods: map[string][]string{},
		embeds:  map[string][]typeRef{},
	}
	// import の名前 → 領域の中のフォルダ（領域の外は持たない）
	local := map[string]string{}
	for _, im := range f.Imports {
		v, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			return nil, err
		}
		x.api.Imports = append(x.api.Imports, v)
		if module == "" || !strings.HasPrefix(v, module+"/") {
			continue
		}
		name := path.Base(v)
		if im.Name != nil {
			name = im.Name.Name
		}
		local[name] = strings.TrimPrefix(v, module+"/")
	}
	sort.Strings(x.api.Imports)
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			x.readFunc(d)
		case *ast.GenDecl:
			x.readGen(d, local)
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

func (x *parsedFile) readGen(d *ast.GenDecl, local map[string]string) {
	for _, s := range d.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			x.readType(s, local)
		case *ast.ValueSpec:
			for _, n := range s.Names {
				if n.IsExported() {
					x.api.Names = append(x.api.Names, n.Name)
				}
			}
		}
	}
}

func (x *parsedFile) readType(s *ast.TypeSpec, local map[string]string) {
	name := s.Name.Name
	if s.Name.IsExported() {
		x.api.Names = append(x.api.Names, name)
		x.types = append(x.types, name)
	}
	var fields []*ast.Field
	switch t := s.Type.(type) {
	case *ast.StructType:
		fields = t.Fields.List
	case *ast.InterfaceType:
		fields = t.Methods.List
		for _, f := range fields {
			if _, isFunc := f.Type.(*ast.FuncType); !isFunc {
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
	for _, f := range fields {
		if len(f.Names) != 0 {
			continue
		}
		if ref, ok := embedded(f.Type, x.dir, local); ok {
			x.embeds[name] = append(x.embeds[name], ref)
		}
	}
}

// embedded は、埋め込んだ型の参照を返す。領域の外の型と、型でないもの（~int などの制約）は false。
func embedded(t ast.Expr, dir string, local map[string]string) (typeRef, bool) {
	for {
		switch v := t.(type) {
		case *ast.StarExpr:
			t = v.X
		case *ast.IndexExpr:
			t = v.X
		case *ast.IndexListExpr:
			t = v.X
		case *ast.Ident:
			return typeRef{dir: dir, name: v.Name}, true
		case *ast.SelectorExpr:
			pkg, ok := v.X.(*ast.Ident)
			if !ok {
				return typeRef{}, false
			}
			to, ok := local[pkg.Name]
			if !ok {
				return typeRef{}, false
			}
			return typeRef{dir: to, name: v.Sel.Name}, true
		default:
			return typeRef{}, false
		}
	}
}

// addPromoted は、公開の型が埋め込みで持つ公開のメソッドを、その型を宣言したファイルの名前に足す。
func addPromoted(files []*parsedFile) {
	methods := map[typeRef][]string{}
	embeds := map[typeRef][]typeRef{}
	for _, f := range files {
		for t, ms := range f.methods {
			ref := typeRef{dir: f.dir, name: t}
			methods[ref] = append(methods[ref], ms...)
		}
		for t, es := range f.embeds {
			ref := typeRef{dir: f.dir, name: t}
			embeds[ref] = append(embeds[ref], es...)
		}
	}
	for _, f := range files {
		for _, t := range f.types {
			own := map[string]bool{}
			for _, m := range methods[typeRef{dir: f.dir, name: t}] {
				own[m] = true
			}
			seen := map[typeRef]bool{{dir: f.dir, name: t}: true}
			added := map[string]bool{}
			var walk func(ref typeRef)
			walk = func(ref typeRef) {
				for _, e := range embeds[ref] {
					if seen[e] {
						continue
					}
					seen[e] = true
					for _, m := range methods[e] {
						if !own[m] && !added[m] {
							added[m] = true
							f.api.Names = append(f.api.Names, t+"."+m)
						}
					}
					walk(e)
				}
			}
			walk(typeRef{dir: f.dir, name: t})
		}
	}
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
