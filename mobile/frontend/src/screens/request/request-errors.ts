import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";

// 頼む画面で、PC が断ったときの誤りを欄の下と帯に振り分ける

export type RequestField = "title" | "description" | "term" | "time" | "template" | "agent";

// 欄の下に出す、PC が断ったときのコードと、その欄
const fieldCodes = new Map<string, RequestField>([
  ["VIDEO_INVALID_TITLE", "title"],
  ["REQUEST_INVALID_DESCRIPTION", "description"],
  ["VIDEO_INVALID_TERM", "term"],
  ["VIDEO_INVALID_CUT_TIME_MS", "time"],
  ["REQUEST_INVALID_TEMPLATE_ID", "template"],
  ["TEMPLATE_NOT_FOUND", "template"],
  ["REQUEST_INVALID_AGENT", "agent"],
]);

// 頼む画面に合わせて文を変える誤り。送れたか分からないときは、ui.md の「送れたか分かりません。もう一度送ると確かめます」。
// PC がつながっていないときは、ui.md の「送れないことと設定からつなぐ方法」（説明の文は人が決めた（2026-12-10、PR #270 の質問で答えた））
const requestTexts = new Map<string, ErrorText>([
  [
    "RESULT_UNKNOWN",
    {
      title: "送れたか分かりません。",
      description: "内容を変えずにもう一度送ると、PCに届いたかを確かめます。そのときは同じ依頼が2つ入りません。",
    },
  ],
  [
    "PC_OFFLINE",
    {
      title: "PCとつながっていません。",
      description: "依頼を送れませんでした。PCでアプリを起動して取り次ぎ役とつながったら、もう一度送ってください。",
    },
  ],
]);

// 設定を開くと直る誤り（帯に「設定を開く」を添える）
const settingsCodes = new Set(["PC_OFFLINE", "DEVICE_NOT_PAIRED", "UNAUTHORIZED"]);

export type RequestBanner = ErrorText & { settings: boolean };

export type SplitRequestError = {
  // 欄の下に出すなら、その欄と文
  field?: RequestField;
  fieldText?: string;
  // フォームの上の帯に出すなら、その文と、「設定を開く」を添えるか
  banner?: RequestBanner;
};

// 送った結果の誤りを、欄の下に出すものと、フォームの上の帯に出すものに分ける
export function splitRequestError(error: unknown): SplitRequestError {
  if (error === null || error === undefined) {
    return {};
  }
  const code = errorCode(error) ?? "";
  const field = fieldCodes.get(code);
  if (field !== undefined) {
    return { field, fieldText: errorMessage(error).title };
  }
  const text = requestTexts.get(code) ?? errorMessage(error);
  return { banner: { ...text, settings: settingsCodes.has(code) } };
}
