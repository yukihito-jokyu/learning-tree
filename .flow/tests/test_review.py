from __future__ import annotations

import subprocess
import tempfile
import unittest
from pathlib import Path

import yaml

from flow_kit import records as rec
from flow_kit import review
from flow_kit.records import dump
from flow_kit.rules import REVIEW_AGENTS
from tests.helpers import good_data, records


class PackTest(unittest.TestCase):
    def test_pack(self) -> None:
        cases = [
            ("仕様は解釈・計画・差分を渡す", "仕様", ["解釈", "計画", "差分", "DIFF", "問題なし・問題あり・判断できない"], ["表している", "reviews"]),
            ("判定は前例を渡し、差分は渡さない", "判定", ["前例", "当てはまる・当てはまらない・聞く・決めてよい"], ["DIFF", "計画"]),
        ]
        for name, role, wants, not_wants in cases:
            with self.subTest(name):
                with tempfile.TemporaryDirectory() as tmp:
                    text = review.pack(records(), Path(tmp), role, "E2 のテスト", diff_text="DIFF")
                for want in wants:
                    self.assertIn(want, text)
                for not_want in not_wants:
                    self.assertNotIn(not_want, text)

    def test_pack_rejects_unknown_role(self) -> None:
        for role in ("不具合", "雰囲気"):
            with self.subTest(role), self.assertRaises(ValueError):
                review.pack(records(), Path("/tmp"), role, "x", diff_text="")


class AddTest(unittest.TestCase):
    def test_add(self) -> None:
        cases = [
            ("1件目は r1", [], "role: 仕様\nabout: E2\nconclusion: 問題なし\n", "r1", []),
            ("続きの番号", [{"id": "r1", "role": "仕様", "about": "E2", "conclusion": "問題なし"}], "role: 仕様\nabout: E2\nconclusion: 問題なし\n", "r2", []),
            ("渡した id は使わない", [], "id: r9\nrole: 仕様\nabout: E2\nconclusion: 問題なし\n", "r1", []),
            ("結論が決まった言葉でない", [], "role: 仕様\nabout: E2\nconclusion: よさそう\n", None, ["conclusion"]),
            ("辞書でない", [], "- a\n", None, ["辞書"]),
            ("YAML でない", [], "role: [\n", None, ["YAML"]),
        ]
        for name, current, text, want_id, wants in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                path = Path(tmp)
                dump(path / "reviews.yaml", current)
                rid, problems = review.add(path, text)
                self.assertEqual(rid, want_id)
                for want in wants:
                    self.assertTrue(any(want in p for p in problems), problems)
                saved = yaml.safe_load((path / "reviews.yaml").read_text(encoding="utf-8"))
                self.assertEqual(len(saved), len(current) + (1 if want_id else 0))


def complete_reviews() -> list[dict[str, str]]:
    """PR に要る観点がそろい、最後の結論がどれも問題なしのレビュー。"""
    roles = ["仕様", "仕様", "ルール", "不具合", "壊れる入力", "実装の設計書", "段階"]
    return [{"id": f"r{i}", "role": role, "about": "差分全体", "conclusion": "問題なし"} for i, role in enumerate(roles, 1)]


def without_role(role: str, keep: int = 0) -> list[dict[str, str]]:
    """complete_reviews から、その観点の結論を keep 個だけ残したもの。"""
    kept, out = 0, []
    for r in complete_reviews():
        if r["role"] == role:
            if kept >= keep:
                continue
            kept += 1
        out.append(r)
    return out


def review_item(rid: str, role: str, about: str, conclusion: str) -> dict[str, str]:
    item = {"id": rid, "role": role, "about": about, "conclusion": conclusion}
    if conclusion == "問題あり":
        item["findings"] = ["a.py:1 直す"]
    return item


