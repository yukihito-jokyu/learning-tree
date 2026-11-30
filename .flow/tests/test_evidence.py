from __future__ import annotations

import re
import subprocess
import tempfile
import tokenize
import unittest
from pathlib import Path

from flow_kit import evidence
from flow_kit.rules import TRACE_MARKER
from tests.helpers import good_data, records


def fixed_runner(code: int, output: str):
    return lambda command, cwd: (code, output)


def judge(rid: str, conclusion: str, role: str = "判定", about: str = "部品を足すか") -> dict:
    return {"id": rid, "role": role, "about": about, "conclusion": conclusion}


class DecisionsTest(unittest.TestCase):
    def test_decisions(self) -> None:
        def irreversible(*reviews, **changes):
            def change(d):
                d["reviews.yaml"] += list(reviews)
                d["decisions.yaml"][0].update(reversible=False, intent=False, judge_ids=[r["id"] for r in reviews], **changes)
            return change

        def by_precedent(precedent, *reviews):
            def change(d):
                d["reviews.yaml"] += list(reviews)
                d["decisions.yaml"][0].update(step="前例", precedent=precedent, judge_ids=[r["id"] for r in reviews])
            return change

        def by_human(answer):
            def change(d):
                d["questions.yaml"][0]["answer"] = answer
                d["decisions.yaml"][0].update(decided_by="人", question_id="q1")
            return change

        cases = [
            ("判定役2人が決めてよいで一致", irreversible(judge("j1", "決めてよい"), judge("j2", "決めてよい")), set(), []),
            ("判定役が分かれた", irreversible(judge("j1", "決めてよい"), judge("j2", "聞く")), set(), ["結論（`conclusion`）がそろっていない"]),
            ("判定役2人が聞くで一致", irreversible(judge("j1", "聞く"), judge("j2", "聞く")), set(), ["AI は決められない"]),
            ("判定役でない結論", irreversible(judge("j1", "問題なし", role="仕様"), judge("j2", "問題なし", role="仕様")), set(), ["判定役"]),
            ("判定役の記録がない", irreversible(judge("j1", "決めてよい"), **{}), set(), ["2つ以上"]),
            ("前例が当てはまるで一致", by_precedent("#3 q2", judge("j1", "当てはまる"), judge("j2", "当てはまる")), {"#3 q2"}, []),
            ("前例が記録にない", by_precedent("#3 q9", judge("j1", "当てはまる"), judge("j2", "当てはまる")), {"#3 q2"}, ["#3 q9"]),
            ("前例に決めてよいでは足りない", by_precedent("#3 q2", judge("j1", "決めてよい"), judge("j2", "決めてよい")), {"#3 q2"}, ["当てはまる"]),
            ("人が答えて決めた", by_human("純 Go の部品"), set(), []),
            ("人の答えがまだない", by_human(None), set(), ["答えがまだない"]),
        ]
        for name, change, precedents, wants in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                findings = evidence.decisions(records(data), precedents)
                if not wants:
                    self.assertEqual(findings, [])
                for want in wants:
                    self.assertTrue(any(want in f for f in findings), findings)


class ConditionsAndDivergencesTest(unittest.TestCase):
    def test_conditions(self) -> None:
        def add_condition(d):
            d["interpretation.yaml"]["conditions"].append({"id": "C2", "text": "名前は空にできない"})

        def at_interpretation(d):
            d["claims.yaml"][0]["stage"] = "解釈"

        cases = [
            ("すべての条件に主張がある", lambda d: None, []),
            ("主張のない条件がある", add_condition, ["C2"]),
            ("解釈で見せた主張は数えない", at_interpretation, ["C1"]),
        ]
        for name, change, wants in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                findings = evidence.conditions(records(data))
                if not wants:
                    self.assertEqual(findings, [])
                for want in wants:
                    self.assertTrue(any(want in f for f in findings), findings)

    def test_divergences(self) -> None:
        def handled(qid, answer):
            def change(d):
                d["questions.yaml"][0]["answer"] = answer
                d["plan.yaml"]["divergences"][0].update(handling="実装を直す", question_id=qid)
            return change

        cases = [
            ("人が答えた", handled("q1", "実装を直す"), []),
            ("まだ答えていない", handled("q1", None), ["答えがまだない"]),
            ("質問の記録がない", handled("q9", "x"), ["q9"]),
        ]
        for name, change, wants in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                findings = evidence.divergences(records(data))
                if not wants:
                    self.assertEqual(findings, [])
                for want in wants:
                    self.assertTrue(any(want in f for f in findings), findings)


