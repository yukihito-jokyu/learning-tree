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

// 頼む画面に合わせて文を変える誤り（説明の文は人が決めた（2026-12-10、PR #270 の質問で答えた））。送れたか分からないときは、ui.md の「送れたか分かりません。
// もう一度送ると確かめます」。PC がつながっていないときは、ui.md の「送れないことと設定からつなぐ方法」
const requestTexts = new Map<string, ErrorText>([
  [
    "RESULT_UNKNOWN",
    {
      title: "送れたか分かりません。",
      description: "もう一度送ると、PCに届いたかを確かめます。前の依頼が届いていれば、同じ依頼を2つ入れません。",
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

// PC が同じ組の前の依頼を探した後に返す断り。このときは前の client_request_id の依頼が PC に無いと分かるので、次は作り直す。
// ほかの誤り（送れたか分からない・取り次ぎ役が答えない・PC とつながっていない・取り次ぎ役の INVALID_INPUT など）は PC に
// 届いたかが分からないか、届いていないので、同じ値で送り直す（人が決めた（2026-12-10、PR #270 の質問で答えた）。一覧に入れたコードは作業役の案（人の確認待ち、#77））
const answeredCodes = new Set([
  ...fieldCodes.keys(),
  "AGENT_OFFLINE",
  "PROJECT_NOT_FOUND",
  "VIDEO_NOT_FOUND",
  "STATE_CONFLICT",
  "REQUEST_INVALID_MODEL",
]);

export function pcAnswered(error: unknown): boolean {
  return answeredCodes.has(errorCode(error) ?? "");
}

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
