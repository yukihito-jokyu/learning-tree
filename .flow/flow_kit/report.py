"""記録から PR の説明文を作る（7章、10章 部品2 `report`）。

並びは PR_HEADINGS のとおり。同じ見出しを .github/pull_request_template.md にも書き、
template_problems で一致を確かめる。
"""

from __future__ import annotations

import re
from pathlib import Path
from typing import Any

from flow_kit.records import Records
from flow_kit.schema import plan_started
from flow_kit.rules import LEVELS, LEVELS_TO_LOOK, PR_HEADINGS, PR_LINES_GUIDE

LEVEL_MARK = dict(zip(LEVELS, "①②③④⑤⑥", strict=True))
TEMPLATE = Path(".github") / "pull_request_template.md"


def mark(level: Any) -> str:
    return f"{LEVEL_MARK.get(level, '?')} {level}" if level in LEVEL_MARK else str(level)


def cell(value: Any) -> str:
    return str(value if value is not None else "—").replace("|", "\\|").replace("\n", " ")


def evidence_text(ev: Any) -> str:
    if not isinstance(ev, dict):
        return "—"
    kind = ev.get("kind")
    if kind == "command":
        how = "、終了コードだけを比べる" if ev.get("compare") == "exit_code" else ""
        return f"`{ev.get('run')}`（終了コード {ev.get('exit_code')}{how}）"
    if kind == "answer":
        return f"人の答え（{ev.get('question_id')}）"
    if kind == "reviews":
        return f"レビュー（{', '.join(map(str, ev.get('review_ids') or []))}）"
    if kind == "judgment":
        return f"AI の判断（{ev.get('review_id') or ev.get('note')}）"
    return "—"


def counts(records: Records) -> tuple[int, int, int, int]:
    """聞きすぎの数・答えた質問の数・聞かなすぎの数・AI が決めた数（5章 判定を測って直す）。"""
    answered = [q for q in records.items("questions.yaml") if q.get("answer")]
    over = sum(1 for q in answered if q.get("recommended_chosen") is True)
    by_ai = [d for d in records.items("decisions.yaml") if d.get("decided_by") == "AI"]
    under = sum(1 for d in by_ai if d.get("overturned") is True)
    return over, len(answered), under, len(by_ai)


def claims_at(records: Records, stage: str) -> list[dict[str, Any]]:
    """その人の確認で見せる主張。`stage` を書いていない主張は受け入れ（PR の説明文）で見せる。"""
    return [x for x in records.items("claims.yaml") if (x.get("stage") or "受け入れ") == stage]


def weakest(claims: list[dict[str, Any]]) -> Any:
    """つながった主張のうち、いちばん低い段階（6章 確かさのつながり）。"""
    levels = [x.get("level") for x in claims if x.get("level") in LEVELS]
    return max(levels, key=LEVELS.index) if levels else None


def divergence_lines(records: Records) -> list[str]:
    """8章：乖離が漏れなく挙がっていること（④）と、予定になかった乖離は、毎回見てほしいところに出す。"""
    plan = records.mapping("plan.yaml")
    lines = []
    for d in plan.get("divergences") or []:
        if isinstance(d, dict) and d.get("when") == "実装":
            lines.append(f"- 予定になかった乖離：{d.get('design')} — {d.get('summary')}")
    checked = [r for r in records.items("reviews.yaml") if r.get("role") == "実装の設計書" and r.get("conclusion") == "問題なし"]
    if checked:
        lines.append(f"- 元の設計書との乖離が漏れなく挙がっていること（{mark('AI単独')}）：実装の設計書のレビュー役 {checked[-1].get('id')} の判断")
    else:
        lines.append(f"- 元の設計書との乖離が漏れなく挙がっていること（{mark('確かめていない')}）：実装の設計書のレビュー役がまだ見ていない")
    return lines


