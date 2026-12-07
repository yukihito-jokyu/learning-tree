import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode } from "../../error-messages";
import { splitFieldError } from "./video-create-fields";
import type { SplitError } from "./video-create-fields";
import { formatPlayTime } from "./use-video-player";

// ここから切り出すモーダルで使う、時刻の読み書き（欄の「分:秒」は再生の枠と同じ formatPlayTime で書く）・入力検査・誤りの振り分け

const msPerSecond = 1000;
const secondsPerMinute = 60;
const pad = 2;

// 用語の入力検査（ui.md の「用語が空なら「用語を入れてください」と示し、送らない」）。文字数の上限は中核が確かめる
export function termIsEmpty(term: string): boolean {
  return term.trim() === "";
}

export const termEmptyText = "用語を入れてください。";

// ミリ秒を、中核が指示文の {時刻} に入れる形（分:秒の2けたずつ。3分5秒は 03:05）にする。送られる文の例に使う
export function formatCutPreview(ms: number): string {
  const seconds = Math.floor(ms / msPerSecond);
  const minutes = Math.floor(seconds / secondsPerMinute);
  return `${String(minutes).padStart(pad, "0")}:${String(seconds % secondsPerMinute).padStart(pad, "0")}`;
}

// 時刻の欄の「分:秒」をミリ秒にする。形が違えば null
export function parseCutInput(text: string): number | null {
  const match = /^(\d{1,4}):([0-5]\d)$/u.exec(text.trim());
  if (match === null) {
    return null;
  }
  return (Number(match[1]) * secondsPerMinute + Number(match[2])) * msPerSecond;
}

// 時刻の入力検査（ui.md の「時刻は分:秒で、0以上で動画の長さ未満」）。通れば null、落ちれば欄の下に出す文
export function cutTimeError(text: string, durationMs: number): string | null {
  const ms = parseCutInput(text);
  if (ms !== null && ms < durationMs) {
    return null;
  }
  return `0:00〜${formatPlayTime(Math.max(0, durationMs - 1))} の分:秒で入れてください。`;
}

// fieldCodes は、欄の下に出す誤りのコードと、その欄
const fieldCodes = {
  VIDEO_INVALID_TERM: "term",
  VIDEO_INVALID_CUT_TIME_MS: "time",
  REQUEST_INVALID_TEMPLATE_ID: "template",
  REQUEST_INVALID_AGENT: "agent",
  REQUEST_INVALID_MODEL: "model",
} as const;

export type VideoCutField = (typeof fieldCodes)[keyof typeof fieldCodes];

// 誤りの文を、入力欄の下に出すもの（用語・時刻・テンプレート・作成の AI・モデル）と Banner に出すものに分ける
export function splitVideoCutError(error: unknown): SplitError<VideoCutField> {
  return splitFieldError(error, fieldCodes);
}

// 切り出し元が変わった（削除されたか、完了でなくなった）誤りか。ui.md の「STATE_CONFLICTとNOT_FOUNDは
// 「切り出し元が変わりました」と示して閉じる」
export function parentChanged(error: unknown): boolean {
  const code = errorCode(error);
  return code === "STATE_CONFLICT" || code === "VIDEO_NOT_FOUND";
}

export const parentChangedText = {
  title: "切り出し元が変わりました。",
  description: "削除されたか、作り直しています。マップを確かめてから、もう一度選んでください。",
};

// 開いている動画から切り出せるか。切り出せるのは完了で長さのある動画だけ（設計書の「動画の状態」の ready）
export function cuttable(video: VideoResponse | undefined): video is VideoResponse {
  return video !== undefined && video.state === "ready" && video.durationMs > 0;
}
