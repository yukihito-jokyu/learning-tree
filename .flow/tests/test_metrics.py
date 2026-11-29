from __future__ import annotations

import unittest

from flow_kit import metrics
from tests.helpers import question, records


def asked(topic: str, chosen: bool) -> dict:
    return question(id=f"q-{topic}-{chosen}", topic=topic, answer="x", recommended_chosen=chosen)


def decided(topic: str, overturned: bool) -> dict:
    return {"id": f"k-{topic}", "summary": "s", "topic": topic, "step": "影響の表", "basis": "b",
            "reversible": True, "intent": True, "decided_by": "AI", "overturned": overturned}


def recs(issue: int, questions=(), decisions=(), findings=()):
    return records({"questions.yaml": list(questions), "decisions.yaml": list(decisions), "findings.yaml": list(findings)}, issue=issue)


class MetricsTest(unittest.TestCase):
    def test_candidates(self) -> None:
        cases = [
            ("推奨どおりが3件で AI 側へ", [recs(1, [asked("文言", True)]), recs(2, [asked("文言", True)]), recs(3, [asked("文言", True)])], ["文言"], []),
            ("2件では移さない", [recs(1, [asked("文言", True)]), recs(2, [asked("文言", True)])], [], []),
            ("1件でも推奨と違えば移さない", [recs(i, [asked("文言", i != 2)]) for i in range(1, 5)], [], []),
            ("覆されたのが2件で聞く側へ", [recs(1, decisions=[decided("名前", True)]), recs(2, decisions=[decided("名前", True)])], [], ["名前"]),
            ("覆されたのが1件では移さない", [recs(1, decisions=[decided("名前", True)]), recs(2, decisions=[decided("名前", False)])], [], []),
        ]
        for name, all_records, over, under in cases:
            with self.subTest(name):
                m = metrics.collect(all_records)
                self.assertEqual(m.over_ask(), over)
                self.assertEqual(m.under_ask(), under)

    def test_errors_and_uncaught(self) -> None:
        findings = [
            {"id": "f1", "kind": "あとで見つかった誤り", "summary": "上限", "topic": "t", "level": "確定", "catch": "テストを足した"},
            {"id": "f2", "kind": "あとで見つかった誤り", "summary": "文言", "topic": "t", "level": "AI単独"},
            {"id": "f3", "kind": "人が見つけた", "summary": "空", "topic": "t"},
            {"id": "f4", "kind": "伝え方のずれ", "summary": "前提を書かなかった", "topic": "t"},
        ]
        m = metrics.collect([recs(5, findings=findings)])
        self.assertEqual(m.broken_levels(), ["確定"])
        self.assertEqual(m.uncaught, ["#5 f2：文言", "#5 f3：空"])
        self.assertIsNone(m.error_rate("確定"))  # 主張の記録がない段階は割合を出さない
        m.claims_by_level["AI単独"] = 4
        self.assertEqual(m.error_rate("AI単独"), 0.25)
        text = metrics.render(m)
        self.assertIn("| AI単独 | 4 | 1 | 25% |", text)
        self.assertIn("仕組みの不備として直す", text)
        self.assertIn("#5 f3：空", text)
        self.assertEqual(m.miscommunications, ["#5 f4：前提を書かなかった"])
        self.assertNotIn("#5 f4", "\n".join(m.uncaught))


if __name__ == "__main__":
    unittest.main()
