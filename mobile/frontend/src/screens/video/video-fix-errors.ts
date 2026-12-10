import { errorCode, errorCurrentState, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { pcAnswered } from "../request/request-errors";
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

// 作り直すかの判断は、頼む画面の pcAnswered と同じく、PC が答えたと分かる断りのコードだけを並べ、一覧に無いコード（送れたか分からない・
// 取り次ぎ役が答えない・PC とつながっていない・INTERNAL・知らないコードなど）では同じ値で送り直す。
// 頼むは同じ create_request なので、頼む画面の一覧に、指示での手直しだけで返る REQUEST_INVALID_INSTRUCTION を足す
const instructAnsweredCodes = new Set(["REQUEST_INVALID_INSTRUCTION"]);

export function instructAnswered(error: unknown): boolean {
  return pcAnswered(error) || instructAnsweredCodes.has(errorCode(error) ?? "");
}

// 保存（save_fix）で PC の境界が答える断り。PC は save_fix の client_request_id を記録せず、内容の版で二重の保存を防ぐ
const saveAnsweredCodes = new Set([
  "AGENT_OFFLINE",
  "VIDEO_INVALID_VIDEO_ID",
  "PROJECT_NOT_FOUND",
  "VIDEO_NOT_FOUND",
  "STATE_CONFLICT",
  "REVISION_CONFLICT",
  "VIDEO_INVALID_EDITS",
  "VIDEO_INVALID_EXPECTED_CONTENT_REVISION",
]);

export function saveAnswered(error: unknown): boolean {
  return saveAnsweredCodes.has(errorCode(error) ?? "");
}
