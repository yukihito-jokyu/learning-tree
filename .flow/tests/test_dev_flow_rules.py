"""読む中身を issue のコメントに載せ、質問を会話で選択式にする決まりが、開発フローの文書と dev-flow スキルにあるか。#97 の具体例の表。

確かめるのは決まりの文が決まった節にあることだけで、AI がその決まりどおりに動くかは確かめない。
"""

from __future__ import annotations

import unittest
from collections.abc import Callable
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
DOC = ROOT / "docs" / "development-flow" / "development-flow-document.md"
SKILL = ROOT / ".agents" / "skills" / "dev-flow" / "SKILL.md"

DOC_SPIKE = "### spike の issue の流れ"
DOC_PLACE = "### 読む中身の置き場と聞き方"
DOC_FLOW = "## 2. 1つの issue の流れ"
SKILL_INTERPRET = "## 1. 解釈を作り、解釈の確認を受ける"
SKILL_SPIKE = "### spike のとき"
SKILL_PLAN = "## 2. 計画を作り、計画の確認を受ける"
SKILL_ASK = "## 4. 人に聞くとき"
SKILL_REVIEW = "## 6. AI のレビュー"
SKILL_REPORT = "## 7. 主張を書き、PR の説明文を作る"


def section(path: Path, heading: str) -> str:
    """見出しの行から、同じ深さか浅い次の見出しの手前までの文を返す。コードの囲みの中の # は見出しと数えない。"""
    lines = path.read_text(encoding="utf-8").replace("\r\n", "\n").split("\n")
    if heading not in lines:
        raise AssertionError(f"{path.name} に見出し「{heading}」がない")
    start = lines.index(heading)
    depth = len(heading) - len(heading.lstrip("#"))
    out = [lines[start]]
    fenced = False
    for line in lines[start + 1 :]:
        if line.startswith("```"):
            fenced = not fenced
        if not fenced and line.startswith("#"):
            level = len(line) - len(line.lstrip("#"))
            if level <= depth and line[level : level + 1] == " ":
                break
        out.append(line)
    return "\n".join(out)


def row(text: str, first_cell: str) -> str:
    """表の中で、最初の欄が first_cell の行の、2つ目からの欄をつないで返す。"""
    for line in text.split("\n"):
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if line.lstrip().startswith("|") and cells and cells[0] == first_cell:
            return "|".join(cells[1:])
    raise AssertionError(f"表に「{first_cell}」の行がない")


class SectionTest(unittest.TestCase):
    def test_section(self) -> None:
        import tempfile

        text = "# 題\n\n## 一\n\nあ\n\n```\n# 囲みの中\n```\n\n### 一の下\n\nい\n\n## 二\n\nう\n"
        cases = [
            ("下の見出しは含め、同じ深さで止まる", "## 一", ["あ", "# 囲みの中", "い"], ["う"]),
            ("深い見出しは浅い見出しで止まる", "### 一の下", ["い"], ["あ", "う"]),
            ("最後の節は終わりまで", "## 二", ["う"], ["あ"]),
        ]
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "doc.md"
            path.write_text(text, encoding="utf-8")
            for name, heading, inside, outside in cases:
                with self.subTest(name):
                    got = section(path, heading)
                    for w in inside:
                        self.assertIn(w, got)
                    for w in outside:
                        self.assertNotIn(w, got)
            with self.subTest("見出しがなければ落ちる"), self.assertRaises(AssertionError):
                section(path, "## 三")

    def test_row(self) -> None:
        table = "| 載せるもの | 載せるとき |\n| --- | --- |\n| 解釈   | 確認の前 |\n| 計画 | あと |\n"
        cases = [
            ("欄の前後の空白を無視する", "解釈", "確認の前"),
            ("2つ目の行", "計画", "あと"),
        ]
        for name, first, want in cases:
            with self.subTest(name):
                self.assertEqual(row(table, first), want)
        with self.subTest("行がなければ落ちる"), self.assertRaises(AssertionError):
            row(table, "PR")


