"""段階2の検査：確定の証拠（claims）、引用（quotes）、具体例とテストの対応（trace）。

10章 部品2 のサブコマンドに当たる。
"""

from __future__ import annotations

import hashlib
import re
import subprocess
from collections.abc import Callable, Iterable
from pathlib import Path, PurePosixPath

from flow_kit.records import Records
from flow_kit.rules import CONCLUSIONS_NOT_AGREEMENT, TEST_FILE_PY_PREFIX, TEST_FILE_SUFFIXES, TRACE_MARKER

Runner = Callable[[str, Path], tuple[int, str]]


def run_shell(command: str, cwd: Path) -> tuple[int, str]:
    out = subprocess.run(command, shell=True, cwd=cwd, capture_output=True, text=True, check=False)
    return out.returncode, out.stdout


def sha256(text: str) -> str:
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def claims(records: Records, root: Path, rerun: bool, runner: Runner = run_shell) -> list[str]:
    """①②③の証拠があるかを確かめる。rerun のときは①のコマンドをもう一度実行する。"""
    findings: list[str] = []
    questions = {q.get("id"): q for q in records.items("questions.yaml")}
    reviews = {r.get("id"): r for r in records.items("reviews.yaml")}
    for i, x in enumerate(records.items("claims.yaml")):
        where = f"claims.yaml [{i}] 「{x.get('claim')}」"
        ev = x.get("evidence") if isinstance(x.get("evidence"), dict) else {}
        level = x.get("level")
        if level == "確定" and rerun and isinstance(ev.get("run"), str):
            code, output = runner(ev["run"], root)
            if code != ev.get("exit_code"):
                findings.append(f"{where}: 終了コードが記録と違う（記録 {ev.get('exit_code')}、今 {code}）。段階を下げる")
            elif ev.get("compare") != "exit_code" and sha256(output) != ev.get("output_sha256"):
                findings.append(f"{where}: 出力が記録と違う。段階を下げるか、記録を取り直す")
        elif level == "人の承認":
            q = questions.get(ev.get("question_id"))
            if q is None:
                findings.append(f"{where}: `question_id` {ev.get('question_id')!r} が質問の記録にない")
            elif not q.get("answer"):
                findings.append(f"{where}: 質問 {q.get('id')} に人の答えがまだない")
        elif level == "AI一致":
            ids = ev.get("review_ids") or []
            found = [reviews.get(r) for r in ids]
            missing = [r for r, v in zip(ids, found, strict=True) if v is None]
            if missing:
                findings.append(f"{where}: レビューの記録にない ID がある：{', '.join(map(str, missing))}")
                continue
            findings += [f"{where}: {p}" for p in agreement_problems([v for v in found if v])]
    return findings


def decisions(records: Records, precedents: set[str]) -> list[str]:
    """決定の記録の証拠を確かめる（5章）。precedents は人が答えた質問の `#<issue> <id>` の集まり。"""
    findings: list[str] = []
    questions = {q.get("id"): q for q in records.items("questions.yaml")}
    reviews = {r.get("id"): r for r in records.items("reviews.yaml")}
    for d in records.items("decisions.yaml"):
        where = f"decisions.yaml {d.get('id')}「{d.get('summary')}」"
        qid = d.get("question_id")
        if qid:
            q = questions.get(qid)
            if q is None:
                findings.append(f"{where}: `question_id` {qid!r} が質問の記録にない")
            elif not q.get("answer"):
                findings.append(f"{where}: 質問 {qid} に人の答えがまだない")
        if d.get("step") == "前例" and d.get("precedent") and d["precedent"] not in precedents:
            findings.append(f"{where}: 前例 {d['precedent']} が、人が答えた質問の記録にない")
        ids = d.get("judge_ids")
        if not isinstance(ids, list) or not ids:
            continue
        found = [reviews.get(r) for r in ids]
        missing = [r for r, v in zip(ids, found, strict=True) if v is None]
        if missing:
            findings.append(f"{where}: レビューの記録にない ID がある：{', '.join(map(str, missing))}")
            continue
        if any(v.get("role") != "判定" for v in found):
            findings.append(f"{where}: `judge_ids` は判定役（`role: 判定`）の結論にする")
            continue
        findings += [f"{where}: {p}" for p in agreement_problems(found)]
        want = "当てはまる" if d.get("step") == "前例" else "決めてよい"
        if not agreement_problems(found) and found[0].get("conclusion") != want:
            findings.append(f"{where}: 判定役の結論が「{found[0].get('conclusion')}」なので、AI は決められない（「{want}」で一致したときだけ）")
    return findings


