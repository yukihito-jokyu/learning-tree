"""開発フローの検査の CLI。

終了コードは 0（指摘なし）、1（指摘あり）、2（使い方・記録の読み込みの誤り）。
issue の番号を省くと、今のブランチ（feature/<番号>・spike/<番号>）から読む。
"""

from __future__ import annotations

import argparse
import sys
import unittest
from collections.abc import Sequence
from pathlib import Path

from flow_kit import design, evidence, hooks, metrics, records, report, review, schema

USAGE = """\
使い方:
  flow new <issue> [--spike]          記録の雛形を作る
  flow schema [<issue>]               記録の形を確かめる
  flow question <id> [<issue>]        質問の記録が「質問を出す前の確認」を通るか確かめる
  flow claims [<issue>] [--run]       ①②③の証拠を確かめる（--run は①のコマンドをもう一度実行する）
  flow quotes [<issue>]               引用が設計書と一字一句同じか確かめる
  flow trace [<issue>]                具体例の表のすべての行にテストがあるか確かめる
  flow report [<issue>]               PR の説明文（spike は調査記録）を作る。記録に指摘があれば作らない
  flow show <解釈|計画> [<issue>]     解釈の確認・計画の確認で人に見せる文を作る。記録に指摘があれば作らない
  flow template                       PR テンプレートの見出しが report と同じか確かめる
  flow precedents [--topic <種類>]    人が答えた質問（前例）を issue をまたいで一覧にする
  flow metrics                        聞きすぎ・聞かなすぎ・段階ごとの誤りを数え、移す候補を出す
  flow pack <役> <対象> [<issue>] [--topic <種類>]
                                      レビュー役・判定役に渡す材料を出す（会話は渡さない）
  flow review-add [<issue>]           標準入力の結論を reviews.yaml に足す（レビュー役が呼ぶ）
  flow ci --branch <枝> --body-file <ファイル>
                                      CI から呼ぶ。claims --run と、PR の説明文が report と同じかを確かめる
  flow design gen                     実装の設計書（docs/implementation）の作る部分を、今のコードから作り直す
  flow design check                   作る部分の手の直し・コードとの差・流れの図の名前・乖離の引用を確かめる
  flow design show <文書> <解釈|計画|PR>
                                      場面ごとに貼る節を出す
  flow design diff [<版>]             <版>（省くと develop との分かれ目）からの名前の差を出す
  flow check [--fast]                 すべての issue の記録・PR テンプレート・実装の設計書を確かめる（task check から呼ぶ。
                                      --fast は schema と quotes だけ。lefthook から呼ぶ）
  flow hook <pre-ask|post-ask|stop>   Claude Code の hooks から呼ぶ
  flow selftest                       このスクリプトのテストを動かす
"""

INTERPRETATION_FEATURE = """\
kind: feature
# 依頼の言い直し（1〜3文）
restatement: ""
# 採らなかった別の解釈
alternatives: []
# 具体例の表。1行ごとにテストを書き、テストのコードに印 flow:#{issue}/<id> を書く
examples:
  - id: E1
    input: ""
    expected: ""
# 受け入れ条件。id は C1・C2…。満たしたと言える主張に conditions: [C1] を付ける
conditions:
  - id: C1
    text: ""
# ゴールの図（mermaid）。図が要らないほど短いときは空のまま
diagram: ""
# 実装の設計書（できるまではコード）から読んだ、触る範囲の今の実態
current_state: ""
# 触る範囲の実装の設計書（docs/implementation/<領域>/<名前>.md）。flow show 解釈・計画に節が入る
design_docs: []
# 根拠の引用。file の line 行目から text と一字一句同じであること
quotes: []
# 今の実態などの主張は claims.yaml に stage: 解釈 を付けて書き、flow show 解釈 で見せる
"""

INTERPRETATION_SPIKE = """\
kind: spike
restatement: ""
# 何を確かめるか
verify: ""
# わかったら何を決めるか
decide_after: ""
# 試してわかったこと。flow report がこれから調査記録を作り、人が認めたら issue にコメントする
result: ""
alternatives: []
quotes: []
"""

