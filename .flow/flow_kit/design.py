"""段階5：実装の設計書（docs/implementation/<領域>/*.md）を作り、確かめ、場面ごとに出す（8章、10章 部品7）。

1つの文書に、コードから作る部分（層と依存の図・公開の名前の表）と、AI が書く部分（処理の流れの図・乖離）を並べる。
作る部分は `<!-- design:gen kind="layers|api" [files="..."] -->` と `<!-- design:end sha256=... -->` の
区切りの中に置き、手では直さない。区切りの中は、作る時点で文書全体を Prettier に通してから sha256 を書く
（Prettier はコミットの前に表の列をそろえ、注釈の前後に空行を足すので、通さないと毎回「手で直された」になる）。

Go は goapi.go（標準の go/parser）で、TypeScript は src の .ts を正規表現で読む。
"""

from __future__ import annotations

import hashlib
import json
import re
import subprocess
from collections.abc import Callable
from pathlib import Path, PurePosixPath
from typing import Any

from flow_kit.records import Records

DOCS_DIR = PurePosixPath("docs/implementation")
FLOW_KIT = Path(__file__).resolve().parent
REPO = FLOW_KIT.parents[1]
GOAPI = FLOW_KIT / "goapi.go"

# (文書のリポジトリからのパス, 文書) -> 整形した文書
Prettier = Callable[[str, str], str]

GEN = re.compile(
    r"^<!-- design:gen (?P<args>[^>\n]*?) -->\n(?P<body>(?:(?!<!-- design:).)*?)<!-- design:end sha256=(?P<sha>[0-9a-f]*) -->",
    re.S | re.M,
)
MARK = re.compile(r"^<!-- design:(?:gen|end)\b", re.M)
ARG = re.compile(r'(\w+)="([^"]*)"')
KINDS = ("layers", "api")
API_HEADER = ("層", "ファイル", "公開の名前")
NO_NAMES = "（なし）"

# 流れの図の矢印の文の中の「名前(」。前に パッケージ. や 型. や 受け手. が付いてもよい。括弧は半角で、名前のすぐあと
CALL = re.compile(r"(?<![A-Za-z0-9_$.])((?:[A-Za-z_$][A-Za-z0-9_$]*\.)*[A-Za-z_$][A-Za-z0-9_$]*)\(")
# sequenceDiagram の矢印の行（A->>B: 文）。文は最初の : のあと
ARROW = re.compile(r"^\s*[^:\n]*?(?:-->>|->>|--x|-x|--\)|-\)|-->|->)[^:\n]*:(?P<text>.*)$", re.M)
MERMAID = re.compile(r"^```mermaid[ \t]*\n(.*?)^```", re.M | re.S)
# 乖離の節の引用：- 元の設計書：<ファイル>:<行>「<文>」
QUOTE = re.compile(r"^\s*- 元の設計書：(?P<file>[^:：\s`]+):(?P<line>\d+)「(?P<text>.*)」\s*$", re.M)
QUOTE_LIKE = re.compile(r"^[ \t]*(?:[-*+]|\d+[.)])?[ \t]*元の設計書[：:].*$", re.M)

# 場面ごとに出す節（#5 で決めた形）
SCENES = {
    "解釈": ("今の実態", "層と依存", "処理の流れ", "元の設計書との乖離"),
    "計画": ("層と依存", "公開の名前", "処理の流れ"),
    "PR": ("処理の流れ", "元の設計書との乖離"),
}

TS_EXPORT = re.compile(
    r"^export\s+(?:default\s+)?(?:declare\s+)?(?:abstract\s+)?(?:async\s+)?(?:const\s+enum|class|function\*?|const|let|var|interface|type|enum|namespace)\s+([A-Za-z_$][\w$]*)",
    re.M,
)
TS_EXPORT_LIST = re.compile(r"^export\s+(?:type\s+)?\{([^}]*)\}", re.M)
TS_EXPORT_DEFAULT = re.compile(r"^export\s+default\b", re.M)
TS_EXPORT_NAMESPACE = re.compile(r"^export\s+\*\s+as\s+([A-Za-z_$][\w$]*)", re.M)
TS_RELATIVE = re.compile(r"""(?:from|import)\s+["'](\.{1,2}/[^"']*)["']""")