class DevFlowRulesTest(unittest.TestCase):
    def test_rules(self) -> None:
        doc_flow = section(DOC, DOC_FLOW)
        doc_spike = section(DOC, DOC_SPIKE)
        doc_place = section(DOC, DOC_PLACE)
        skill_interpret = section(SKILL, SKILL_INTERPRET)
        skill_spike = section(SKILL, SKILL_SPIKE)
        skill_plan = section(SKILL, SKILL_PLAN)
        skill_ask = section(SKILL, SKILL_ASK)
        skill_review = section(SKILL, SKILL_REVIEW)
        skill_report = section(SKILL, SKILL_REPORT)
        url_rule = "選択肢の説明に、読むコメントの URL を書く"

        def has(text: str, *words: str) -> Callable[[], None]:
            def check() -> None:
                for w in words:
                    self.assertIn(w, text)

            return check

        cases: list[tuple[str, Callable[[], None]]] = [
            # flow:#97/E1
            ("E1 文書：解釈は解釈の確認の前に載せる", has(row(doc_place, "解釈"), "解釈の確認の前")),
            ("E1 文書：選択肢の説明に URL を書く", has(doc_place, "AskUserQuestion", url_rule)),
            (
                "E1 スキル：解釈をコメントに載せる",
                # 下の「spike のとき」にも「issue のコメントに載せる」があるので、手順1の文にしかない語で確かめる
                has(skill_interpret, "`gh issue comment <issue番号> --body-file <ファイル>` で issue のコメントに載せる"),
            ),
            ("E1 スキル：選択肢の説明に URL を書く", has(skill_ask, "選択肢の説明（description）に、読むコメントの URL を書く")),
            # flow:#97/E2
            ("E2 文書：計画は計画の確認の前に載せる", has(row(doc_place, "計画"), "計画の確認の前")),
            ("E2 スキル：計画をコメントに載せる", has(skill_plan, "issue のコメントに載せる")),
            # flow:#97/E3
            (
                "E3 文書：人に決めてもらうことがあるときは結果を載せる",
                has(row(doc_place, "実装とレビューの結果"), "人に決めてもらうことがあるときだけ"),
            ),
            ("E3 文書2章：受け入れの確認の前に聞く", has(doc_flow, "人に決めてもらうことがあるときは、受け入れの確認の前に聞く")),
            ("E3 スキル：結果をコメントに載せて聞く", has(skill_review, "実装とレビューの結果を issue のコメントに載せ")),
            # flow:#97/E4
            (
                "E4 文書：決めてもらうことがなければ載せない",
                has(row(doc_place, "実装とレビューの結果"), "ないときは載せず、PR の説明文の案に進む"),
            ),
            ("E4 スキル：決めてもらうことがなければ載せない", has(skill_review, "結果のコメントは載せず")),
            # flow:#97/E5
            (
                "E5 文書：PR の説明文の案は認めてもらってから PR にする",
                has(row(doc_place, "PR の説明文の案"), "認めてもらうまで push と PR はしない"),
            ),
            ("E5 文書2章：受け入れの確認で説明文の案を見る", has(doc_flow, "PR の説明文の案を issue のコメントで見る")),
            (
                "E5 スキル：説明文の案をコメントに載せて聞く",
                has(skill_report, "PR の説明文の案として issue のコメントに載せ", "認めてもらうまで push と PR はしない"),
            ),
            # flow:#97/E6
            ("E6 文書：調査記録は確認待ちで載せる", has(doc_spike, "確認待ちとして issue のコメントに載せる")),
            ("E6 文書の表：spike の調査記録", has(row(doc_place, "spike の調査記録"), "確認待ち", "確定")),
            ("E6 スキル：調査記録は確認待ちで載せる", has(skill_spike, "確認待ちとして")),
            # flow:#97/E7
            (
                "E7 文書：認めたら閉じて捨てる",
                has(doc_spike, "issue を閉じ、ブランチは捨てる", "確定の調査記録を issue のコメントに残し、issue を閉じ、ブランチを捨てる"),
            ),
            ("E7 スキル：認めたら閉じて捨てる", has(skill_spike, "`gh issue close <issue番号>`", "ブランチは捨てる")),
            # flow:#97/E8
            (
                "E8 文書：認めなければ載せ直し、閉じない",
                has(doc_spike, "b3 -- 直す --> b2", "新しいコメントとして載せ直し", "issue は閉じず、ブランチも捨てない"),
            ),
            (
                "E8 スキル：認めなければ載せ直し、閉じない",
                has(skill_spike, "新しいコメントとして載せ直し、もう一度聞く", "issue は閉じず、ブランチも捨てない"),
            ),
            # flow:#97/E9
            ("E9 文書：ほかの issue の本文に書き足す", has(doc_spike, "「## #<spike の番号> の spike から足すこと」")),
            ("E9 スキル：ほかの issue の本文に書き足す", has(skill_spike, "「## #<spike の番号> の spike から足すこと」")),
            # flow:#97/E10
            ("E10 文書：なければほかの issue は変えない", has(doc_spike, "ほかの issue の本文は変えない")),
            ("E10 スキル：なければほかの issue は変えない", has(skill_spike, "ほかの issue の本文は変えない")),
            # flow:#97/E11
            (
                "E11 文書：直した版は新しいコメントで出す",
                has(doc_place, "前のコメントを書き換えず、直した版を新しいコメントとして載せ、質問には新しいコメントの URL を書く"),
            ),
            (
                "E11 スキル：直した版は新しいコメントで出す（解釈と計画）",
                has(skill_interpret, "前のコメントを書き換えず、新しいコメントとして載せ、質問には新しいコメントの URL を書く"),
            ),
            ("E11 スキル：計画も新しいコメントで出す", has(skill_plan, "前のコメントを書き換えず、新しいコメントとして載せ、質問には新しいコメントの URL を書く")),
            # flow:#97/E12
            (
                "E12 文書：会話の返答にだけ書いて聞かない",
                has(doc_place, "質問の画面には、それより前の返答が見えない", "読む中身を会話の返答にだけ書いて聞かない"),
            ),
            ("E12 スキル：会話の返答にだけ書かない", has(skill_ask, "会話の返答にだけ書かず")),
        ]
        for name, check in cases:
            with self.subTest(name):
                check()


if __name__ == "__main__":
    unittest.main()