def demote(text: str, by: int) -> str:
    """見出しを by だけ下げる（PR の説明文の節の中に、実装の設計書の節を入れるため）。"""
    out, fence = [], ""
    for line in text.splitlines():
        mark = re.match(r"\s*(```|~~~)", line)
        if mark and (not fence or mark.group(1) == fence):
            fence = "" if fence else mark.group(1)
        elif not fence and (h := re.match(r"(#+) ", line)):
            line = "#" * min(len(h.group(1)) + by, 6) + line[len(h.group(1)) :]
        out.append(line)
    return "\n".join(out)


def build(records: Records, changed_lines: int | None = None, design_diff: list[str] | None = None, design_pr: str = "") -> str:
    """PR の説明文。design_diff は develop との実装の設計書の名前の差、design_pr は変わった文書の処理の流れ・乖離。"""
    interp = records.mapping("interpretation.yaml")
    plan = records.mapping("plan.yaml")
    claims = claims_at(records, "受け入れ")
    out: list[str] = [f"close #{records.issue}", ""]

    # 1. 決めてほしいこと
    out += [PR_HEADINGS[0], ""]
    asks = []
    for d in plan.get("divergences") or []:
        if isinstance(d, dict) and d.get("handling") is None:
            asks.append(
                f"- 元の設計書との乖離（{d.get('when')}）：{d.get('design')} — {d.get('summary')}"
                "\n  → 元の設計書を直す／実装を直す／乖離のまま記録する"
            )
    for d in records.items("decisions.yaml"):
        if d.get("decided_by") == "AI" and d.get("intent") is True and d.get("reversible") is True and not d.get("overturned"):
            asks.append(f"- AI が決めて進めたこと：{d.get('summary')}（覆せます）")
    out += asks or ["- なし"]
    out.append("")

    # 2. 見てほしいところ
    out += [PR_HEADINGS[1], ""]
    look = [x for x in claims if x.get("level") in LEVELS_TO_LOOK]
    look.sort(key=lambda x: LEVELS.index(x["level"]), reverse=True)
    look_lines = [f"- {x.get('claim')}（{mark(x.get('level'))}）" + (f"：{x['scope']}" if x.get("scope") else "") for x in look]
    look_lines += divergence_lines(records)
    if changed_lines is not None and changed_lines > PR_LINES_GUIDE:
        look_lines.append(f"- この PR は {changed_lines} 行変わっている（生成物と記録を除く）。目安の {PR_LINES_GUIDE} 行を超えている")
    out += look_lines
    out.append("")

    # 3. 具体例の表の結果
    out += [PR_HEADINGS[2], ""]
    examples = [e for e in interp.get("examples") or [] if isinstance(e, dict)]
    if examples:
        out += ["| 例 | 入力 | 期待する結果 | 実際の結果 | 段階 | 証拠 |", "| --- | --- | --- | --- | --- | --- |"]
        for e in examples:
            linked = [x for x in claims if x.get("example") == e.get("id")]
            result = next((x.get("result") for x in linked if x.get("result")), None)
            proofs = []
            for x in linked:
                proof = evidence_text(x.get("evidence"))
                if x.get("images"):
                    proof += " " + " ".join(f"![{e.get('id')}]({p})" for p in x["images"])
                elif x.get("no_images"):
                    proof += f"（画像なし：{x['no_images']}）"
                proofs.append(proof)
            out.append(
                f"| {cell(e.get('id'))} | {cell(e.get('input'))} | {cell(e.get('expected'))} | "
                f"{cell(result)} | {cell(mark(weakest(linked)) if linked else None)} | {cell('、'.join(proofs) or None)} |"
            )
    else:
        out.append("- 具体例の表がない")
    conds = [c for c in interp.get("conditions") or [] if isinstance(c, dict)]
    if conds:
        out += ["", "| 受け入れ条件 | 段階 | 満たしたと言える主張 |", "| --- | --- | --- |"]
        for c in conds:
            linked = [x for x in claims if c.get("id") in (x.get("conditions") or [])]
            out.append(f"| {cell(c.get('id'))} {cell(c.get('text'))} | {cell(mark(weakest(linked)) if linked else None)} | {cell('、'.join(str(x.get('claim')) for x in linked) or None)} |")
        out.append("")
        out.append("段階は、その行につながる主張のうち、いちばん低いもの（6章「確かさのつながり」）。")
    out.append("")

    # 4. 実装の設計書の、予定と実際の差
    out += [PR_HEADINGS[3], ""]
    planned = [p for p in plan.get("design_changes") or [] if isinstance(p, str)]
    actual = [p for p in plan.get("design_actual") or [] if isinstance(p, str)]
    if not planned and not actual:
        if design_diff is None:
            out.append("- 実装の設計書はまだない（作り方は決まっていない）")
        elif not design_diff:
            out.append("- 実装の設計書は変えていない")
    else:
        only_planned = [p for p in planned if p not in actual]
        only_actual = [p for p in actual if p not in planned]
        out += [f"- 予定にあったが、していない：{p}" for p in only_planned]
        out += [f"- 予定になかった：{p}" for p in only_actual]
        if not only_planned and not only_actual:
            out.append("- なし")
    if design_diff:
        if planned or actual:
            out.append("")
        out += ["実際（develop との名前の差）：", ""] + design_diff
    if design_pr.strip():
        out += ["", demote(design_pr.strip(), 2)]
    out.append("")

    # 5. 確かめたことの全部
    out += [PR_HEADINGS[4], ""]
    if claims:
        out += ["| 主張 | 段階 | 証拠 | 範囲・残る誤り |", "| --- | --- | --- | --- |"]
        for x in sorted(claims, key=lambda x: LEVELS.index(x["level"]) if x.get("level") in LEVELS else len(LEVELS)):
            out.append(f"| {cell(x.get('claim'))} | {cell(mark(x.get('level')))} | {cell(evidence_text(x.get('evidence')))} | {cell(x.get('scope'))} |")
    else:
        out.append("- 主張の記録がない")
    handled = [d for d in plan.get("divergences") or [] if isinstance(d, dict) and d.get("handling")]
    if handled:
        out += ["", "| 元の設計書との乖離 | 人が選んだ扱い | 段階 |", "| --- | --- | --- |"]
        out += [f"| {cell(d.get('design'))} — {cell(d.get('summary'))} | {cell(d.get('handling'))}（{cell(d.get('question_id'))}） | {mark('人の承認')} |" for d in handled]
    over, answered, under, by_ai = counts(records)
    out += ["", f"聞きすぎ：答えた質問 {answered} 件のうち、推奨どおり {over} 件。聞かなすぎ：AI が決めた {by_ai} 件のうち、覆された {under} 件。", ""]
    return "\n".join(out)