PLAN = """\
files: []
# コードの骨組み（型・関数の名前と呼び出しの流れ）
skeleton: ""
# 処理の流れの図（mermaid）。骨組みの呼び出しの順を描く
flow: ""
commits: []
# 実装の設計書の変わる予定と、実際に変えたこと
design_changes: []
design_actual: []
# 元の設計書との乖離。handling は人が選ぶまで null。選んだら答えた質問の question_id も書く
divergences: []
quotes: []
"""


def main(argv: Sequence[str], root: Path | None = None) -> int:
    parser = argparse.ArgumentParser(prog="flow", description=USAGE, formatter_class=argparse.RawTextHelpFormatter)
    sub = parser.add_subparsers(dest="command", required=True)
    new = sub.add_parser("new")
    new.add_argument("issue", type=int)
    new.add_argument("--spike", action="store_true")
    for name in ("schema", "quotes", "trace", "report"):
        sub.add_parser(name).add_argument("issue", type=int, nargs="?")
    sh = sub.add_parser("show")
    sh.add_argument("stage", choices=("解釈", "計画"))
    sh.add_argument("issue", type=int, nargs="?")
    q = sub.add_parser("question")
    q.add_argument("id")
    q.add_argument("issue", type=int, nargs="?")
    c = sub.add_parser("claims")
    c.add_argument("issue", type=int, nargs="?")
    c.add_argument("--run", action="store_true")
    sub.add_parser("template")
    sub.add_parser("precedents").add_argument("--topic")
    sub.add_parser("metrics")
    pk = sub.add_parser("pack")
    pk.add_argument("role")
    pk.add_argument("about")
    pk.add_argument("issue", type=int, nargs="?")
    pk.add_argument("--topic")
    sub.add_parser("review-add").add_argument("issue", type=int, nargs="?")
    ci = sub.add_parser("ci")
    ci.add_argument("--branch", required=True)
    ci.add_argument("--body-file", type=Path, required=True)
    dz = sub.add_parser("design").add_subparsers(dest="action", required=True)
    dz.add_parser("gen")
    dz.add_parser("check")
    ds = dz.add_parser("show")
    ds.add_argument("doc")
    ds.add_argument("scene", choices=tuple(design.SCENES))
    dz.add_parser("diff").add_argument("base", nargs="?")
    sub.add_parser("check").add_argument("--fast", action="store_true")
    h = sub.add_parser("hook")
    h.add_argument("kind", choices=("pre-ask", "post-ask", "stop"))
    sub.add_parser("selftest")
    args = parser.parse_args(argv)

    if args.command == "hook":
        return hooks.main(args.kind)
    if args.command == "selftest":
        return selftest()
    try:
        root = root or records.repo_root()
        return dispatch(args, root)
    except (records.RecordError, ValueError) as exc:
        print(f"エラー: {exc}", file=sys.stderr)
        return 2


def resolve_issue(root: Path, issue: int | None) -> int:
    if issue is not None:
        return issue
    found = records.issue_from_branch(records.current_branch(root))
    if found is None:
        raise ValueError("issue の番号がない。引数で渡すか、feature/<番号> のブランチで動かす")
    return found


def emit(name: str, findings: list[str]) -> int:
    for f in findings:
        print(f)
    print(f"flow {name}: 指摘 {len(findings)} 件")
    return 1 if findings else 0


