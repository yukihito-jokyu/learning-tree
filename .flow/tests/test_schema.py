from __future__ import annotations

import unittest

from flow_kit import schema
from tests.helpers import good_data, question, records


class SchemaTest(unittest.TestCase):
    def test_check(self) -> None:
        def drop_examples(d):
            del d["interpretation.yaml"]["examples"]

        def bad_level(d):
            d["claims.yaml"][0]["level"] = "たぶん"

        def wrong_evidence(d):
            d["claims.yaml"][1]["evidence"] = {"kind": "judgment", "note": "見た"}

        def sure_without_scope(d):
            del d["claims.yaml"][0]["scope"]

        def bad_sha(d):
            d["claims.yaml"][0]["evidence"]["output_sha256"] = "abc"

        def unknown_example(d):
            d["claims.yaml"][0]["example"] = "E9"

        def one_review(d):
            d["claims.yaml"][2]["evidence"]["review_ids"] = ["r1"]

        def bad_handling(d):
            d["plan.yaml"]["divergences"][0]["handling"] = "放っておく"

        def duplicate_id(d):
            d["reviews.yaml"][1]["id"] = "r1"

        def no_interpretation(d):
            del d["interpretation.yaml"]

        def spike_without_examples(d):
            d["interpretation.yaml"] = {"kind": "spike", "restatement": "試す", "verify": "動くか", "decide_after": "使うか"}
            for c in d["claims.yaml"]:
                c.pop("example", None)
                c.pop("conditions", None)

        def decision_bad_step(d):
            d["decisions.yaml"][0]["step"] = "気分"

        def exit_code_only(d):
            ev = d["claims.yaml"][0]["evidence"]
            ev["compare"] = "exit_code"
            del ev["output_sha256"]

        def unknown_compare(d):
            d["claims.yaml"][0]["evidence"]["compare"] = "雰囲気"

        def example_without_images(d):
            d["claims.yaml"][2].pop("no_images")

        def unknown_condition(d):
            d["claims.yaml"][0]["conditions"] = ["C9"]

        def condition_as_text(d):
            d["interpretation.yaml"]["conditions"] = ["名前は1〜100文字"]

        def plan_without_flow(d):
            del d["plan.yaml"]["flow"]

        def handled_without_answer(d):
            d["plan.yaml"]["divergences"][0]["handling"] = "実装を直す"

        def bad_stage(d):
            d["claims.yaml"][0]["stage"] = "雑談"

        def spike_with_result(d):
            spike_without_examples(d)
            d["interpretation.yaml"]["result"] = "動いた"

        def decision(**changes):
            def change(d):
                d["decisions.yaml"][0].update(changes)
            return change

        def decision_no_topic(d):
            del d["decisions.yaml"][0]["topic"]

        def review_free_conclusion(d):
            d["reviews.yaml"][0]["conclusion"] = "表している"

        def review_problem_without_findings(d):
            d["reviews.yaml"][0]["conclusion"] = "問題あり"

        def review_problem_with_findings(d):
            d["reviews.yaml"][0].update(conclusion="問題あり", findings=["a.go:3 上限を見ていない"])
            d["claims.yaml"][2]["level"] = "AI単独"
            d["claims.yaml"][2]["evidence"] = {"kind": "judgment", "review_id": "r2"}

        def judge_conclusion(d):
            d["reviews.yaml"].append({"id": "r3", "role": "判定", "about": "前例 q1", "conclusion": "当てはまる"})

        def judge_with_review_conclusion(d):
            d["reviews.yaml"].append({"id": "r3", "role": "判定", "about": "前例 q1", "conclusion": "問題なし"})

        def good_findings(d):
            d["findings.yaml"] = [
                {"id": "f1", "kind": "人が見つけた", "summary": "空の名前", "topic": "入力の検査", "catch": "E3 を足す"},
                {"id": "f2", "kind": "あとで見つかった誤り", "summary": "上限", "topic": "入力の検査", "level": "AI一致"},
            ]

        def error_without_level(d):
            d["findings.yaml"] = [{"id": "f1", "kind": "あとで見つかった誤り", "summary": "上限", "topic": "入力の検査"}]

        def unknown_finding_kind(d):
            d["findings.yaml"] = [{"id": "f1", "kind": "気づき", "summary": "上限", "topic": "入力の検査"}]

        def design_docs(*paths):
            def change(d):
                d["interpretation.yaml"]["design_docs"] = list(paths)
            return change

        cases = [
            ("正しい記録", lambda d: None, []),
            ("実装の設計書を指す", design_docs("docs/implementation/pc/project.md"), []),
            ("実装の設計書の置き場所の外", design_docs("docs/detailed/app/features.md"), ["design_docs"]),
            ("実装の設計書の置き場所から .. で出る", design_docs("docs/implementation/../detailed/app.md"), ["design_docs"]),
            ("実装の設計書の指し方が文字列でない", lambda d: d["interpretation.yaml"].update(design_docs="docs/implementation/pc/project.md"), ["design_docs"]),
            ("終了コードだけを比べる確定", exit_code_only, []),
            ("知らない比べ方", unknown_compare, ["compare"]),
            ("決定に種類がない", decision_no_topic, ["topic"]),
            ("知らない見せる確認", bad_stage, ["stage"]),
            ("具体例の行に画像も理由もない", example_without_images, ["no_images"]),
            ("知らない受け入れ条件", unknown_condition, ["C9"]),
            ("受け入れ条件に ID がない", condition_as_text, ["C1・C2"]),
            ("計画に処理の流れがない", plan_without_flow, ["flow"]),
            ("扱いを選んだ乖離に人の答えがない", handled_without_answer, ["question_id"]),
            ("spike のわかったこと", spike_with_result, []),
            ("意図に関わり戻せない決定を AI が決めた", decision(reversible=False), ["AI が決めずに人に聞く"]),
            ("人が決めたのに質問がない", decision(decided_by="人"), ["question_id"]),
            ("人が決めて質問がある", decision(decided_by="人", question_id="q1", reversible=False), []),
            ("根拠で決めたのに引用がない", decision(step="根拠"), ["quotes"]),
            ("根拠で決めて引用がある", decision(step="根拠", quotes=[{"file": "AGENTS.md", "line": 1, "text": "# AGENTS.md"}]), []),
            ("前例で決めたのに前例も判定役もない", decision(step="前例"), ["precedent", "judge_ids"]),
            ("戻せない内部の決定に判定役がない", decision(reversible=False, intent=False), ["判定役2人"]),
            ("戻せない内部の決定に判定役2人", decision(reversible=False, intent=False, judge_ids=["r1", "r2"]), []),
            ("レビューの結論が決まった言葉でない", review_free_conclusion, ["conclusion"]),
            ("問題ありなのに見つけたことがない", review_problem_without_findings, ["findings"]),
            ("問題ありで見つけたことがある", review_problem_with_findings, []),
            ("判定役の結論", judge_conclusion, []),
            ("判定役にレビュー役の結論", judge_with_review_conclusion, ["conclusion"]),
            ("あとで見つかったことがそろう", good_findings, []),
            ("誤りに段階がない", error_without_level, ["level"]),
            ("知らない種類の見つけたこと", unknown_finding_kind, ["kind"]),
            ("具体例の表がない", drop_examples, ["examples"]),
            ("知らない段階", bad_level, ["level"]),
            ("段階と証拠の種類が合わない", wrong_evidence, ["answer"]),
            ("確定に範囲がない", sure_without_scope, ["scope"]),
            ("SHA の形が違う", bad_sha, ["output_sha256"]),
            ("具体例の表にない例", unknown_example, ["E9"]),
            ("AI一致のレビューが1つ", one_review, ["review_ids"]),
            ("知らない乖離の扱い", bad_handling, ["handling"]),
            ("ID の重なり", duplicate_id, ["重なっている"]),
            ("解釈の記録がない", no_interpretation, ["解釈の記録がない"]),
            ("spike は具体例の表がなくてよい", spike_without_examples, []),
            ("知らない判定の段", decision_bad_step, ["step"]),
        ]
        for name, change, wants in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                findings = schema.check(records(data))
                if not wants:
                    self.assertEqual(findings, [])
                for want in wants:
                    self.assertTrue(any(want in f for f in findings), findings)

    def test_question_problems(self) -> None:
        cases = [
            ("そろっている", question(), []),
            ("種類がない", question(topic=""), ["topic"]),
            ("外したときの影響がない", question(if_wrong=None), ["if_wrong"]),
            ("推奨が先頭にない", question(options=list(reversed(question()["options"]))), ["先頭"]),
            ("聞く理由が一覧にない", question(reason="念のため"), ["reason"]),
            ("根拠を探していない", question(searched=[]), ["searched"]),
            ("選択肢が1つ", question(options=[question()["options"][0]]), ["2〜4個"]),
            ("推奨がない", question(options=[{"label": "a", "next_action": "x"}, {"label": "b", "next_action": "y"}]), ["ちょうど1つ"]),
            ("推奨の理由がない", question(options=[{"label": "a", "next_action": "x", "recommended": True}, {"label": "b", "next_action": "y"}]), ["why"]),
            ("答えで次にすることが変わらない", question(options=[{"label": "a", "next_action": "x", "recommended": True, "why": "w"}, {"label": "b", "next_action": "x"}]), ["next_action"]),
        ]
        for name, q, wants in cases:
            with self.subTest(name):
                problems = schema.question_problems(q)
                if not wants:
                    self.assertEqual(problems, [])
                for want in wants:
                    self.assertTrue(any(want in p for p in problems), problems)


if __name__ == "__main__":
    unittest.main()