def template_headings(text: str) -> list[str]:
    return [line.rstrip() for line in text.splitlines() if line.startswith("## ")]


def template_problems(root: Path) -> list[str]:
    path = root / TEMPLATE
    if not path.is_file():
        return [f"{TEMPLATE}: ない"]
    got = template_headings(path.read_text(encoding="utf-8"))
    if got != list(PR_HEADINGS):
        return [f"{TEMPLATE}: 見出しが report と違う（今：{' / '.join(got) or 'なし'}）"]
    return []


def claim_lines(claims: list[dict[str, Any]]) -> list[str]:
    return [
        f"- {x.get('claim')}（{mark(x.get('level'))}。{evidence_text(x.get('evidence'))}）" + (f"：{x['scope']}" if x.get("scope") else "")
        for x in claims
    ]


def quote_lines(quotes: Any) -> list[str]:
    return [
        f"- {q.get('file')}:{q.get('line')}「{q.get('text', '').strip()}」（{mark('確定')}。一字一句の照合）"
        for q in quotes or []
        if isinstance(q, dict)
    ]


def show(records: Records, stage: str, design_text: str = "") -> str:
    """解釈の確認・計画の確認で人に見せる文を作る（2章）。主張には段階を付ける。

    design_text は、解釈の design_docs の実装の設計書から出した、その場面に貼る節（design.excerpt）。
    """
    if stage == "解釈":
        d = records.mapping("interpretation.yaml")
        out = [f"# #{records.issue} の解釈", "", "## 言い直し", "", str(d.get("restatement") or ""), ""]
        if d.get("kind") == "spike":
            out += ["## 何を確かめるか", "", str(d.get("verify") or ""), "", "## わかったら何を決めるか", "", str(d.get("decide_after") or ""), ""]
        out += ["## 採らなかった別の解釈", ""] + [f"- {a}" for a in d.get("alternatives") or []] + [""]
        examples = [e for e in d.get("examples") or [] if isinstance(e, dict)]
        if examples:
            out += ["## 具体例の表", "", "| 例 | 入力 | 期待する結果 |", "| --- | --- | --- |"]
            out += [f"| {cell(e.get('id'))} | {cell(e.get('input'))} | {cell(e.get('expected'))} |" for e in examples] + [""]
        conds = [c for c in d.get("conditions") or [] if isinstance(c, dict)]
        if conds:
            out += ["## 受け入れ条件", ""] + [f"- {c.get('id')} {c.get('text')}" for c in conds] + [""]
        if d.get("diagram"):
            out += ["## ゴールの図", "", "```mermaid", str(d["diagram"]).rstrip(), "```", ""]
        if d.get("current_state"):
            out += ["## 触る範囲の今の実態", "", str(d["current_state"]), ""]
    else:
        d = records.mapping("plan.yaml")
        out = [f"# #{records.issue} の計画", "", "## 作る・直すファイル", ""] + [f"- {f}" for f in d.get("files") or []] + [""]
        if d.get("skeleton"):
            out += ["## コードの骨組み", "", "```", str(d["skeleton"]).rstrip(), "```", ""]
        if d.get("flow"):
            out += ["## 処理の流れ", "", "```mermaid", str(d["flow"]).rstrip(), "```", ""]
        out += ["## コミットの分け方", ""] + [f"- {c}" for c in d.get("commits") or []] + [""]
        out += ["## 実装の設計書の変わる予定", ""] + ([f"- {c}" for c in d.get("design_changes") or []] or ["- 実装の設計書はまだない"]) + [""]
        divs = [x for x in d.get("divergences") or [] if isinstance(x, dict)]
        out += ["## 元の設計書との違い（予定）", ""]
        out += [f"- {x.get('design')} — {x.get('summary')}\n  → 元の設計書を直す／実装を直す／乖離のまま記録する" for x in divs] or ["- なし"]
        out.append("")
    if design_text.strip():
        out += [design_text.strip(), ""]
    out += ["## 主張と確かさ", ""] + quote_lines(d.get("quotes")) + claim_lines(claims_at(records, stage))
    return "\n".join(out) + "\n"


