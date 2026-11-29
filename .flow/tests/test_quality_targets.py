"""品質の目標の確かめ方と値を決める時期が、要件定義と基本設計に書かれているか。#6 の具体例の表。"""

from __future__ import annotations

import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
REQ = ROOT / "docs" / "requirement" / "requirement-document.md"
BASIC = ROOT / "docs" / "basic-design" / "basic-design-document.md"

HOW = "確かめ方"
WHEN = "値を決める時期"

# 要件定義の節と、同じ中身を持つ基本設計の節
SECTIONS = [
    ("#### 性能（未決）", "### 7.1 性能"),
    ("#### 可用性（入力に記載）", "### 7.2 可用性"),
    ("#### 運用（未決）", "### 7.5 運用"),
    ("#### アクセシビリティ（入力に記載）", "### 7.6 アクセシビリティ"),
]

# 目標の値に見える「数と単位」の組（1秒・500ミリ秒・九十日・99%・500ms・90 days など）。「3回」は測る回数なので含めない。
# 漢数字は「十分に」のような言葉と区別できないので、「分」と組むときは算用数字だけを数える
TARGET_VALUE = re.compile(
    r"[0-9０-９]+(?:[.．][0-9０-９]+)?\s*(?:ミリ秒|秒|分|時間|日|週|か月|ヶ月|カ月|年|%|％"
    r"|(?:MiB|MB|GB|ms|sec|secs|seconds?|min|mins|minutes?|hours?|days?|weeks?|months?)(?![A-Za-z]))"
    r"|[〇一二三四五六七八九十百千]+(?:ミリ秒|秒|時間|日|週|か月|ヶ月|カ月|年)"
)


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8").replace("\r\n", "\n")


def section(text: str, heading: str) -> str:
    """見出しの行から、同じかより上の段の次の見出しの前までを返す。見出しがなければ空を返す。"""
    lines = text.split("\n")
    level = len(heading) - len(heading.lstrip("#"))
    for i, line in enumerate(lines):
        if line.rstrip() == heading:
            out = [line]
            for rest in lines[i + 1 :]:
                m = re.match(r"(#+) ", rest)
                if m and len(m.group(1)) <= level:
                    break
                out.append(rest)
            return "\n".join(out)
    return ""


def line_after(text: str, label: str) -> str:
    """「- 確かめ方: …」（要件定義）か「確かめ方：…」（基本設計）の後ろの文を返す。なければ空を返す。"""
    m = re.search(rf"^(?:- )?{re.escape(label)}(?:: |：)(.+)$", text, re.M)
    return m.group(1).strip() if m else ""


class HelperTest(unittest.TestCase):
    def test_section(self) -> None:
        text = "## 上\n#### 甲\nあ\n##### 下の段\nい\n#### 乙\nう\n### 上の段\nえ"
        cases = [
            ("同じ段の次の見出しで止まる", "#### 甲", "#### 甲\nあ\n##### 下の段\nい"),
            ("上の段の見出しで止まる", "#### 乙", "#### 乙\nう"),
            ("最後の節は終わりまで", "### 上の段", "### 上の段\nえ"),
            ("見出しがなければ空", "#### 丙", ""),
            ("見出しの途中の一致は数えない", "#### 甲乙", ""),
        ]
        for name, heading, want in cases:
            with self.subTest(name):
                self.assertEqual(section(text, heading), want)

    def test_line_after(self) -> None:
        cases = [
            ("要件定義の書き方", "- 確かめ方: 測る。\n", "測る。"),
            ("基本設計の書き方", "確かめ方：測る。\n", "測る。"),
            ("ラベルがなければ空", "根拠：あ\n", ""),
            ("行の途中のラベルは数えない", "- 根拠: 確かめ方: 測る。\n", ""),
        ]
        for name, text, want in cases:
            with self.subTest(name):
                self.assertEqual(line_after(text, HOW), want)

    def test_target_value(self) -> None:
        cases = [
            ("秒", "1秒以内", True),
            ("日", "90日残す", True),
            ("割合", "99%", True),
            ("全角の数字", "９０日", True),
            ("全角の小数", "１．５秒", True),
            ("漢数字", "三か月", True),
            ("漢数字の日", "九十日", True),
            ("英語の単位", "500ms", True),
            ("英語の単位と空白", "90 days", True),
            ("英語の単語の頭は数えない", "3 steps", False),
            ("十分にの分は数えない", "十分に確かめる", False),
            ("測る回数", "3回測る", False),
            ("段階の番号", "段階4のあと", False),
        ]
        for name, text, want in cases:
            with self.subTest(name):
                self.assertEqual(bool(TARGET_VALUE.search(text)), want)


