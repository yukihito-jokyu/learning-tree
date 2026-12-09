const msPerSecond = 1000;
const secondsPerMinute = 60;
const secondsPad = 2;

// 動画の中の時刻を「2:14」の形にする（PC の画面の formatPlayTime と同じ形）
export function playTime(ms: number): string {
  const seconds = Math.floor(ms / msPerSecond);
  return `${String(Math.floor(seconds / secondsPerMinute))}:${String(seconds % secondsPerMinute).padStart(secondsPad, "0")}`;
}