class ClaimsTest(unittest.TestCase):
    def test_claims(self) -> None:
        def unanswered(d):
            d["questions.yaml"][0]["answer"] = None

        def missing_question(d):
            d["claims.yaml"][1]["evidence"]["question_id"] = "q9"

        def split_reviews(d):
            d["reviews.yaml"][1]["conclusion"] = "問題あり"

        def other_about(d):
            d["reviews.yaml"][1]["about"] = "E1 のテスト"

        def other_role(d):
            d["reviews.yaml"][1]["role"] = "ルール"

        def both_unsure(d):
            for r in d["reviews.yaml"]:
                r["conclusion"] = "判断できない"

        def exit_code_only(d):
            ev = d["claims.yaml"][0]["evidence"]
            ev["compare"] = "exit_code"
            del ev["output_sha256"]

        def one_review(d):
            d["claims.yaml"][2]["evidence"]["review_ids"] = ["r1"]

        def missing_review(d):
            d["claims.yaml"][2]["evidence"]["review_ids"] = ["r1", "r9"]

        cases = [
            ("証拠がそろう", lambda d: None, fixed_runner(0, "hi\n"), True, []),
            ("終了コードが違う", lambda d: None, fixed_runner(1, "hi\n"), True, ["終了コード"]),
            ("出力が違う", lambda d: None, fixed_runner(0, "bye\n"), True, ["出力"]),
            ("実行しなければ出力は見ない", lambda d: None, fixed_runner(1, "bye\n"), False, []),
            ("人の答えがない", unanswered, fixed_runner(0, "hi\n"), False, ["答えがまだない"]),
            ("質問の記録がない", missing_question, fixed_runner(0, "hi\n"), False, ["q9"]),
            ("レビューの結論が分かれた", split_reviews, fixed_runner(0, "hi\n"), False, ["結論（`conclusion`）がそろっていない"]),
            ("レビューの対象が違う", other_about, fixed_runner(0, "hi\n"), False, ["対象（`about`）がそろっていない"]),
            ("レビューの観点が違う", other_role, fixed_runner(0, "hi\n"), False, ["観点（`role`）がそろっていない"]),
            ("どちらも判断できない", both_unsure, fixed_runner(0, "hi\n"), False, ["AI一致にできない"]),
            ("終了コードだけなら出力が変わってよい", exit_code_only, fixed_runner(0, "took 3.2s\n"), True, []),
            ("終了コードだけでも終了コードは比べる", exit_code_only, fixed_runner(1, "took 3.2s\n"), True, ["終了コード"]),
            ("レビューが1つだけ", one_review, fixed_runner(0, "hi\n"), False, ["2つ以上"]),
            ("レビューの記録がない", missing_review, fixed_runner(0, "hi\n"), False, ["r9"]),
        ]
        for name, change, runner, rerun, wants in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                findings = evidence.claims(records(data), Path("."), rerun=rerun, runner=runner)
                if not wants:
                    self.assertEqual(findings, [])
                for want in wants:
                    self.assertTrue(any(want in f for f in findings), findings)

    def test_sha256(self) -> None:
        self.assertEqual(evidence.sha256("hi\n"), "98ea6e4f216f2fb4b69fff9b3a44842c38686ca685f3f55dc48c5d3fb1107be4")


