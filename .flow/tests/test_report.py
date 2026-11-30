from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from flow_kit import report
from flow_kit.rules import PR_HEADINGS
from tests.helpers import good_data, records


class ReportTest(unittest.TestCase):
    def test_headings_in_order(self) -> None:
        text = report.build(records())
        positions = [text.index(h) for h in PR_HEADINGS]
        self.assertEqual(positions, sorted(positions))
        self.assertTrue(text.startswith("close #12"))

    def test_sections(self) -> None:
        def with_image(d):
            d["claims.yaml"][0]["images"] = ["docs/img/e1.png"]

        def handled(d):
            d["plan.yaml"]["divergences"][0].update(handling="実装を直す", question_id="q1")
            d["decisions.yaml"][0]["overturned"] = True

        def design(d):
            d["plan.yaml"]["design_changes"] = ["Project を足す"]
            d["plan.yaml"]["design_actual"] = ["Project を足す", "Name を足す"]

        def exit_code_only(d):
            d["claims.yaml"][0]["evidence"]["compare"] = "exit_code"

        def at_interpretation(d):
            d["claims.yaml"][3]["stage"] = "解釈"

        def unplanned_divergence(d):
            d["plan.yaml"]["divergences"].append({"id": "d2", "design": "app/ui.md", "summary": "並びが違う", "when": "実装", "handling": None})

        def design_reviewed(d):
            d["reviews.yaml"].append({"id": "r9", "role": "実装の設計書", "about": "差分全体", "conclusion": "問題なし"})

        cases = [
            ("解釈で見せた主張は説明文に出さない", at_interpretation, [], ["Windows で動く"]),
            ("予定になかった乖離を見てほしいところに出す", unplanned_divergence, ["- 予定になかった乖離：app/ui.md — 並びが違う"], []),
            ("乖離の漏れはレビュー役がいなければ確かめていない", lambda d: None, ["乖離が漏れなく挙がっていること（⑥ 確かめていない）"], []),
            ("乖離の漏れはレビュー役が見れば AI単独", design_reviewed, ["乖離が漏れなく挙がっていること（④ AI単独）：実装の設計書のレビュー役 r9"], []),
            ("行の段階はつながる主張のいちばん低いもの", lambda d: d["claims.yaml"][2].update(example="E1"), ["| E1 | 名前「あ」 | 作れる | 作れた | ③ AI一致 |"], []),
            ("画像のない理由を出す", lambda d: None, ["（画像なし：domain だけで画面がない）"], []),
            ("受け入れ条件の表", lambda d: None, ["| C1 名前は1〜100文字 | ① 確定 | テストが通る |"], []),
            ("出力を比べる確定", lambda d: None, ["`echo hi`（終了コード 0）"], ["終了コードだけを比べる"]),
            ("終了コードだけを比べる確定", exit_code_only, ["`echo hi`（終了コード 0、終了コードだけを比べる）"], []),
            ("乖離の扱いを聞く", lambda d: None, ["上限が違う", "元の設計書を直す／実装を直す／乖離のまま記録する"], []),
            ("事後報告を出す", lambda d: None, ["AI が決めて進めたこと：エラーの文言"], []),
            ("③〜⑥を見るべき場所に出す", lambda d: None, ["- Windows で動く（⑥ 確かめていない）", "- テストが E2 を表す（③ AI一致）"], ["- テストが通る（"]),
            ("具体例の表の結果", lambda d: None, ["| E1 | 名前「あ」 | 作れる | 作れた | ① 確定 |"], []),
            ("画像の証拠", with_image, ["![E1](docs/img/e1.png)"], []),
            ("扱いが決まった乖離と覆された決定は聞かない", handled, ["| app/common.md — 上限が違う | 実装を直す（q1） | ② 人の承認 |"], ["上限が違う\n  →", "エラーの文言（覆せます）"]),
            ("実装の設計書がない", lambda d: None, ["実装の設計書はまだない"], []),
            ("実装の設計書の差", design, ["予定になかった：Name を足す"], []),
            ("聞きすぎと聞かなすぎの数", lambda d: None, ["答えた質問 1 件のうち、推奨どおり 1 件", "AI が決めた 1 件のうち、覆された 0 件"], []),
        ]
        for name, change, wants, not_wants in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                text = report.build(records(data))
                for want in wants:
                    self.assertIn(want, text)
                for nw in not_wants:
                    self.assertNotIn(nw, text)

    def test_pr_lines(self) -> None:
        cases = [("目安以内", 400, False), ("目安を超えた", 401, True), ("数えられない", None, False)]
        for name, lines, shown in cases:
            with self.subTest(name):
                text = report.build(records(), lines)
                self.assertEqual("目安の 400 行を超えている" in text, shown)

    def test_show(self) -> None:
        def at(stage):
            def change(d):
                d["claims.yaml"][3]["stage"] = stage
            return change

        def spike(d):
            d["interpretation.yaml"] = {"kind": "spike", "restatement": "試す", "verify": "動くか", "decide_after": "使うか"}

        cases = [
            ("解釈", at("解釈"), "解釈", ["## 具体例の表", "| E2 | 名前が101文字 | 作れない |", "- C1 名前は1〜100文字", "- Windows で動く（⑥ 確かめていない"], []),
            ("計画", at("計画"), "計画", ["## コミットの分け方", "## 処理の流れ\n\n```mermaid\nsequenceDiagram", "app/common.md — 上限が違う", "- Windows で動く（⑥"], []),
            ("主張がなければ見せない", lambda d: None, "解釈", [], ["見せる主張がない"]),
            ("引用があれば見せられる", lambda d: d["interpretation.yaml"].update(quotes=[{"file": "a.md", "line": 1, "text": "x"}]), "解釈", ["a.md:1「x」（① 確定"], []),
            ("spike に計画はない", spike, "計画", [], ["spike には計画の確認がない"]),
        ]
        for name, change, stage, wants, problems in cases:
            with self.subTest(name):
                data = good_data()
                change(data)
                recs = records(data)
                got = report.show_problems(recs, stage)
                for p in problems:
                    self.assertTrue(any(p in g for g in got), got)
                if not problems:
                    self.assertEqual(got, [])
                    text = report.show(recs, stage)
                    for want in wants:
                        self.assertIn(want, text)

    def test_design(self) -> None:
        planned = good_data()
        planned["plan.yaml"]["design_changes"] = ["Project を足す"]
        excerpt = "## 実装の設計書（docs/implementation/pc/project.md）\n\n### 処理の流れ\n\n流れの図\n"
        names = ["- docs/implementation/pc/project.md：足した名前 internal/usecase/project.go:ProjectUsecase.Make／消した名前 なし／処理の流れの図 変わった"]

        def shown(stage):
            data = good_data()
            data["claims.yaml"][3]["stage"] = stage
            return report.show(records(data), stage, excerpt)

        def plain_show(stage):
            data = good_data()
            data["claims.yaml"][3]["stage"] = stage
            return report.show(records(data), stage)

        cases = [
            # 実装の設計書を指した issue では、show 解釈・計画に設計書から出した節が、主張の前に入る
            ("解釈に貼る", shown("解釈"), [excerpt.rstrip() + "\n\n## 主張と確かさ"], []),
            ("計画に貼る", shown("計画"), ["## 実装の設計書の変わる予定", excerpt.rstrip() + "\n\n## 主張と確かさ"], []),
            # 実装の設計書を変えた PR では、4節に develop との名前の差と、処理の流れ・乖離が入る
            ("4節に名前の差と流れ", report.build(records(), None, names, excerpt),
             ["実際（develop との名前の差）：\n\n" + names[0], "#### 実装の設計書（docs/implementation/pc/project.md）", "##### 処理の流れ\n\n流れの図"],
             ["実装の設計書はまだない"]),
            # 実装の設計書を指さない・変えない issue では、今までどおりの出力
            ("4節は今までどおり", report.build(records()), ["## 4. 実装の設計書の、予定と実際の差\n\n- 実装の設計書はまだない（作り方は決まっていない）\n"], ["実際（develop との名前の差）"]),
            ("解釈は今までどおり", plain_show("解釈"), [], ["## 実装の設計書（"]),
            ("予定があって設計書を変えていない", report.build(records(planned), None, [], ""), ["- 予定にあったが、していない：Project を足す", "- 実装の設計書は変えていない"], []),
            ("コードの囲みの中の # は下げない", report.build(records(), None, names, "## 実装の設計書（d）\n\n### 乖離\n\n```sh\n# 手で流す\n```\n"),
             ["##### 乖離", "```sh\n# 手で流す\n```"], ["### 手で流す"]),
            ("見出しは6段より深くしない", report.build(records(), None, names, "## 実装の設計書（d）\n\n##### 補足\n\n~~~sh\n# 手で流す\n~~~\n"),
             ["###### 補足", "~~~sh\n# 手で流す\n~~~"], ["####### 補足", "### 手で流す"]),
            ("計画は今までどおり", plain_show("計画"), ["- 実装の設計書はまだない"], ["## 実装の設計書（"]),
        ]
        for name, text, wants, not_wants in cases:
            with self.subTest(name):
                for want in wants:
                    self.assertIn(want, text)
                for nw in not_wants:
                    self.assertNotIn(nw, text)

    def test_spike_record(self) -> None:
        data = good_data()
        data["interpretation.yaml"] = {"kind": "spike", "restatement": "試す", "verify": "動くか", "decide_after": "使うか", "result": "動いた"}
        text = report.spike_record(records(data))
        for want in ("## 調査記録（spike/12）", "### 確かめたこと\n\n動くか", "### わかったこと\n\n動いた", "### 決めること\n\n使うか", "Windows で動く"):
            self.assertIn(want, text)

    def test_template(self) -> None:
        good = "close #<issue番号>\n\n" + "\n\n".join(PR_HEADINGS) + "\n"
        cases = [
            ("同じ見出し", good, []),
            ("見出しが足りない", "## 1. 決めてほしいこと\n", ["見出しが report と違う"]),
            ("順が違う", "\n".join(reversed(PR_HEADINGS)), ["見出しが report と違う"]),
        ]
        for name, text, wants in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                (root / ".github").mkdir()
                (root / ".github" / "pull_request_template.md").write_text(text, encoding="utf-8")
                problems = report.template_problems(root)
                if not wants:
                    self.assertEqual(problems, [])
                for want in wants:
                    self.assertTrue(any(want in p for p in problems), problems)


if __name__ == "__main__":
    unittest.main()
