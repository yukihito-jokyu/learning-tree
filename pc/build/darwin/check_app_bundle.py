# /// script
# requires-python = ">=3.12"
# dependencies = [
#   "pyyaml==6.0.3",
# ]
# ///
"""PC アプリの .app が、macOS が開ける形に組まれるか（#96 の再発を防ぐ）。

`uv run --locked --script pc/build/darwin/check_app_bundle.py` で動かす。

本物の .app は CI（Ubuntu）では作れないので、pc/build/darwin/Taskfile.yml と同じ写し方で
一時フォルダに .app の形を組み、macOS が open のときに探す Contents/MacOS/<CFBundleExecutable> があるかを見る。
"""

from __future__ import annotations

import plistlib
import re
import shutil
import tempfile
import unittest
from pathlib import Path
from typing import Any

import yaml

ROOT = Path(__file__).resolve().parents[3]
PC = ROOT / "pc"
DARWIN_TASKFILE = PC / "build" / "darwin" / "Taskfile.yml"
BIN_DIR = "bin"

# 直す前の Info.plist の、CFBundleExecutable のほかの値（#96 で変えないもの）
EXPECTED_INFO: dict[str, Any] = {
    "CFBundlePackageType": "APPL",
    "CFBundleName": "学習ツリー",
    "CFBundleIdentifier": "tokyo.yukihi.learningtree",
    "CFBundleVersion": "0.1.0",
    "CFBundleGetInfoString": " ",
    "CFBundleShortVersionString": "0.1.0",
    "CFBundleIconFile": "icons",
    "LSMinimumSystemVersion": "12.0.0",
    "NSHighResolutionCapable": "true",
    "NSHumanReadableCopyright": " ",
    # #45 で足した、マイクを使う理由（macOS の許可の問いに出る）
    "NSMicrophoneUsageDescription": "声の画面で、声を作るための録音にマイクを使います。録音はこのPCの中だけで使います。",
}
# Info.dev.plist にだけある値
EXPECTED_DEV_EXTRA: dict[str, Any] = {"NSAppTransportSecurity": {"NSAllowsLocalNetworking": True}}

CP = re.compile(r'^cp\s+"?([^"\s]+)"?\s+"?([^"\s]+)"?$')


def app_name() -> str:
    """pc/Taskfile.yml の APP_NAME。"""
    taskfile = yaml.safe_load((PC / "Taskfile.yml").read_text(encoding="utf-8"))
    return str(taskfile["vars"]["APP_NAME"])


def render(text: str, name: str) -> str:
    return text.replace("{{.BIN_DIR}}", BIN_DIR).replace("{{.APP_NAME}}", name)


def bundle_copies(task: str, name: str) -> tuple[tuple[str, str], tuple[str, str]]:
    """Taskfile の task の cmds から、Contents/MacOS に写す実行ファイルと、Contents に写す plist の（元, 先）を返す。"""
    taskfile = yaml.safe_load(DARWIN_TASKFILE.read_text(encoding="utf-8"))
    binary = plist = None
    for cmd in taskfile["tasks"][task]["cmds"]:
        if not isinstance(cmd, str):
            continue
        m = CP.match(render(cmd.strip(), name))
        if not m:
            continue
        src, dst = m.group(1), m.group(2)
        if dst.endswith("/Contents/MacOS"):
            binary = (src, dst)
        elif src.endswith(".plist") and "/Contents" in dst:
            plist = (src, dst)
    if binary is None or plist is None:
        raise AssertionError(f"{task} に実行ファイルか plist を .app に写す cp がない")
    return binary, plist


def cp(src: Path, dst: Path) -> None:
    """cp と同じく、先がフォルダならその中に同じ名前で写す。"""
    shutil.copy(src, dst / src.name if dst.is_dir() else dst)