# ---- Prettier ----


def run_prettier(path: str, text: str) -> str:
    """リポジトリの Prettier（pnpm exec）で整形する。設定は path から決まる。"""
    try:
        out = subprocess.run(
            ["pnpm", "exec", "prettier", "--stdin-filepath", path],
            cwd=REPO, input=text, capture_output=True, text=True, encoding="utf-8", check=False,
        )
    except FileNotFoundError as exc:
        raise ValueError("pnpm が見つからない。開発の環境（direnv の Nix）の中で動かす") from exc
    if out.returncode != 0:
        raise ValueError(f"Prettier が {path} を整形できなかった：{out.stderr.strip()}")
    return out.stdout


# ---- コードを読む ----


def read_region(root: Path, region: str) -> list[dict[str, Any]]:
    """領域のファイルごとの {path, pkg, names, deps}。go.mod があれば Go、src があれば TypeScript として読む。"""
    base = root / region
    if (base / "go.mod").is_file():
        return read_go(base)
    if (base / "src").is_dir():
        return read_ts(base)
    raise ValueError(f"領域 {region} に go.mod も src もない")


def read_go(base: Path) -> list[dict[str, Any]]:
    try:
        out = subprocess.run(
            ["go", "run", str(GOAPI), str(base)],
            cwd=FLOW_KIT, capture_output=True, text=True, encoding="utf-8", check=False,
        )
    except FileNotFoundError as exc:
        raise ValueError("go が見つからない。開発の環境（direnv の Nix）の中で動かす") from exc
    if out.returncode != 0:
        raise ValueError(f"goapi.go が {base.name} を読めなかった：{out.stderr.strip()}")
    m = re.search(r"^module\s+(\S+)", (base / "go.mod").read_text(encoding="utf-8"), re.M)
    module = m.group(1) if m else ""
    files = []
    for f in json.loads(out.stdout) or []:
        path = f["path"]
        pkg = str(PurePosixPath(path).parent) if "/" in path else path
        deps = sorted({i[len(module) + 1 :] for i in f["imports"] if module and i.startswith(module + "/")})
        files.append({"path": path, "pkg": pkg, "names": sorted(f["names"]), "deps": deps, "lang": "go"})
    return files


def read_ts(base: Path) -> list[dict[str, Any]]:
    paths = sorted(
        p for p in (base / "src").rglob("*.ts")
        if not p.name.endswith((".d.ts", ".test.ts", ".spec.ts")) and "node_modules" not in p.parts
    )
    known = {p.relative_to(base).as_posix() for p in paths}
    files = []
    for p in paths:
        text = strip_ts_comments(p.read_text(encoding="utf-8"))
        rel = p.relative_to(base).as_posix()
        names = set(TS_EXPORT.findall(text)) | set(TS_EXPORT_NAMESPACE.findall(text))
        for group in TS_EXPORT_LIST.findall(text):
            for part in group.split(","):
                part = part.strip().removeprefix("type ").strip()
                if part:
                    names.add(part.split(" as ")[-1].strip())
        if TS_EXPORT_DEFAULT.search(text):
            names.add("default")
        deps = {resolve_ts(rel, spec, known) for spec in TS_RELATIVE.findall(text)}
        files.append({"path": rel, "pkg": rel, "names": sorted(names), "deps": sorted(deps), "lang": "ts"})
    return files


def strip_ts_comments(text: str) -> str:
    """注釈（// と /* */）を消す。文字列（' " `）の中の // や /* は消さない。改行は残す。"""
    out: list[str] = []
    i, n, quote = 0, len(text), ""
    while i < n:
        c = text[i]
        if quote:
            out.append(c)
            if c == "\\" and i + 1 < n:
                out.append(text[i + 1])
                i += 2
                continue
            if c == quote:
                quote = ""
            i += 1
        elif c in "'\"`":
            quote = c
            out.append(c)
            i += 1
        elif text.startswith("//", i):
            end = text.find("\n", i)
            i = n if end < 0 else end
        elif text.startswith("/*", i):
            end = text.find("*/", i + 2)
            chunk = text[i : n if end < 0 else end + 2]
            out.append("\n" * chunk.count("\n"))
            i = n if end < 0 else end + 2
        else:
            out.append(c)
            i += 1
    return "".join(out)


