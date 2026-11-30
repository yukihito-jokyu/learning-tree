"""段階3：レビュー役と判定役に渡す材料を作り、結論を記録に足す（4章、10章 部品4）。

レビュー役には作業役の会話を渡さない。渡すのは解釈・計画・差分だけにする。
判定役には、判定すること・解釈・同じ種類の前例だけを渡す。
ほかのレビュー役の結論（reviews.yaml）と主張（claims.yaml）は渡さない。
"""

from __future__ import annotations

import fcntl
import subprocess
from pathlib import Path
from typing import Any

import yaml

from flow_kit import records as rec
from flow_kit.records import Records
from flow_kit.rules import JUDGE_CONCLUSIONS, NOT_COUNTED_PATHS, PR_REVIEWS_REQUIRED, REVIEW_AGENTS, REVIEW_CONCLUSIONS, REVIEW_ROLES
from flow_kit.schema import Checker, reviews

BASE_BRANCHES = ("origin/develop", "develop")
AGENTS_DIR = Path(".claude") / "agents"
EXCLUDE_FROM_DIFF = ":(exclude).flow/issues"


def merge_base(root: Path) -> str | None:
    for base in BASE_BRANCHES:
        out = subprocess.run(["git", "merge-base", "HEAD", base], cwd=root, capture_output=True, text=True, check=False)
        if out.returncode == 0 and out.stdout.strip():
            return out.stdout.strip()
    return None


def diff(root: Path) -> str:
    """develop から分かれたところと今の作業ツリーの差分。記録のフォルダは除く。"""
    base = merge_base(root)
    if base is None:
        return "（develop が見つからないため、差分を出せなかった）"
    out = subprocess.run(["git", "diff", base, "--", ".", EXCLUDE_FROM_DIFF], cwd=root, capture_output=True, text=True, check=True)
    return out.stdout or "（差分なし）"


def changed_lines(root: Path) -> int | None:
    """develop から分かれたところからの、足した行と消した行の数（3章）。生成物と記録は数えない。"""
    base = merge_base(root)
    if base is None:
        return None
    excludes = [f":(exclude,glob){p}" if "*" in p else f":(exclude){p}" for p in NOT_COUNTED_PATHS]
    out = subprocess.run(["git", "diff", "--numstat", base, "--", ".", *excludes], cwd=root, capture_output=True, text=True, check=True)
    total = 0
    for line in out.stdout.splitlines():
        added, deleted, _ = line.split("\t", 2)
        total += int(added) + int(deleted) if added.isdigit() and deleted.isdigit() else 0
    return total


def pr_review_gaps(records: Records) -> list[str]:
    """PR に要るレビューのうち、足りない観点と、最後の結論が「問題あり」のままの観点・対象を返す（4章）。

    「問題あり」は、観点と対象ごとの最後の一巡（その観点に要る数の結論）で見る。
    「判断できない」は止めない。判定役は PR のレビューではないので見ない。
    """
    items = [r for r in records.items("reviews.yaml") if r.get("role") in PR_REVIEWS_REQUIRED]
    gaps = []
    for role, need in PR_REVIEWS_REQUIRED.items():
        count = sum(1 for r in items if r.get("role") == role)
        if count >= need:
            continue
        have = "がない" if count == 0 else f"が{count}つしかない"
        gaps.append(f"{role}のレビューの結論{have}" + (f"（{need}つ要る）" if need > 1 else ""))
    # 観点と対象ごとに、最後の一巡（要る数だけの結論。仕様は2人を同時に呼ぶので最後の2つ）を見る。
    # 仕様の2人のうち1人が「問題あり」なら、並びの順によらず落とす。直したら2人とも呼び直す
    by_target: dict[tuple[str, str], list[str]] = {}
    for r in items:
        by_target.setdefault((str(r.get("role")), str(r.get("about"))), []).append(str(r.get("conclusion")))
    gaps += [
        f"{role}（{about}）の最後の結論が「問題あり」のまま"
        for (role, about), conclusions in by_target.items()
        if "問題あり" in conclusions[-PR_REVIEWS_REQUIRED[role]:]
    ]
    return gaps


def block(title: str, value: Any) -> list[str]:
    body = value if isinstance(value, str) else yaml.safe_dump(value, allow_unicode=True, sort_keys=False, width=1000)
    return [f"## {title}", "", "```", body.rstrip(), "```", ""]


