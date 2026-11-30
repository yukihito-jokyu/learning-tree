"""記録のファイルが決めた形かを確かめる（10章 部品2 `schema`）。

指摘は `<ファイル> <場所>: <説明>` の文字列で返す。
"""

from __future__ import annotations

import re
from typing import Any

from flow_kit.records import Records
from flow_kit.rules import (
    CLAIM_STAGES,
    DECIDERS,
    DIVERGENCE_TIMES,
    EVIDENCE_FOR_LEVEL,
    COMPARES,
    EVIDENCE_KINDS,
    FINDING_KINDS,
    HANDLINGS,
    ISSUE_KINDS,
    JUDGE_CONCLUSIONS,
    LEVELS,
    REASONS,
    RECORD_FILES,
    REVIEW_CONCLUSIONS,
    REVIEW_ROLES,
    STEPS,
)

EXAMPLE_ID = re.compile(r"E\d+")
CONDITION_ID = re.compile(r"C\d+")
DESIGN_DOC = re.compile(r"docs/implementation/(?!\.\.?/)[^/]+/(?!\.\.?/)[^/]+\.md")


class Checker:
    def __init__(self) -> None:
        self.findings: list[str] = []

    def add(self, file: str, where: str, message: str) -> None:
        self.findings.append(f"{file} {where}: {message}")

    def text(self, file: str, where: str, obj: dict[str, Any], key: str, required: bool = True) -> None:
        value = obj.get(key)
        if value is None or (value == "" and not required):
            if required:
                self.add(file, where, f"`{key}` がない")
            return
        if not isinstance(value, str) or not value.strip():
            self.add(file, where, f"`{key}` は空でない文字列にする")

    def texts(self, file: str, where: str, obj: dict[str, Any], key: str, required: bool = True, min_len: int = 0) -> None:
        value = obj.get(key)
        if value is None:
            if required:
                self.add(file, where, f"`{key}` がない")
            return
        if not isinstance(value, list) or not all(isinstance(v, str) and v.strip() for v in value):
            self.add(file, where, f"`{key}` は文字列の一覧にする")
            return
        if len(value) < min_len:
            self.add(file, where, f"`{key}` は {min_len} 件以上にする")

    def choice(self, file: str, where: str, obj: dict[str, Any], key: str, choices: tuple[str, ...], nullable: bool = False) -> None:
        value = obj.get(key)
        if value is None and nullable:
            return
        if value not in choices:
            self.add(file, where, f"`{key}` は {'・'.join(choices)} のどれかにする（今は {value!r}）")

    def boolean(self, file: str, where: str, obj: dict[str, Any], key: str, nullable: bool = False) -> None:
        value = obj.get(key)
        if value is None and nullable:
            return
        if not isinstance(value, bool):
            self.add(file, where, f"`{key}` は true か false にする")

    def unique_ids(self, file: str, items: list[dict[str, Any]]) -> None:
        seen: set[str] = set()
        for i, item in enumerate(items):
            value = item.get("id")
            where = f"[{i}]"
            if not isinstance(value, str) or not value.strip():
                self.add(file, where, "`id` がない")
                continue
            if value in seen:
                self.add(file, where, f"`id` {value} が重なっている")
            seen.add(value)

    def quotes(self, file: str, obj: dict[str, Any]) -> None:
        value = obj.get("quotes")
        if value is None:
            return
        if not isinstance(value, list):
            self.add(file, "quotes", "一覧にする")
            return
        for i, q in enumerate(value):
            where = f"quotes[{i}]"
            if not isinstance(q, dict):
                self.add(file, where, "`file`・`line`・`text` を持つ辞書にする")
                continue
            self.text(file, where, q, "file")
            self.text(file, where, q, "text")
            if not isinstance(q.get("line"), int) or q.get("line", 0) < 1:
                self.add(file, where, "`line` は1以上の整数にする")


def check(records: Records) -> list[str]:
    c = Checker()
    for name, kind in RECORD_FILES.items():
        value = records.get(name)
        if name in records.data and not isinstance(value, kind):
            c.add(name, "全体", "辞書にする" if kind is dict else "一覧にする")
    if "interpretation.yaml" not in records.data:
        c.add("interpretation.yaml", "全体", "解釈の記録がない")
    interpretation(c, records)
    plan(c, records)
    decisions(c, records)
    questions(c, records)
    reviews(c, records)
    claims(c, records)
    findings(c, records)
    return c.findings


