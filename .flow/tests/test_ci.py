from __future__ import annotations

import contextlib
import io
import tempfile
import unittest
from pathlib import Path

from flow_kit import cli, records, report
from flow_kit.records import dump
from tests.helpers import good_data


def runner(code: int, output: str):
    return lambda command, cwd: (code, output)


class CiTest(unittest.TestCase):
    def test_ci_check(self) -> None:
        cases = [
            ("記録どおりで説明文も同じ", "feature/12", "same", runner(0, "hi\n"), 0, ""),
            ("説明文の行末と前後の空白は見ない", "feature/12", "same-with-spaces", runner(0, "hi\n"), 0, ""),
            ("説明文が report と違う", "feature/12", "different", runner(0, "hi\n"), 1, "説明文"),
            ("確定のコマンドの結果が変わった", "feature/12", "same", runner(1, "hi\n"), 1, "終了コード"),
            ("記録のない枝は確かめない", "feature/99", "different", runner(1, ""), 0, "記録がない"),
            ("issue の枝でない", "renovate/x", "different", runner(1, ""), 0, "記録がない"),
        ]
        for name, branch, body_kind, run, want_code, want_text in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                path = records.issue_dir(root, 12)
                path.mkdir(parents=True)
                for file, value in good_data().items():
                    dump(path / file, value)
                expected = report.build(records.load(root, 12))
                body = {
                    "same": expected,
                    "same-with-spaces": "\n\n" + expected.replace("\n", "  \r\n") + "\n\n",
                    "different": expected + "\n手で足した行\n",
                }[body_kind]
                body_file = root / "body.md"
                body_file.write_text(body, encoding="utf-8")
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    code = cli.ci_check(root, branch, body_file, runner=run)
                self.assertEqual(code, want_code, out.getvalue())
                self.assertIn(want_text, out.getvalue())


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
