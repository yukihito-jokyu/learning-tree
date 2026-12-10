import { errorCode, errorCurrentState, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import type { RequestBanner } from "../request/request-errors";

// 手直しの画面（ui.md の「スマホアプリ 手直し」）の誤りを、画面の上の帯の文にする。文は PC の手直しのモーダルと同じにし、
// スマホだけの誤り（送れたか分からない・PC とつながっていない・作成の AI とつながっていない）は、頼む画面の文に合わせた

// 保存する・頼む。誤りの文の「もう一度〜」に入れる
export type FixAction = "保存して" | "頼んで";

// 保存の誤りの文（ui.md の「手直し（PCアプリ）」の保存結果と、PC の画面の同じコードの文）
function fixTexts(action: FixAction): Record<string, ErrorText> {
  return {
    REVISION_CONFLICT: {
      title: "動画が変わりました。",
      description: "新しい内容を読み直しました。確かめてから、もう一度保存してください。",
    },
    STATE_CONFLICT: {
      title: "この動画の依頼が進んでいます。",
      description: `依頼が終わってから、もう一度${action}ください。`,
    },
    VIDEO_INVALID_EDITS: {
      title: "直した文を保存できませんでした。",
      description: "空の文や、文字の区切りを変える直しは保存できません。直した文を確かめてください。",
    },
    REQUEST_INVALID_INSTRUCTION: {
      title: "直したいことが正しくありません。",
      description: "前後の空白を除いて、1文字以上4000文字以下で入れてください。",
    },
    // 保存は設定の既定の AI で、頼むも AI を選ばないので、頼む画面の「選んだAI」ではなく既定の AI の文にする
    AGENT_OFFLINE: {
      title: "PCの既定の作成のAIがつながっていません。",
      description: `PCで作成のAIをつないでから、もう一度${action}ください。`,
    },
    PC_OFFLINE: {
      title: "PCとつながっていません。",
      description: `手直しを送れませんでした。PCでアプリを起動して取り次ぎ役とつながったら、もう一度${action}ください。`,
    },
    RESULT_UNKNOWN:
      action === "保存して"
        ? {
            title: "保存できたか分かりません。",
            description: "内容を読み直しました。直した文が欄に残っていれば、もう一度保存してください。",
          }
        : {
            title: "送れたか分かりません。",
            description: "もう一度頼むと、PCに届いたかを確かめます。前の依頼が届いていれば、同じ依頼を2つ入れません。",
          },
  };
}

// 前の声の作り直しの写しが残って断られたときの文（STATE_CONFLICT の currentState が写しの依頼の状態。PC の画面と同じ文）
function leftBackupTexts(action: FixAction): Record<string, ErrorText> {
  return {
    failed: {
      title: "前の声の作り直しを戻せていません。",
      description:
        "PCアプリを開き直すと、作り直す前の動画に戻します。キューの失敗した依頼の「もう一度試す」で作り直すこともできます。",
    },
    canceled: {
      title: "前の声の作り直しを戻せていません。",
      description: `PCアプリを開き直すと、作り直す前の動画に戻します。戻してから、もう一度${action}ください。`,
    },
  };
}

// 設定を開くと直る誤り（帯に「設定を開く」を添える）。頼む画面と同じ
const settingsCodes = new Set(["PC_OFFLINE", "DEVICE_NOT_PAIRED", "UNAUTHORIZED"]);

// fixBanner は、保存か頼むの誤りを、画面の上の帯の文にする
export function fixBanner(error: unknown, action: FixAction): RequestBanner {
  const code = errorCode(error) ?? "";
  const state = errorCurrentState(error);
  const left = code === "STATE_CONFLICT" && state !== undefined ? leftBackupTexts(action)[state] : undefined;
  const text = left ?? fixTexts(action)[code] ?? errorMessage(error);
  return { ...text, settings: settingsCodes.has(code) };
}

// PC に届いたかが分からないか、届いていない誤り。このときは同じ client_request_id で送り直し、ほか（PC が答えた断り）は次に作り直す
const unansweredCodes = new Set([
  "RESULT_UNKNOWN",
  "RELAY_UNAVAILABLE",
  "PC_OFFLINE",
  "INVALID_INPUT",
  "APP_UPDATE_REQUIRED",
  "DEVICE_NOT_PAIRED",
  "UNAUTHORIZED",
]);

export function fixAnswered(error: unknown): boolean {
  return !unansweredCodes.has(errorCode(error) ?? "");
}