def same_topic_precedents(root: Path, topic: str | None) -> list[dict[str, Any]]:
    found = []
    for issue in rec.all_issues(root):
        for q in rec.load(root, issue).items("questions.yaml"):
            if q.get("answer") and (topic is None or q.get("topic") == topic):
                found.append({"issue": issue, "id": q.get("id"), "topic": q.get("topic"), "question": q.get("question"),
                              "answer": q.get("answer"), "reason": q.get("reason")})
    return found


def pack(records: Records, root: Path, role: str, about: str, topic: str | None = None, diff_text: str | None = None) -> str:
    if role not in REVIEW_ROLES or role == "不具合":
        raise ValueError(f"役は {'・'.join(r for r in REVIEW_ROLES if r != '不具合')} のどれか（不具合は /code-review を使う）")
    out = [f"# 開発フローのレビューの材料：#{records.issue}・{role}", "", f"見る対象（about）：{about}", ""]
    out += block("解釈（interpretation.yaml）", records.mapping("interpretation.yaml"))
    if role == "判定":
        out += block(f"同じ種類（{topic or '指定なし'}）の前例", same_topic_precedents(root, topic) or "（前例なし）")
    elif role == "段階":
        for name in ("claims.yaml", "reviews.yaml", "questions.yaml", "decisions.yaml"):
            out += block(f"{name}", records.items(name))
        out += block("差分（develop から。記録のフォルダは除く）", diff_text if diff_text is not None else diff(root))
    else:
        out += block("計画（plan.yaml）", records.mapping("plan.yaml"))
        out += block("差分（develop から。記録のフォルダは除く）", diff_text if diff_text is not None else diff(root))
    choices = JUDGE_CONCLUSIONS if role == "判定" else REVIEW_CONCLUSIONS
    out += [
        "## 結論の書き方",
        "",
        "次の形の YAML を標準入力に渡し、"
        f"`uv run --locked --script .flow/flow.py review-add {records.issue}` で記録に足す。",
        "",
        "```yaml",
        f"role: {role}",
        f"about: {about}",
        f"conclusion: {choices[0]}  # {'・'.join(choices)} のどれか",
        "findings:  # 見つけたこと。conclusion が問題ありのときは1件以上",
        "  - <ファイル:行> <何が、なぜ問題か>",
        "```",
    ]
    return "\n".join(out)


def add(path: Path, text: str) -> tuple[str | None, list[str]]:
    """結論を reviews.yaml に足す。足した ID と、形の指摘を返す。指摘があれば足さない。"""
    try:
        item = yaml.safe_load(text)
    except yaml.YAMLError as exc:
        return None, [f"YAML として読めない: {exc}"]
    if not isinstance(item, dict):
        return None, ["結論は辞書（role・about・conclusion・findings）にする"]
    # 仕様の2人のように同時に呼ばれたレビュー役が、互いの結論を上書きしないように、読んで書く間はロックする
    with (path / "reviews.yaml").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        return append(path, item)


def append(path: Path, item: dict[str, Any]) -> tuple[str | None, list[str]]:
    file = path / "reviews.yaml"
    current = yaml.safe_load(file.read_text(encoding="utf-8")) if file.exists() else []
    current = current if isinstance(current, list) else []
    used = {str(r.get("id")) for r in current if isinstance(r, dict)}
    n = len(current) + 1
    while f"r{n}" in used:
        n += 1
    item = {"id": f"r{n}", **{k: v for k, v in item.items() if k != "id"}}
    c = Checker()
    reviews(c, Records(issue=0, path=path, data={"reviews.yaml": [item]}))
    if c.findings:
        return None, c.findings
    rec.dump(file, [*current, item])
    return item["id"], []


def agent_problems(root: Path) -> list[str]:
    """観点ごとのエージェント定義が、REVIEW_AGENTS のとおりにあるか。"""
    problems = []
    for role, name in REVIEW_AGENTS.items():
        file = AGENTS_DIR / f"{name}.md"
        path = root / file
        if not path.is_file():
            problems.append(f"{file}: {role}のエージェント定義がない")
            continue
        text = path.read_text(encoding="utf-8")
        if f"\nname: {name}\n" not in text.split("\n---", 1)[0] + "\n":
            problems.append(f"{file}: 先頭の name が {name} でない")
        if f"pack {role} " not in text:
            problems.append(f"{file}: 材料を `flow pack {role}` で出す手順がない")
    return problems
