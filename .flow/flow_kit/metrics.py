"""段階4：前例と計測を、すべての issue の記録から毎回数える（5章 判定を測って直す、10章 部品6）。

数えた結果はファイルに貯めない。記録と食い違わないようにするため。
"""

from __future__ import annotations

from collections import defaultdict
from dataclasses import dataclass, field

from flow_kit.records import Records
from flow_kit.rules import LEVELS, LEVELS_MUST_NOT_FAIL, OVER_ASK_MIN, UNDER_ASK_MIN


@dataclass
class Topic:
    answered: int = 0
    recommended: int = 0
    by_ai: int = 0
    overturned: int = 0


@dataclass
class Metrics:
    topics: dict[str, Topic] = field(default_factory=lambda: defaultdict(Topic))
    errors: dict[str, list[str]] = field(default_factory=lambda: defaultdict(list))
    uncaught: list[str] = field(default_factory=list)
    claims_by_level: dict[str, int] = field(default_factory=lambda: defaultdict(int))
    miscommunications: list[str] = field(default_factory=list)

    def error_rate(self, level: str) -> float | None:
        """その段階の主張のうち、あとで誤りが見つかった割合（6章）。主張がなければ None。"""
        total = self.claims_by_level.get(level, 0)
        return len(self.errors.get(level, [])) / total if total else None

    def over_ask(self) -> list[str]:
        """答えた質問がすべて推奨どおりで、その数が OVER_ASK_MIN に達した種類。AI が決める側へ移す候補。"""
        return sorted(t for t, v in self.topics.items() if v.answered >= OVER_ASK_MIN and v.recommended == v.answered)

    def under_ask(self) -> list[str]:
        """AI が決めて覆された数が UNDER_ASK_MIN に達した種類。聞く側へ移す候補。"""
        return sorted(t for t, v in self.topics.items() if v.overturned >= UNDER_ASK_MIN)

    def broken_levels(self) -> list[str]:
        """誤りが出てはいけない段階（確定・人の承認）で誤りが出たもの。仕組みの不備として直す。"""
        return [lv for lv in LEVELS_MUST_NOT_FAIL if self.errors.get(lv)]


def collect(all_records: list[Records]) -> Metrics:
    m = Metrics()
    for r in all_records:
        for q in r.items("questions.yaml"):
            if not q.get("answer"):
                continue
            t = m.topics[str(q.get("topic") or "（種類なし）")]
            t.answered += 1
            t.recommended += q.get("recommended_chosen") is True
        for d in r.items("decisions.yaml"):
            if d.get("decided_by") != "AI":
                continue
            t = m.topics[str(d.get("topic") or "（種類なし）")]
            t.by_ai += 1
            t.overturned += d.get("overturned") is True
        for x in r.items("claims.yaml"):
            m.claims_by_level[str(x.get("level"))] += 1
        for f in r.items("findings.yaml"):
            label = f"#{r.issue} {f.get('id')}：{f.get('summary')}"
            if f.get("kind") == "伝え方のずれ":
                m.miscommunications.append(label)
                continue
            if f.get("kind") == "あとで見つかった誤り":
                m.errors[str(f.get("level"))].append(label)
            if not f.get("catch"):
                m.uncaught.append(label)
    return m


def render(m: Metrics) -> str:
    out = ["# 前例と計測", "", "## 種類ごとの数", ""]
    if m.topics:
        out += ["| 種類 | 答えた質問 | うち推奨どおり | AI が決めた | うち覆された |", "| --- | --- | --- | --- | --- |"]
        for name in sorted(m.topics):
            v = m.topics[name]
            out.append(f"| {name} | {v.answered} | {v.recommended} | {v.by_ai} | {v.overturned} |")
    else:
        out.append("- 記録なし")
    out += ["", "## 移す候補", ""]
    moves = [f"- {t}：AI が決める側へ（答えた質問がすべて推奨どおり）" for t in m.over_ask()]
    moves += [f"- {t}：聞く側へ（AI が決めて {UNDER_ASK_MIN} 件以上覆された）" for t in m.under_ask()]
    out += moves or ["- なし"]
    out += ["", "## 段階ごとの誤り", ""]
    levels = [lv for lv in LEVELS if m.claims_by_level.get(lv) or m.errors.get(lv)]
    if levels:
        out += ["| 段階 | 主張 | あとで見つかった誤り | 誤りの割合 |", "| --- | --- | --- | --- |"]
        for lv in levels:
            rate = m.error_rate(lv)
            out.append(f"| {lv} | {m.claims_by_level.get(lv, 0)} | {len(m.errors.get(lv, []))} | {'—' if rate is None else f'{rate:.0%}'} |")
        for lv in levels:
            items = m.errors.get(lv, [])
            if items:
                note = "（仕組みの不備として直す）" if lv in LEVELS_MUST_NOT_FAIL else ""
                out.append(f"- {lv}の誤り{note}")
                out += [f"  - {x}" for x in items]
    else:
        out.append("- なし")
    out += ["", "## 捕まえる手がまだないもの", ""]
    out += [f"- {x}" for x in m.uncaught] or ["- なし"]
    out += ["", "## 伝え方のずれ（型か送る前の確認を直す候補）", ""]
    out += [f"- {x}" for x in m.miscommunications] or ["- なし"]
    return "\n".join(out) + "\n"
