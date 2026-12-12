// 動画の一覧の行の補足（デザインの PhoneRequest2.dc.html の動画の行）。派生は「「用語」分:秒 から」と長さを「 · 」でつなぐ
const msPerSecond = 1000;
const secondsPerMinute = 60;
const twoDigits = 2;

type VideoTextInput = { state: string; term: string | null; cutTimeMs: number | null; durationMs: number };

// 動画の行の札。作成中は「作成中」、作成の依頼が失敗した作成中は「失敗」（ui.md のツリーの帯と同じ。人が決めた（2026-12-09、
// PR #260 の質問で答えた））
export type VideoBadge = "making" | "failed" | null;

export function videoBadge(video: { state: string; failed: boolean }): VideoBadge {
  if (video.state !== "making") {
    return null;
  }
  return video.failed ? "failed" : "making";
}

type Unavailable = { title: string; description: string };

// YouTube で見られないときの帯の文。失敗の文は人が決めた（2026-12-09、PR #260 の質問で答えた）。
// 次の反映で載る動画（reflect が fixed か new）の題と、手直しした動画（fixed）の説明は人が決めた（2026-12-12、#306 の質問で答えた）。
// 最後の反映の後にできた動画（new）の説明は作業役の案（人の確認待ち、#306）
const unavailableTexts = {
  failed: { title: "作成できませんでした", description: "PCの作成キューで、もう一度試すか取り消してください。" },
  making: { title: "作成中です", description: "できあがってPCで公開すると、ここで見られます。" },
  fixed: {
    title: "PCで反映すると見られます",
    description: "手直しした内容は、PCでこのプロジェクトを反映すると、ここで再生できます。",
  },
  new: { title: "PCで反映すると見られます", description: "PCでこのプロジェクトを反映すると、ここで再生できます。" },
  none: { title: "PCで公開すると見られます", description: "PCでこのプロジェクトを公開すると、ここで再生できます。" },
} as const satisfies Record<string, Unavailable>;

// 埋め込めない動画（youTubeVideoId が null）の帯の文を選ぶ（ui.md の「スマホアプリ プロジェクトと動画」の表示状態）。
// reflect は PC が送る次の反映で載る理由で、知らない値は null と同じに扱う
export function unavailableText(video: { state: string; failed: boolean; reflect: string | null }): Unavailable {
  const badge = videoBadge(video);
  if (badge !== null) {
    return unavailableTexts[badge];
  }
  if (video.reflect === "fixed" || video.reflect === "new") {
    return unavailableTexts[video.reflect];
  }
  return unavailableTexts.none;
}

// プロジェクトの行の補足（デザインの「動画 N本」。人が決めた（2026-12-09、PR #260 の質問で答えた））
export function projectMeta(project: { videoCount: number }): string {
  return `動画 ${project.videoCount}本`;
}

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