def resolve_ts(rel: str, spec: str, known: set[str]) -> str:
    joined = PurePosixPath(rel).parent / spec
    parts: list[str] = []
    for part in joined.parts:
        if part == "..":
            if parts:
                parts.pop()
        elif part != ".":
            parts.append(part)
    target = "/".join(parts)
    if target.endswith(".js"):
        target = target[:-3] + ".ts"
    for cand in (target, target + ".ts", target + "/index.ts"):
        if cand in known:
            return cand
    return target if target.endswith(".ts") else target + ".ts"


# ---- 作る部分を作る ----


def node(name: str) -> str:
    return re.sub(r"[^0-9A-Za-z]", "_", name)


def node_ids(pkgs: list[str]) -> dict[str, str]:
    """図の箱の ID。英数字以外を _ にして重なったら、並びの2つ目から _2・_3 を付ける。"""
    ids: dict[str, str] = {}
    used: set[str] = set()
    for p in pkgs:
        base = node(p)
        cand, n = base, 1
        while cand in used:
            n += 1
            cand = f"{base}_{n}"
        used.add(cand)
        ids[p] = cand
    return ids


def selected(files: list[dict[str, Any]], only: set[str] | None) -> list[dict[str, Any]]:
    return [f for f in files if only is None or f["path"] in only]


def build(kind: str, files: list[dict[str, Any]], only: set[str] | None) -> str:
    chosen = selected(files, only)
    if kind == "layers":
        pkgs = sorted({f["pkg"] for f in chosen})
        edges = sorted({(f["pkg"], d) for f in chosen for d in f["deps"] if d in pkgs and d != f["pkg"]})
        ids = node_ids(pkgs)
        lines = ["```mermaid", "flowchart LR"]
        lines += [f'  {ids[p]}["{p}"]' for p in pkgs]
        lines += [f"  {ids[a]} --> {ids[b]}" for a, b in edges]
        return "\n".join(lines + ["```"]) + "\n"
    if kind == "api":
        rows = ["| " + " | ".join(API_HEADER) + " |", "| --- | --- | --- |"]
        for f in sorted(chosen, key=lambda f: (f["pkg"], f["path"])):
            rows.append(f"| {f['pkg']} | {PurePosixPath(f['path']).name} | {'・'.join(f['names']) or NO_NAMES} |")
        return "\n".join(rows) + "\n"
    raise ValueError(f"区切りの kind は {'・'.join(KINDS)} のどれか（{kind}）")


def args_of(m: re.Match[str]) -> dict[str, str]:
    return dict(ARG.findall(m["args"]))


def only_of(args: dict[str, str]) -> set[str] | None:
    return set(args["files"].split()) if args.get("files") else None


def sha(text: str) -> str:
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def marker_problems(text: str) -> list[str]:
    """区切りの注釈が、開きと閉じの組になっているか（E9）。"""
    spans = set()
    for m in GEN.finditer(text):
        spans.add(m.start())
        spans.add(m.start() + m.group(0).rindex("<!-- design:end"))
    problems = []
    for m in MARK.finditer(text):
        if m.start() not in spans:
            line = text[: m.start()].count("\n") + 1
            problems.append(f"{line}行目 作る部分の区切りが閉じていない（design:gen と design:end sha256= の組にする）")
    return problems


def render(rel: str, text: str, files: list[dict[str, Any]], prettier: Prettier) -> str:
    """区切りの中を今のコードから作り直し、文書全体を Prettier に通してから、区切りごとの sha256 を書く。"""
    problems = marker_problems(text)
    if problems:
        raise ValueError(f"{rel} " + "／".join(problems))

    def fill(m: re.Match[str]) -> str:
        args = args_of(m)
        body = build(args.get("kind", ""), files, only_of(args))
        return f"<!-- design:gen {m['args']} -->\n\n{body}\n<!-- design:end sha256= -->"

    formatted = prettier(rel, GEN.sub(fill, text))
    return GEN.sub(lambda m: f"<!-- design:gen {m['args']} -->\n{m['body']}<!-- design:end sha256={sha(m['body'])} -->", formatted)


