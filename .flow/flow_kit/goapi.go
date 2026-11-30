// 開発フローの実装の設計書（design.py）が使う、Go の読み手。
//
// 引数に受けた領域のフォルダ（pc など）の .go のファイル（_test.go を除く）を読み、
// ファイルごとの import と公開の名前（型・関数・変数・定数。メソッドとインターフェースのメソッドは 型.メソッド）を JSON で出す。
// 標準ライブラリだけを使い、go.mod を置かずに `go run goapi.go <フォルダ>` で動かす。
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type fileAPI struct {
	Path    string   `json:"path"`
	Imports []string `json:"imports"`
	Names   []string `json:"names"`
}

// 領域の直下で読まないフォルダ（画面と、作ったもの）
var skipTopDirs = map[string]bool{"frontend": true, "build": true}

// どの深さでも読まないフォルダ（外の部品と、go のツールも読まないもの）
var skipDirs = map[string]bool{"node_modules": true, "testdata": true, "vendor": true}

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
	out := []fileAPI{}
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
		x, err := readFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		x.Path = filepath.ToSlash(rel)
		out = append(out, x)
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

func readFile(path string) (fileAPI, error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return fileAPI{}, err
	}
	x := fileAPI{Imports: []string{}, Names: []string{}}
	for _, im := range f.Imports {
		v, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			return fileAPI{}, err
		}
		x.Imports = append(x.Imports, v)
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			if d.Recv == nil || len(d.Recv.List) == 0 {
				x.Names = append(x.Names, d.Name.Name)
				continue
			}
			if recv := receiver(d.Recv.List[0].Type); recv != "" && ast.IsExported(recv) {
				x.Names = append(x.Names, recv+"."+d.Name.Name)
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						x.Names = append(x.Names, s.Name.Name)
						x.Names = append(x.Names, interfaceMethods(s)...)
					}
				case *ast.ValueSpec:
					for _, n := range s.Names {
						if n.IsExported() {
							x.Names = append(x.Names, n.Name)
						}
					}
				}
			}
		}
	}
	sort.Strings(x.Imports)
	sort.Strings(x.Names)
	return x, nil
}

// interfaceMethods は、公開のインターフェースの公開のメソッドを 型.メソッド で返す。
func interfaceMethods(s *ast.TypeSpec) []string {
	it, ok := s.Type.(*ast.InterfaceType)
	if !ok || it.Methods == nil {
		return nil
	}
	var out []string
	for _, f := range it.Methods.List {
		if _, isFunc := f.Type.(*ast.FuncType); !isFunc {
			continue
		}
		for _, n := range f.Names {
			if n.IsExported() {
				out = append(out, s.Name.Name+"."+n.Name)
			}
		}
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
