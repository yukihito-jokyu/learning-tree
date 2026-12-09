// 頼む画面の派生の時刻の読み書きと、送る前の入力検査（ui.md の「スマホアプリ 頼む」の「題か用語が空なら送らない。時刻は分:秒」）

const msPerSecond = 1000;
const secondsPerMinute = 60;
const twoDigits = 2;

// 時刻の欄の「分:秒」をミリ秒にする。分は1〜3けた、秒は2けた（00〜59）。形が違えば null
export function parseCutInput(text: string): number | null {
  const match = /^(\d{1,3}):([0-5]\d)$/u.exec(text.trim());
  if (match === null) {
    return null;
  }
  return (Number(match[1]) * secondsPerMinute + Number(match[2])) * msPerSecond;
}

// 切り出す時刻の「05:10」（時刻の欄と同じ、分と秒の2けた）
export function formatCutTime(ms: number): string {
  const total = Math.floor(ms / msPerSecond);
  const minutes = String(Math.floor(total / secondsPerMinute)).padStart(twoDigits, "0");
  return `${minutes}:${String(total % secondsPerMinute).padStart(twoDigits, "0")}`;
}

// 動画の長さの「8:24」（動画の一覧の行と同じ形）
export function formatDuration(ms: number): string {
  const total = Math.floor(ms / msPerSecond);
  return `${Math.floor(total / secondsPerMinute)}:${String(total % secondsPerMinute).padStart(twoDigits, "0")}`;
}

export const termEmptyText = "用語を入れてください。";
// 文は設計書の C002
export const titleEmptyText = "題を入れてください。";

// 時刻の入力検査。通れば null、落ちれば欄の下に出す文（デザインの PhoneRequest2.dc.html の文）。
// 切り出せるのは動画の長さより前（PC の video.CheckCuttable と同じ）
export function cutTimeError(text: string, durationMs: number): string | null {
  const ms = parseCutInput(text);
  if (ms === null) {
    return "「分:秒」の形で入れてください(例:05:10)。";
  }
  if (ms >= durationMs) {
    return `この動画は ${formatDuration(durationMs)} までです。それより前の時刻を入れてください。`;
  }
  return null;
}

// 派生の切り出し元にできる動画か。完了で長さのある動画だけ（PC の video.CheckCuttable）
export function cuttable(video: { state: string; durationMs: number }): boolean {
  return video.state === "ready" && video.durationMs > 0;
}
