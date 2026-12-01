from __future__ import annotations

import contextlib
import io
import subprocess
import tempfile
import unittest
from collections.abc import Callable
from pathlib import Path

from flow_kit import cli, design
from flow_kit.records import dump
from tests.helpers import good_data, records

GO_MOD = "module example.com/pc\n\ngo 1.27\n"

GO_FILES = {
    "main.go": 'package main\n\nimport "example.com/pc/internal/usecase"\n\nfunc main() { _ = usecase.NewProjectUsecase() }\n',
    "internal/usecase/project.go": (
        "package usecase\n\n"
        'import "example.com/pc/internal/domain/project"\n\n'
        "// ProjectUsecase はプロジェクトを作る。\n"
        "type ProjectUsecase struct{ last project.Project }\n\n"
        "// NewProjectUsecase は ProjectUsecase を作る。\n"
        "func NewProjectUsecase() *ProjectUsecase { return &ProjectUsecase{} }\n\n"
        "// Create はプロジェクトを作る。\n"
        "func (u *ProjectUsecase) Create(name string) error {\n"
        "\tp, err := project.New(name)\n"
        "\tu.last = p\n"
        "\treturn err\n"
        "}\n\n"
        "func helper() {}\n"
    ),
    "internal/usecase/project_test.go": "package usecase\n\nfunc TestHidden() {}\n",
    "internal/usecase/port.go": (
        "package usecase\n\n"
        'import "example.com/pc/internal/domain/project"\n\n'
        "// ProjectRepository はプロジェクトを保存する。\n"
        "type ProjectRepository interface {\n\tSave(p project.Project) error\n}\n"
    ),
    "internal/usecase/gen.go": "//go:build ignore\n\npackage main\n\n// Ignored は作られない。\nfunc Ignored() {}\n",
    "internal/usecase/x_plan9.go": "package usecase\n\n// OnPlan9 は決めた機械の組にない。\nfunc OnPlan9() {}\n",
    "internal/usecase/x_windows.go": "package usecase\n\n// OnWindows は windows で作られる。\nfunc OnWindows() {}\n",
    "internal/usecase/x_prod.go": "//go:build production\n\npackage usecase\n\n// OnProd は独自のビルドの名前で作られる。\nfunc OnProd() {}\n",
    "internal/usecase/old_prod.go": "// +build production\n\npackage usecase\n\n// OldProd は古い形の独自のビルドの名前で作られる。\nfunc OldProd() {}\n",
    "internal/usecase/alrecv.go": (
        "package usecase\n\n"
        "// Inner は中の型。\ntype Inner struct{}\n\n"
        "// InnerAl は Inner の別名。\ntype InnerAl = Inner\n\n"
        "// Extra は別名を受け手にして書いたメソッド。\nfunc (InnerAl) Extra() {}\n\n"
        "// Outer は Inner を埋め込む。\ntype Outer struct{ Inner }\n"
    ),
    "internal/usecase/deftype.go": (
        "package usecase\n\n"
        "// Keeper は保つ。\ntype Keeper struct{}\n\n// Keep は保つ。\nfunc (Keeper) Keep() {}\n\n"
        "// User は Keeper を埋め込む。\ntype User struct{ Keeper }\n\n"
        "// Admin は User を元にした定義の型。\ntype Admin User\n\n"
        "// Reader2 は読む。\ntype Reader2 interface{ Read2() error }\n\n"
        "// Named は Reader2 を元にした定義の型。\ntype Named Reader2\n\n"
        "// Lit は struct の型を書いた別名。\ntype Lit = struct{ Keeper }\n"
    ),
    "internal/usecase/plat2.go": "package usecase\n\n// LinuxPart は linux の部品。\ntype LinuxPart struct{}\n\n// Do は動く。\nfunc (LinuxPart) Do() {}\n\n// WinPart は windows の部品。\ntype WinPart struct{}\n\n// Do は動く。\nfunc (WinPart) Do() {}\n",
    "internal/usecase/plat2_linux.go": "package usecase\n\n// Plat2 は linux では LinuxPart を埋め込む。\ntype Plat2 struct{ LinuxPart }\n",
    "internal/usecase/plat2_windows.go": "package usecase\n\n// Plat2 は windows では WinPart を埋め込む。\ntype Plat2 struct{ WinPart }\n",
    "internal/usecase/nocgo.go": "//go:build !cgo\n\npackage usecase\n\n// NoCgo は cgo なしで作られる。\nfunc NoCgo() {}\n",
    "internal/usecase/cycle.go": (
        "package usecase\n\n"
        "// CycA は輪になる埋め込みの1つ目。\n"
        "type CycA struct {\n\t*CycB\n\t*CycC\n}\n\n"
        "// Spin は回る。\n"
        "func (CycA) Spin() {}\n\n"
        "// CycB は輪になる埋め込みの2つ目。\n"
        "type CycB struct {\n\t*CycA\n\t*CycC\n}\n\n"
        "// CycC は輪になる埋め込みの3つ目。\n"
        "type CycC struct {\n\t*CycA\n\t*CycB\n}\n"
    ),
    "internal/usecase/iface.go": (
        "package usecase\n\n"
        "// R は読んで閉じる。\n"
        "type R interface {\n\tClose() error\n\tRead()\n}\n\n"
        "// W は書いて閉じる。\n"
        "type W interface {\n\tClose() error\n\tWrite()\n}\n\n"
        "// RW は R と W を合わせる。\n"
        "type RW interface {\n\tR\n\tW\n}\n"
    ),
    "internal/usecase/plat_windows.go": "package usecase\n\n// Plat は機械ごとのファイルに書く。\ntype Plat struct{}\n\n// Run は動く。\nfunc (Plat) Run() {}\n",
    "internal/usecase/plat_other.go": (
        "//go:build !windows\n\npackage usecase\n\n"
        "// Plat は機械ごとのファイルに書く。\ntype Plat struct{}\n\n// Run は動く。\nfunc (Plat) Run() {}\n\n"
        "// UsesPlat は Plat を埋め込む。\ntype UsesPlat struct{ Plat }\n\n"
        "// PlatAlias は Plat の別名。\ntype PlatAlias = Plat\n"
    ),
    "internal/domain/go-store/store.go": "package store\n\n// Base は保つ。\ntype Base struct{}\n\n// Keep は保つ。\nfunc (Base) Keep() {}\n",
    "internal/usecase/embed.go": (
        "package usecase\n\n"
        "import (\n"
        '\t"sync"\n\n'
        '\t"example.com/pc/internal/domain/go-store"\n'
        '\t"example.com/pc/internal/domain/project"\n'
        ")\n\n"
        "type base struct{}\n\n"
        "// Do は埋め込みで上がる。\n"
        "func (base) Do() {}\n\n"
        "func (base) hidden() {}\n\n"
        "// Svc は base と project.Project と領域の外の sync.Mutex と、フォルダ名とパッケージ名が違う store.Base を埋め込む。\n"
        "type Svc struct {\n\t*base\n\tproject.Project\n\tsync.Mutex\n\tstore.Base\n}\n\n"
        "// Alias は Svc の別名。\n"
        "type Alias = Svc\n\n"
        "// A は閉じる。\n"
        "type A struct{}\n\n"
        "// Close は閉じる。\n"
        "func (A) Close() {}\n\n"
        "// B も閉じる。\n"
        "type B struct{}\n\n"
        "// Close は閉じる。\n"
        "func (B) Close() {}\n\n"
        "// Both は同じ深さに Close が2つあるので Close を持たない。\n"
        "type Both struct {\n\tA\n\tB\n}\n\n"
        "// Shadow はフィールドの Do が base の Do を隠す。\n"
        "type Shadow struct {\n\tbase\n\tDo int\n}\n\n"
        "// Reader は読む。\n"
        "type Reader interface{ Read() error }\n\n"
        "// ReadCloser は Reader を埋め込む。\n"
        "type ReadCloser interface {\n\tReader\n\tClose() error\n}\n"
    ),
    "internal/domain/build/build.go": "package build\n\n// Make は作る。\nfunc Make() {}\n",
    "testdata/x.go": "package testdata\n\nfunc Hidden() {}\n",
    "internal/domain/project/project.go": (
        "package project\n\n"
        'import "errors"\n\n'
        "// ErrInvalidName は名前が正しくないこと。\n"
        'var ErrInvalidName = errors.New("project: invalid name")\n\n'
        "// Project はプロジェクト。\n"
        "type Project struct{ name string }\n\n"
        "// New はプロジェクトを作る。\n"
        "func New(name string) (Project, error) {\n"
        '\tif name == "" {\n'
        "\t\treturn Project{}, ErrInvalidName\n"
        "\t}\n"
        "\treturn Project{name: name}, nil\n"
        "}\n\n"
        "// Name は名前を返す。\n"
        "func (p Project) Name() string { return p.name }\n"
    ),
}