def divergences(records: Records) -> list[str]:
    """乖離の扱いは人が選ぶ（8章）。扱いを書いた乖離に、人の答えがあるか。"""
    findings: list[str] = []
    questions = {q.get("id"): q for q in records.items("questions.yaml")}
    for d in records.mapping("plan.yaml").get("divergences") or []:
        if not isinstance(d, dict) or d.get("handling") is None or not d.get("question_id"):
            continue
        q = questions.get(d["question_id"])
        where = f"plan.yaml 乖離 {d.get('id')}"
        if q is None:
            findings.append(f"{where}: `question_id` {d['question_id']!r} が質問の記録にない")
        elif not q.get("answer"):
            findings.append(f"{where}: 質問 {d['question_id']} に人の答えがまだない")
    return findings


def conditions(records: Records) -> list[str]:
    """受け入れ条件のすべてに、満たしたと言える主張が紐づいているか（3章・4章）。PR の説明文を作る前に確かめる。"""
    claims = [x for x in records.items("claims.yaml") if (x.get("stage") or "受け入れ") == "受け入れ"]
    findings = []
    for c in records.mapping("interpretation.yaml").get("conditions") or []:
        if isinstance(c, dict) and not any(c.get("id") in (x.get("conditions") or []) for x in claims):
            findings.append(f"受け入れ条件 {c.get('id')}「{c.get('text')}」: 満たしたと言える主張（`conditions: [{c.get('id')}]`）がない")
    return findings


def agreement_problems(found: list[dict]) -> list[str]:
    """AI一致の証拠になるか。同じ観点・同じ対象で、同じ結論が2つ以上そろっていること（6章）。"""
    if len(found) < 2:
        return ["AI一致には、2つ以上のレビューの記録が要る"]
    problems = []
    for key, name in (("role", "観点"), ("about", "対象"), ("conclusion", "結論")):
        if len({str(v.get(key, "")).strip() for v in found}) != 1:
            problems.append(f"レビューの{name}（`{key}`）がそろっていない")
    conclusion = found[0].get("conclusion")
    if not problems and conclusion in CONCLUSIONS_NOT_AGREEMENT:
        problems.append(f"結論が「{conclusion}」なので AI一致にできない")
    return problems


def quote_sources(records: Records) -> list[tuple[str, list]]:
    sources = [(name, records.mapping(name).get("quotes") or []) for name in ("interpretation.yaml", "plan.yaml")]
    for d in records.items("decisions.yaml"):
        sources.append((f"decisions.yaml {d.get('id')}", d.get("quotes") or []))
    return sources


def quotes(records: Records, root: Path) -> list[str]:
    """根拠の引用が、そのファイルのその行と一字一句同じかを確かめる。"""
    findings: list[str] = []
    for name, items in quote_sources(records):
        for i, q in enumerate(items if isinstance(items, list) else []):
            if not isinstance(q, dict):
                continue
            where = f"{name} quotes[{i}]"
            file, line, text = q.get("file"), q.get("line"), q.get("text")
            if not isinstance(file, str) or not isinstance(line, int) or not isinstance(text, str):
                continue
            path = root / file
            if not path.is_file():
                findings.append(f"{where}: {file} がない")
                continue
            want = [t.strip() for t in text.strip().splitlines()]
            lines = path.read_text(encoding="utf-8").splitlines()
            got = [t.strip() for t in lines[line - 1 : line - 1 + len(want)]]
            if got != want:
                findings.append(f"{where}: {file}:{line} と一致しない")
    return findings


def tracked_test_files(root: Path) -> list[Path]:
    # -z で取ると、ASCII でない文字を含むパスも引用符と8進の表記にならず、名前のまま返る
    out = subprocess.run(["git", "ls-files", "-z"], cwd=root, capture_output=True, text=True, check=True)
    return [root / p for p in out.stdout.split("\0") if p and is_test_file(p)]


def is_test_file(path: str) -> bool:
    """trace がテストとして数えるファイルか。"""
    name = PurePosixPath(path).name
    return name.endswith(TEST_FILE_SUFFIXES) or (name.startswith(TEST_FILE_PY_PREFIX) and name.endswith(".py"))


def has_marker(marker: str, content: str) -> bool:
    """印の直後に英数字が続かないときだけ一致にする（E10 の印を E1 の印と数えない）。"""
    return re.search(re.escape(marker) + r"(?![0-9A-Za-z])", content) is not None


def trace(records: Records, test_files: Iterable[Path]) -> list[str]:
    """具体例の表のすべての行に、印 `flow:#<issue>/<ID>` の付いたテストがあるかを確かめる。"""
    interp = records.mapping("interpretation.yaml")
    examples = [e for e in interp.get("examples") or [] if isinstance(e, dict) and isinstance(e.get("id"), str)]
    if not examples:
        return []
    contents = []
    for f in test_files:
        try:
            contents.append(f.read_text(encoding="utf-8"))
        except (OSError, UnicodeDecodeError):
            continue
    findings = []
    for e in examples:
        marker = TRACE_MARKER.format(issue=records.issue, example=e["id"])
        if not any(has_marker(marker, c) for c in contents):
            findings.append(f"interpretation.yaml {e['id']}「{e.get('input')}」: テストに印 `{marker}` がない")
    return findings