def show_problems(records: Records, stage: str) -> list[str]:
    """見せる前に足りないもの。段階の付いた主張が1つもなければ見せない。"""
    if stage == "計画" and records.mapping("interpretation.yaml").get("kind") == "spike":
        return ["spike には計画の確認がない"]
    if stage == "計画" and not plan_started(records.mapping("plan.yaml")):
        return ["計画（plan.yaml の files・commits）がまだない"]
    if not claims_at(records, stage) and not records.mapping("interpretation.yaml" if stage == "解釈" else "plan.yaml").get("quotes"):
        return [f"{stage}の確認で見せる主張がない。根拠や今の実態を、段階を付けた主張（`stage: {stage}`）か引用にする"]
    return []


def spike_record(records: Records) -> str:
    """spike の調査記録（2章）。人が読んで認めたら、issue にコメントとして残す。"""
    d = records.mapping("interpretation.yaml")
    out = [f"## 調査記録（spike/{records.issue}）", "", "### 確かめたこと", "", str(d.get("verify") or ""), "",
           "### わかったこと", "", str(d.get("result") or "（まだ書いていない）"), "",
           "### 決めること", "", str(d.get("decide_after") or ""), "", "### 確かさ", ""]
    out += claim_lines(records.items("claims.yaml")) or ["- 主張の記録がない"]
    return "\n".join(out) + "\n"
