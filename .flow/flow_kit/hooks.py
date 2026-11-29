"""Claude Code の hooks から呼ばれる入口（10章 部品3）。

- pre-ask：AskUserQuestion の前。質問の記録がない・そろっていない質問を止める
- post-ask：AskUserQuestion の後。人の答えと、推奨どおりだったかを質問の記録に書く
- stop：返答の終わり。最後の文が質問に見えて、記録がなければ続けさせる

今のブランチの記録フォルダ（.flow/issues/<番号>/）がないときは何もしない。
hooks 自体が壊れたときは作業を止めない（終了コード 1 は Claude Code では止めない扱い）。
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path
from typing import Any, TextIO

from flow_kit import records as rec
from flow_kit.schema import question_problems

QUESTION_END = re.compile(r"[？?]\s*$")


def active_dir(cwd: Path) -> tuple[Path, int] | None:
    root = rec.repo_root(cwd)
    issue = rec.issue_from_branch(rec.current_branch(root))
    if issue is None:
        return None
    path = rec.issue_dir(root, issue)
    return (path, issue) if path.is_dir() else None


def load_questions(path: Path) -> list[dict[str, Any]]:
    file = path / "questions.yaml"
    if not file.exists():
        return []
    import yaml

    value = yaml.safe_load(file.read_text(encoding="utf-8"))
    return [q for q in value if isinstance(q, dict)] if isinstance(value, list) else []


def asked_texts(tool_input: dict[str, Any]) -> list[str]:
    return [q.get("question", "").strip() for q in tool_input.get("questions") or [] if isinstance(q, dict)]


def find_open(questions: list[dict[str, Any]], text: str) -> dict[str, Any] | None:
    for q in questions:
        if str(q.get("question", "")).strip() == text and not q.get("answer"):
            return q
    return None


def pre_ask(event: dict[str, Any], path: Path) -> dict[str, Any] | None:
    """止めるときは hooks に返す JSON を、通すときは None を返す。"""
    questions = load_questions(path)
    problems: list[str] = []
    for text in asked_texts(event.get("tool_input") or {}):
        q = find_open(questions, text)
        if q is None:
            problems.append(f"「{text}」に当たる、答えのまだない質問の記録が questions.yaml にない")
            continue
        problems += [f"{q.get('id')}：{p}" for p in question_problems(q)]
    if not problems:
        return None
    reason = (
        "開発フローの「質問を出す前の確認」を通っていないので止めた。"
        "判定の順（docs/development-flow/development-flow-document.md 5章）に戻り、"
        "聞く必要があるなら questions.yaml に記録を書いてから聞き直す。\n- " + "\n- ".join(problems)
    )
    return {
        "hookSpecificOutput": {
            "hookEventName": "PreToolUse",
            "permissionDecision": "deny",
            "permissionDecisionReason": reason,
        }
    }


RECOMMENDED_SUFFIX = re.compile(r"\s*\(Recommended\)\s*$")


def extract_answers(event: dict[str, Any]) -> dict[str, str]:
    """人の答えを {問い: 選んだ答え} で取り出す。

    PostToolUse の入力では、答えは tool_input.answers に {問い: 選んだ選択肢の label} の形で入る
    （2026-11-29 に Claude Code の対話の画面で確かめた）。推奨の印「(Recommended)」は外す。
    """
    answers = (event.get("tool_input") or {}).get("answers")
    if not isinstance(answers, dict):
        return {}
    return {str(k).strip(): RECOMMENDED_SUFFIX.sub("", str(v)) for k, v in answers.items()}


def recommended_label(q: dict[str, Any]) -> str | None:
    for o in q.get("options") or []:
        if isinstance(o, dict) and o.get("recommended") is True:
            return str(o.get("label", "")).strip()
    return None


def post_ask(event: dict[str, Any], path: Path) -> list[str]:
    """答えを質問の記録に書く。書いた質問の ID を返す。"""
    answers = extract_answers(event)
    if not answers:
        return []
    questions = load_questions(path)
    written: list[str] = []
    for text, answer in answers.items():
        q = find_open(questions, text)
        if q is None:
            continue
        q["answer"] = answer
        rec_label = recommended_label(q)
        q["recommended_chosen"] = rec_label is not None and answer.strip() == rec_label
        written.append(str(q.get("id")))
    if written:
        rec.dump(path / "questions.yaml", questions)
    return written


def looks_like_question(message: str) -> bool:
    """最後の3行のどれかが「？」で終わるか。目安の判定なので ④ として扱う。"""
    lines = [ln.strip().strip("*_`>").strip() for ln in message.splitlines() if ln.strip()]
    return any(QUESTION_END.search(ln) for ln in lines[-3:])


def stop(event: dict[str, Any], path: Path) -> dict[str, Any] | None:
    if event.get("stop_hook_active"):
        return None
    message = event.get("last_assistant_message") or ""
    if not looks_like_question(message):
        return None
    for q in load_questions(path):
        text = str(q.get("question", "")).strip()
        if text and text in message and not q.get("answer") and not question_problems(q):
            return None
    return {
        "decision": "block",
        "reason": (
            "返答の終わりが人への質問に見えるが、質問の記録がない。"
            "判定の順（docs/development-flow/development-flow-document.md 5章）で聞く必要があるかを確かめ、"
            "聞くなら questions.yaml に記録を書いて AskUserQuestion で聞く。"
            "聞く必要がなければ、決めて記録し、質問の形で終えない。"
        ),
    }


def main(kind: str, stdin: TextIO = sys.stdin, stdout: TextIO = sys.stdout) -> int:
    try:
        event = json.load(stdin)
        found = active_dir(Path(event.get("cwd") or Path.cwd()))
        if found is None:
            return 0
        path, _ = found
        if kind == "pre-ask":
            result = pre_ask(event, path)
        elif kind == "stop":
            result = stop(event, path)
        elif kind == "post-ask":
            post_ask(event, path)
            result = None
        else:
            print(f"flow hook: 知らない種類 {kind}", file=sys.stderr)
            return 1
        if result is not None:
            json.dump(result, stdout, ensure_ascii=False)
        return 0
    except Exception as exc:  # noqa: BLE001  hooks が壊れても作業は止めない
        print(f"flow hook {kind}: 内部の誤りのため確かめずに通した: {exc}", file=sys.stderr)
        return 1
