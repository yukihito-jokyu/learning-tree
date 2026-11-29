"""テストで使う、記録の組み立て。"""

from __future__ import annotations

import copy
from pathlib import Path
from typing import Any

from flow_kit.records import Records

SHA_OF_HI = "98ea6e4f216f2fb4b69fff9b3a44842c38686ca685f3f55dc48c5d3fb1107be4"  # "hi\n"

QUESTION: dict[str, Any] = {
    "id": "q1",
    "question": "SQLite を Go から使う部品をどれにするか",
    "topic": "部品の選定",
    "reason": "ルールが人の承認を求めている",
    "searched": [".golangci.yml", "AGENTS.md"],
    "options": [
        {"label": "純 Go の部品", "next_action": "純 Go で書く", "recommended": True, "why": "C の道具が要らない"},
        {"label": "C を使う部品", "next_action": "CI に C の道具を足す"},
    ],
    "if_wrong": "戻せる。adapter/sqlite を書き直す",
    "answer": None,
    "recommended_chosen": None,
}


def question(**changes: Any) -> dict[str, Any]:
    q = copy.deepcopy(QUESTION)
    q.update(changes)
    return q


def good_data() -> dict[str, Any]:
    return {
        "interpretation.yaml": {
            "kind": "feature",
            "restatement": "名前を付けてプロジェクトを作れるようにする",
            "alternatives": ["一覧の画面も作る"],
            "examples": [
                {"id": "E1", "input": "名前「あ」", "expected": "作れる"},
                {"id": "E2", "input": "名前が101文字", "expected": "作れない"},
            ],
            "conditions": [{"id": "C1", "text": "名前は1〜100文字"}],
        },
        "plan.yaml": {
            "files": ["pc/domain/project.go"],
            "skeleton": "func NewProject(name string) (Project, error)",
            "flow": "sequenceDiagram\n  U->>D: NewProject",
            "commits": ["domain の追加"],
            "divergences": [{"id": "d1", "design": "app/common.md", "summary": "上限が違う", "when": "計画", "handling": None}],
        },
        "decisions.yaml": [
            {"id": "k1", "summary": "エラーの文言", "topic": "文言", "step": "影響の表", "basis": "既定値", "reversible": True, "intent": True, "decided_by": "AI"},
        ],
        "questions.yaml": [question(answer="純 Go の部品", recommended_chosen=True)],
        "reviews.yaml": [
            {"id": "r1", "role": "仕様", "about": "E2 のテスト", "conclusion": "問題なし"},
            {"id": "r2", "role": "仕様", "about": "E2 のテスト", "conclusion": "問題なし"},
        ],
        "claims.yaml": [
            {"claim": "テストが通る", "level": "確定", "scope": "E1・E2 だけ", "example": "E1", "result": "作れた",
             "conditions": ["C1"], "no_images": "domain だけで画面がない",
             "evidence": {"kind": "command", "run": "echo hi", "exit_code": 0, "output_sha256": SHA_OF_HI}},
            {"claim": "部品を承認された", "level": "人の承認", "evidence": {"kind": "answer", "question_id": "q1"}},
            {"claim": "テストが E2 を表す", "level": "AI一致", "example": "E2", "no_images": "domain だけで画面がない", "evidence": {"kind": "reviews", "review_ids": ["r1", "r2"]}},
            {"claim": "Windows で動く", "level": "確かめていない", "evidence": {"kind": "none"}},
        ],
    }


def records(data: dict[str, Any] | None = None, issue: int = 12, path: Path = Path("/tmp")) -> Records:
    return Records(issue=issue, path=path, data=data if data is not None else good_data())