def make_bundle(tmp: Path, task: str, name: str, plist_source: Path | None = None) -> Path:
    """Taskfile と同じ写し方で、tmp に .app の形を組み、.app のフォルダを返す。実行ファイルは空のファイルにする。"""
    (binary_src, binary_dst), (plist_src, plist_dst) = bundle_copies(task, name)
    macos = tmp / binary_dst
    bundle = macos.parent.parent
    macos.mkdir(parents=True)
    built = tmp / binary_src
    built.parent.mkdir(parents=True, exist_ok=True)
    built.touch()
    cp(built, macos)
    cp(plist_source or PC / plist_src, tmp / plist_dst)
    return bundle


def read_info(bundle: Path) -> dict[str, Any]:
    with (bundle / "Contents" / "Info.plist").open("rb") as f:
        # pc の plist は先頭に <?xml ...?> がなく、形の自動の見分けが効かないので XML と指定する
        return plistlib.load(f, fmt=plistlib.FMT_XML)


def executable_found(bundle: Path) -> bool:
    """macOS が open のときに起動する Contents/MacOS/<CFBundleExecutable> があるか。"""
    executable = read_info(bundle).get("CFBundleExecutable")
    macos = bundle / "Contents" / "MacOS"
    # 名前は一覧と一字一句で比べる（macOS の既定のファイルの仕組みは大文字と小文字を区別しないため）
    return isinstance(executable, str) and any(p.name == executable and p.is_file() for p in macos.iterdir())


def without_executable(info: dict[str, Any]) -> dict[str, Any]:
    return {k: v for k, v in info.items() if k != "CFBundleExecutable"}


class ExecutableFoundTest(unittest.TestCase):
    """executable_found が、名前が食い違う .app を見分けられるか（#8 で開けなかった形）。"""

    def test_executable_found(self) -> None:
        cases = [
            ("名前が同じ", "learning-tree", True),
            ("#8 で開けなかった pc", "pc", False),
            ("大文字と小文字が違う", "Learning-Tree", False),
            ("空の名前", "", False),
        ]
        for name, executable, want in cases:
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                plist = Path(tmp) / "Info.plist"
                plist.write_bytes(plistlib.dumps({**EXPECTED_INFO, "CFBundleExecutable": executable}))
                bundle = make_bundle(Path(tmp) / "work", "create:app:bundle", "learning-tree", plist)
                self.assertEqual(executable_found(bundle), want)


class DarwinAppBundleTest(unittest.TestCase):
    def test_bundles(self) -> None:
        name = app_name()
        with tempfile.TemporaryDirectory() as tmp:
            app = make_bundle(Path(tmp) / "app", "create:app:bundle", name)
            dev = make_bundle(Path(tmp) / "dev", "run", name)
            app_info, dev_info = read_info(app), read_info(dev)
            macos_files = sorted(p.name for p in (app / "Contents" / "MacOS").iterdir())
            cases = [
                # flow:#96/E1
                ("E1 作った .app を開くと実行ファイルが見つかる", lambda: self.assertTrue(executable_found(app))),
                # flow:#96/E2
                (
                    "E2 CFBundleExecutable と Contents/MacOS のファイルがどちらも learning-tree",
                    lambda: self.assertEqual(
                        (app.name, app_info.get("CFBundleExecutable"), macos_files),
                        ("learning-tree.app", "learning-tree", ["learning-tree"]),
                    ),
                ),
                # flow:#96/E3
                (
                    "E3 開発用の .dev.app の Info.dev.plist も learning-tree",
                    lambda: self.assertEqual(
                        (dev_info.get("CFBundleExecutable"), executable_found(dev)), ("learning-tree", True)
                    ),
                ),
                # flow:#96/E4
                (
                    "E4 2つの plist の CFBundleExecutable のほかの値は変わらない",
                    lambda: self.assertEqual(
                        (without_executable(app_info), without_executable(dev_info)),
                        (EXPECTED_INFO, {**EXPECTED_INFO, **EXPECTED_DEV_EXTRA}),
                    ),
                ),
                # flow:#96/E5
                ("E5 pc/Taskfile.yml の APP_NAME は learning-tree のまま", lambda: self.assertEqual(name, "learning-tree")),
            ]
            for case, check in cases:
                with self.subTest(case):
                    check()


if __name__ == "__main__":
    unittest.main()