def interpretation(c: Checker, records: Records) -> None:
    f = "interpretation.yaml"
    d = records.mapping(f)
    if not d:
        return
    c.choice(f, "kind", d, "kind", ISSUE_KINDS)
    c.text(f, "restatement", d, "restatement")
    c.texts(f, "alternatives", d, "alternatives", required=False)
    c.text(f, "diagram", d, "diagram", required=False)
    conditions = d.get("conditions") or []
    if not isinstance(conditions, list):
        c.add(f, "conditions", "一覧にする")
        conditions = []
    seen_c: set[str] = set()
    for i, x in enumerate(conditions):
        where = f"conditions[{i}]"
        if not isinstance(x, dict):
            c.add(f, where, "`id`（C1・C2…）と `text` を持つ辞書にする")
            continue
        cid = x.get("id")
        if not isinstance(cid, str) or not CONDITION_ID.fullmatch(cid):
            c.add(f, where, "`id` は C1・C2 のような形にする")
        elif cid in seen_c:
            c.add(f, where, f"`id` {cid} が重なっている")
        else:
            seen_c.add(cid)
        c.text(f, where, x, "text")
    c.text(f, "current_state", d, "current_state", required=False)
    c.texts(f, "design_docs", d, "design_docs", required=False)
    for doc in d.get("design_docs") or [] if isinstance(d.get("design_docs"), list) else []:
        if isinstance(doc, str) and not DESIGN_DOC.fullmatch(doc):
            c.add(f, "design_docs", f"{doc} は docs/implementation/<領域>/<名前>.md にする")
    c.quotes(f, d)
    examples = d.get("examples")
    if d.get("kind") == "spike":
        c.text(f, "verify", d, "verify")
        c.text(f, "decide_after", d, "decide_after")
        c.text(f, "result", d, "result", required=False)
        if examples is None:
            return
    if not isinstance(examples, list) or not examples:
        c.add(f, "examples", "具体例の表（`examples`）を1行以上書く")
        return
    seen: set[str] = set()
    for i, e in enumerate(examples):
        where = f"examples[{i}]"
        if not isinstance(e, dict):
            c.add(f, where, "`id`・`input`・`expected` を持つ辞書にする")
            continue
        eid = e.get("id")
        if not isinstance(eid, str) or not EXAMPLE_ID.fullmatch(eid):
            c.add(f, where, "`id` は E1・E2 のような形にする")
        elif eid in seen:
            c.add(f, where, f"`id` {eid} が重なっている")
        else:
            seen.add(eid)
        c.text(f, where, e, "input")
        c.text(f, where, e, "expected")


def plan(c: Checker, records: Records) -> None:
    f = "plan.yaml"
    d = records.mapping(f)
    if not plan_started(d):
        return
    c.texts(f, "files", d, "files", min_len=1)
    c.texts(f, "commits", d, "commits", min_len=1)
    c.text(f, "skeleton", d, "skeleton")
    c.text(f, "flow", d, "flow")
    c.texts(f, "design_changes", d, "design_changes", required=False)
    c.texts(f, "design_actual", d, "design_actual", required=False)
    c.quotes(f, d)
    divs = d.get("divergences")
    if divs is None:
        return
    if not isinstance(divs, list):
        c.add(f, "divergences", "一覧にする")
        return
    items = [x for x in divs if isinstance(x, dict)]
    c.unique_ids(f, items)
    for i, x in enumerate(items):
        where = f"divergences[{i}]"
        c.text(f, where, x, "design")
        c.text(f, where, x, "summary")
        c.choice(f, where, x, "when", DIVERGENCE_TIMES)
        c.choice(f, where, x, "handling", HANDLINGS, nullable=True)
        if x.get("handling") is not None and not x.get("question_id"):
            c.add(f, where, "扱いは人が選ぶので、答えた質問の `question_id` を書く")


def decisions(c: Checker, records: Records) -> None:
    f = "decisions.yaml"
    items = records.items(f)
    c.unique_ids(f, items)
    for i, x in enumerate(items):
        where = f"[{i}]"
        c.text(f, where, x, "summary")
        c.text(f, where, x, "topic")
        c.choice(f, where, x, "step", STEPS)
        c.text(f, where, x, "basis")
        c.boolean(f, where, x, "reversible")
        c.boolean(f, where, x, "intent")
        c.choice(f, where, x, "decided_by", DECIDERS)
        c.boolean(f, where, x, "overturned", nullable=True)
        c.quotes(f, x)
        for message in decision_problems(x):
            c.add(f, where, message)


