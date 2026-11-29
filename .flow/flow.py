# /// script
# requires-python = ">=3.12"
# dependencies = [
#   "pyyaml==6.0.3",
# ]
# ///
"""開発フローの検査の入口。`uv run --locked --script .flow/flow.py <サブコマンド>` で起動する。

決まりの本体は docs/development-flow/development-flow-document.md にある。
依存の版は上の宣言と flow.py.lock で固定する。
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from flow_kit.cli import main  # noqa: E402

if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
