from __future__ import annotations

import subprocess
import tempfile
import unittest
from collections.abc import Callable
from pathlib import Path

from flow_kit import design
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
        "}\n"
    ),
}

TS_FILES = {
    "src/hub.ts": 'import { DurableObject } from "cloudflare:workers";\n\nexport class PcRelay extends DurableObject<Env> {}\n',
    "src/index.ts": 'export { PcRelay } from "./hub";\n\nexport default {\n  fetch() {\n    return new Response(null, { status: 404 });\n  },\n};\n',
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
  U->>U: Create(name) の結果を返す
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


class DesignTest(unittest.TestCase):
    def test_check(self) -> None:
        def nothing(_root: Path) -> None:
            pass

        def rename_create(root: Path) -> None:
            edit("pc/internal/usecase/project.go", "Create(name string)", "Make(name string)")(root)

        def swap_arrows(root: Path) -> None:
            path = root / FEATURE
            text = path.read_text(encoding="utf-8")
            a, b = "  U->>D: New(name)\n", "  U->>U: Create(name) の結果を返す\n"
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
            ("公開の名前を変えて作り直さない", rename_create, ["今のコードと違う", "流れの図の「Create」がコードの公開の名前にない"]),
            # flow:#98/E4 流れの図にコードにない名前を書くと止まる
            ("流れの図にない名前", edit(FEATURE, "U->>D: New(name)", "U->>D: Delete(name)"), ["流れの図の「Delete」がコードの公開の名前にない"]),
            # flow:#98/E5 矢印の順を入れ替えても、名前がすべてあれば止めない（順と意味はレビュー役が見る）
            ("矢印の順の入れ替え", swap_arrows, []),
            # flow:#98/E8 乖離の引用の行がずれると止まる
            ("乖離の引用の行がずれる", edit(FEATURE, "docs/detailed/app.md:3", "docs/detailed/app.md:2"), ["乖離の引用 docs/detailed/app.md:2 が元の設計書の行と合わない"]),
            # flow:#98/E9 終わりの区切りを消すと、閉じていないことで止まる
            ("終わりの区切りを消す", drop_end, ["区切りが閉じていない"]),
            ("終わりの区切りの sha256 を壊す", edit(FEATURE, "<!-- design:end sha256=", "<!-- design:end sha="), ["区切りが閉じていない"]),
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
              "| internal/domain/project | project.go | ErrInvalidName・New・Project |"], ["helper", "TestHidden"]),
            # flow:#98/E6 TypeScript の領域は、エラーにせず依存の図と export の表を作る
            ("TypeScript の依存の矢印と export", relay,
             ["src_index_ts --> src_hub_ts", "| src/hub.ts | hub.ts | PcRelay |", "| src/index.ts | index.ts | PcRelay・default |"], ["cloudflare"]),
        ]
        for name, text, wants, not_wants in cases:
            with self.subTest(name):
                for want in wants:
                    self.assertIn(want, text)
                for nw in not_wants:
                    self.assertNotIn(nw, text)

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
            for scene, wants, not_wants in cases:
                with self.subTest(scene):
                    text = design.excerpt(root, FEATURE, scene)
                    self.assertTrue(text.startswith(f"## 実装の設計書（{FEATURE}）"), text)
                    for want in wants:
                        self.assertIn(want, text)
                    for nw in not_wants:
                        self.assertNotIn(nw, text)

    def test_missing_docs(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            make_repo(root)
            cases = [
                ("指さない", None, []),
                ("ある文書を指す", [FEATURE], []),
                ("ない文書を指す", ["docs/implementation/pc/none.md"], ["docs/implementation/pc/none.md がない"]),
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
            edit(FEATURE, "U->>U: Create(name)", "U->>U: Make(name)")(root)
            design.gen(root, same)
            got = design.diff(root, "HEAD")
        self.assertEqual(
            got,
            [f"- {FEATURE}：足した名前 internal/usecase/project.go:ProjectUsecase.Make／消した名前 internal/usecase/project.go:ProjectUsecase.Create／処理の流れの図 変わった"],
        )


if __name__ == "__main__":
    unittest.main()
