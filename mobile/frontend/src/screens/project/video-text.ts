// 動画の一覧の行の補足（デザインの PhoneRequest2.dc.html の動画の行）。派生は「「用語」分:秒 から」と長さを「 · 」でつなぐ
const msPerSecond = 1000;
const secondsPerMinute = 60;
const twoDigits = 2;

type VideoTextInput = { state: string; term: string | null; cutTimeMs: number | null; durationMs: number };

function minutesAndSeconds(ms: number): { minutes: number; seconds: string } {
  const total = Math.floor(ms / msPerSecond);
  return {
    minutes: Math.floor(total / secondsPerMinute),
    seconds: String(total % secondsPerMinute).padStart(twoDigits, "0"),
  };
}

// 切り出し点は、頼む画面の時刻の欄と同じ「分:秒」の2けた（05:10）
function cutTimeText(ms: number): string {
  const { minutes, seconds } = minutesAndSeconds(ms);
  return `${String(minutes).padStart(twoDigits, "0")}:${seconds}`;
}

// 長さは「8:24」
function durationText(ms: number): string {
  const { minutes, seconds } = minutesAndSeconds(ms);
  return `${minutes}:${seconds}`;
}

export function videoMeta(video: VideoTextInput): string {
  const parts: string[] = [];
  if (video.term !== null && video.cutTimeMs !== null) {
    parts.push(`「${video.term}」${cutTimeText(video.cutTimeMs)} から`);
  }
  // 作成中の動画はまだ長さが無い
  if (video.state !== "making") {
    parts.push(durationText(video.durationMs));
  }
  return parts.join(" · ");
}
