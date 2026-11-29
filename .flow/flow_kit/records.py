"""記録のフォルダとファイルの読み書き。

記録は `.flow/issues/<issue番号>/` に YAML で置く。issue の番号はブランチ名
（`feature/<番号>`・`spike/<番号>`）から読む。
"""

from __future__ import annotations

import re
import subprocess
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

import yaml

from flow_kit.rules import RECORD_FILES

ISSUES_DIR = Path(".flow") / "issues"
BRANCH_PATTERN = re.compile(r"(?:feature|spike)/(\d+)")


class RecordError(Exception):
    """記録のファイルが読めないとき。"""


def repo_root(start: Path | None = None) -> Path:
    out = subprocess.run(
        ["git", "rev-parse", "--show-toplevel"],
        cwd=start or Path.cwd(),
        capture_output=True,
        text=True,
        check=True,
    )
    return Path(out.stdout.strip())


def current_branch(root: Path) -> str:
    """今の枝の名前。まだコミットのない枝でも読める。枝にいない（detached）ときは空。"""
    out = subprocess.run(
        ["git", "symbolic-ref", "--short", "-q", "HEAD"],
        cwd=root,
        capture_output=True,
        text=True,
        check=False,
    )
    return out.stdout.strip()


def issue_from_branch(branch: str) -> int | None:
    m = BRANCH_PATTERN.fullmatch(branch)
    return int(m.group(1)) if m else None


def issue_dir(root: Path, issue: int) -> Path:
    return root / ISSUES_DIR / str(issue)


def all_issues(root: Path) -> list[int]:
    base = root / ISSUES_DIR
    if not base.is_dir():
        return []
    return sorted(int(p.name) for p in base.iterdir() if p.is_dir() and p.name.isdigit())


@dataclass
class Records:
    """1つの issue の記録。ないファイルは None。"""

    issue: int
    path: Path
    data: dict[str, Any] = field(default_factory=dict)

    def get(self, name: str) -> Any:
        return self.data.get(name)

    def items(self, name: str) -> list[dict[str, Any]]:
        value = self.data.get(name)
        return [v for v in value if isinstance(v, dict)] if isinstance(value, list) else []

    def mapping(self, name: str) -> dict[str, Any]:
        value = self.data.get(name)
        return value if isinstance(value, dict) else {}


def load(root: Path, issue: int) -> Records:
    path = issue_dir(root, issue)
    records = Records(issue=issue, path=path)
    for name in RECORD_FILES:
        file = path / name
        if not file.exists():
            continue
        try:
            records.data[name] = yaml.safe_load(file.read_text(encoding="utf-8"))
        except yaml.YAMLError as exc:
            raise RecordError(f"{file}: YAML として読めない: {exc}") from exc
    return records


def dump(path: Path, value: Any) -> None:
    path.write_text(
        yaml.safe_dump(value, allow_unicode=True, sort_keys=False, width=1000),
        encoding="utf-8",
    )