def docs(root: Path) -> list[Path]:
    return sorted((root / DOCS_DIR).glob("*/*.md"))


def region_files(root: Path, cache: dict[str, list[dict[str, Any]]], doc: Path) -> list[dict[str, Any]]:
    region = doc.parent.name
    if region not in cache:
        cache[region] = read_region(root, region)
    return cache[region]


def gen(root: Path, prettier: Prettier = run_prettier) -> list[str]:
    """docs/implementation/*/*.md の作る部分を、今のコードから作り直して書く。書いた文書のパスを返す。"""
    cache: dict[str, list[dict[str, Any]]] = {}
    rendered = []
    for doc in docs(root):
        rel = doc.relative_to(root).as_posix()
        text = doc.read_text(encoding="utf-8")
        rendered.append((doc, rel, render(rel, text, region_files(root, cache, doc), prettier)))
    for doc, _rel, text in rendered:
        doc.write_text(text, encoding="utf-8")
    return [rel for _doc, rel, _text in rendered]


# ---- 確かめる ----


def ai_parts(text: str) -> str:
    return GEN.sub("", text)


def flow_calls(ai: str) -> list[str]:
    """AI が書く部分の sequenceDiagram の矢印の文から、「名前(」の形で書いた名前を出す。"""
    found = set()
    for block in MERMAID.findall(ai):
        if not any(line.strip().startswith("sequenceDiagram") for line in block.splitlines()):
            continue
        for m in ARROW.finditer(block):
            found.update(CALL.findall(m["text"]))
    return sorted(found)


def unknown_flow_names(ai: str, files: list[dict[str, Any]]) -> list[str]:
    """流れの図の名前のうち、領域のコードの公開の名前にないもの。

    照合するのは Go の領域だけで、TypeScript の領域は照合しない（読み手が export だけを読み、
    クラスのメソッドや Response・JSON のような組み込みの名前と見分けられないため。レビュー役が見る）。
    - 名前だけ（New(）：大文字で始まるものを、型・関数・変数・定数の公開の名前と照合する。メソッドは 型.メソッド( で書く
    - 型.メソッド（ProjectRepository.Save(・usecase.ProjectUsecase.Create(）：型.メソッド を照合する。
      領域の外の型は sql.DB.ExecContext( のように領域の外のパッケージ名を付けて書く決まりで、そう書いたものは見ない
    - パッケージ.名前（project.New(）：パッケージが領域のパッケージのときだけ、その中の名前と照合する
    - 領域の外のパッケージや受け手の変数（sql.Open(・u.Create(）と、小文字で始まる名前は見ない
    """
    if not any(f.get("lang") == "go" for f in files):
        return []
    names = known_names(files)
    top = {n for f in files for n in f["names"] if "." not in n}
    packages: dict[str, set[str]] = {}
    for f in files:
        if "/" in f["path"]:
            packages.setdefault(PurePosixPath(f["pkg"]).name, set()).update(f["names"])
    missing = []
    for full in flow_calls(ai):
        parts = full.split(".")
        last = parts[-1]
        if len(parts) == 1:
            if last[:1].isupper() and last not in top:
                missing.append(last)
            continue
        qualifier = parts[-2]
        if qualifier[:1].isupper():
            if len(parts) >= 3 and parts[-3] not in packages:
                continue
            if qualifier not in top or f"{qualifier}.{last}" not in names:
                missing.append(f"{qualifier}.{last}")
        elif qualifier in packages and last[:1].isupper() and last not in packages[qualifier]:
            missing.append(last)
    return sorted(set(missing))