class QuotesTest(unittest.TestCase):
    def test_quotes(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "design.md").write_text("# 設計\n名前は1〜100文字\n保存は SQLite\n", encoding="utf-8")
            cases = [
                ("1行が同じ", {"file": "design.md", "line": 2, "text": "名前は1〜100文字"}, []),
                ("2行が同じ", {"file": "design.md", "line": 2, "text": "名前は1〜100文字\n保存は SQLite"}, []),
                ("字が違う", {"file": "design.md", "line": 2, "text": "名前は1〜50文字"}, ["一致しない"]),
                ("行がずれている", {"file": "design.md", "line": 3, "text": "名前は1〜100文字"}, ["一致しない"]),
                ("ファイルがない", {"file": "none.md", "line": 1, "text": "x"}, ["ない"]),
            ]
            for name, quote, wants in cases:
                with self.subTest(name):
                    data = good_data()
                    data["interpretation.yaml"]["quotes"] = [quote]
                    findings = evidence.quotes(records(data), root)
                    if not wants:
                        self.assertEqual(findings, [])
                    for want in wants:
                        self.assertTrue(any(want in f for f in findings), findings)

    def test_decision_quotes(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "design.md").write_text("# 設計\n名前は1〜100文字\n", encoding="utf-8")
            cases = [
                ("決定の引用が同じ", "名前は1〜100文字", []),
                ("決定の引用が違う", "名前は1〜50文字", ["decisions.yaml k1 quotes[0]"]),
            ]
            for name, text, wants in cases:
                with self.subTest(name):
                    data = good_data()
                    data["decisions.yaml"][0].update(step="根拠", quotes=[{"file": "design.md", "line": 2, "text": text}])
                    findings = evidence.quotes(records(data), root)
                    if not wants:
                        self.assertEqual(findings, [])
                    for want in wants:
                        self.assertTrue(any(want in f for f in findings), findings)


def mark(issue: int, example: str) -> str:
    """印をその場で組み立てる。このファイルも trace が読むので、データに印の文字をそのまま書くと本物の issue のテストに数えられる。"""
    return TRACE_MARKER.format(issue=issue, example=example)


def missing(findings: list[str]) -> list[str]:
    """trace の指摘から、テストがないと言われた例の ID を取り出す。"""
    return [m.group(1) for f in findings if (m := re.match(r"interpretation\.yaml (E\d+)「", f))]


def with_e10() -> dict:
    data = good_data()
    data["interpretation.yaml"]["examples"].append({"id": "E10", "input": "10行目", "expected": "作れる"})
    return data


def git(root: Path, *args: str) -> None:
    subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)


class TraceTest(unittest.TestCase):
    def test_trace(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)

            def test_file(name: str, text: str) -> Path:
                path = root / name
                path.write_text(text, encoding="utf-8")
                return path

            both = test_file("a_test.go", f'{{name: "1文字", in: "あ"}}, // {mark(12, "E1")}\n{{name: "101文字"}}, // {mark(12, "E2")}\n')
            first = test_file("b_test.go", f"// {mark(12, 'E1')}\n")
            other_issue = test_file("c_test.go", f"// {mark(13, 'E1')}\n// {mark(13, 'E2')}\n")
            e10_only = test_file("d_test.go", f"// {mark(12, 'E2')}\n// {mark(12, 'E10')}\n")
            end_of_line = test_file("e_test.go", f"// {mark(12, 'E2')}\n// {mark(12, 'E1')}")
            comma = test_file("f_test.go", f"// {mark(12, 'E2')}\n[{mark(12, 'E1')}, x]\n")
            quote = test_file("g_test.go", f'// {mark(12, "E2")}\n"{mark(12, "E1")}"\n')
            space = test_file("h_test.go", f"// {mark(12, 'E2')}\n// {mark(12, 'E1')} 名前「あ」\n")
            letter = test_file("i_test.go", f"// {mark(12, 'E2')}\n// {mark(12, 'E1')}a\n")
            cases = [
                ("すべての行にテストがある", good_data(), [both], []),
                ("E2 のテストがない", good_data(), [first], ["E2"]),
                ("別の issue の印は数えない", good_data(), [other_issue], ["E1", "E2"]),
                ("テストがない", good_data(), [], ["E1", "E2"]),
                ("E10 の印だけでは E1 を数えない", with_e10(), [e10_only], ["E1"]),  # flow:#93/E1
                ("印で行が終わる", good_data(), [end_of_line], []),  # flow:#93/E2
                ("印の直後が「,」", good_data(), [comma], []),  # flow:#93/E3
                ("印の直後が「\"」", good_data(), [quote], []),  # flow:#93/E3
                ("印の直後が空白", good_data(), [space], []),  # flow:#93/E3
                ("印の直後が英字", good_data(), [letter], ["E1"]),  # flow:#93/E4
            ]
            for name, data, files, wants in cases:
                with self.subTest(name):
                    self.assertEqual(missing(evidence.trace(records(data), files)), wants)