TS_FILES = {
    "tsconfig.json": '{"compilerOptions": {"module": "ESNext", "moduleResolution": "Bundler", "allowImportingTsExtensions": true, "resolveJsonModule": true, "noEmit": true}, "include": ["src"]}\n',
    "src/hub.ts": 'import { DurableObject } from "cloudflare:workers";\n\nexport class PcRelay extends DurableObject<Env> {}\n',
    "src/kind.ts": "export const enum Kind {\n  A,\n}\n",
    "src/routes.ts": 'export * as kinds from "./kind";\n',
    "src/a-b.ts": "export const one = 1;\n",
    "src/c.ts": "const y = 1;\nconst w = 2;\n\nexport {\n  y, // the y | value\n  w,\n};\n\nexport namespace Api {}\n",
    "src/a_b.ts": 'import { one } from "./a-b";\n\nexport const two = one + 1;\n',
    "src/fake.ts": (
        "// export function fake() {}\n"
        "/* export const Old = 1; */\n"
        "const re = /'/;\n"
        "const msg = \"import x from './ghost'\";\n"
        "export const real = String(re) + msg;\n"
    ),
    "src/def.ts": "const a = 1;\nconst b = 2;\n\nexport {\n  a,\n  b,\n};\n\nexport default function foo(): void {}\n",
    "src/all.ts": 'export * from "./def";\n',
    "src/poly.ts": "const marker = 1;\nconsole.log(marker);\n",
    "src/data.json": "{}\n",
    "src/dir/index.ts": "export const inner = 1;\n",
    "src/svc.ts": (
        'import { one } from "./a-b.ts";\n'
        'import { inner } from "./dir";\n'
        'import "./poly";\n'
        'import data from "./data.json";\n'
        'import "./look.css";\n\n'
        "export const shape = data;\n\n"
        "export class Svc {\n"
        "  run(): number {\n    return one + inner;\n  }\n\n"
        "  static make(): Svc {\n    return new Svc();\n  }\n\n"
        "  private hide(): void {}\n\n"
        "  #sec(): void {}\n"
        "}\n"
    ),
    "src/index.ts": 'const route = "/api/*"; // 道\nexport { PcRelay } from "./hub";\n\nexport default {\n  fetch() {\n    return new Response(null, { status: 404 });\n  },\n};\n\n/** 終わり */\n',
}