def plan_started(plan: dict[str, Any]) -> bool:
    """計画を書き始めたか。雛形のまま（files も commits も空）なら、まだ解釈の段にいる。"""
    return bool(plan.get("files") or plan.get("commits"))


def decision_problems(x: dict[str, Any]) -> list[str]:
    """5章の判定の順と影響の表に、決定の記録が合っているか。証拠の中身は evidence.decisions が確かめる。"""
    problems: list[str] = []
    by_ai = x.get("decided_by") == "AI"
    if by_ai and x.get("intent") is True and x.get("reversible") is False:
        problems.append("人の意図に関わり戻せない決定は、AI が決めずに人に聞く（`decided_by: 人` と `question_id`）")
    if x.get("decided_by") == "人" and not x.get("question_id"):
        problems.append("人が決めたなら、答えた質問の `question_id` を書く")
    step = x.get("step")
    if by_ai and step == "根拠" and not x.get("quotes"):
        problems.append("根拠で決めたなら、照合できる引用（`quotes`）を書く")
    if by_ai and step == "前例":
        if not x.get("precedent"):
            problems.append("前例で決めたなら、前例（`precedent`。例 `#12 q1`）を書く")
        if not isinstance(x.get("judge_ids"), list) or len(x["judge_ids"]) < 2:
            problems.append("前例で決めたなら、判定役2人の結論（`judge_ids`）を書く")
    if by_ai and step == "影響の表" and x.get("reversible") is False and x.get("intent") is False:
        if not isinstance(x.get("judge_ids"), list) or len(x["judge_ids"]) < 2:
            problems.append("戻せない決定を AI が決めたなら、判定役2人の結論（`judge_ids`）を書く")
    return problems


def questions(c: Checker, records: Records) -> None:
    f = "questions.yaml"
    items = records.items(f)
    c.unique_ids(f, items)
    for i, x in enumerate(items):
        for message in question_problems(x):
            c.add(f, f"[{i}]", message)


def question_problems(x: dict[str, Any]) -> list[str]:
    """5章「質問を出す前の確認」。そろっていない点を返す。"""
    problems: list[str] = []
    if not isinstance(x.get("question"), str) or not x["question"].strip():
        problems.append("`question`（問いの1文）がない")
    if not isinstance(x.get("topic"), str) or not x["topic"].strip():
        problems.append("`topic`（決定の種類。前例と計測をまとめる名前）がない")
    if x.get("reason") not in REASONS:
        problems.append(f"`reason` は聞く理由の一覧（{'・'.join(REASONS)}）のどれかにする")
    searched = x.get("searched")
    if not isinstance(searched, list) or not searched:
        problems.append("`searched`（根拠を探した設計書・前例）がない")
    options = x.get("options")
    if not isinstance(options, list) or not 2 <= len(options) <= 4:
        problems.append("`options` は2〜4個にする")
        return problems
    if not isinstance(x.get("if_wrong"), str) or not x["if_wrong"].strip():
        problems.append("`if_wrong`（推奨を外したときの影響。戻せるか、戻すとき何が要るか）がない")
    if isinstance(options[0], dict) and options[0].get("recommended") is not True:
        problems.append("推奨の選択肢を先頭に置く")
    actions: list[str] = []
    recommended = 0
    for j, o in enumerate(options):
        if not isinstance(o, dict):
            problems.append(f"options[{j}] は辞書にする")
            continue
        if not isinstance(o.get("label"), str) or not o["label"].strip():
            problems.append(f"options[{j}] に `label` がない")
        action = o.get("next_action")
        if not isinstance(action, str) or not action.strip():
            problems.append(f"options[{j}] に `next_action`（選ばれたら次にすること）がない")
        else:
            actions.append(action.strip())
        if o.get("recommended") is True:
            recommended += 1
            if not isinstance(o.get("why"), str) or not o["why"].strip():
                problems.append(f"options[{j}] は推奨なので `why`（推奨の理由）を書く")
    if recommended != 1:
        problems.append("推奨（`recommended: true`）はちょうど1つにする")
    if len(actions) != len(set(actions)):
        problems.append("答えごとに次にすること（`next_action`）が違うようにする。同じなら聞かずに決める")
    answer = x.get("answer")
    if answer is not None and not isinstance(answer, str):
        problems.append("`answer` は文字列か null にする")
    rc = x.get("recommended_chosen")
    if rc is not None and not isinstance(rc, bool):
        problems.append("`recommended_chosen` は true・false・null のどれかにする")
    return problems


