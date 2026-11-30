from __future__ import annotations

import contextlib
import io
import tempfile
import unittest
from pathlib import Path

import yaml

from flow_kit import cli, records, report
from flow_kit.records import dump
from tests.helpers import good_data
from tests.test_review import complete_reviews, without_role

ROOT = Path(__file__).resolve().parents[2]
WORKFLOWS = ROOT / ".github" / "workflows"


def runner(code: int, output: str):
    return lambda command, cwd: (code, output)


class CiTest(unittest.TestCase):
    def test_ci_check(self) -> None:
        cases = [
            ("記録どおりで説明文も同じ", "feature/12", "same", runner(0, "hi\n"), 0, ""),
            ("説明文の行末と前後の空白は見ない", "feature/12", "same-with-spaces", runner(0, "hi\n"), 0, ""),
            ("説明文が report と違う", "feature/12", "different", runner(0, "hi\n"), 1, "説明文"),
            ("確定のコマンドの結果が変わった", "feature/12", "same", runner(1, "hi\n"), 1, "終了コード"),
            # flow:#4/E8
            ("記録のない枝は確かめない", "feature/99", "different", runner(1, ""), 0, "記録がない"),
            ("issue の枝でない", "renovate/x", "different", runner(1, ""), 0, "記録がない"),
            # flow:#4/E8
            ("spike の枝はレビューのそろいも見ない", "spike/12", "spike", runner(1, ""), 0, "spike なので"),
            ("レビューが足りなければ落とす", "feature/12", "missing-review", runner(0, "hi\n"), 1, "壊れる入力のレビューの結論がない"),
        ]
        for name, branch, body_kind, run, want_code, want_text in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                path = records.issue_dir(root, 12)
                path.mkdir(parents=True)
                data = good_data()
                # 説明文の証拠になる r1・r2 を残し、PR に要るほかの観点の結論を足す
                extra = without_role("仕様")
                if body_kind == "missing-review":
                    extra = [r for r in extra if r["role"] != "壊れる入力"]
                data["reviews.yaml"] += [dict(r, id=f"r{i}") for i, r in enumerate(extra, 3)]
                if body_kind == "spike":
                    data["interpretation.yaml"]["kind"] = "spike"
                    data["reviews.yaml"] = []
                for file, value in data.items():
                    dump(path / file, value)
                expected = report.build(records.load(root, 12))
                body = {
                    "same": expected,
                    "same-with-spaces": "\n\n" + expected.replace("\n", "  \r\n") + "\n\n",
                    "different": expected + "\n手で足した行\n",
                    "spike": expected,
                    "missing-review": expected,
                }[body_kind]
                body_file = root / "body.md"
                body_file.write_text(body, encoding="utf-8")
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    code = cli.ci_check(root, branch, body_file, runner=run)
                self.assertEqual(code, want_code, out.getvalue())
                self.assertIn(want_text, out.getvalue())

                if body_kind == "spike":
                    self.assertNotIn("レビューの結論", out.getvalue())


class WorkflowTest(unittest.TestCase):
    def test_no_ai_review_on_github(self) -> None:
        """PR の AI の確認は手元のレビュー役で行い、GitHub の上では AI に見させない（4章）。"""
        words = ["claude-code-action", "ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN"]
        files = sorted(WORKFLOWS.glob("*.y*ml"))
        self.assertNotEqual(files, [])
        zizmor = yaml.safe_load((ROOT / ".gha" / "zizmor.yml").read_text(encoding="utf-8"))
        ci = yaml.safe_load((WORKFLOWS / "ci.yml").read_text(encoding="utf-8"))
        cases = [
            # flow:#4/E9
            ("ci.yml のジョブは lint・lint-flow・report のまま", lambda: self.assertEqual(sorted(ci["jobs"]), ["lint", "lint-flow", "report"])),
            # 外部アクションは許可表にあるものだけ使える（gha check の zizmor が確かめる）。表に AI のアクションを足していない
            (
                "外部アクションの許可表は今の4つのまま",
                lambda: self.assertEqual(
                    zizmor["rules"]["forbidden-uses"]["config"]["allow"],
                    ["actions/*", "github/*", "astral-sh/setup-uv", "cachix/install-nix-action"],
                ),
            ),
        ]
        for path in files:
            text = path.read_text(encoding="utf-8")
            cases.append((f"{path.name} に AI のレビューのアクションの名前がない", lambda t=text: self.assertEqual([w for w in words if w in t], [])))
            cases.append((f"{path.name} は秘密の値（secrets）を読まない", lambda t=text: self.assertNotIn("secrets.", t)))
        for name, check in cases:
            with self.subTest(name):
                check()


class ReportGateTest(unittest.TestCase):
    def test_report_refuses_with_findings(self) -> None:
        cases = [
            ("記録がそろえば作る", lambda d: None, 0, "close #12"),
            ("証拠のない確定があれば作らない", lambda d: d["claims.yaml"][1]["evidence"].update(question_id="q9"), 1, "説明文を作らなかった"),
            ("決定が決まりに反していれば作らない", lambda d: d["decisions.yaml"][0].update(reversible=False), 1, "人に聞く"),
        ]
        for name, change, want_code, want_text in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                path = records.issue_dir(root, 12)
                path.mkdir(parents=True)
                data = good_data()
                change(data)
                for file, value in data.items():
                    dump(path / file, value)
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    code = cli.main(["report", "12"], root=root)
                self.assertEqual(code, want_code, out.getvalue())
                self.assertIn(want_text, out.getvalue())


if __name__ == "__main__":
    unittest.main()