def quote_problems(root: Path, rel: str, ai: str) -> list[str]:
    """乖離の節の引用が、元の設計書のその行と一字一句同じか（前後の空白は見ない）。形の違う引用も止める。"""
    problems = []
    for line in QUOTE_LIKE.findall(ai):
        q = QUOTE.fullmatch(line)
        if q is None:
            problems.append(f"{rel} 乖離の引用の形が違う（- 元の設計書：<ファイル>:<行>「<文>」にする）：{line.strip()}")
            continue
        src = root / q["file"]
        number = int(q["line"])
        try:
            lines = src.read_text(encoding="utf-8").splitlines() if src.is_file() else []
        except (OSError, UnicodeDecodeError):
            problems.append(f"{rel} 乖離の引用の {q['file']} を読めない（UTF-8 の文書にする）")
            continue
        got = lines[number - 1].strip() if 0 < number <= len(lines) else None
        if got is None or got != q["text"].strip():
            problems.append(f"{rel} 乖離の引用 {q['file']}:{q['line']} が元の設計書の行と合わない")
    return problems


def known_names(files: list[dict[str, Any]]) -> set[str]:
    names = set()
    for f in files:
        for n in f["names"]:
            names.add(n)
            if "." in n:
                names.add(n.split(".", 1)[1])
    return names


def check(root: Path, prettier: Prettier = run_prettier) -> list[str]:
    """作る部分の手の直し・今のコードとの差・区切りの壊れ・流れの図の名前・乖離の引用を確かめる。"""
    problems: list[str] = []
    cache: dict[str, list[dict[str, Any]]] = {}
    for doc in docs(root):
        rel = doc.relative_to(root).as_posix()
        text = doc.read_text(encoding="utf-8")
        broken = marker_problems(text)
        if broken:
            problems += [f"{rel}:{p}" for p in broken]
            continue
        try:
            files = region_files(root, cache, doc)
        except ValueError as exc:
            problems.append(f"{rel} {exc}")
            continue
        paths = {f["path"] for f in files}
        for m in GEN.finditer(text):
            line = text[: m.start("body")].count("\n") + 1
            if sha(m["body"]) != m["sha"]:
                problems.append(f"{rel}:{line} 作った部分が手で直されている（sha256 が合わない）。flow design gen で作り直す")
            for missing in sorted((only_of(args_of(m)) or set()) - paths):
                problems.append(f"{rel}:{line - 1} 区切りの files に書いた {missing} がコードにない")
        try:
            fresh = list(GEN.finditer(render(rel, text, files, prettier)))
        except ValueError as exc:
            problems.append(f"{rel} 作る部分を作り直せない：{exc}")
            continue
        current = list(GEN.finditer(text))
        if len(current) != len(fresh):
            problems.append(f"{rel} 作り直すと作る部分の区切りの数が変わる（{len(current)} → {len(fresh)}）。区切りの前後を直す")
            continue
        for m, f in zip(current, fresh, strict=True):
            if m["body"] == f["body"]:
                continue
            old, new = m["body"].splitlines(), f["body"].splitlines()
            start = text[: m.start("body")].count("\n") + 1
            for i in range(max(len(old), len(new))):
                a = old[i] if i < len(old) else ""
                b = new[i] if i < len(new) else ""
                if a != b:
                    problems.append(f"{rel}:{start + i} 作った部分が今のコードと違う：「{a}」→ コードからは「{b}」。flow design gen で作り直す")
                    break
        ai = ai_parts(text)
        for n in unknown_flow_names(ai, files):
            problems.append(f"{rel} 流れの図の「{n}」がコードの公開の名前にない")
        problems += quote_problems(root, rel, ai)
    return problems


def missing_docs(records: Records, root: Path) -> list[str]:
    """解釈の design_docs に書いた実装の設計書があるか。"""
    found = []
    listed = records.mapping("interpretation.yaml").get("design_docs")
    for d in listed if isinstance(listed, list) else []:
        if isinstance(d, str) and not (root / d).is_file():
            found.append(f"interpretation.yaml design_docs: {d} がない")
    return found


# ---- 場面ごとに出す ----


def section(text: str, title: str) -> str:
    m = re.search(rf"^## {re.escape(title)}[ \t]*\r?\n(.*?)(?=^## |\Z)", text, re.M | re.S)
    return m.group(1).strip() if m else ""


