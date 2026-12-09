import { errorCode } from "../../error-messages";

// 読めなかった誤りの示し方。settings はスマホの設定からつなぐと直る（つないでいない・PC から外された）、offline は PC が
// つながっていない（PC の側で直るので読み直しを出し、つなぎ方を見られるよう設定も出す）、retry はほかの誤りで読み直しだけ
// （ui.md の「スマホアプリ プロジェクトと動画」の PC_OFFLINE の表示状態。PC_OFFLINE に読み直しも出すことは人が決めた（2026-12-09、
// PR #260 の質問で答えた））
export type LoadErrorKind = "settings" | "offline" | "retry";

const settingsCodes: ReadonlySet<string> = new Set(["DEVICE_NOT_PAIRED", "UNAUTHORIZED"]);

export function loadErrorKind(error: unknown): LoadErrorKind {
  const code = errorCode(error) ?? "";
  if (code === "PC_OFFLINE") {
    return "offline";
  }
  return settingsCodes.has(code) ? "settings" : "retry";
}