ORIGINAL = "# 機能\n\n1. 作るときは、名前が1文字以上で100文字以下\n"

FEATURE_DOC = """# プロジェクトを作る（pc）

## 今の実態

名前を受け取り、domain で確かめる。

## 層と依存

<!-- design:gen kind="layers" files="internal/usecase/project.go internal/domain/project/project.go" -->
<!-- design:end sha256= -->

## 公開の名前

<!-- design:gen kind="api" files="internal/usecase/project.go internal/domain/project/project.go" -->
<!-- design:end sha256= -->

## 処理の流れ

```mermaid
sequenceDiagram
  participant U as internal/usecase
  participant D as internal/domain/project
  U->>D: New(name)
  D-->>U: Project か ErrInvalidName
  U->>U: ProjectUsecase.Create(name) の結果を返す
```

## 元の設計書との乖離

- 名前の上限：元の設計書は100文字、実装は上限なし
- 元の設計書：docs/detailed/app.md:3「1. 作るときは、名前が1文字以上で100文字以下」
"""

LAYERS_DOC = """# relay の層と依存

## 層と依存

<!-- design:gen kind="layers" -->
<!-- design:end sha256= -->

## 公開の名前

<!-- design:gen kind="api" -->
<!-- design:end sha256= -->
"""


def same(_path: str, text: str) -> str:
    return text


def write(root: Path, files: dict[str, str]) -> None:
    for rel, text in files.items():
        path = root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")


def make_repo(root: Path) -> None:
    write(root, {"pc/go.mod": GO_MOD} | {f"pc/{k}": v for k, v in GO_FILES.items()})
    write(root, {f"relay/{k}": v for k, v in TS_FILES.items()})
    write(root, {"docs/detailed/app.md": ORIGINAL})
    write(root, {"docs/implementation/pc/project.md": FEATURE_DOC, "docs/implementation/relay/layers.md": LAYERS_DOC})


def edit(rel: str, old: str, new: str) -> Callable[[Path], None]:
    def change(root: Path) -> None:
        path = root / rel
        text = path.read_text(encoding="utf-8")
        assert old in text, (rel, old)
        path.write_text(text.replace(old, new, 1), encoding="utf-8")

    return change


FEATURE = "docs/implementation/pc/project.md"
RELAY = "docs/implementation/relay/layers.md"
RELAY_FLOW = "\n## 処理の流れ\n\n```mermaid\nsequenceDiagram\n  participant I as src/index.ts\n  participant H as src/hub.ts\n  I->>I: fetch(request)\n  I->>H: {}\n```\n"


def append(rel: str, text: str) -> Callable[[Path], None]:
    def change(root: Path) -> None:
        path = root / rel
        path.write_text(path.read_text(encoding="utf-8") + text, encoding="utf-8")

    return change