class TrackedTestFilesTest(unittest.TestCase):
    def test_tracked_test_files(self) -> None:
        # 使い捨ての git に1つのファイルを入れ、tracked_test_files で選んだものを trace に渡して E1・E2 の印を数える
        cases = [
            ("日本語の名前のテスト", "pc/テスト_test.go", True, []),  # flow:#93/E5
            ("日本語のフォルダの下のテスト", "資料/a_test.go", True, []),  # flow:#93/E6
            ("日本語の名前のテストでないファイル", "メモ.md", False, ["E1", "E2"]),  # flow:#93/E7
            ("ASCII だけのパスのテスト", "pc/a_test.go", True, []),  # flow:#93/E8
        ]
        for name, path, want_selected, wants in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                (root / path).parent.mkdir(parents=True, exist_ok=True)
                (root / path).write_text(f"// {mark(12, 'E1')}\n// {mark(12, 'E2')}\n", encoding="utf-8")
                git(root, "init", "-q")
                git(root, "add", ".")
                files = evidence.tracked_test_files(root)
                self.assertEqual([f.relative_to(root).as_posix() for f in files], [path] if want_selected else [])
                self.assertEqual(missing(evidence.trace(records(), files)), wants)


class IsTestFileTest(unittest.TestCase):
    def test_is_test_file(self) -> None:
        cases = [
            ("Go のテスト", "pc/internal/domain/project_test.go", True),
            ("TypeScript のテスト", "relay/src/index.test.ts", True),
            ("TSX のテスト", "web/ui/src/button.test.tsx", True),
            ("末尾が _test.py", "tools/x_test.py", True),
            ("unittest の既定の名前 test_*.py", ".flow/tests/test_issue_templates.py", True),
            ("test_ で始まるが .py でない", "docs/test_plan.md", False),
            ("フォルダの名前だけが test_", "test_data/main.py", False),
            ("テストでない Python", ".flow/flow_kit/evidence.py", False),
            ("テストでない Go", "pc/main.go", False),
        ]
        for name, path, want in cases:
            with self.subTest(name):
                self.assertEqual(evidence.is_test_file(path), want)


class OwnTestsMarkerTest(unittest.TestCase):
    def test_no_literal_markers(self) -> None:
        """flow_kit を確かめるテストのデータに印の文字をそのまま書くと、trace が本物の issue のテストに数える。

        注釈（# の後ろ）の印は、その表の行がその issue のテストだという印なので許す。
        """
        literal = re.compile(r"flow:#\d+/")
        tests = Path(__file__).resolve().parent
        own = [p for p in sorted(tests.glob("*.py")) if "flow_kit" in p.read_text(encoding="utf-8")]
        self.assertIn(Path(__file__).resolve(), own)
        for path in own:
            with self.subTest(path.name), path.open(encoding="utf-8") as f:
                tokens = tokenize.generate_tokens(f.readline)
                self.assertEqual([t.string for t in tokens if t.type != tokenize.COMMENT and literal.search(t.string)], [])


if __name__ == "__main__":
    unittest.main()