class PrReviewGapsTest(unittest.TestCase):
    def test_pr_review_gaps(self) -> None:
        cases = [
            # flow:#4/E1
            ("E1 そろって最後がどれも問題なしなら指摘しない", complete_reviews(), []),
            # flow:#4/E2
            ("E2 仕様の結論が1つだけなら指摘する", without_role("仕様", keep=1), ["仕様のレビューの結論が1つしかない（2つ要る）"]),
            # flow:#4/E3
            ("E3 壊れる入力の結論がなければ観点の名前を出す", without_role("壊れる入力"), ["壊れる入力のレビューの結論がない"]),
            # flow:#4/E4
            (
                "E4 問題ありのあとに問題なしなら最後の結論で見る",
                complete_reviews() + [review_item("r8", "ルール", "E2 のテスト", "問題あり"), review_item("r9", "ルール", "E2 のテスト", "問題なし")],
                [],
            ),
            # flow:#4/E4
            (
                "E4 仕様は最後の2つで見て、2人とも呼び直して問題なしなら通る",
                complete_reviews() + [review_item("r8", "仕様", "E2 のテスト", "問題あり"), review_item("r9", "仕様", "E2 のテスト", "問題なし"),
                                      review_item("r10", "仕様", "E2 のテスト", "問題なし")],
                [],
            ),
            # flow:#4/E4
            (
                "E4 仕様の問題ありのあとに問題なしが1つだけなら落とす",
                complete_reviews() + [review_item("r8", "仕様", "E2 のテスト", "問題あり"), review_item("r9", "仕様", "E2 のテスト", "問題なし")],
                ["仕様（E2 のテスト）の最後の結論が「問題あり」のまま"],
            ),
            # flow:#4/E5
            (
                "E5 最後の結論が問題ありのままなら観点と対象を出す",
                complete_reviews() + [review_item("r8", "壊れる入力", "E2 のテスト", "問題なし"), review_item("r9", "壊れる入力", "E2 のテスト", "問題あり")],
                ["壊れる入力（E2 のテスト）の最後の結論が「問題あり」のまま"],
            ),
            # flow:#4/E6
            ("E6 最後の結論が判断できないなら止めない", complete_reviews() + [review_item("r8", "段階", "主張", "判断できない")], []),
            # flow:#4/E7
            ("E7 判定役の結論は求めない", [r for r in complete_reviews() if r["role"] != "判定"], []),
            ("結論が1つもなければ観点ごとに指摘する", [], ["仕様のレビューの結論がない（2つ要る）", "ルールのレビューの結論がない", "不具合のレビューの結論がない",
                                                       "壊れる入力のレビューの結論がない", "実装の設計書のレビューの結論がない", "段階のレビューの結論がない"]),
            ("問題ありの結論も数に入れる", without_role("ルール") + [review_item("r8", "ルール", "差分全体", "問題あり")],
             ["ルール（差分全体）の最後の結論が「問題あり」のまま"]),
            (
                "仕様の2人の片方が問題ありなら、並びの順によらず落とす（問題ありが先）",
                without_role("仕様") + [review_item("r8", "仕様", "差分全体", "問題あり"), review_item("r9", "仕様", "差分全体", "問題なし")],
                ["仕様（差分全体）の最後の結論が「問題あり」のまま"],
            ),
            (
                "仕様の2人の片方が問題ありなら、並びの順によらず落とす（問題ありが後）",
                without_role("仕様") + [review_item("r8", "仕様", "差分全体", "問題なし"), review_item("r9", "仕様", "差分全体", "問題あり")],
                ["仕様（差分全体）の最後の結論が「問題あり」のまま"],
            ),
            (
                # 結論に誰が出したかがないので、最後の2つだけで見る。誰が呼び直したかは確かめられない
                "仕様の最後の2つが問題なしなら通る",
                without_role("仕様") + [review_item("r8", "仕様", "差分全体", "問題あり"), review_item("r9", "仕様", "差分全体", "問題なし"),
                                       review_item("r10", "仕様", "差分全体", "問題なし")],
                [],
            ),
            (
                "仕様の問題ありを直して2人とも呼び直せば通る",
                without_role("仕様") + [review_item("r8", "仕様", "差分全体", "問題あり"), review_item("r9", "仕様", "差分全体", "問題なし"),
                                       review_item("r10", "仕様", "差分全体", "問題なし"), review_item("r11", "仕様", "差分全体", "問題なし")],
                [],
            ),
            ("判定役の問題ありの結論は見ない", complete_reviews() + [{"id": "r8", "role": "判定", "about": "q1", "conclusion": "聞く"}], []),
        ]
        for name, items, want in cases:
            with self.subTest(name):
                data = good_data()
                data["reviews.yaml"] = items
                self.assertEqual(review.pr_review_gaps(records(data)), want)