def dispatch(args: argparse.Namespace, root: Path) -> int:
    cmd = args.command
    if cmd == "new":
        return new_records(root, args.issue, args.spike)
    if cmd == "template":
        return emit("template", report.template_problems(root))
    if cmd == "precedents":
        return precedents(root, args.topic)
    if cmd == "metrics":
        print(metrics.render(metrics.collect([records.load(root, i) for i in records.all_issues(root)])), end="")
        return 0
    if cmd == "ci":
        return ci_check(root, args.branch, args.body_file)
    if cmd == "check":
        return check_all(root, fast=args.fast)
    if cmd == "design":
        return design_command(root, args)
    issue = resolve_issue(root, args.issue)
    if not records.issue_dir(root, issue).is_dir():
        raise ValueError(f"issue {issue} の記録フォルダがない（flow new {issue} で作る）")
    recs = records.load(root, issue)
    if cmd == "schema":
        return emit("schema", schema.check(recs))
    if cmd == "question":
        q = next((x for x in recs.items("questions.yaml") if x.get("id") == args.id), None)
        if q is None:
            return emit("question", [f"questions.yaml: {args.id} がない"])
        return emit("question", [f"{args.id}：{p}" for p in schema.question_problems(q)])
    if cmd == "claims":
        return emit("claims", evidence.claims(recs, root, rerun=args.run))
    if cmd == "quotes":
        return emit("quotes", evidence.quotes(recs, root))
    if cmd == "trace":
        return emit("trace", evidence.trace(recs, evidence.tracked_test_files(root)))
    if cmd == "report":
        problems = record_problems(recs, root)
        if recs.mapping("interpretation.yaml").get("kind") != "spike":
            if not schema.plan_started(recs.mapping("plan.yaml")):
                problems.append("計画（plan.yaml の files・commits）がまだない")
            problems += evidence.conditions(recs)
        if problems:
            return emit("report（説明文を作らなかった）", problems)
        if recs.mapping("interpretation.yaml").get("kind") == "spike":
            print(report.spike_record(recs))
        else:
            print(report.build(recs, review.changed_lines(root), *design_for_report(root, issue, records.current_branch(root))))
        return 0
    if cmd == "show":
        problems = record_problems(recs, root) + report.show_problems(recs, args.stage)
        if problems:
            return emit("show（見せる文を作らなかった）", problems)
        print(report.show(recs, args.stage, design_for_show(recs, root, args.stage)), end="")
        return 0
    if cmd == "pack":
        print(review.pack(recs, root, args.role, args.about, args.topic))
        return 0
    if cmd == "review-add":
        rid, problems = review.add(recs.path, sys.stdin.read())
        if rid:
            print(f"reviews.yaml に {rid} を足した")
            return 0
        return emit("review-add（足さなかった）", problems)
    raise ValueError(f"知らないサブコマンド {cmd}")


def design_command(root: Path, args: argparse.Namespace) -> int:
    if args.action == "gen":
        for rel in design.gen(root):
            print(f"作った：{rel}")
        return 0
    if args.action == "check":
        return emit("design check", design.check(root))
    if args.action == "show":
        print(design.excerpt(root, args.doc, args.scene), end="")
        return 0
    base = args.base or review.merge_base(root)
    if base is None:
        raise ValueError("develop が見つからない。比べる版を引数で渡す")
    for line in design.diff(root, base):
        print(line)
    return 0


def new_records(root: Path, issue: int, spike: bool) -> int:
    path = records.issue_dir(root, issue)
    if path.exists():
        raise ValueError(f"{path} はもうある")
    path.mkdir(parents=True)
    interp = INTERPRETATION_SPIKE if spike else INTERPRETATION_FEATURE.replace("{issue}", str(issue))
    (path / "interpretation.yaml").write_text(interp, encoding="utf-8")
    if not spike:
        (path / "plan.yaml").write_text(PLAN, encoding="utf-8")
    for name in ("decisions.yaml", "questions.yaml", "claims.yaml", "reviews.yaml", "findings.yaml"):
        (path / name).write_text("[]\n", encoding="utf-8")
    print(f"{path.relative_to(root)} に記録の雛形を作った")
    return 0


def precedents(root: Path, topic: str | None = None) -> int:
    for p in review.same_topic_precedents(root, topic):
        print(f"#{p['issue']} {p['id']}［{p['topic']}］：{p['question']} → {p['answer']}（理由：{p['reason']}）")
    return 0


def answered_precedents(root: Path) -> set[str]:
    return {f"#{p['issue']} {p['id']}" for p in review.same_topic_precedents(root, None)}


def record_problems(recs: records.Records, root: Path) -> list[str]:
    """人に見せる前に通す検査。形・引用・証拠（再実行なし）・決定の証拠。"""
    return (
        schema.check(recs)
        + evidence.quotes(recs, root)
        + evidence.claims(recs, root, rerun=False)
        + evidence.decisions(recs, answered_precedents(root))
        + evidence.divergences(recs)
        + design.missing_docs(recs, root)
    )