def reviews(c: Checker, records: Records) -> None:
    f = "reviews.yaml"
    items = records.items(f)
    c.unique_ids(f, items)
    for i, x in enumerate(items):
        where = f"[{i}]"
        c.choice(f, where, x, "role", REVIEW_ROLES)
        c.text(f, where, x, "about")
        allowed = JUDGE_CONCLUSIONS if x.get("role") == "判定" else REVIEW_CONCLUSIONS
        c.choice(f, where, x, "conclusion", allowed)
        c.texts(f, where, x, "findings", required=x.get("conclusion") == "問題あり", min_len=1 if x.get("conclusion") == "問題あり" else 0)


def claims(c: Checker, records: Records) -> None:
    f = "claims.yaml"
    interp = records.mapping("interpretation.yaml")
    examples = {e.get("id") for e in interp.get("examples") or [] if isinstance(e, dict)}
    conditions = {x.get("id") for x in interp.get("conditions") or [] if isinstance(x, dict)}
    for i, x in enumerate(records.items(f)):
        where = f"[{i}]"
        c.text(f, where, x, "claim")
        c.choice(f, where, x, "level", LEVELS)
        c.choice(f, where, x, "stage", CLAIM_STAGES, nullable=True)
        level = x.get("level")
        if level == "確定":
            c.text(f, where, x, "scope")
        else:
            c.text(f, where, x, "scope", required=False)
        if "example" in x and x["example"] not in examples:
            c.add(f, where, f"`example` {x['example']!r} が具体例の表にない")
        if "example" in x and (x.get("stage") or "受け入れ") == "受け入れ" and not x.get("images") and not x.get("no_images"):
            c.add(f, where, "具体例の行の結果には、画像（`images`）か、画像を付けない理由（`no_images`）を書く")
        c.text(f, where, x, "no_images", required=False)
        refs = x.get("conditions")
        if refs is not None:
            if not isinstance(refs, list) or not all(isinstance(r, str) for r in refs):
                c.add(f, where, "`conditions` は受け入れ条件の ID（C1 など）の一覧にする")
            else:
                for r in refs:
                    if r not in conditions:
                        c.add(f, where, f"`conditions` の {r!r} が受け入れ条件にない")
        if "result" in x:
            c.text(f, where, x, "result")
        c.texts(f, where, x, "images", required=False)
        ev = x.get("evidence")
        if not isinstance(ev, dict):
            c.add(f, where, "`evidence` がない")
            continue
        kind = ev.get("kind")
        if kind not in EVIDENCE_KINDS:
            c.add(f, where, f"`evidence.kind` は {'・'.join(EVIDENCE_KINDS)} のどれかにする")
            continue
        want = EVIDENCE_FOR_LEVEL.get(level)
        if want and kind != want:
            c.add(f, where, f"段階が「{level}」なら `evidence.kind` は {want} にする（今は {kind}）")
        if kind == "command":
            c.text(f, where, ev, "run")
            if not isinstance(ev.get("exit_code"), int):
                c.add(f, where, "`evidence.exit_code` は整数にする")
            c.choice(f, where, ev, "compare", COMPARES, nullable=True)
            sha = ev.get("output_sha256")
            if ev.get("compare") == "exit_code" and sha is None:
                pass
            elif not isinstance(sha, str) or not re.fullmatch(r"[0-9a-f]{64}", sha):
                c.add(f, where, "`evidence.output_sha256` は出力の SHA-256（16進の64文字）にする")
        elif kind == "answer":
            c.text(f, where, ev, "question_id")
        elif kind == "reviews":
            ids = ev.get("review_ids")
            if not isinstance(ids, list) or len(ids) < 2:
                c.add(f, where, "`evidence.review_ids` は2つ以上にする")
        elif kind == "judgment":
            if not ev.get("review_id") and not ev.get("note"):
                c.add(f, where, "`evidence.review_id` か `evidence.note` を書く")


def findings(c: Checker, records: Records) -> None:
    """あとで見つかったこと（10章 部品6）。人が見つけた見落としと、あとで見つかった誤り。"""
    f = "findings.yaml"
    items = records.items(f)
    c.unique_ids(f, items)
    for i, x in enumerate(items):
        where = f"[{i}]"
        c.choice(f, where, x, "kind", FINDING_KINDS)
        c.text(f, where, x, "summary")
        c.text(f, where, x, "topic")
        if x.get("kind") == "あとで見つかった誤り":
            c.choice(f, where, x, "level", LEVELS)
        c.text(f, where, x, "catch", required=False)