def git(root: Path, *args: str) -> None:
    subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)


class ConcurrentAddTest(unittest.TestCase):
    def test_parallel_adds_keep_all(self) -> None:
        from concurrent.futures import ProcessPoolExecutor

        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)
            dump(path / "reviews.yaml", [])
            text = "role: 仕様\nabout: E2\nconclusion: 問題なし\n"
            with ProcessPoolExecutor(max_workers=8) as pool:
                ids = list(pool.map(add_one, [str(path)] * 16, [text] * 16))
            saved = yaml.safe_load((path / "reviews.yaml").read_text(encoding="utf-8"))
            self.assertEqual(len(saved), 16)
            self.assertEqual(sorted(ids), sorted(r["id"] for r in saved))


def add_one(path: str, text: str) -> str | None:
    return review.add(Path(path), text)[0]


class ChangedLinesTest(unittest.TestCase):
    def test_changed_lines(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            git(root, "init", "-q", "-b", "develop")
            git(root, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init")
            git(root, "checkout", "-q", "-b", "feature/12")
            (root / "a.go").write_text("1\n2\n3\n", encoding="utf-8")
            (root / "pnpm-lock.yaml").write_text("x\n" * 50, encoding="utf-8")
            (root / ".flow" / "issues" / "12").mkdir(parents=True)
            (root / ".flow" / "issues" / "12" / "claims.yaml").write_text("[]\n" * 9, encoding="utf-8")
            (root / "flow.py.lock").write_text("y\n" * 7, encoding="utf-8")
            git(root, "add", ".")
            # 生成物（pnpm-lock.yaml・*.lock）と記録のフォルダは数えず、a.go の3行だけを数える
            self.assertEqual(review.changed_lines(root), 3)

    def test_current_branch(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            git(root, "init", "-q", "-b", "feature/7")
            self.assertEqual(rec.current_branch(root), "feature/7")  # まだコミットがない
            git(root, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init")
            git(root, "checkout", "-q", "--detach")
            self.assertEqual(rec.current_branch(root), "")

    def test_without_develop(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            git(root, "init", "-q", "-b", "main")
            self.assertIsNone(review.changed_lines(root))


class AgentsTest(unittest.TestCase):
    def test_agent_problems(self) -> None:
        def write_all(root: Path, change=None) -> None:
            for role, name in REVIEW_AGENTS.items():
                text = f"---\nname: {name}\ndescription: x\n---\n\n`flow.py pack {role} \"<対象>\" <issue番号>`\n"
                if change:
                    text = change(role, text)
                (root / ".claude" / "agents").mkdir(parents=True, exist_ok=True)
                if text is not None:
                    (root / ".claude" / "agents" / f"{name}.md").write_text(text, encoding="utf-8")

        cases = [
            ("すべてそろう", None, []),
            ("定義がない", lambda role, t: None if role == "判定" else t, ["判定のエージェント定義がない"]),
            ("名前が違う", lambda role, t: t.replace("name: flow-breaker", "name: breaker"), ["name が flow-breaker でない"]),
            ("材料の出し方がない", lambda role, t: t.replace("pack 仕様", "pack"), ["flow pack 仕様"]),
        ]
        for name, change, wants in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                write_all(root, change)
                problems = review.agent_problems(root)
                if not wants:
                    self.assertEqual(problems, [])
                for want in wants:
                    self.assertTrue(any(want in p for p in problems), problems)

    def test_repository_agents(self) -> None:
        root = Path(__file__).resolve().parents[2]
        self.assertEqual(review.agent_problems(root), [])


if __name__ == "__main__":
    unittest.main()