class QualityTargetsTest(unittest.TestCase):
    def test_sections(self) -> None:
        req = read(REQ)
        basic = read(BASIC)
        perf = section(req, "#### 性能（未決）")
        avail = section(req, "#### 可用性（入力に記載）")
        ops = section(req, "#### 運用（未決）")
        a11y = section(req, "#### アクセシビリティ（入力に記載）")

        def has(text: str, *words: str) -> None:
            self.assertTrue(text, "文がない")
            for w in words:
                self.assertIn(w, text)

        def no_target_values() -> None:
            for heading, _ in SECTIONS:
                sec = section(req, heading)
                self.assertIn("未決", line_after(sec, WHEN), heading)
                for label in (HOW, WHEN):
                    self.assertIsNone(TARGET_VALUE.search(line_after(sec, label)), f"{heading} の{label}")

        def same_in_basic() -> None:
            for req_heading, basic_heading in SECTIONS:
                for label in (HOW, WHEN):
                    want = line_after(section(req, req_heading), label)
                    self.assertTrue(want, f"{req_heading} の{label}")
                    self.assertEqual(line_after(section(basic, basic_heading), label), want, f"{basic_heading} の{label}")
            has(section(basic, "### 8.1 品質の目標と確認方法"), "7.1・7.2・7.5・7.6")

        cases = [
            # flow:#6/E1
            (
                "E1 マップの表示速度の確かめ方と、段階4のあとで決めること",
                lambda: (has(line_after(perf, HOW), "マップの表示速度", "開いてから描き終わるまで", "3回"), has(line_after(perf, WHEN), "段階4")),
            ),
            # flow:#6/E2
            (
                "E2 1本を作る時間の確かめ方と、段階3のあとで決めること",
                lambda: (has(line_after(perf, HOW), "作成中になってから完了するまで", "作成キューの記録"), has(line_after(perf, WHEN), "段階3")),
            ),
            # flow:#6/E3
            (
                "E3 稼働時間は PC は今のままで、取り次ぎ役を段階6のあとで決めること",
                lambda: (has(line_after(avail, HOW), "起動して", "取り次ぎ役", "Cloudflareの管理画面"), has(line_after(avail, WHEN), "段階6")),
            ),
            # flow:#6/E4
            (
                "E4 ファイルの退避の確かめ方と、段階4のあとで決めること",
                lambda: (has(line_after(ops, HOW), "作業フォルダを別の場所へ写して戻し"), has(line_after(ops, WHEN), "ファイルの退避は段階4")),
            ),
            # flow:#6/E5
            (
                "E5 ログの保管の対象と確かめ方と、段階3のあとで決めること",
                lambda: (
                    has(line_after(ops, HOW), "依頼ごとのログ", "完了・失敗・取り消し済み", "残す期間を過ぎたもの"),
                    has(line_after(ops, WHEN), "ログの保管は段階3"),
                ),
            ),
            # flow:#6/E6
            (
                "E6 キーボード操作の確かめ方と、各画面のあとで決めること",
                lambda: (has(line_after(a11y, HOW), "フォーカスとキーボード操作", "マウスを使わずに"), has(line_after(a11y, WHEN), "各画面")),
            ),
            # flow:#6/E7
            ("E7 目標の値は未決で、数字の目標を書かない", no_target_values),
            # flow:#6/E8
            ("E8 基本設計の 7.1・7.2・7.5・7.6 が要件定義と同じ文で、8.1 が7章を指す", same_in_basic),
            # flow:#6/E9
            ("E9 文字の大きさの目標は未決のまま", lambda: has(line_after(a11y, WHEN), "文字の大きさの目標は", "未決のまま")),
        ]
        for name, check in cases:
            with self.subTest(name):
                check()


if __name__ == "__main__":
    unittest.main()