def design_for_show(recs: records.Records, root: Path, stage: str) -> str:
    """解釈の design_docs の実装の設計書から、その場面に貼る節を出す。"""
    docs = [d for d in recs.mapping("interpretation.yaml").get("design_docs") or [] if isinstance(d, str)]
    return "\n".join(t for t in (design.excerpt(root, d, stage) for d in docs) if t)


def design_for_report(root: Path, issue: int, branch: str) -> tuple[list[str] | None, str]:
    """PR の説明文の4節に入れる、develop との名前の差と、変わった実装の設計書の処理の流れ・乖離。

    枝の差から出すので、枝の issue（feature/<番号>）の説明文にだけ入れる。ほかの issue の記録には入れない。
    """
    if records.issue_from_branch(branch) != issue:
        return None, ""
    base = review.merge_base(root)
    if base is None:
        return None, ""
    pr = "\n".join(t for t in (design.excerpt(root, d, "PR") for d in design.changed_docs(root, base)) if t)
    return design.diff(root, base), pr


def normalize(text: str) -> list[str]:
    return [line.rstrip() for line in text.replace("\r\n", "\n").strip().splitlines()]


def ci_check(root: Path, branch: str, body_file: Path, runner: evidence.Runner = evidence.run_shell) -> int:
    """PR の CI で、確定の主張のコマンドをもう一度実行し、レビューのそろいと、PR の説明文が report と同じかを確かめる。"""
    issue = records.issue_from_branch(branch)
    if issue is None or not records.issue_dir(root, issue).is_dir():
        print(f"flow ci: {branch} には開発フローの記録がないので、確かめることはない")
        return 0
    recs = records.load(root, issue)
    if recs.mapping("interpretation.yaml").get("kind") == "spike":
        print(f"flow ci: {branch} は spike なので PR を使わない")
        return 0
    findings = [f"#{issue} {f}" for f in evidence.claims(recs, root, rerun=True, runner=runner)]
    findings += [f"#{issue} {f}" for f in evidence.decisions(recs, answered_precedents(root))]
    findings += [f"#{issue} {f}" for f in evidence.divergences(recs) + evidence.conditions(recs)]
    findings += [f"#{issue} {f}" for f in review.pr_review_gaps(recs)]
    if normalize(body_file.read_text(encoding="utf-8")) != normalize(report.build(recs, review.changed_lines(root), *design_for_report(root, issue, branch))):
        findings.append(f"#{issue} PR の説明文が `flow report {issue}` の出力と違う。記録を直して report の出力を説明文にする")
    return emit("ci", findings)


def check_all(root: Path, fast: bool = False) -> int:
    findings = [f"template: {p}" for p in report.template_problems(root)]
    findings += [f"agents: {p}" for p in review.agent_problems(root)]
    tests = [] if fast else evidence.tracked_test_files(root)
    precedents = set() if fast else answered_precedents(root)
    for issue in records.all_issues(root):
        recs = records.load(root, issue)
        prefix = f"#{issue} "
        findings += [prefix + f for f in schema.check(recs)]
        findings += [prefix + f for f in evidence.quotes(recs, root)]
        if fast:
            continue
        findings += [prefix + f for f in evidence.claims(recs, root, rerun=False)]
        findings += [prefix + f for f in evidence.decisions(recs, precedents)]
        findings += [prefix + f for f in evidence.divergences(recs)]
        findings += [prefix + f for f in design.missing_docs(recs, root)]
        if recs.mapping("interpretation.yaml").get("kind") != "spike":
            findings += [prefix + f for f in evidence.trace(recs, tests)]
    if not fast:
        findings += [f"design: {p}" for p in design.check(root)]
    return emit("check", findings)


def selftest() -> int:
    tests = Path(__file__).resolve().parent.parent / "tests"
    suite = unittest.defaultTestLoader.discover(str(tests), top_level_dir=str(tests.parent))
    result = unittest.TextTestRunner(verbosity=1).run(suite)
    return 0 if result.wasSuccessful() else 1