class DesignTest(unittest.TestCase):
    def test_check(self) -> None:
        def nothing(_root: Path) -> None:
            pass

        def rename_create(root: Path) -> None:
            edit("pc/internal/usecase/project.go", "Create(name string)", "Make(name string)")(root)

        def swap_arrows(root: Path) -> None:
            path = root / FEATURE
            text = path.read_text(encoding="utf-8")
            a, b = "  U->>D: New(name)\n", "  U->>U: ProjectUsecase.Create(name) の結果を返す\n"
            path.write_text(text.replace(a, "@@").replace(b, a).replace("@@", b), encoding="utf-8")

        def drop_end(root: Path) -> None:
            path = root / FEATURE
            lines = path.read_text(encoding="utf-8").splitlines(keepends=True)
            first_end = next(i for i, x in enumerate(lines) if x.startswith("<!-- design:end"))
            path.write_text("".join(lines[:first_end] + lines[first_end + 1 :]), encoding="utf-8")

        cases: list[tuple[str, Callable[[Path], None], list[str]]] = [
            # flow:#98/E1 同じコードで作るを2回流しても同じで、指摘は0件
            ("作ったまま", nothing, []),
            # flow:#98/E2 作った部分の表を手で1行直すと、sha256 とコードとの差で止まる
            ("作った部分を手で直す", edit(FEATURE, "| internal/domain/project", "| internal/domain/x"), ["sha256 が合わない", "今のコードと違う"]),
            # flow:#98/E3 公開の名前を変えて作り直さないと、表の差と流れの図の古い名前で止まる
            ("公開の名前を変えて作り直さない", rename_create, ["今のコードと違う", "流れの図の「ProjectUsecase.Create」がコードの公開の名前にない"]),
            # flow:#98/E4 流れの図にコードにない名前を書くと止まる
            ("流れの図にない名前", edit(FEATURE, "U->>D: New(name)", "U->>D: Delete(name)"), ["流れの図の「Delete」がコードの公開の名前にない"]),
            # flow:#98/E5 矢印の順を入れ替えても、名前がすべてあれば止めない（順と意味はレビュー役が見る）
            ("矢印の順の入れ替え", swap_arrows, []),
            # flow:#98/E8 乖離の引用の行がずれると止まる
            ("乖離の引用の行がずれる", edit(FEATURE, "docs/detailed/app.md:3", "docs/detailed/app.md:2"), ["乖離の引用 docs/detailed/app.md:2 が元の設計書の行と合わない"]),
            # flow:#98/E9 終わりの区切りを消すと、閉じていないことで止まる
            ("終わりの区切りを消す", drop_end, ["区切りが閉じていない"]),
            ("終わりの区切りの sha256 を壊す", edit(FEATURE, "<!-- design:end sha256=", "<!-- design:end sha="), ["区切りが閉じていない"]),
            ("流れの図に port のインターフェースのメソッドを書く", edit(FEATURE, "U->>D: New(name)", "U->>D: ProjectRepository.Save(p)"), []),
            ("流れの図にパッケージ名付きで無い名前を書く", edit(FEATURE, "U->>D: New(name)", "U->>D: project.Delete(name)"), ["流れの図の「Delete」"]),
            ("全角の括弧と括弧の前の空白は呼び出しとして見ない", edit(FEATURE, "U->>D: New(name)", "U->>D: SQLite（ファイル）を開き SQL (INSERT) を送る"), []),
            ("領域の外の部品の呼び出しは見ない", edit(FEATURE, "U->>D: New(name)", "U->>D: db.ExecContext(ctx) と tx.Commit()"), []),
            ("字下げした乖離の引用もずれで止まる", edit(FEATURE, "- 元の設計書：docs/detailed/app.md:3", "  - 元の設計書：docs/detailed/app.md:2"), ["乖離の引用 docs/detailed/app.md:2 が元の設計書の行と合わない"]),
            ("流れの図の頭に注釈がある", edit(FEATURE, "```mermaid\nsequenceDiagram\n  participant U as internal/usecase\n  participant D as internal/domain/project\n  U->>D: New(name)", "```mermaid\n%% 作る流れ\nsequenceDiagram\n  participant U as internal/usecase\n  participant D as internal/domain/project\n  U->>D: Delete(name)"), ["流れの図の「Delete」"]),
            ("TypeScript の流れの図の小文字の名前と、ある export", append(RELAY, RELAY_FLOW.format("PcRelay(req)")), []),
            ("TypeScript の流れの図の大文字の名前と 型.メソッド は照合しない", append(RELAY, RELAY_FLOW.format("JSON.stringify(x) と Response(body) と PcRelay.fetch(req) と Date.now()")), []),
            ("Go の流れの図のパッケージ付きの領域の外の型の呼び出し", edit(FEATURE, "U->>D: New(name)", "U->>D: sql.DB.ExecContext(ctx) と New(name)"), []),
            ("メソッドを型なしで書く", edit(FEATURE, "U->>D: New(name)", "U->>D: Create(name)"), ["流れの図の「Create」"]),
            ("乖離の節の見出しに付け足しがあっても引用のずれで止まる", edit(FEATURE, "## 元の設計書との乖離\n", "## 元の設計書との乖離（1件）\n"), []),
            ("乖離の節の見出しに付け足しがあり引用の行がずれる", lambda root: (edit(FEATURE, "## 元の設計書との乖離\n", "## 元の設計書との乖離（1件）\n")(root), edit(FEATURE, "docs/detailed/app.md:3", "docs/detailed/app.md:2")(root)), ["乖離の引用 docs/detailed/app.md:2 が元の設計書の行と合わない"]),
            ("引用先が UTF-8 でない", lambda root: (root / "docs/detailed/app.md").write_bytes("1. 作るとき".encode("shift_jis")), ["docs/detailed/app.md を読めない"]),
            ("流れの図の型の名前が古い", edit(FEATURE, "U->>D: New(name)", "U->>D: ProjectService.Create(name)"), ["流れの図の「ProjectService.Create」"]),
            ("流れの図のパッケージ付きの型の名前が古い", edit(FEATURE, "U->>D: New(name)", "U->>D: usecase.ProjectService.Create(name)"), ["流れの図の「ProjectService.Create」"]),
            ("乖離の説明の文は引用として見ない", edit(FEATURE, "- 名前の上限：", "- 元の設計書では上限がある。名前の上限："), []),
            ("今の実態の文に元の設計書と書く", edit(FEATURE, "名前を受け取り、domain で確かめる。", "元の設計書は100文字までと書いている。"), []),
            ("地の文で区切りの書き方を説明する", edit(FEATURE, "名前を受け取り、domain で確かめる。", "作る部分は `<!-- design:gen kind=\"api\" -->` の中に置く。"), []),
            ("領域の型の無いメソッド", edit(FEATURE, "U->>D: New(name)", "U->>D: ProjectUsecase.Delete(name)"), ["流れの図の「ProjectUsecase.Delete」"]),
            ("乖離の引用を * の箇条で書く", edit(FEATURE, "- 元の設計書：docs/detailed/app.md:3", "* 元の設計書：docs/detailed/app.md:2"), ["乖離の引用の形が違う"]),
            ("乖離の引用を番号の箇条で書く", edit(FEATURE, "- 元の設計書：docs/detailed/app.md:3", "1. 元の設計書：docs/detailed/app.md:2"), ["乖離の引用の形が違う"]),
            ("乖離の引用を短くして行をずらす", edit(FEATURE, "docs/detailed/app.md:3「1. 作るときは、名前が1文字以上で100文字以下」", "docs/detailed/app.md:1「1.」"), ["乖離の引用 docs/detailed/app.md:1 が元の設計書の行と合わない"]),
            ("乖離の引用の形が違う", edit(FEATURE, "- 元の設計書：docs/detailed/app.md:3", "- 元の設計書: `docs/detailed/app.md:2`"), ["乖離の引用の形が違う"]),
            # flow:#98/E14 解けない相対の import は止まる
            ("TypeScript の解けない相対の import", lambda root: write(root, {"relay/src/bad.ts": 'import { x } from "./missing";\n\nexport const y = x;\n'}), ["./missing を解けない"]),
            # flow:#98/E18 pkg.Type.Method( は Type をそのパッケージの中で照合する
            ("流れの図のパッケージにない型", edit(FEATURE, "U->>D: New(name)", "U->>D: project.ProjectUsecase.Create(name)"), ["流れの図の「ProjectUsecase.Create」"]),
            ("流れの図のパッケージにある型とメソッド", edit(FEATURE, "U->>D: New(name)", "U->>D: project.Project.Name() と usecase.ProjectUsecase.Create(name)"), []),
            # flow:#98/E17 埋め込みで持つメソッドを流れの図に書いても止まらない
            ("流れの図に埋め込みで持つメソッド", edit(FEATURE, "U->>D: New(name)", "U->>D: Svc.Do() と Svc.Name() と ReadCloser.Read()"), []),
            ("流れの図に埋め込みで持たない非公開のメソッドの名前", edit(FEATURE, "U->>D: New(name)", "U->>D: Svc.Close()"), ["流れの図の「Svc.Close」"]),
            ("知らない kind", edit(FEATURE, 'kind="api"', 'kind="apis"'), ["kind"]),
        ]
        for name, change, wants in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                make_repo(root)
                design.gen(root, same)
                first = {p: (root / p).read_text(encoding="utf-8") for p in (FEATURE, "docs/implementation/relay/layers.md")}
                design.gen(root, same)
                self.assertEqual(first, {p: (root / p).read_text(encoding="utf-8") for p in first})
                change(root)
                got = design.check(root, same)
                if not wants:
                    self.assertEqual(got, [])
                for want in wants:
                    self.assertTrue(any(want in g for g in got), got)

    def test_generated_parts(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            design.gen(root, same)
            feature = (root / FEATURE).read_text(encoding="utf-8")
            relay = (root / "docs/implementation/relay/layers.md").read_text(encoding="utf-8")
        cases = [
            ("Go の依存の矢印", feature, ['internal_usecase["internal/usecase"]', "internal_usecase --> internal_domain_project"], ["main_go"]),
            ("Go の公開の名前（メソッドは 型.メソッド、テストと非公開は出さない）", feature,
             ["| internal/usecase | project.go | NewProjectUsecase・ProjectUsecase・ProjectUsecase.Create |",
              "| internal/domain/project | project.go | ErrInvalidName・New・Project・Project.Name |"], ["helper", "TestHidden"]),
            ("TypeScript の依存の矢印と export", relay,
             ["src_index_ts --> src_hub_ts", "| src/hub.ts | hub.ts | PcRelay |", "| src/index.ts | index.ts | PcRelay・default |",
              "| src/kind.ts | kind.ts | Kind |", "| src/routes.ts | routes.ts | kinds |", "| src/c.ts | c.ts | Api・w・y |",
              'src_a_b_ts["src/a-b.ts"]', 'src_a_b_ts_2["src/a_b.ts"]', "src_a_b_ts_2 --> src_a_b_ts"], ["cloudflare", "| enum"]),
            # flow:#98/E13 コメントや文字列の中の export・import の形の文は、表にも図にも出ない
            ("TypeScript のコメントと文字列の中の export・import", relay, ["| src/fake.ts | fake.ts | real |"], ["fake()", "Old", "ghost", "src_fake_ts -->"]),
            # flow:#98/E14 複数行の export・クラスの公開のメソッド・拡張子つきと index への import
            ("TypeScript の複数行の export とクラスのメソッドと import の解き方", relay,
             ["| src/def.ts | def.ts | a・b・default |",
              "src_svc_ts --> src_a_b_ts\n", "src_svc_ts --> src_dir_index_ts\n"], ["foo", "hide", "sec", "Svc.constructor", "src_svc_ts --> src_a_b_ts_2"]),
            # flow:#98/E14 export * from で出し直した名前・モジュールでないファイルへの import・.json と .css の import
            ("TypeScript の export * from と副作用の import と .json・.css", relay,
             ["| src/all.ts | all.ts | a・b |", "src_svc_ts --> src_poly_ts", "| src/svc.ts | svc.ts | Svc・Svc.make・Svc.run・shape |"],
             ["__export", "data_json", "look"]),
        ]
        for name, text, wants, not_wants in cases:
            with self.subTest(name):
                for want in wants:
                    self.assertIn(want, text)
                for nw in not_wants:
                    self.assertNotIn(nw, text)

    def test_relay_now(self) -> None:
        # flow:#98/E6 今の relay/src の2つのファイルの領域で作ると、表は hub.ts の PcRelay と index.ts の PcRelay・default、図は index.ts → hub.ts の1本
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            write(root, {f"relay/{k}": TS_FILES[k] for k in ("tsconfig.json", "src/hub.ts", "src/index.ts")})
            files = design.read_region(root, "relay")
        self.assertEqual(
            design.build("layers", files, None),
            '```mermaid\nflowchart LR\n  src_hub_ts["src/hub.ts"]\n  src_index_ts["src/index.ts"]\n  src_index_ts --> src_hub_ts\n```\n',
        )
        self.assertEqual(
            design.build("api", files, None),
            "| 層 | ファイル | 公開の名前 |\n| --- | --- | --- |\n| src/hub.ts | hub.ts | PcRelay |\n| src/index.ts | index.ts | PcRelay・default |\n",
        )

    def test_read_go(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            files = {f["path"]: f for f in design.read_region(root, "pc")}
        cases = [
            ("インターフェースのメソッドは 型.メソッド", "internal/usecase/port.go", ["ProjectRepository", "ProjectRepository.Save"]),
            # flow:#98/E17 埋め込みで持つ公開のメソッドは 型.メソッド で出す（同じパッケージ・フォルダ名と違う名前のパッケージを含む領域の別のパッケージ・interface・別名）。
            # 領域の外の型（sync.Mutex）は展開せず、同じ深さに2つあるもの（Both の Close）とフィールドが隠すもの（Shadow の Do）は出さない
            ("埋め込みで持つメソッド", "internal/usecase/embed.go",
             ["A", "A.Close", "Alias", "Alias.Do", "Alias.Keep", "Alias.Name", "B", "B.Close", "Both", "ReadCloser", "ReadCloser.Close", "ReadCloser.Read",
              "Reader", "Reader.Read", "Shadow", "Svc", "Svc.Do", "Svc.Keep", "Svc.Name"]),
            # flow:#98/E16 _windows.go は決めた機械の組で作られ、独自のビルドの名前のファイルも付ければ作られるので読む
            ("windows で作られるファイル", "internal/usecase/x_windows.go", ["OnWindows"]),
            ("独自のビルドの名前で作られるファイル", "internal/usecase/x_prod.go", ["OnProd"]),
            ("cgo なしで作られるファイル", "internal/usecase/nocgo.go", ["NoCgo"]),
            ("// +build だけの独自のビルドの名前で作られるファイル", "internal/usecase/old_prod.go", ["OldProd"]),
            # flow:#98/E17 別名を受け手にしたメソッドは、もとの型と埋め込んだ型にも付く
            ("別名を受け手にしたメソッド", "internal/usecase/alrecv.go", ["Inner", "Inner.Extra", "InnerAl", "InnerAl.Extra", "Outer", "Outer.Extra"]),
            # flow:#98/E17 定義の型は元の型の埋め込みと interface のメソッドを持ち、struct の型を書いた別名も埋め込みのメソッドを持つ
            ("定義の型と struct の型の別名", "internal/usecase/deftype.go",
             ["Admin", "Admin.Keep", "Keeper", "Keeper.Keep", "Lit", "Lit.Keep", "Named", "Named.Read2", "Reader2", "Reader2.Read2", "User", "User.Keep"]),
            # flow:#98/E17 機械ごとのファイルで同じ型に違う型を埋め込んでも、どちらのファイルでもメソッドを持つ
            ("機械ごとに違う型を埋め込む同じ型（linux）", "internal/usecase/plat2_linux.go", ["Plat2", "Plat2.Do"]),
            ("機械ごとに違う型を埋め込む同じ型（windows）", "internal/usecase/plat2_windows.go", ["Plat2", "Plat2.Do"]),
            # flow:#98/E17 輪になる埋め込みでも終わり、interface の埋め込みはメソッドを合わせ、機械ごとのファイルの同じ型は1つとして数える
            ("輪になる埋め込み", "internal/usecase/cycle.go", ["CycA", "CycA.Spin", "CycB", "CycB.Spin", "CycC", "CycC.Spin"]),
            ("interface の埋め込みの同じメソッド", "internal/usecase/iface.go", ["R", "R.Close", "R.Read", "RW", "RW.Close", "RW.Read", "RW.Write", "W", "W.Close", "W.Write"]),
            ("機械ごとのファイルの同じ型", "internal/usecase/plat_other.go", ["Plat", "Plat.Run", "PlatAlias", "PlatAlias.Run", "UsesPlat", "UsesPlat.Run"]),
            ("深いところの build という名前のパッケージも読む", "internal/domain/build/build.go", ["Make"]),
        ]
        for name, path, names in cases:
            with self.subTest(name):
                self.assertEqual(files[path]["names"], names)
        self.assertNotIn("testdata/x.go", files)
        # flow:#98/E16 ビルドの条件で作られないファイル（//go:build ignore・決めた機械の組にない _plan9.go）は読まない
        self.assertNotIn("internal/usecase/gen.go", files)
        self.assertNotIn("internal/usecase/x_plan9.go", files)

    def test_prettier(self) -> None:
        # flow:#98/E7 作る時点で Prettier を通すので、作ったあとに Prettier を通しても変わらず、確かめるも通る
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            design.gen(root, design.run_prettier)
            for rel in (FEATURE, "docs/implementation/relay/layers.md"):
                with self.subTest(rel):
                    text = (root / rel).read_text(encoding="utf-8")
                    self.assertEqual(design.run_prettier(rel, text), text)
            self.assertEqual(design.check(root, design.run_prettier), [])

    def test_excerpt(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            design.gen(root, same)
            cases = [
                ("解釈", ["### 今の実態", "### 層と依存", "### 処理の流れ", "### 元の設計書との乖離"], ["### 公開の名前", "design:gen"]),
                ("計画", ["### 層と依存", "### 公開の名前", "### 処理の流れ"], ["### 今の実態", "### 元の設計書との乖離"]),
                ("PR", ["### 処理の流れ", "### 元の設計書との乖離"], ["### 層と依存"]),
            ]
            with self.subTest("節の中の見出しは節の題より1段下げる"):
                edit(FEATURE, "## 今の実態\n\n", "## 今の実態\n\n### 作るとき\n\n")(root)
                self.assertIn("### 今の実態\n\n#### 作るとき", design.excerpt(root, FEATURE, "解釈"))
            with self.subTest("無い文書"), self.assertRaises(ValueError):
                design.excerpt(root, "docs/implementation/pc/none.md", "解釈")
            for scene, wants, not_wants in cases:
                with self.subTest(scene):
                    text = design.excerpt(root, FEATURE, scene)
                    self.assertTrue(text.startswith(f"## 実装の設計書（{FEATURE}）"), text)
                    for want in wants:
                        self.assertIn(want, text)
                    for nw in not_wants:
                        self.assertNotIn(nw, text)

    def test_gen_all_or_nothing(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            edit(RELAY, 'kind="api"', 'kind="apis"')(root)
            before = (root / FEATURE).read_text(encoding="utf-8")
            with self.assertRaises(ValueError):
                design.gen(root, same)
            self.assertEqual((root / FEATURE).read_text(encoding="utf-8"), before)

    def test_missing_docs(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            cases = [
                ("指さない", None, []),
                ("ある文書を指す", [FEATURE], []),
                ("ない文書を指す", ["docs/implementation/pc/none.md"], ["docs/implementation/pc/none.md がない"]),
                ("一覧でない", FEATURE, []),
            ]
            for name, paths, wants in cases:
                with self.subTest(name):
                    data = good_data()
                    if paths is not None:
                        data["interpretation.yaml"]["design_docs"] = paths
                    got = design.missing_docs(records(data), root)
                    self.assertEqual(len(got), len(wants), got)
                    for want in wants:
                        self.assertTrue(any(want in g for g in got), got)

    def test_diff(self) -> None:
        def git(root: Path, *args: str) -> None:
            subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)

        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            design.gen(root, same)
            git(root, "init", "-q")
            git(root, "add", ".")
            git(root, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "base")
            edit("pc/internal/usecase/project.go", "Create(name string)", "Make(name string)")(root)
            edit(FEATURE, "U->>U: ProjectUsecase.Create(name)", "U->>U: ProjectUsecase.Make(name)")(root)
            design.gen(root, same)
            got = design.diff(root, "HEAD")
            with self.assertRaises(ValueError):
                design.diff(root, "nosuchref")
        self.assertEqual(
            got,
            [f"- {FEATURE}：足した名前 internal/usecase/project.go:ProjectUsecase.Make／消した名前 internal/usecase/project.go:ProjectUsecase.Create／処理の流れの図 変わった"],
        )

    def test_diff_japanese_name(self) -> None:
        # flow:#98/E15 日本語の名前の実装の設計書でも、変えた名前だけを差に出す
        def git(root: Path, *args: str) -> None:
            subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)

        doc = "docs/implementation/pc/作る.md"
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            (root / FEATURE).rename(root / doc)
            design.gen(root, same)
            git(root, "init", "-q")
            git(root, "add", ".")
            git(root, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "base")
            edit("pc/internal/usecase/project.go", "Create(name string)", "Make(name string)")(root)
            edit(doc, "U->>U: ProjectUsecase.Create(name)", "U->>U: ProjectUsecase.Make(name)")(root)
            design.gen(root, same)
            got = design.diff(root, "HEAD")
        self.assertEqual(
            got,
            [f"- {doc}：足した名前 internal/usecase/project.go:ProjectUsecase.Make／消した名前 internal/usecase/project.go:ProjectUsecase.Create／処理の流れの図 変わった"],
        )



def git(root: Path, *args: str) -> None:
    subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", *args], cwd=root, check=True, capture_output=True)


def flow(root: Path, *args: str) -> tuple[int, str]:
    out = io.StringIO()
    with contextlib.redirect_stdout(out):
        code = cli.main(list(args), root=root)
    return code, out.getvalue()


class DesignFlowTest(unittest.TestCase):
    """flow show・report・check を、実装の設計書のある一時のリポジトリで流す（E10〜E12）。"""

    def repo(self, root: Path, design_docs: list[str] | None, change_code: bool) -> None:
        make_repo(root)
        design.gen(root, same)
        git(root, "init", "-q", "-b", "develop")
        git(root, "add", ".")
        git(root, "commit", "-q", "-m", "base")
        git(root, "switch", "-q", "-c", "feature/12")
        data = good_data()
        data["claims.yaml"][3]["stage"] = "解釈"
        data["claims.yaml"].append({"claim": "計画の主張", "level": "確かめていない", "stage": "計画", "evidence": {"kind": "none"}})
        if design_docs is not None:
            data["interpretation.yaml"]["design_docs"] = design_docs
        folder = root / ".flow" / "issues" / "12"
        folder.mkdir(parents=True)
        for name, value in data.items():
            dump(folder / name, value)
        if change_code:
            edit("pc/internal/usecase/project.go", "Create(name string)", "Make(name string)")(root)
            edit(FEATURE, "U->>U: ProjectUsecase.Create(name)", "U->>U: ProjectUsecase.Make(name)")(root)
            design.gen(root, same)
        git(root, "add", ".")
        git(root, "commit", "-q", "-m", "change")

    def test_show(self) -> None:
        # flow:#98/E10 design_docs で実装の設計書を指した issue では、show に場面ごとの節が入る
        cases = [
            ("解釈", ["## 実装の設計書（docs/implementation/pc/project.md）", "### 今の実態", "### 層と依存", "### 処理の流れ", "### 元の設計書との乖離"], ["### 公開の名前"]),
            ("計画", ["## 実装の設計書（docs/implementation/pc/project.md）", "### 層と依存", "### 公開の名前", "### 処理の流れ"], ["### 今の実態", "### 元の設計書との乖離"]),
        ]
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.repo(root, [FEATURE], change_code=False)
            for stage, wants, not_wants in cases:
                with self.subTest(stage):
                    code, text = flow(root, "show", stage, "12")
                    self.assertEqual(code, 0, text)
                    section = text[text.index("## 実装の設計書（") : text.index("## 主張と確かさ")]
                    for want in wants:
                        self.assertIn(want, section)
                    for nw in not_wants:
                        self.assertNotIn(nw, section)

    def test_report_of_other_issue(self) -> None:
        # flow:#98/E12 枝の issue でない記録の説明文は、今までどおり「実装の設計書はまだない」で、今の枝の実装の設計書の差を入れない
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.repo(root, [FEATURE], change_code=True)
            other = root / ".flow" / "issues" / "13"
            other.mkdir(parents=True)
            for name, value in good_data().items():
                dump(other / name, value)
            code, text = flow(root, "report", "13")
        self.assertEqual(code, 0, text)
        self.assertIn("## 4. 実装の設計書の、予定と実際の差\n\n- 実装の設計書はまだない（作り方は決まっていない）\n", text)

    def test_report(self) -> None:
        # flow:#98/E11 実装の設計書を変えた PR では、4節に develop との名前の差と、処理の流れ・乖離が入る
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.repo(root, [FEATURE], change_code=True)
            code, text = flow(root, "report", "12")
        self.assertEqual(code, 0, text)
        four = text[text.index("## 4. ") : text.index("## 5. ")]
        for want in (
            "実際（develop との名前の差）：",
            f"- {FEATURE}：足した名前 internal/usecase/project.go:ProjectUsecase.Make／消した名前 internal/usecase/project.go:ProjectUsecase.Create／処理の流れの図 変わった",
            f"#### 実装の設計書（{FEATURE}）",
            "##### 処理の流れ",
            "##### 元の設計書との乖離",
            "- 元の設計書：docs/detailed/app.md:3",
        ):
            self.assertIn(want, four)
        self.assertNotIn("実装の設計書はまだない", four)

    def test_without_design(self) -> None:
        # flow:#98/E12 実装の設計書を指さず変えない issue では、show・report は今までどおりで、check の指摘も増えない
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.repo(root, None, change_code=False)
            outputs = {stage: flow(root, "show", stage, "12") for stage in ("解釈", "計画")}
            outputs["report"] = flow(root, "report", "12")
            checked = design.check(root, same)
            missing = design.missing_docs(records(good_data()), root)
        for name, (code, text) in outputs.items():
            with self.subTest(name):
                self.assertEqual(code, 0, text)
                self.assertNotIn("## 実装の設計書（", text)
        self.assertIn("## 4. 実装の設計書の、予定と実際の差\n\n- 実装の設計書は変えていない\n", outputs["report"][1])
        self.assertIn("- 実装の設計書はまだない", outputs["計画"][1])
        self.assertEqual(checked, [])
        self.assertEqual(missing, [])


if __name__ == "__main__":
    unittest.main()
