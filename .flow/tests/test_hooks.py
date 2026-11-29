from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from flow_kit import hooks
from flow_kit.records import dump
from tests.helpers import question

TEXT = "SQLite を Go から使う部品をどれにするか"


def ask_event(text: str = TEXT) -> dict:
    return {"tool_name": "AskUserQuestion", "tool_input": {"questions": [{"question": text, "options": []}]}}


def answered_event(answer: str) -> dict:
    return {
        "hook_event_name": "PostToolUse",
        "tool_name": "AskUserQuestion",
        "tool_input": {"questions": [{"question": TEXT, "options": []}], "answers": {TEXT: answer}, "annotations": {}},
        "tool_response": {"questions": [{"question": TEXT, "options": []}], "answers": {TEXT: answer}},
    }


class HooksTest(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.TemporaryDirectory()
        self.path = Path(self.tmp.name)

    def tearDown(self) -> None:
        self.tmp.cleanup()

    def write(self, questions: list[dict]) -> None:
        dump(self.path / "questions.yaml", questions)

    def test_pre_ask(self) -> None:
        cases = [
            ("記録がそろっていれば通す", [question()], ask_event(), None),
            ("記録がなければ止める", [], ask_event(), "記録が questions.yaml にない"),
            ("答え済みの記録では通さない", [question(answer="純 Go の部品")], ask_event(), "記録が questions.yaml にない"),
            ("聞く理由が一覧になければ止める", [question(reason="念のため")], ask_event(), "reason"),
            ("問いの文が違えば止める", [question()], ask_event("別の問い"), "別の問い"),
        ]
        for name, qs, event, want in cases:
            with self.subTest(name):
                self.write(qs)
                result = hooks.pre_ask(event, self.path)
                if want is None:
                    self.assertIsNone(result)
                else:
                    out = result["hookSpecificOutput"]
                    self.assertEqual(out["permissionDecision"], "deny")
                    self.assertIn(want, out["permissionDecisionReason"])

    def test_extract_answers(self) -> None:
        # 2026-11-29 に対話の画面で取った PostToolUse の入力と同じ形
        cases = [
            ("推奨の印を外す", answered_event("純 Go の部品 (Recommended)"), {TEXT: "純 Go の部品"}),
            ("推奨でない答え", answered_event("C を使う部品"), {TEXT: "C を使う部品"}),
            ("自由に書いた答え", answered_event("どちらも使わない"), {TEXT: "どちらも使わない"}),
            ("答えがない", {"tool_input": {"questions": []}}, {}),
        ]
        for name, event, want in cases:
            with self.subTest(name):
                self.assertEqual(hooks.extract_answers(event), want)

    def test_post_ask(self) -> None:
        cases = [
            ("推奨を選んだ", "純 Go の部品 (Recommended)", "純 Go の部品", True),
            ("推奨でないものを選んだ", "C を使う部品", "C を使う部品", False),
            ("推奨で始まる別の答え", "純 Go の部品と C の部品の両方", "純 Go の部品と C の部品の両方", False),
        ]
        for name, given, answer, chosen in cases:
            with self.subTest(name):
                self.write([question()])
                written = hooks.post_ask(answered_event(given), self.path)
                self.assertEqual(written, ["q1"])
                q = hooks.load_questions(self.path)[0]
                self.assertEqual(q["answer"], answer)
                self.assertIs(q["recommended_chosen"], chosen)

    def test_stop(self) -> None:
        cases = [
            ("質問で終わらなければ通す", [], {"last_assistant_message": "終わりました。"}, False),
            ("記録のない質問で終われば止める", [], {"last_assistant_message": "どちらにしますか？"}, True),
            ("英語の質問も止める", [], {"last_assistant_message": "Which one?"}, True),
            ("2回目は止めない", [], {"last_assistant_message": "どちらにしますか？", "stop_hook_active": True}, False),
            ("記録のある質問は通す", [question()], {"last_assistant_message": f"{TEXT}？"}, False),
            ("答え済みの記録では通さない", [question(answer="x")], {"last_assistant_message": f"{TEXT}？"}, True),
        ]
        for name, qs, event, blocked in cases:
            with self.subTest(name):
                self.write(qs)
                result = hooks.stop(event, self.path)
                if blocked:
                    self.assertEqual(result["decision"], "block")
                else:
                    self.assertIsNone(result)


if __name__ == "__main__":
    unittest.main()