def demote_headings(text: str, by: int = 1) -> str:
    """見出しを by だけ下げる（6段まで）。コードの囲み（``` と ~~~）の中は変えない。"""
    out, fence = [], ""
    for line in text.splitlines():
        mark = re.match(r"\s*(```|~~~)", line)
        if mark and (not fence or mark.group(1) == fence):
            fence = "" if fence else mark.group(1)
        elif not fence and (h := re.match(r"(#+) ", line)):
            line = "#" * min(len(h.group(1)) + by, 6) + line[len(h.group(1)) :]
        out.append(line)
    return "\n".join(out)


def excerpt(root: Path, doc: str, scene: str) -> str:
    """場面（解釈・計画・PR）に貼る節を出す。区切りの注釈は外す。貼る節がなければ空。"""
    if scene not in SCENES:
        raise ValueError(f"場面は {'・'.join(SCENES)} のどれか（{scene}）")
    if not (root / doc).is_file():
        raise ValueError(f"{doc} がない")
    text = GEN.sub(lambda m: m["body"].strip("\n") + "\n", (root / doc).read_text(encoding="utf-8"))
    parts = [(title, section(text, title)) for title in SCENES[scene]]
    parts = [(t, b) for t, b in parts if b]
    if not parts:
        return ""
    out = [f"## 実装の設計書（{doc}）", ""]
    for title, body in parts:
        out += [f"### {title}", "", demote_headings(body), ""]
    return "\n".join(out)


# ---- 名前の差を出す ----


def names_in(text: str) -> set[str]:
    out = set()
    for m in GEN.finditer(text):
        for row in m["body"].splitlines():
            if not row.startswith("|"):
                continue
            cells = [c.strip() for c in row.strip().strip("|").split("|")]
            if len(cells) != 3 or cells[0] == API_HEADER[0] or cells[0].startswith("-"):
                continue
            pkg, file, listed = cells
            where = pkg if pkg.endswith(file) else f"{pkg}/{file}"
            out |= {f"{where}:{n}" for n in listed.split("・") if n and n != NO_NAMES}
    return out


def git(root: Path, *args: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(["git", *args], cwd=root, capture_output=True, text=True, encoding="utf-8", check=False)


def versions(root: Path, base: str) -> list[tuple[str, str, str]]:
    """base の版から変わった実装の設計書の (パス, base の文書, 今の文書)。ないほうは空。"""
    if git(root, "rev-parse", "--verify", "--quiet", f"{base}^{{commit}}").returncode != 0:
        raise ValueError(f"版 {base} が見つからない")
    listed = git(root, "ls-tree", "-r", "--name-only", base, "--", str(DOCS_DIR))
    before = {p for p in listed.stdout.splitlines() if re.fullmatch(rf"{DOCS_DIR}/[^/]+/[^/]+\.md", p)}
    now = {d.relative_to(root).as_posix() for d in docs(root)}
    out = []
    for rel in sorted(before | now):
        old = git(root, "show", f"{base}:{rel}").stdout if rel in before else ""
        new = (root / rel).read_text(encoding="utf-8") if rel in now else ""
        if old != new:
            out.append((rel, old, new))
    return out


def diff(root: Path, base: str) -> list[str]:
    """base の版と今の実装の設計書の、名前の差（足した名前・消した名前・処理の流れの図が変わったか）。"""
    lines = []
    for rel, old, new in versions(root, base):
        added, removed = sorted(names_in(new) - names_in(old)), sorted(names_in(old) - names_in(new))
        flow = "変わった" if section(ai_parts(old), "処理の流れ") != section(ai_parts(new), "処理の流れ") else "変わらない"
        lines.append(f"- {rel}：足した名前 {', '.join(added) or 'なし'}／消した名前 {', '.join(removed) or 'なし'}／処理の流れの図 {flow}")
    return lines


def changed_docs(root: Path, base: str) -> list[str]:
    """base の版から変わり、今もある実装の設計書。"""
    return [rel for rel, _old, new in versions(root, base) if new]
