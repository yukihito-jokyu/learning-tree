import { errorCode } from "../../error-messages";

// 設定からつなぐと直る誤り。PC とつながっていない・このスマホをつないでいない・PC から外された
const settingsCodes: ReadonlySet<string> = new Set(["PC_OFFLINE", "DEVICE_NOT_PAIRED", "UNAUTHORIZED"]);

// 読めなかった誤りが、設定を開くよう示すものか（ui.md の「スマホアプリ プロジェクトと動画」の PC_OFFLINE の表示状態）
export function opensSettings(error: unknown): boolean {
  return settingsCodes.has(errorCode(error) ?? "");
}
