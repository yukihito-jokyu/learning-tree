"""issue の型（.github/ISSUE_TEMPLATE/）が開発フローの入口の形になっているか。#3 の具体例の表。"""

from __future__ import annotations

import re
import tempfile
import unittest
from pathlib import Path
from typing import Any

import yaml

ROOT = Path(__file__).resolve().parent.parent.parent
TEMPLATES = ROOT / ".github" / "ISSUE_TEMPLATE"

# 今ある issue の見出し。機能は #20、spike は #7 の本文から写した
FEATURE_HEADINGS = ["やりたいこと", "元の設計書", "範囲の外", "先に要る issue"]
SPIKE_HEADINGS = ["何を確かめるか", "わかったら何を決めるか", "元の設計書", "範囲の外", "先に要る issue"]


def read_template(name: str) -> tuple[dict[str, Any], list[str], str]:
    """型を front matter・「## 」の見出し・本文に分けて読む。"""
    text = (TEMPLATES / name).read_text(encoding="utf-8").replace("\r\n", "\n")
    m = re.fullmatch(r"---\n(.*?)\n---\n?(.*)", text, re.S)
    if not m:
        raise AssertionError(f"{name} に front matter がない")
    front = yaml.safe_load(m.group(1))
    body = m.group(2)
    headings = [line[3:] for line in body.splitlines() if line.startswith("## ")]
    return front, headings, body


def labels(front: dict[str, Any]) -> list[str]:
    value = front.get("labels")
    if isinstance(value, str):
        return [x.strip() for x in value.split(",") if x.strip()]
    return list(value or [])


def blank_issues_allowed(folder: Path) -> bool:
    """空の issue を開けるか。config.yml（config.yaml）がないか、あっても blank_issues_enabled が false でなければ開ける。"""
    for path in sorted(folder.glob("config.y*ml")):
        config = yaml.safe_load(path.read_text(encoding="utf-8")) or {}
        if config.get("blank_issues_enabled") is False:
            return False
    return True


class BlankIssuesAllowedTest(unittest.TestCase):
    def test_blank_issues_allowed(self) -> None:
        cases = [
            ("config.yml がない", {}, True),
            ("blank_issues_enabled が true", {"config.yml": "blank_issues_enabled: true\n"}, True),
            ("連絡先だけの config.yml", {"config.yml": "contact_links: []\n"}, True),
            ("空の config.yml", {"config.yml": ""}, True),
            ("blank_issues_enabled が false", {"config.yml": "blank_issues_enabled: false\n"}, False),
            ("config.yaml で false", {"config.yaml": "blank_issues_enabled: false\n"}, False),
        ]
        for name, files, want in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                folder = Path(tmp)
                for file_name, text in files.items():
                    (folder / file_name).write_text(text, encoding="utf-8")
                self.assertEqual(blank_issues_allowed(folder), want)


class IssueTemplateTest(unittest.TestCase):
    def test_templates(self) -> None:
        feature_front, feature_headings, feature_body = read_template("feature.md")
        spike_front, spike_headings, spike_body = read_template("spike.md")
        cases = [
            # flow:#3/E1
            ("E1 機能の型の本文は4つの見出しをこの順で持つ", lambda: self.assertEqual(feature_headings, FEATURE_HEADINGS)),
            # flow:#3/E2
            ("E2 機能の型を選ぶと feature のラベルが付く", lambda: self.assertEqual(labels(feature_front), ["feature"])),
            # flow:#3/E3
            ("E3 spike の型の本文は5つの見出しをこの順で持つ", lambda: self.assertEqual(spike_headings, SPIKE_HEADINGS)),
            # flow:#3/E4
            ("E4 spike の型を選ぶと spike のラベルだけが付く", lambda: self.assertEqual(labels(spike_front), ["spike"])),
            # flow:#3/E5
            (
                "E5 どちらの本文にも受け入れ条件と具体例の表がない",
                lambda: self.assertEqual(
                    [w for b in (feature_body, spike_body) for w in ("受け入れ条件", "具体例の表") if w in b], []
                ),
            ),
            # flow:#3/E6
            (
                "E6 選べる型は機能と spike のちょうど2つ",
                # .DS_Store などの隠しファイルは GitHub の型にならないので数えない
                lambda: self.assertEqual(
                    sorted(p.name for p in TEMPLATES.iterdir() if not p.name.startswith(".")), ["feature.md", "spike.md"]
                ),
            ),
            # flow:#3/E7
            ("E7 型を選ばずに空の issue も開ける", lambda: self.assertTrue(blank_issues_allowed(TEMPLATES))),
            # flow:#3/E8
            (
                "E8 見出しの文字が #20・#7 の見出しと一字一句同じ",
                lambda: self.assertEqual(
                    (feature_headings, spike_headings),
                    (
                        ["やりたいこと", "元の設計書", "範囲の外", "先に要る issue"],
                        ["何を確かめるか", "わかったら何を決めるか", "元の設計書", "範囲の外", "先に要る issue"],
                    ),
                ),
            ),
        ]
        for name, check in cases:
            with self.subTest(name):
                check()

    def test_front_matter(self) -> None:
        """GitHub の Markdown の型が要る name と about がある。"""
        for name in ("feature.md", "spike.md"):
            with self.subTest(name):
                front, _, _ = read_template(name)
                self.assertTrue(front.get("name"))
                self.assertTrue(front.get("about"))


if __name__ == "__main__":
    unittest.main()
